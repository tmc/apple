//go:build darwin && arm64

package jaccl

import (
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/x/workgroup"
)

// wireQoSMode controls how lockWireThread manages darwin/arm64 thread QoS.
type wireQoSMode uint8

const (
	// wireQoSSticky (default) promotes each OS thread to UserInteractive once
	// and leaves it promoted across unlock so subsequent collectives avoid
	// per-op __bsdthread_ctl traps and XNU P-core demotion.
	wireQoSSticky wireQoSMode = iota
	// wireQoSPerOp raises QoS on entry and restores the prior QoS on unlock.
	wireQoSPerOp
	// wireQoSNone leaves thread QoS untouched (LockOSThread/UnlockOSThread
	// still keep the goroutine on one OS thread during RDMA CQ polling).
	wireQoSNone
)

func parseWireQoSMode(raw string) wireQoSMode {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "sticky", "pinned":
		return wireQoSSticky
	case "per_op", "per-op":
		return wireQoSPerOp
	case "none", "off":
		return wireQoSNone
	default:
		return wireQoSSticky
	}
}

// wireQoSPromotions counts successful pthread_set_qos_class_self_np promotions
// to UserInteractive for diagnostics and benchmark attribution.
var wireQoSPromotions atomic.Uint64

func wireQoSPromotionCount() uint64 {
	return wireQoSPromotions.Load()
}

// QoS classes are raised and restored with purego.SyscallN rather than
// workgroup.SetThreadQoS: the reflection-based purego.RegisterFunc wrappers
// allocate on every call, and the collective hot path must stay at 0 allocs/op.
var qosSyms struct {
	once                          sync.Once
	self, setQoS, getQoS, qosSelf uintptr
	mode                          wireQoSMode
}

func loadQoSSyms() bool {
	qosSyms.once.Do(func() {
		qosSyms.mode = parseWireQoSMode(os.Getenv("JACCL_WIRE_QOS"))
		lib, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			lib = purego.RTLD_DEFAULT
		}
		self, e1 := purego.Dlsym(lib, "pthread_self")
		set, e2 := purego.Dlsym(lib, "pthread_set_qos_class_self_np")
		get, e3 := purego.Dlsym(lib, "pthread_get_qos_class_np")
		if e1 == nil && e2 == nil && e3 == nil {
			qosSyms.self, qosSyms.setQoS, qosSyms.getQoS = self, set, get
		}
		if qs, e4 := purego.Dlsym(lib, "qos_class_self"); e4 == nil {
			qosSyms.qosSelf = qs
		}
	})
	return qosSyms.setQoS != 0
}

// currentThreadToken returns a per-OS-thread identifier (TPIDRRO_EL0, the
// Darwin/libpthread per-thread TSD address) in a single instruction with zero
// cgocall overhead. Because a destroyed and recreated OS thread could reuse
// the same TSD address, a stale cache hit can at worst miss one promotion
// (costing latency, never correctness).
func currentThreadToken() uintptr

// wireQoSScratch is caller-owned argument storage. Passing it to
// purego.SyscallN as a slice avoids heap-allocating the variadic arguments on
// every call, the same idiom rdma uses for its datapath verbs. A scratch must
// not be shared by concurrent lockWireThread calls.
type wireQoSScratch struct {
	args         [3]uintptr
	state        [2]int32 // class, relative priority
	stickyThread uintptr  // last OS thread token confirmed at UserInteractive in sticky mode
}

//go:uintptrescapes
func (s *wireQoSScratch) call(fn, a1, a2, a3 uintptr) uintptr {
	s.args[0], s.args[1], s.args[2] = a1, a2, a3
	r1, _, _ := purego.SyscallN(fn, s.args[:]...)
	return r1
}

// wireThread records the QoS state of a locked wire-polling thread.
type wireThread struct {
	restore bool
	prev    workgroup.QoSClass
	rel     int32
}

// lockWireThread locks the calling goroutine to its OS thread and raises the
// thread to UserInteractive QoS so the busy-poll loop is not demoted to an
// efficiency core. In the default sticky mode the OS thread remains at
// UserInteractive after unlock; JACCL_WIRE_QOS=per_op restores the prior QoS
// on unlock, and JACCL_WIRE_QOS=none skips QoS calls. The caller must call
// unlock with the same scratch on the returned value. QoS failures are ignored;
// they only cost latency.
func lockWireThread(s *wireQoSScratch) wireThread {
	return lockWireThreadWithMode(s, WireQoSDefault)
}

