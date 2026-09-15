//go:build darwin

package objectivec_test

import (
	"os"
	"testing"

	"github.com/ebitengine/purego"
)

// TestMain loads CoreFoundation before the examples run.
//
// A Go test binary links no Apple framework, and the Objective-C classes these
// examples message are unusable until one is loaded: -[NSString description]
// returns an empty string rather than failing, so the example reports a wrong
// answer instead of an error. RTLD_GLOBAL matters because the runtime resolves
// implementations by symbol; a private load does not satisfy it.
func TestMain(m *testing.M) {
	if _, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_LAZY|purego.RTLD_GLOBAL); err != nil {
		panic("load CoreFoundation: " + err.Error())
	}
	os.Exit(m.Run())
}
