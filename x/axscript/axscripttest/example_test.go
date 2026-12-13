//go:build darwin

package axscripttest_test

import (
	"os"
	"runtime"
	"testing"

	"github.com/tmc/apple/x/axscript"
	"github.com/tmc/apple/x/axscript/axscripttest"
)

func init() { runtime.LockOSThread() }

func TestMain(m *testing.M) {
	os.Exit(axscripttest.Main(m))
}

func TestScript(t *testing.T) {
	t.Setenv("AXSCRIPT_PARENT_ONLY", "parent-only-value")
	axscripttest.RunFile(t, axscript.Config{App: "unused"}, "testdata/offline.txt")
}
