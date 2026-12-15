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
	// in-use base records with a preferred Win32 name. Opening a volume
	// normally requires administrator rights.
	Scan(ctx context.Context, volumeID string) iter.Seq2[[]Entry, error]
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

// Entry is one MFT record.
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

const (
	// FlagDirectory marks an Entry that is a directory.
	FlagDirectory uint16 = 1
)

var (
	// ErrAccessDenied reports that opening the raw volume requires
	// administrator rights.
	ErrAccessDenied = native.NewError("access_denied")
	// ErrVolumeNotFound reports that the requested volume is no longer present.
	ErrVolumeNotFound = native.NewError("volume_not_found")
)
