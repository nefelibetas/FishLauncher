//! Rust implementation of the NTFS native module, backed by ntfs-rs.

mod mygo;

use mygo::*;
use ntfs_core::{
    AttributeData, AttributeList, FileName, MftRecord, Namespace, Runlist,
    ATTRIBUTE_ATTRIBUTE_LIST, ATTRIBUTE_DATA, ATTRIBUTE_FILE_NAME,
};
use ntfs_rs::NtfsVolume;
use ntfs_win32::{
    Error as Win32Error, RawVolume, UsnReadOptions, Volume as NtfsVolumeInfo,
};
use std::sync::Arc;

const SCAN_BATCH_RECORDS: u64 = 65_536;
const SCAN_BUFFER_BYTES: usize = 4 * 1024 * 1024;
const ROOT_RECORD: u32 = 5;
const REASON_FILE_DELETE: u32 = 0x0000_0200;
const REASON_RENAME_OLD_NAME: u32 = 0x0000_1000;

pub fn make_scanner() -> Result<Arc<dyn Scanner>, Error> {
    Ok(Arc::new(NativeScanner))
}

struct NativeScanner;

impl Scanner for NativeScanner {
    fn volumes(&self) -> Result<Vec<Volume>, Error> {
        let list = ntfs_win32::volumes().map_err(map_win32)?;
        let mut result = Vec::new();
        for volume in list {
            let Ok(details) = volume.probe() else {
                continue;
            };
            if !details.is_ntfs() {
                continue;
            }
            let Some(id) = volume_id(&volume) else {
                continue;
            };
            let Some(mount_point) = mount_point(&volume) else {
                continue;
            };
            result.push(Volume {
                id,
                mount_point,
                label: details.label,
            });
        }
        Ok(result)
    }

    fn scan(&self, _ctx: &Context, volume_id: String) -> Stream<Result<Vec<Entry>, Error>> {
        let volume = match open_volume(&volume_id) {
            Ok(volume) => volume,
            Err(error) => return stream_of(std::iter::once(Err(error))),
        };
        let end = volume.mft_record_count();
        stream_of(ScanState {
            volume,
            next: 0,
            end,
        })
    }

    fn journal(&self, volume_id: String) -> Result<Journal, Error> {
        let mut volume = open_volume(&volume_id)?;
        let journal = volume.usn_journal().map_err(map_ntfs)?;
        Ok(Journal {
            journal_id: journal.journal_id as i64,
            first_usn: journal.first_usn,
            next_usn: journal.next_usn,
        })
    }

    fn changes(&self, ctx: &Context, volume_id: String, since: i64) -> Result<UsnBatch, Error> {
        ctx.check()?;
        let mut volume = open_volume(&volume_id)?;
        let batch = volume
            .scan_usn_collect(Some(since), UsnReadOptions::default())
            .map_err(map_ntfs)?;
        ctx.check()?;
        let mut changes = Vec::with_capacity(batch.events.len());
        for event in batch.events {
            let Ok(record) = u32::try_from(event.file_id.record_number()) else {
                continue;
            };
            let parent = u32::try_from(event.parent_file_id.record_number()).unwrap_or(0);
            let event_flags = if event.is_directory() {
                ntfs_flags::FLAG_DIRECTORY
            } else {
                0
            };
            let old_or_deleted = event.reason & (REASON_FILE_DELETE | REASON_RENAME_OLD_NAME) != 0;
            let (name, size, mtime, flags, parent) = if old_or_deleted {
                (event.name, 0, 0, event_flags, parent)
            } else if let Some(entry) = entry_for_record(&mut volume, record) {
                (entry.name, entry.size, entry.m_time, entry.flags, entry.parent)
            } else {
                (event.name, 0, 0, event_flags, parent)
            };
            changes.push(Change {
                usn: event.usn,
                reason: event.reason,
                record,
                parent,
                name,
                size,
                m_time: mtime,
                flags,
            });
        }
        Ok(UsnBatch {
            journal_id: batch.journal_id as i64,
            first_usn: batch.first_usn,
            next_usn: batch.next_usn,
            wrapped: batch.wrapped,
            changes,
        })
    }
}

struct ScanState {
    volume: NtfsVolume<RawVolume>,
    next: u64,
    end: u64,
}

// RawVolume holds a Win32 HANDLE as a raw pointer, so rustc cannot prove it is
// Send. The stream moves the handle to its own worker thread and only that
// thread reads the volume; no other thread shares it.
unsafe impl Send for ScanState {}

impl Iterator for ScanState {
    type Item = Result<Vec<Entry>, Error>;

    fn next(&mut self) -> Option<Self::Item> {
        if self.next >= self.end {
            return None;
        }
        let start = self.next;
        let end = (start + SCAN_BATCH_RECORDS).min(self.end);
        self.next = end;

        let mut entries = Vec::new();
        let result = self.volume.scan_mft_batched(
            start,
            end,
            SCAN_BUFFER_BYTES,
            |volume, index, bytes| {
                if let Some(entry) = parse_entry(volume, index, bytes) {
                    entries.push(entry);
                }
                Ok(())
            },
        );
        Some(match result {
            Ok(()) => Ok(entries),
            Err(error) => Err(map_ntfs(error)),
        })
    }
}

