//go:build darwin

package axscripttest

import (
	"os"
	"strconv"
	"testing"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/x/axscript"
	"rsc.io/script"
)

func TestMainThread(t *testing.T) {
	e, err := axscript.NewEngine(axscript.Config{App: "unused"})
	if err != nil {
		t.Fatal(err)
	}
	var cmdThread, condThread bool
	e.Cmds["probe"] = script.Command(script.CmdUsage{Summary: "check thread"}, func(*script.State, ...string) (script.WaitFunc, error) {
		cmdThread = foundation.GetThreadClass().CurrentThread().IsMainThread()
		return nil, nil
	})
	e.Conds["probe"] = script.Condition("check thread", func(*script.State) (bool, error) {
		condThread = foundation.GetThreadClass().CurrentThread().IsMainThread()
		return true, nil
	})
	engine := testEngine(e)
	if _, err := engine.Cmds["probe"].Run(nil); err != nil {
		t.Fatal(err)
	}
	if ok, err := engine.Conds["probe"].Eval(nil, ""); err != nil || !ok {
		t.Fatalf("condition: %v, %v", ok, err)
	}
	if !cmdThread || !condThread {
		t.Fatalf("ran on main thread: command=%t condition=%t", cmdThread, condThread)
	}
}

func TestOnMainPanic(t *testing.T) {
	want := new(int)
	func() {
		defer func() {
			if got := recover(); got != want {
				t.Fatalf("recovered %v, want %p", got, want)
			}
		}()
		onMain(func() { panic(want) })
	}()
	// The main thread must still be available for cleanup.
	onMain(func() {})
}

func TestFinder(t *testing.T) {
	if os.Getenv("AXSCRIPT_TEST_FINDER") != "1" {
		t.Skip("set AXSCRIPT_TEST_FINDER=1 to query Finder")
	}
	RunFile(t, axscript.Config{App: "com.apple.finder"}, "testdata/finder.txt")
}

func TestSkip(t *testing.T) {
	var skipped bool
	t.Run("script", func(t *testing.T) {
		defer func() { skipped = t.Skipped() }()
		RunFile(t, axscript.Config{App: "unused"}, "testdata/skip.txt")
	})
	if !skipped {
		t.Fatal("script did not skip its test")
	}
}

// Exercise real application lookup without interacting with another process.
func TestSelf(t *testing.T) {
	e, err := axscript.NewEngine(axscript.Config{App: strconv.Itoa(os.Getpid())})
	if err != nil {
		t.Fatal(err)
	}
	defer onMain(e.Close)
	// A test binary may have no accessible windows or application attributes.
	// Lookup and cleanup must still succeed.
	if _, err := testEngine(e).Conds["app-running"].Eval(nil, ""); err != nil {
		t.Fatal(err)
	}
	onMain(e.Close)
}
