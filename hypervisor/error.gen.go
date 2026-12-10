// Code generated from Apple documentation for Hypervisor. DO NOT EDIT.

package hypervisor

// Additional arm64 hv_return_t codes from <arm64/hv/hv_kern_types.h> that are
// not emitted by Apple's DocC documentation.
const (
	// HVIllegalGuestState indicates that the guest state is invalid for execution (0xfae94004).
	HVIllegalGuestState HVReturn = -85377020
	// HVExists indicates that the requested resource already exists (0xfae94008).
	// On x86_64 the same numeric value is named [HVFault].
	HVExists HVReturn = -85377016
)

// Error implements the error interface for [HVReturn].
func (e HVReturn) Error() string {
	switch e {
	case HVIllegalGuestState:
		return "HVIllegalGuestState"
	default:
		return e.String()
	}
}

// Err returns nil if e is [HVSuccess], or e as a Go error otherwise.
func (e HVReturn) Err() error {
	if e == HVSuccess {
		return nil
	}
	return e
}
