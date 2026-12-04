//go:build darwin && arm64

package jaccl

import (
	"context"
	"runtime"
	"sync"
	"testing"

	"github.com/tmc/apple/x/workgroup"
)

func TestCurrentThreadToken(t *testing.T) {
	var t1, t2 uintptr
	var ready sync.WaitGroup
	ready.Add(2)
	release := make(chan struct{})
	var done sync.WaitGroup
	done.Add(2)

	capture := func(dst *uintptr) {
		defer done.Done()
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		a := currentThreadToken()
		b := currentThreadToken()
		if a == 0 || a != b {
			t.Errorf("currentThreadToken unstable or zero: %x vs %x", a, b)
		}
		*dst = a
		ready.Done()
		<-release
	}
	go capture(&t1)
	go capture(&t2)
	ready.Wait()
	close(release)
	done.Wait()

	if t1 == 0 || t2 == 0 || t1 == t2 {
		t.Fatalf("distinct locked OS threads returned tokens %x and %x", t1, t2)
	}
}

func TestParseWireQoSMode(t *testing.T) {
	tests := []struct {
		raw  string
		want wireQoSMode
	}{
		{"", wireQoSSticky},
		{"sticky", wireQoSSticky},
		{"STICKY", wireQoSSticky},
		{" pinned ", wireQoSSticky},
		{"per_op", wireQoSPerOp},
		{"per-op", wireQoSPerOp},
		{"PER_OP", wireQoSPerOp},
		{"none", wireQoSNone},
		{"off", wireQoSNone},
		{"unknown", wireQoSSticky},
	}
	for _, tc := range tests {
		if got := parseWireQoSMode(tc.raw); got != tc.want {
			t.Errorf("parseWireQoSMode(%q) = %v, want %v", tc.raw, got, tc.want)
		}
	}
}

// runOnRestoredThread runs fn on a locked goroutine initialized to Default QoS
// and restores the original QoS before unlocking so sticky-QoS tests do not
// leak UserInteractive onto shared test Ms.
func runOnRestoredThread(t *testing.T, fn func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		origClass, origRel, origErr := workgroup.CurrentThreadQoS()
		if origErr != nil || origClass == workgroup.Unspecified {
			origClass, origRel = workgroup.Default, 0
		}
		defer func() {
			_ = workgroup.SetThreadQoS(origClass, origRel)
		}()
		if err := workgroup.SetThreadQoS(workgroup.Default, 0); err != nil {
			t.Errorf("SetThreadQoS(Default): %v", err)
			return
		}
		fn()
	}()
	<-done
}

func TestLockWireThreadQoS(t *testing.T) {
	t.Run("sticky", func(t *testing.T) {
		runOnRestoredThread(t, func() {
			var s wireQoSScratch
			before := wireQoSPromotionCount()
			w := lockWireThreadWithMode(&s, WireQoSSticky)
			got, _, err := workgroup.CurrentThreadQoS()
			if err != nil || got != workgroup.UserInteractive {
				t.Errorf("locked QoS = %v, %v; want UserInteractive", got, err)
			}
			afterFirst := wireQoSPromotionCount()
			if afterFirst != before+1 {
				t.Errorf("promotions after first lock = %d, want +1", afterFirst-before)
			}
			w.unlock(&s)

			// Sticky mode must leave the OS thread at UserInteractive after unlock.
			got, _, err = workgroup.CurrentThreadQoS()
			if err != nil || got != workgroup.UserInteractive {
				t.Errorf("post-unlock sticky QoS = %v, %v; want UserInteractive", got, err)
			}

			// A second lock on the same OS thread must not re-promote.
			w2 := lockWireThreadWithMode(&s, WireQoSSticky)
			w2.unlock(&s)
			if got := wireQoSPromotionCount(); got != afterFirst {
				t.Errorf("promotions after second lock = %d, want 0 additional", got-afterFirst)
			}
		})
	})

	t.Run("per_op", func(t *testing.T) {
		runOnRestoredThread(t, func() {
			var s wireQoSScratch
			before := wireQoSPromotionCount()
			w := lockWireThreadWithMode(&s, WireQoSPerOp)
			got, _, err := workgroup.CurrentThreadQoS()
			if err != nil || got != workgroup.UserInteractive {
				t.Errorf("locked QoS = %v, %v; want UserInteractive", got, err)
			}
			if got := wireQoSPromotionCount(); got != before+1 {
				t.Errorf("promotions = %d, want +1", got-before)
			}
			w.unlock(&s)

			got, _, err = workgroup.CurrentThreadQoS()
			if err != nil || got != workgroup.Default {
				t.Errorf("post-unlock per_op QoS = %v, %v; want Default", got, err)
			}
		})
	})

	t.Run("none", func(t *testing.T) {
		runOnRestoredThread(t, func() {
			var s wireQoSScratch
			before := wireQoSPromotionCount()
			w := lockWireThreadWithMode(&s, WireQoSNone)
			got, _, err := workgroup.CurrentThreadQoS()
			if err != nil || got != workgroup.Default {
				t.Errorf("locked none QoS = %v, %v; want Default", got, err)
			}
			if got := wireQoSPromotionCount(); got != before {
				t.Errorf("promotions in none mode = %d, want 0", got-before)
			}
			w.unlock(&s)
		})
	})

	t.Run("nested_run_pinned", func(t *testing.T) {
		runOnRestoredThread(t, func() {
			err := workgroup.RunPinned(context.Background(), workgroup.UserInteractive, nil, func(context.Context) error {
				var s wireQoSScratch
				before := wireQoSPromotionCount()
				w := lockWireThreadWithMode(&s, WireQoSSticky)
				got, _, err := workgroup.CurrentThreadQoS()
				if err != nil || got != workgroup.UserInteractive {
					t.Errorf("nested locked QoS = %v, %v; want UserInteractive", got, err)
				}
				w.unlock(&s)
				if got := wireQoSPromotionCount(); got != before {
					t.Errorf("nested promotions = %d, want 0", got-before)
				}
				return nil
			})
			if err != nil {
				t.Fatalf("RunPinned: %v", err)
			}
			got, _, err := workgroup.CurrentThreadQoS()
			if err != nil || got != workgroup.Default {
				t.Errorf("post-RunPinned QoS = %v, %v; want Default", got, err)
			}
		})
	})

	t.Run("sticky_after_run_pinned", func(t *testing.T) {
		runOnRestoredThread(t, func() {
			var s wireQoSScratch
			err := workgroup.RunPinned(context.Background(), workgroup.UserInteractive, nil, func(context.Context) error {
				w := lockWireThreadWithMode(&s, WireQoSSticky)
				w.unlock(&s)
				return nil
			})
			if err != nil {
				t.Fatalf("RunPinned: %v", err)
			}
			// RunPinned restored this locked OS thread back to Default.
			// A subsequent sticky-mode lockWireThread reusing the same scratch
			// must still promote it to UserInteractive rather than trusting a
			// cached token observed during RunPinned.
			w := lockWireThreadWithMode(&s, WireQoSSticky)
			got, _, err := workgroup.CurrentThreadQoS()
			w.unlock(&s)
			if err != nil || got != workgroup.UserInteractive {
				t.Errorf("post-RunPinned sticky QoS = %v, %v; want UserInteractive", got, err)
			}
		})
	})
}

