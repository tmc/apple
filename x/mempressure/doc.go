//go:build darwin

// Package mempressure provides Darwin process memory accounting, live
// memory-pressure notifications, and coordinated memory shedding without cgo.
//
// [Snapshot] reads the current task's kernel VM accounting from
// task_info(TASK_VM_INFO) alongside getrusage(RUSAGE_SELF), reporting the same
// physical footprint metric that macOS jetsam and Activity Monitor use.
//
// [Watcher] wraps a live DISPATCH_SOURCE_TYPE_MEMORYPRESSURE source on a
// dedicated serial dispatch queue, translating Darwin pressure flags into
// [Level] values ([Normal], [Warn], [Critical]). [Watcher.Notify] delivers
// synthetic events through the same serialized path for deterministic testing.
//
// [Controller] coordinates memory shedding across a [Level] transition by
// invoking registered eviction callbacks, tightening or restoring
// [runtime/debug.SetMemoryLimit], and calling [runtime/debug.FreeOSMemory] on
// elevated pressure.
//
// Basic usage:
//
//	ctrl := mempressure.NewController(mempressure.Config{
//		BaseLimit: 512 << 20,
//	})
//	defer ctrl.Close()
//	ctrl.Register(func(level mempressure.Level) uint64 {
//		return cache.Evict(level)
//	})
//
//	w := mempressure.NewWatcher(func(level mempressure.Level) {
//		ctrl.Handle(level)
//	})
//	defer w.Close()
package mempressure
