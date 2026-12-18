// Package ntfs is a native module that reads NTFS volumes through ntfs-rs.
package ntfs

import (
	"context"
	"iter"

	"github.com/egoist/mygo/native"
)

// Scanner enumerates NTFS volumes and scans their MFT records.
//
//mygo:native
type Scanner interface {
	// Volumes returns the local NTFS volumes that can be scanned.
	Volumes() ([]Volume, error)
	// Scan yields MFT records in batches for volumeID. Each batch contains
	// one entry per non-DOS file name of every in-use base record; hard links
	// share the same Record but have their own Name and Parent. Opening a
	// volume normally requires administrator rights.
	Scan(ctx context.Context, volumeID string) iter.Seq2[[]Entry, error]
	// Journal returns the current USN journal state for volumeID.
	Journal(volumeID string) (Journal, error)
	// Changes returns USN events after since for volumeID.
	Changes(ctx context.Context, volumeID string, since int64) (UsnBatch, error)
}

// Volume is one NTFS volume.
type Volume struct {
	// ID is the stable identifier passed to Scan. It is the volume GUID path
	// when available, otherwise a mount point.
	ID string
	// MountPoint is the path used to build full file paths, such as `C:\`.
	MountPoint string
	// Label is the volume label.
	Label string
}

// Entry is one directory link of an MFT record; hard links share Record but
// have their own Name and Parent.
type Entry struct {
	Name string
	// Parent is the parent directory MFT record number.
	Parent uint32
	// Record is this record's MFT number.
	Record uint32
	// Size is the unnamed data size; values over 32 bits are saturated.
	Size uint32
	// MTime is the modification time as Unix seconds.
	MTime uint32
	// Flags uses bit 0 for directories.
	Flags uint16
}

// Journal is the current state of a volume's USN journal.
type Journal struct {
	JournalID int64
	FirstUSN  int64
	NextUSN   int64
}

// UsnBatch is one batch of USN changes.
type UsnBatch struct {
	JournalID int64
	FirstUSN  int64
	NextUSN   int64
	Wrapped   bool
	Changes   []Change
}

// Change is one USN change event; Parent and Name identify the affected link.
type Change struct {
	USN    int64
	Reason uint32
	Record uint32
	Parent uint32
	Name   string
	// Size and MTime are the current values when the record was readable;
	// delete and rename-old events leave them zero.
	Size  uint32
	MTime uint32
	Flags uint16
}

const (
	// FlagDirectory marks an Entry that is a directory.
	FlagDirectory uint16 = 1

	ReasonDataOverwrite  uint32 = 0x0000_0001
	ReasonDataExtend     uint32 = 0x0000_0002
	ReasonDataTruncation uint32 = 0x0000_0004
	ReasonFileCreate     uint32 = 0x0000_0100
	ReasonFileDelete     uint32 = 0x0000_0200
	ReasonRenameOldName  uint32 = 0x0000_1000
	ReasonRenameNewName  uint32 = 0x0000_2000
	ReasonBasicInfo      uint32 = 0x0000_8000
	ReasonClose          uint32 = 0x8000_0000
)

var (
	// ErrAccessDenied reports that opening the raw volume requires
	// administrator rights.
	ErrAccessDenied = native.NewError("access_denied")
	// ErrVolumeNotFound reports that the requested volume is no longer present.
	ErrVolumeNotFound = native.NewError("volume_not_found")
	// ErrJournalNotActive reports that the volume has no active USN journal.
	ErrJournalNotActive = native.NewError("journal_not_active")
)
