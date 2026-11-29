//go:build !darwin

package diskimages

import "context"

// Available reports whether DiskImages2.framework is loaded and usable.
func Available() bool {
	return false
}

// ListAttached returns information about all currently attached disk images.
func ListAttached() ([]AttachedDevice, error) {
	return nil, ErrUnsupported
}

// DeviceByBSDName looks up a single currently attached disk image by its BSD
// device name.
func DeviceByBSDName(_ string) (*AttachedDevice, error) {
	return nil, ErrUnsupported
}

// Unmount unmounts the volume identified by bsdName using DiskArbitration.
func Unmount(_ context.Context, _ string, _ UnmountOptions) error {
	return ErrUnsupported
}

// Eject ejects the whole disk identified by bsdName using DiskArbitration.
func Eject(_ context.Context, _ string) error {
	return ErrUnsupported
}

// Detach unmounts all volumes on the whole disk identified by bsdName and then
// ejects it using DiskArbitration.
func Detach(_ context.Context, _ string, _ DetachOptions) error {
	return ErrUnsupported
}
