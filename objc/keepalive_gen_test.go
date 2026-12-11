//go:build darwin

package objc

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"
)

// Generated bindings hand Objective-C a pointer derived from a Go []byte —
// BytesPointer(b) — and the slice itself never appears at the call site. The
// backing array must survive until objc_msgSend returns or the callee reads
// freed memory. Send is where that is arranged, so it is tested here rather
// than at each of the hundreds of call sites.
//
// keepAliveProbe registers a real Objective-C method whose NewIMP callback
// runs runtime.GC() at the exact moment the process is inside objc_msgSend
// through appleffi.Call, which is the only window in which collection could
// happen.
var (
	keepAliveProbeOnce     sync.Once
	keepAliveProbeClass    Class
	keepAliveProbeErr      error
	keepAliveProbeFreed    atomic.Pointer[atomic.Bool]
	keepAliveProbeObserved atomic.Pointer[atomic.Bool]
)

func newKeepAliveProbe(t *testing.T) ID {
	t.Helper()
	keepAliveProbeOnce.Do(func() {
		keepAliveProbeClass, keepAliveProbeErr = RegisterClass(
			"GoSendKeepAliveProbe",
			GetClass("NSObject"),
			nil,
			nil,
			[]MethodDef{
				{
					Cmd: Sel("probePtr:len:flags:"),
					Fn: func(_ ID, _ SEL, _ uintptr, _ uint, _ uintptr) {
						for i := 0; i < 5; i++ {
							runtime.GC()
							time.Sleep(5 * time.Millisecond)
						}
						if freed := keepAliveProbeFreed.Load(); freed != nil {
							if obs := keepAliveProbeObserved.Load(); obs != nil {
								obs.Store(freed.Load())
							}
						}
					},
				},
			},
		)
	})
	if keepAliveProbeErr != nil {
		t.Fatal(keepAliveProbeErr)
	}
	obj := Send[ID](ID(keepAliveProbeClass), Sel("new"))
	t.Cleanup(func() { Send[struct{}](obj, Sel("release")) })
	return obj
}

func TestSendKeepsSliceAliveThroughDerivedPointer(t *testing.T) {
	if objcMsgSendAddr == 0 {
		t.Skip("libobjc unavailable; fast path not registered")
	}
	probe := newKeepAliveProbe(t)

	var freed atomic.Bool
	var collectedDuringCall atomic.Bool
	keepAliveProbeFreed.Store(&freed)
	keepAliveProbeObserved.Store(&collectedDuringCall)
	defer func() {
		keepAliveProbeFreed.Store(nil)
		keepAliveProbeObserved.Store(nil)
	}()

	func() {
		b := make([]byte, 64)
		runtime.SetFinalizer(&b[0], func(*byte) { freed.Store(true) })
		Send[struct{}](probe, Sel("probePtr:len:flags:"), BytesPointer(b), uint(len(b)), uintptr(0))
	}()

	if collectedDuringCall.Load() {
		t.Error("GC reclaimed the []byte backing array while Objective-C still held the pointer; Send stopped keeping its arguments alive across the call")
	}
}

// TestKeepAliveProbeCanDetectCollection is the positive control for the test
// above. It passes a uintptr, which the collector does not trace, so the
// backing array must be reclaimed. If this reports no collection, the probe
// cannot observe the failure at all and the test above proves nothing.
func TestKeepAliveProbeCanDetectCollection(t *testing.T) {
	if objcMsgSendAddr == 0 {
		t.Skip("libobjc unavailable; fast path not registered")
	}
	probe := newKeepAliveProbe(t)

	var freed atomic.Bool
	var collectedDuringCall atomic.Bool
	keepAliveProbeFreed.Store(&freed)
	keepAliveProbeObserved.Store(&collectedDuringCall)
	defer func() {
		keepAliveProbeFreed.Store(nil)
		keepAliveProbeObserved.Store(nil)
	}()

	func() {
		b := make([]byte, 64)
		runtime.SetFinalizer(&b[0], func(*byte) { freed.Store(true) })
		Send[struct{}](probe, Sel("probePtr:len:flags:"), uintptr(unsafe.Pointer(unsafe.SliceData(b))), uint(len(b)), uintptr(0))
	}()

	if !collectedDuringCall.Load() {
		t.Error("probe never observed a collection, so TestSendKeepsSliceAliveThroughDerivedPointer is vacuous")
	}
}
