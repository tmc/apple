package virtualization

import (
	"fmt"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// VZVirtualMachineGuestTypeLinux returns the Linux guest identifier used by
// [VZGenericPlatformConfiguration.GuestType]. It fails if this system does
// not export the private constant.
func VZVirtualMachineGuestTypeLinux() (string, error) {
	return guestType("_VZVirtualMachineGuestTypeLinux")
}

// VZVirtualMachineGuestTypeCoprocessor returns the coprocessor guest identifier
// used by [VZGenericPlatformConfiguration.GuestType]. It fails if this system
// does not export the private constant.
func VZVirtualMachineGuestTypeCoprocessor() (string, error) {
	return guestType("_VZVirtualMachineGuestTypeCoprocessor")
}

func guestType(name string) (string, error) {
	addr, err := SymbolAddress(name)
	if err != nil {
		return "", err
	}
	// The exported symbol is a slot holding an NSString *, not the string.
	id := objc.IDValueAt(addr)
	if id == 0 {
		return "", fmt.Errorf("virtualization: %s is nil", name)
	}
	return foundation.NSStringFromID(id).String(), nil
}
