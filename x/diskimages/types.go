package diskimages

import (
	"errors"
	"fmt"
	"strings"
)

var (
	// ErrUnsupported is returned on non-Darwin platforms or when the required
	// Apple framework is not available.
	ErrUnsupported = errors.New("diskimages: unsupported on this platform")

	// ErrNotFound is returned when the requested BSD disk device cannot be found.
	ErrNotFound = errors.New("diskimages: device not found")

	// ErrInvalidBSDName is returned when a BSD device name is empty or malformed.
	ErrInvalidBSDName = errors.New("diskimages: invalid BSD device name")
)

// AttachedDevice describes a currently attached disk image device.
type AttachedDevice struct {
	// BSDName is the whole-disk BSD device name (for example, "disk4").
	BSDName string

	// ImagePath is the local filesystem path of the backing disk image, if any.
	ImagePath string

	// ImageURL is the URL string of the backing disk image.
	ImageURL string

	// ShadowPath is the local filesystem path of the shadow file, if any.
	ShadowPath string

	// CachePath is the local filesystem path of the cache file, if any.
	CachePath string

	// MediaSize is the media size in bytes, if reported.
	MediaSize int64

	// BlockSize is the logical block size in bytes, if reported.
	BlockSize int64

	// PID is the process ID of the backing diskimages daemon, if reported.
	PID int

	// FrameworkNum identifies the DiskImages framework version (1 or 2).
	FrameworkNum int64

	// InstanceID is the framework instance identifier for the attached image.
	InstanceID string

	// ReadOnly reports whether the attached media is read-only when
	// determinable from DiskArbitration.
	ReadOnly bool
}

// UnmountOptions configures [Unmount].
type UnmountOptions struct {
	// Force unmounts even if files are still open on the volume.
	Force bool

	// Whole unmounts all volumes tied to the whole disk object.
	Whole bool
}

// DetachOptions configures [Detach].
type DetachOptions struct {
	// Force forces unmounting of busy volumes before ejecting the whole disk.
	Force bool
}

// DissenterError reports a rejection from DiskArbitration during an unmount
// or eject operation.
type DissenterError struct {
	// Operation is the DiskArbitration operation that was rejected
	// ("unmount" or "eject").
	Operation string

	// BSDName is the normalized BSD device name targeted by the operation.
	BSDName string

	// Status is the raw DAReturn status code from the dissenter.
	Status int32

	// StatusName is the human-readable DAReturn constant name, if known.
	StatusName string

	// Message is the optional status string supplied by the dissenter.
	Message string
}

func (e *DissenterError) Error() string {
	if e == nil {
		return ""
	}
	status := e.StatusName
	if status == "" {
		status = fmt.Sprintf("DAReturn(%d)", e.Status)
	}
	if e.Message != "" {
		return fmt.Sprintf("diskimages: %s %s rejected (%s): %s", e.Operation, e.BSDName, status, e.Message)
	}
	return fmt.Sprintf("diskimages: %s %s rejected (%s)", e.Operation, e.BSDName, status)
}

// normalizeBSDName converts "/dev/disk4", "/dev/rdisk4", "rdisk4", or "disk4"
// into "disk4". It rejects empty names, path traversal, and names that do not
// begin with "disk" followed by at least one digit.
func normalizeBSDName(name string) (string, error) {
	s := strings.TrimSpace(name)
	s = strings.TrimPrefix(s, "/dev/")
	if strings.HasPrefix(s, "rdisk") {
		s = s[1:]
	}
	if !strings.HasPrefix(s, "disk") || len(s) <= len("disk") {
		return "", fmt.Errorf("%w: %q", ErrInvalidBSDName, name)
	}
	if strings.ContainsAny(s, "/ \t\r\n") {
		return "", fmt.Errorf("%w: %q", ErrInvalidBSDName, name)
	}
	rest := s[len("disk"):]
	if rest[0] < '0' || rest[0] > '9' {
		return "", fmt.Errorf("%w: %q", ErrInvalidBSDName, name)
	}
	for i := 0; i < len(rest); i++ {
		c := rest[i]
		if (c < '0' || c > '9') && c != 's' {
			return "", fmt.Errorf("%w: %q", ErrInvalidBSDName, name)
		}
	}
	return s, nil
}