func wireQoSModeFromConfig(mode WireQoSMode) wireQoSMode {
	switch mode {
	case WireQoSSticky:
		return wireQoSSticky
	case WireQoSPerOp:
		return wireQoSPerOp
	case WireQoSNone:
		return wireQoSNone
	default:
		loadQoSSyms()
		return qosSyms.mode
	}
}

func lockWireThreadWithMode(s *wireQoSScratch, mode WireQoSMode) wireThread {
	return lockWireThreadInternal(s, wireQoSModeFromConfig(mode))
}

// lockWireThreadResolved is the fast entry point when the caller already
// resolved mode and initialized qosSyms (e.g. in nativeBackend.bindLinks).
func lockWireThreadResolved(s *wireQoSScratch, mode wireQoSMode) wireThread {
	runtime.LockOSThread()
	if mode == wireQoSNone || qosSyms.setQoS == 0 {
		return wireThread{}
	}
	return lockWireThreadPromote(s, mode)
}

func lockWireThreadInternal(s *wireQoSScratch, mode wireQoSMode) wireThread {
	runtime.LockOSThread()
	if mode == wireQoSNone || !loadQoSSyms() {
		return wireThread{}
	}
	return lockWireThreadPromote(s, mode)
}

func lockWireThreadPromote(s *wireQoSScratch, mode wireQoSMode) wireThread {
	var tok uintptr
	if mode == wireQoSSticky {
		tok = currentThreadToken()
		if tok != 0 && tok == s.stickyThread {
			return wireThread{}
		}
		if qosSyms.qosSelf != 0 {
			cls, _, _ := purego.SyscallN(qosSyms.qosSelf)
			if workgroup.QoSClass(cls) == workgroup.UserInteractive {
				// Do not cache stickyThread when we only observed UserInteractive:
				// a caller scope such as workgroup.RunPinned may restore the thread's
				// QoS on exit, after which subsequent collectives must promote it.
				return wireThread{}
			}
			if s.call(qosSyms.setQoS, uintptr(workgroup.UserInteractive), 0, 0) != 0 {
				return wireThread{}
			}
			wireQoSPromotions.Add(1)
			if tok != 0 {
				s.stickyThread = tok
			}
			return wireThread{}
		}
	}
	thread, _, _ := purego.SyscallN(qosSyms.self)
	rc := s.call(qosSyms.getQoS, thread, uintptr(unsafe.Pointer(&s.state[0])), uintptr(unsafe.Pointer(&s.state[1])))
	prev, rel := workgroup.QoSClass(s.state[0]), s.state[1]
	if rc != 0 {
		prev, rel = workgroup.Default, 0
	}
	if prev == workgroup.UserInteractive {
		// Do not cache stickyThread when we only observed UserInteractive:
		// a caller scope such as workgroup.RunPinned may restore the thread's
		// QoS on exit, after which subsequent collectives must promote it.
		return wireThread{}
	}
	if s.call(qosSyms.setQoS, uintptr(workgroup.UserInteractive), 0, 0) != 0 {
		return wireThread{}
	}
	wireQoSPromotions.Add(1)
	if mode == wireQoSSticky {
		if tok != 0 {
			s.stickyThread = tok
		}
		return wireThread{}
	}
	if prev == workgroup.Unspecified {
		prev, rel = workgroup.Default, 0
	}
	return wireThread{restore: true, prev: prev, rel: rel}
}

// unlock restores the QoS captured by lockWireThread and unlocks the thread.
func (w wireThread) unlock(s *wireQoSScratch) {
	if w.restore {
		s.call(qosSyms.setQoS, uintptr(w.prev), uintptr(w.rel), 0)
	}
	runtime.UnlockOSThread()
}

// lockWireThreadFunc adapts lockWireThread to the func() func() form used by
// platform-independent striping code. It allocates, so only the striped large
// payload paths use it.
func lockWireThreadFunc() func() {
	return lockWireThreadFuncWithMode(WireQoSDefault)()
}

func lockWireThreadFuncWithMode(mode WireQoSMode) func() func() {
	return func() func() {
		s := new(wireQoSScratch)
		w := lockWireThreadWithMode(s, mode)
		return func() { w.unlock(s) }
	}
}
