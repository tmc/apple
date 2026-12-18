// Package appletest provides test helpers for macOS Go tests, including
// automatic ad-hoc entitlement signing, macOS version gating, and GUI session
// detection.
//
// Call [RunWithEntitlements] from TestMain for tests that require macOS
// entitlements (such as Hypervisor.framework or Virtualization.framework)
// without manual codesign wrappers:
//
//	func TestMain(m *testing.M) {
//		appletest.RunWithEntitlements(m, appletest.Hypervisor)
//	}
//
// When the test binary does not yet carry the requested entitlements on macOS,
// RunWithEntitlements copies the executable to a temporary path, ad-hoc signs
// it via [github.com/tmc/apple/x/codesign], and re-executes it once with the
// original test flags. Set APPLETEST_NO_RESIGN=1 to disable automatic signing.
//
// Use [MacOSVersion] and [RequireMacOS] to gate tests by macOS version, and
// [HasGUISession] and [RequireGUI] to skip interactive GUI or Accessibility
// tests when running headless (such as over SSH).
package appletest
