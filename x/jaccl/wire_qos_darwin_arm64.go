//go:build darwin && arm64

package jaccl

import (
	"os"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/x/workgroup"
)

// QoS classes are raised and restored with purego.SyscallN rather than
// workgroup.SetThreadQoS: the reflection-based purego.RegisterFunc wrappers
// allocate on every call, and the collective hot path must stay at 0 allocs/op.
var qosSyms struct {
	once                 sync.Once
	self, setQoS, getQoS uintptr
	skipPerOp            bool
}

func loadQoSSyms() bool {
	qosSyms.once.Do(func() {
		if os.Getenv("JACCL_WIRE_QOS") == "none" {
			qosSyms.skipPerOp = true
			return
		}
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
	})
	return !qosSyms.skipPerOp && qosSyms.setQoS != 0
}

// wireQoSScratch is caller-owned argument storage. Passing it to
// purego.SyscallN as a slice avoids heap-allocating the variadic arguments on
// every call, the same idiom rdma uses for its datapath verbs. A scratch must
// not be shared by concurrent lockWireThread calls.
type wireQoSScratch struct {
	args  [3]uintptr
	state [2]int32 // class, relative priority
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
// efficiency core. The caller must call unlock with the same scratch on the
// returned value. QoS failures are ignored; they only cost latency.
func lockWireThread(s *wireQoSScratch) wireThread {
	runtime.LockOSThread()
	if !loadQoSSyms() {
		return wireThread{}
	}
	thread, _, _ := purego.SyscallN(qosSyms.self)
	rc := s.call(qosSyms.getQoS, thread, uintptr(unsafe.Pointer(&s.state[0])), uintptr(unsafe.Pointer(&s.state[1])))
	prev, rel := workgroup.QoSClass(s.state[0]), s.state[1]
	if rc != 0 {
		prev, rel = workgroup.Default, 0
	}
	if prev == workgroup.UserInteractive {
		return wireThread{}
	}
	if s.call(qosSyms.setQoS, uintptr(workgroup.UserInteractive), 0, 0) != 0 {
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
	s := new(wireQoSScratch)
	w := lockWireThread(s)
	return func() { w.unlock(s) }
}
