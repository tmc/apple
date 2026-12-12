//go:build darwin

package workgroup

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// ErrUnsupported reports that the required libSystem symbols are unavailable
// on this macOS version.
var ErrUnsupported = errors.New("workgroup: unsupported on this system")

var (
	symsOnce sync.Once
	symsErr  error

	fnPthreadSelf            func() uintptr
	fnPthreadMachThreadNP    func(thread uintptr) uint32
	fnPthreadSetQoSClassSelf func(qosClass uint32, relPriority int32) int32
	fnPthreadGetQoSClass     func(thread uintptr, qosClass *uint32, relPriority *int32) int32

	fnMachTimebaseInfo func(info unsafe.Pointer) int32
	fnThreadPolicySet  func(thread uint32, flavor uint32, policyInfo unsafe.Pointer, count uint32) int32

	fnWorkgroupParallelCreate     func(name *byte, attr unsafe.Pointer) uintptr
	fnWorkgroupJoin               func(wg uintptr, token unsafe.Pointer) int32
	fnWorkgroupLeave              func(wg uintptr, token unsafe.Pointer)
	fnWorkgroupCancel             func(wg uintptr)
	fnWorkgroupTestcancel         func(wg uintptr) bool
	fnWorkgroupMaxParallelThreads func(wg uintptr, attr unsafe.Pointer) int32
	fnOSRetain                    func(obj uintptr) uintptr
	fnOSRelease                   func(obj uintptr)
)

func loadSymbols() error {
	symsOnce.Do(func() {
		lib, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			lib = purego.RTLD_DEFAULT
		}

		bind := func(fn any, name string) bool {
			addr, err := purego.Dlsym(lib, name)
			if err != nil || addr == 0 {
				return false
			}
			purego.RegisterFunc(fn, addr)
			return true
		}

		bind(&fnPthreadSelf, "pthread_self")
		bind(&fnPthreadMachThreadNP, "pthread_mach_thread_np")
		bind(&fnPthreadSetQoSClassSelf, "pthread_set_qos_class_self_np")
		bind(&fnPthreadGetQoSClass, "pthread_get_qos_class_np")

		bind(&fnMachTimebaseInfo, "mach_timebase_info")
		bind(&fnThreadPolicySet, "thread_policy_set")

		bind(&fnWorkgroupParallelCreate, "os_workgroup_parallel_create")
		bind(&fnWorkgroupJoin, "os_workgroup_join")
		bind(&fnWorkgroupLeave, "os_workgroup_leave")
		bind(&fnWorkgroupCancel, "os_workgroup_cancel")
		bind(&fnWorkgroupTestcancel, "os_workgroup_testcancel")
		bind(&fnWorkgroupMaxParallelThreads, "os_workgroup_max_parallel_threads")
		bind(&fnOSRetain, "os_retain")
		bind(&fnOSRelease, "os_release")

		if fnPthreadSelf == nil || fnPthreadSetQoSClassSelf == nil || fnPthreadGetQoSClass == nil {
			symsErr = ErrUnsupported
		}
	})
	return symsErr
}

func cstring(s string) []byte {
	b := make([]byte, len(s)+1)
	copy(b, s)
	return b
}
