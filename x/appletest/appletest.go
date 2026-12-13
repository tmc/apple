package appletest

import "github.com/tmc/apple/entitlements"

// Common macOS entitlements that work with ad-hoc signing.
// Additional constants are available in package [entitlements].
const (
	Hypervisor     = entitlements.Hypervisor
	Virtualization = entitlements.Virtualization
)

// Plist returns an XML entitlements property list enabling every key in
// keys as <true/>.
func Plist(keys ...string) []byte {
	return entitlements.Plist(keys...)
}