fn open_volume(id: &str) -> Result<NtfsVolume<RawVolume>, Error> {
    let volumes = ntfs_win32::volumes().map_err(map_win32)?;
    let volume = volumes
        .into_iter()
        .find(|volume| volume_id(volume).as_deref() == Some(id))
        .ok_or(NtfsError::VolumeNotFound)?;
    NtfsVolume::open_volume(&volume).map_err(map_ntfs)
}

fn volume_id(volume: &NtfsVolumeInfo) -> Option<String> {
    if let Some(name) = &volume.volume_name {
        return Some(name.to_string_lossy().into_owned());
    }
    volume
        .mount_points
        .first()
        .map(|path| path.to_string_lossy().into_owned())
}

fn mount_point(volume: &NtfsVolumeInfo) -> Option<String> {
    // 无盘符的 NTFS 卷（如恢复分区）不作为搜索来源，避免路径无法展示。
    let letter = volume.drive_letter()?;
    let prefix = format!("{letter}:");
    volume
        .mount_points
        .iter()
        .find(|path| path.to_string_lossy().starts_with(&prefix))
        .map(|path| path.to_string_lossy().into_owned())
}

fn map_win32(error: Win32Error) -> Error {
    match error {
        Win32Error::AccessDenied { .. } => NtfsError::AccessDenied.into(),
        Win32Error::JournalNotActive => NtfsError::JournalNotActive.into(),
        other => Error::other(other),
    }
}

fn map_ntfs(error: ntfs_rs::Error) -> Error {
    if let ntfs_rs::Error::Win32(error) = &error {
        match error {
            Win32Error::AccessDenied { .. } => return NtfsError::AccessDenied.into(),
            Win32Error::JournalNotActive => return NtfsError::JournalNotActive.into(),
            _ => {}
        }
    }
    Error::other(error)
}

struct NameCandidate {
    parent: u32,
    name: String,
    size: u32,
    mtime: u32,
    namespace: Namespace,
}

fn entry_for_record(volume: &mut NtfsVolume<RawVolume>, record: u32) -> Option<Entry> {
    let index = u64::from(record);
    let bytes = volume.read_mft_record(index).ok()?;
    parse_entry(volume, index, &bytes)
}

fn parse_entry(volume: &mut NtfsVolume<RawVolume>, index: u64, bytes: &[u8]) -> Option<Entry> {
    let record_number = u32::try_from(index).ok()?;
    let record = MftRecord::parse(bytes).ok()?;
    let header = record.header();
    if !header.is_in_use()
        || header.base_record != 0
        || header.record_number == ROOT_RECORD
        || record_number == ROOT_RECORD
    {
        return None;
    }

    let mut chosen: Option<NameCandidate> = None;
    for attribute in record.attributes() {
        let Ok(attribute) = attribute else {
            break;
        };
        if attribute.header().type_code != ATTRIBUTE_FILE_NAME {
            continue;
        }
        let Ok(file_name) = attribute.as_file_name() else {
            continue;
        };
        if file_name.namespace == Namespace::Dos {
            continue;
        }
        let candidate = candidate_from(&file_name)?;
        let replace = match &chosen {
            None => true,
            Some(existing) => existing.namespace != Namespace::Win32 && candidate.namespace == Namespace::Win32,
        };
        if replace {
            chosen = Some(candidate);
            if chosen.as_ref().is_some_and(|value| value.namespace == Namespace::Win32) {
                break;
            }
        }
    }

    let name = chosen?;
    if name.name.is_empty() {
        return None;
    }
    let size = if header.is_directory() {
        0
    } else {
        resolve_unnamed_data_size(volume, &record, index)
            .unwrap_or(u64::from(name.size))
            .min(u64::from(u32::MAX)) as u32
    };
    Some(Entry {
        name: name.name,
        parent: name.parent,
        record: record_number,
        size,
        m_time: name.mtime,
        flags: if header.is_directory() {
            ntfs_flags::FLAG_DIRECTORY
        } else {
            0
        },
    })
}

// `$FILE_NAME` 里的 real_size 不总是与数据流同步；优先读取无名
// `$DATA` 属性的实际大小。
// `$DATA` 可能只出现在 `$ATTRIBUTE_LIST` 指向的扩展 MFT 记录里。
fn resolve_unnamed_data_size(
    volume: &mut NtfsVolume<RawVolume>,
    record: &MftRecord<'_>,
    record_number: u64,
) -> Option<u64> {
    let direct = unnamed_data_size(record);
    if direct.is_some_and(|value| value > 0) {
        return direct;
    }
    if let Some(size) = attribute_list_data_size(volume, record, record_number) {
        return Some(size);
    }
    direct
}

