//go:build !darwin

package appletest

import (
	"os"
	"testing"
)

// HasEntitlement reports whether the current executable is signed with key.
// On non-darwin platforms it always returns false.
func HasEntitlement(key string) bool {
	return false
}

// RunWithEntitlements runs m.Run directly on non-darwin platforms.
func RunWithEntitlements(m *testing.M, entitlements ...string) {
	os.Exit(m.Run())
}
