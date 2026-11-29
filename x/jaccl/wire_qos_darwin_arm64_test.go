//go:build darwin && arm64

package jaccl

import (
	"testing"

	"github.com/tmc/apple/x/workgroup"
)

func TestLockWireThreadQoS(t *testing.T) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		var s wireQoSScratch
		w := lockWireThread(&s)
		got, _, err := workgroup.CurrentThreadQoS()
		if err != nil || got != workgroup.UserInteractive {
			t.Errorf("locked QoS = %v, %v; want UserInteractive", got, err)
		}
		w.unlock(&s)
	}()
	<-done
}

func TestLockWireThreadZeroAllocs(t *testing.T) {
	if raceEnabled {
		t.Skip("race detector allocates in purego.SyscallN")
	}
	var s wireQoSScratch
	lockWireThread(&s).unlock(&s) // warm symbol loading
	if n := testing.AllocsPerRun(100, func() {
		w := lockWireThread(&s)
		w.unlock(&s)
	}); n != 0 {
		t.Fatalf("lockWireThread allocs/op = %v, want 0", n)
	}
}