fn attribute_list_data_size(
    volume: &mut NtfsVolume<RawVolume>,
    record: &MftRecord<'_>,
    record_number: u64,
) -> Option<u64> {
    let value = attribute_list_value(volume, record)?;
    let target = {
        let list = AttributeList::parse(&value).ok()?;
        let mut target = None;
        for entry in list.entries() {
            let Ok(entry) = entry else {
                break;
            };
            if entry.type_code == ATTRIBUTE_DATA && entry.is_unnamed() && entry.lowest_vcn == 0 {
                target = Some((entry.file_reference, entry.attribute_id));
                break;
            }
        }
        target
    };
    let (reference, attribute_id) = target?;
    if reference.record_number == record_number {
        return size_from_attributes(record, attribute_id);
    }
    let bytes = volume.read_mft_record(reference.record_number).ok()?;
    let extension = MftRecord::parse(&bytes).ok()?;
    if extension.header().sequence_number != reference.sequence_number {
        return None;
    }
    size_from_attributes(&extension, attribute_id)
}

fn size_from_attributes(record: &MftRecord<'_>, attribute_id: u16) -> Option<u64> {
    for attribute in record.attributes() {
        let Ok(attribute) = attribute else {
            break;
        };
        if attribute.header().type_code != ATTRIBUTE_DATA
            || attribute.header().attribute_id != attribute_id
            || !attribute.is_unnamed()
        {
            continue;
        }
        return match attribute.header().data {
            AttributeData::Resident { value_length, .. } => Some(u64::from(value_length)),
            AttributeData::NonResident { data_size, .. } => Some(data_size),
        };
    }
    None
}

fn attribute_list_value(
    volume: &mut NtfsVolume<RawVolume>,
    record: &MftRecord<'_>,
) -> Option<Vec<u8>> {
    for attribute in record.attributes() {
        let Ok(attribute) = attribute else {
            break;
        };
        if attribute.header().type_code != ATTRIBUTE_ATTRIBUTE_LIST {
            continue;
        }
        if let Some(value) = attribute.resident_value() {
            return Some(value.to_vec());
        }
        let AttributeData::NonResident {
            data_size,
            lowest_vcn: 0,
            ..
        } = attribute.header().data
        else {
            continue;
        };
        let runs = attribute.runlist().ok()??;
        return read_runlist(volume, &runs, data_size);
    }
    None
}

fn read_runlist(
    volume: &mut NtfsVolume<RawVolume>,
    runs: &Runlist,
    size: u64,
) -> Option<Vec<u8>> {
    const MAX_ATTRIBUTE_LIST_BYTES: usize = 16 * 1024 * 1024;
    let size = usize::try_from(size).ok()?;
    if size > MAX_ATTRIBUTE_LIST_BYTES {
        return None;
    }
    let cluster = u64::from(volume.boot().bytes_per_cluster);
    if cluster == 0 {
        return None;
    }
    let mut data = vec![0u8; size];
    for run in runs.runs() {
        let run_start = run.vcn.checked_mul(cluster)?;
        if run_start >= size as u64 {
            break;
        }
        let Some(lcn) = run.lcn else {
            continue;
        };
        let run_bytes = run.clusters.checked_mul(cluster)?;
        let take = run_bytes.min(size as u64 - run_start);
        let start = usize::try_from(run_start).ok()?;
        let take = usize::try_from(take).ok()?;
        let offset = lcn.checked_mul(cluster)?;
        volume.read_raw_at(offset, &mut data[start..start + take]).ok()?;
    }
    Some(data)
}

fn unnamed_data_size(record: &MftRecord<'_>) -> Option<u64> {
    let mut size: Option<u64> = None;
    for attribute in record.attributes() {
        let Ok(attribute) = attribute else {
            break;
        };
        if attribute.header().type_code != ATTRIBUTE_DATA || !attribute.is_unnamed() {
            continue;
        }
        let candidate = match attribute.header().data {
            AttributeData::Resident { value_length, .. } => u64::from(value_length),
            AttributeData::NonResident {
                lowest_vcn: 0,
                data_size,
                ..
            } => data_size,
            _ => continue,
        };
        size = Some(size.map_or(candidate, |current| current.max(candidate)));
    }
    size
}

fn candidate_from(file_name: &FileName<'_>) -> Option<NameCandidate> {
    let parent = u32::try_from(file_name.parent.record_number).ok()?;
    Some(NameCandidate {
        parent,
        name: file_name.name_lossy(),
        size: file_name.real_size.min(u32::MAX as u64) as u32,
        mtime: filetime_to_unix(file_name.modify_time),
        namespace: file_name.namespace,
    })
}

fn filetime_to_unix(filetime: u64) -> u32 {
    const EPOCH_DIFF_SECONDS: u64 = 11_644_473_600;
    let seconds = filetime / 10_000_000;
    seconds
        .saturating_sub(EPOCH_DIFF_SECONDS)
        .min(u32::MAX as u64) as u32
}

mod ntfs_flags {
    pub const FLAG_DIRECTORY: u16 = 1;
}