func TestLockWireThreadWithModeOverridesEnv(t *testing.T) {
	// Set JACCL_WIRE_QOS to a conflicting value and verify explicit
	// WireQoSMode values passed to lockWireThreadWithMode take precedence.
	t.Setenv("JACCL_WIRE_QOS", "none")
	t.Run("sticky_overrides_none_env", func(t *testing.T) {
		runOnRestoredThread(t, func() {
			var s wireQoSScratch
			mode := (Config{WireQoS: WireQoSSticky}).effectiveWireQoS()
			w := lockWireThreadWithMode(&s, mode)
			got, _, err := workgroup.CurrentThreadQoS()
			w.unlock(&s)
			if err != nil || got != workgroup.UserInteractive {
				t.Errorf("sticky override QoS = %v, %v; want UserInteractive", got, err)
			}
		})
	})

	t.Run("per_op_overrides_none_env", func(t *testing.T) {
		runOnRestoredThread(t, func() {
			var s wireQoSScratch
			mode := (Config{WireQoS: WireQoSPerOp}).effectiveWireQoS()
			w := lockWireThreadWithMode(&s, mode)
			locked, _, err := workgroup.CurrentThreadQoS()
			w.unlock(&s)
			after, _, err2 := workgroup.CurrentThreadQoS()
			if err != nil || locked != workgroup.UserInteractive {
				t.Errorf("per_op override locked QoS = %v, %v; want UserInteractive", locked, err)
			}
			if err2 != nil || after != workgroup.Default {
				t.Errorf("per_op override post-unlock QoS = %v, %v; want Default", after, err2)
			}
		})
	})

	t.Setenv("JACCL_WIRE_QOS", "sticky")
	t.Run("none_overrides_sticky_env", func(t *testing.T) {
		runOnRestoredThread(t, func() {
			var s wireQoSScratch
			before := wireQoSPromotionCount()
			mode := (Config{WireQoS: WireQoSNone}).effectiveWireQoS()
			w := lockWireThreadWithMode(&s, mode)
			got, _, err := workgroup.CurrentThreadQoS()
			w.unlock(&s)
			if err != nil || got != workgroup.Default {
				t.Errorf("none override QoS = %v, %v; want Default", got, err)
			}
			if got := wireQoSPromotionCount(); got != before {
				t.Errorf("none override promotions = %d, want 0", got-before)
			}
		})
	})
}

func TestLockWireThreadZeroAllocs(t *testing.T) {
	if raceEnabled {
		t.Skip("race detector allocates in purego.SyscallN")
	}
	runOnRestoredThread(t, func() {
		var s wireQoSScratch
		for _, tc := range []struct {
			name string
			mode WireQoSMode
		}{
			{"sticky", WireQoSSticky},
			{"per_op", WireQoSPerOp},
			{"none", WireQoSNone},
		} {
			lockWireThreadWithMode(&s, tc.mode).unlock(&s) // warm symbol loading
			if n := testing.AllocsPerRun(100, func() {
				w := lockWireThreadWithMode(&s, tc.mode)
				w.unlock(&s)
			}); n != 0 {
				t.Fatalf("lockWireThread(%s) allocs/op = %v, want 0", tc.name, n)
			}
		}
	})
}
