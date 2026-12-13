//go:build darwin

package axscripttest

import (
	"bytes"
	"io"
	"os"
	"testing"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/x/axscript"
	"golang.org/x/tools/txtar"
	"rsc.io/script"
	"rsc.io/script/scripttest"
)

var requests chan func()

// Main runs m while serving accessibility calls on the main OS thread.
// Call it from TestMain after locking the initial goroutine in init.
func Main(m *testing.M) int {
	requests = make(chan func())
	done := make(chan int)
	go func() { done <- m.Run() }()
	for {
		select {
		case f := <-requests:
			objc.AutoreleasePool(f)
		case result := <-done:
			return result
		}
	}
}

func onMain(f func()) {
	// Re-panic on the test goroutine so its deferred cleanup can still
	// use the main thread.
	done := make(chan any)
	requests <- func() {
		defer func() { done <- recover() }()
		f()
	}
	if v := <-done; v != nil {
		panic(v)
	}
}

// RunFile runs the script in the comment of a txtar file. Its files are
// extracted into a fresh temporary directory. Scripts start with a system
// PATH and private HOME and TMPDIR. The skip command skips the test.
func RunFile(t *testing.T, cfg axscript.Config, file string) {
	t.Helper()
	if requests == nil {
		t.Fatal("axscripttest: call axscripttest.Main from TestMain")
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	ar := txtar.Parse(data)
	e, err := axscript.NewEngine(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer onMain(e.Close)
	// scripttest.Run logs the initial environment in verbose mode.
	dir := t.TempDir()
	env := []string{"PATH=/usr/bin:/bin:/usr/sbin:/sbin", "HOME=" + dir, "TMPDIR=" + dir}
	s, err := script.NewState(t.Context(), dir, env)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ExtractFiles(ar); err != nil {
		s.CloseAndWait(io.Discard)
		t.Fatal(err)
	}
	scripttest.Run(t, testEngine(e), s, file, bytes.NewReader(ar.Comment))
}

// Keep testing operations (especially Skip and Fatal) on the test goroutine.
// Only AX commands and conditions need to cross to the main thread.
func testEngine(e *axscript.Engine) *script.Engine {
	test := &script.Engine{Cmds: scripttest.DefaultCmds(), Conds: scripttest.DefaultConds()}
	for name, cmd := range e.Cmds {
		if test.Cmds[name] != nil {
			continue
		}
		test.Cmds[name] = script.Command(*cmd.Usage(), func(s *script.State, args ...string) (wait script.WaitFunc, err error) {
			onMain(func() { wait, err = cmd.Run(s, args...) })
			return wait, err
		})
	}
	for name, cond := range e.Conds {
		if test.Conds[name] != nil {
			continue
		}
		test.Conds[name] = script.Condition(cond.Usage().Summary, func(s *script.State) (ok bool, err error) {
			onMain(func() { ok, err = cond.Eval(s, "") })
			return ok, err
		})
	}
	return test
}
