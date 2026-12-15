package virtualization

import "github.com/tmc/apple/objc"

// CanPreserveDevice reports whether the configuration supports reading preserveDevice.
func (v VZIOUSBHostPassthroughDeviceConfiguration) CanPreserveDevice() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("preserveDevice"))
}

// PreserveDevice reports the private preserveDevice setting. It returns
// [objc.ErrUnrecognizedSelector] if the getter is unavailable.
func (v VZIOUSBHostPassthroughDeviceConfiguration) PreserveDevice() (bool, error) {
	if !v.CanPreserveDevice() {
		return false, &objc.UnrecognizedSelectorError{Selector: "preserveDevice"}
	}
	return objc.Send[bool](v.ID, objc.Sel("preserveDevice")), nil
}

// CanSetPreserveDevice reports whether the configuration supports writing preserveDevice.
func (v VZIOUSBHostPassthroughDeviceConfiguration) CanSetPreserveDevice() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("setPreserveDevice:"))
}

// SetPreserveDevice changes the private preserveDevice setting. It returns
// [objc.ErrUnrecognizedSelector] if the setter is unavailable.
func (v VZIOUSBHostPassthroughDeviceConfiguration) SetPreserveDevice(preserve bool) error {
	if !v.CanSetPreserveDevice() {
		return &objc.UnrecognizedSelectorError{Selector: "setPreserveDevice:"}
	}
	objc.Send[struct{}](v.ID, objc.Sel("setPreserveDevice:"), preserve)
	return nil
}
