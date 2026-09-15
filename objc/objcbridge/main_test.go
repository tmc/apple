package objcbridge

import (
	"os"
	"testing"

	"github.com/ebitengine/purego"
)

// TestMain loads CoreFoundation before any test runs.
//
// A Go test binary links neither CoreFoundation nor Foundation, and the
// Objective-C runtime refuses a handful of NSObject methods without it:
// -[NSObject methodSignatureForSelector:] aborts the process with
// "not available without CoreFoundation" rather than returning nil. An abort
// takes the whole binary down, so one test reaching that selector reports no
// verdict for any other test in the package.
//
// RTLD_GLOBAL matters: the runtime looks the implementation up by symbol, so
// loading the framework privately does not satisfy it.
func TestMain(m *testing.M) {
	if _, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_LAZY|purego.RTLD_GLOBAL); err != nil {
		panic("load CoreFoundation: " + err.Error())
	}
	os.Exit(m.Run())
}
