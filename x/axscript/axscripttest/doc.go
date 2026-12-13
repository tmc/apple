//go:build darwin

// Package axscripttest runs axscript files in Go tests.
//
// Go runs each test on a separate goroutine. Keep the initial goroutine on
// the main thread and let Main service accessibility requests from tests.
//
//	func init() { runtime.LockOSThread() }
//
//	func TestMain(m *testing.M) { os.Exit(axscripttest.Main(m)) }
//
//	func TestFinder(t *testing.T) {
//		axscripttest.RunFile(t, axscript.Config{App: "com.apple.finder"}, "testdata/finder.txt")
//	}
//
// A test script can skip when permissions or the application are unavailable.
//
//	[!trusted] skip 'accessibility permission required'
//	[!app-running] skip 'Finder is not running'
//	exists role=AXMenuBar
//
// Do not run tests that manipulate the same desktop in parallel.
package axscripttest
