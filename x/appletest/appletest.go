package appletest

import (
	"strconv"
	"strings"
	"testing"

	"github.com/tmc/apple/entitlements"
)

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

// RequireMacOS skips the test if the host is not running at least macOS
// major.minor.
func RequireMacOS(t testing.TB, major, minor int) {
	t.Helper()
	curMajor, curMinor, curPatch := MacOSVersion()
	if curMajor == 0 {
		t.Skipf("requires macOS %d.%d+ (macOS version unavailable)", major, minor)
	}
	if !versionAtLeast(curMajor, curMinor, major, minor) {
		t.Skipf("requires macOS %d.%d+ (running macOS %d.%d.%d)", major, minor, curMajor, curMinor, curPatch)
	}
}

// RequireGUI skips the test if the current process does not have an
// interactive macOS GUI session (for example, over headless SSH or on a
// non-darwin host).
func RequireGUI(t testing.TB) {
	t.Helper()
	if !HasGUISession() {
		t.Skip("requires an interactive macOS GUI session")
	}
}

func versionAtLeast(curMajor, curMinor, wantMajor, wantMinor int) bool {
	return curMajor > wantMajor || (curMajor == wantMajor && curMinor >= wantMinor)
}

func parseOSVersion(s string) (major, minor, patch int) {
	s = strings.Trim(s, " \t\r\n\x00")
	if s == "" {
		return 0, 0, 0
	}
	parts := strings.Split(s, ".")
	v, err := strconv.Atoi(parts[0])
	if err != nil || v <= 0 {
		return 0, 0, 0
	}
	major = v
	if len(parts) >= 2 {
		if v, err := strconv.Atoi(parts[1]); err == nil && v >= 0 {
			minor = v
		}
	}
	if len(parts) >= 3 {
		if v, err := strconv.Atoi(parts[2]); err == nil && v >= 0 {
			patch = v
		}
	}
	return major, minor, patch
}
