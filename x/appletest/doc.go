// Package appletest provides test helpers for running Go tests that require
// macOS entitlements (such as Hypervisor.framework or Virtualization.framework)
// without manual codesign wrappers.
//
// Call [RunWithEntitlements] from TestMain:
//
//	func TestMain(m *testing.M) {
//		appletest.RunWithEntitlements(m, appletest.Hypervisor)
//	}
//
// When the test binary does not yet carry the requested entitlements on macOS,
// RunWithEntitlements copies the executable to a temporary path, ad-hoc signs
// it via [github.com/tmc/apple/x/codesign], and re-executes it once with the
// original test flags. Set APPLETEST_NO_RESIGN=1 to disable automatic signing.
package appletest
