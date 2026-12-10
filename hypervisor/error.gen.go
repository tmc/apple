// Code generated from Apple documentation for Hypervisor. DO NOT EDIT.

package hypervisor

// Error implements the error interface for [HVReturn].
func (e HVReturn) Error() string {
	return e.String()
}

// Err returns nil if e is [HVSuccess], or e as a Go error otherwise.
func (e HVReturn) Err() error {
	if e == HVSuccess {
		return nil
	}
	return e
}
