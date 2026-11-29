//go:build darwin

package mempressure

import (
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/dispatch"
)

var (
	dispatchReleaseOnce sync.Once
	dispatchReleaseFn   func(uintptr)
)

func releaseDispatchObject(handle uintptr) {
	if handle == 0 {
		return
	}
	dispatchReleaseOnce.Do(func() {
		if sym, err := purego.Dlsym(purego.RTLD_DEFAULT, "dispatch_release"); err == nil && sym != 0 {
			purego.RegisterFunc(&dispatchReleaseFn, sym)
		}
	})
	if dispatchReleaseFn != nil {
		dispatchReleaseFn(handle)
	}
}

// Level represents a Darwin memory-pressure state.
type Level uint8

const (
	// Normal indicates system memory pressure has returned to normal.
	Normal Level = iota
	// Warn indicates elevated memory pressure; caches should shed non-essential memory.
	Warn
	// Critical indicates severe memory pressure; jetsam termination is imminent
	// unless the process drops memory promptly.
	Critical
)

// String returns the lowercase name of l.
func (l Level) String() string {
	switch l {
	case Normal:
		return "normal"
	case Warn:
		return "warn"
	case Critical:
		return "critical"
	default:
		return fmt.Sprintf("level(%d)", uint8(l))
	}
}

// levelFromFlags converts a Darwin memory-pressure bitmask into the highest
// matching Level.
func levelFromFlags(flags dispatch.MemoryPressureFlags) (Level, bool) {
	switch {
	case flags&dispatch.MemPressureCritical != 0:
		return Critical, true
	case flags&dispatch.MemPressureWarn != 0:
		return Warn, true
	case flags&dispatch.MemPressureNormal != 0:
		return Normal, true
	default:
		return Normal, false
	}
}

// Watcher receives live Darwin memory-pressure notifications from a
// DISPATCH_SOURCE_TYPE_MEMORYPRESSURE source.
//
// The zero value is not usable; construct a Watcher with [NewWatcher] and call
// [Watcher.Close] when done.
type Watcher struct {
	src        dispatch.Source
	queue      dispatch.Queue
	cancelDone chan struct{}
	handler    func(Level)
	mu         sync.Mutex
	level      atomic.Uint32
	closed     atomic.Bool
	closeOnce  sync.Once
}

// NewWatcher creates an active Watcher that invokes handler on Darwin
// memory-pressure transitions (Normal, Warn, Critical).
//
// Callbacks are serialized on a dedicated dispatch queue and with calls to
// [Watcher.Notify]. A nil handler is allowed and still updates [Watcher.Level].
func NewWatcher(handler func(Level)) *Watcher {
	w := &Watcher{
		handler:    handler,
		cancelDone: make(chan struct{}),
	}
	queue := dispatch.QueueCreate("com.github.tmc.apple.mempressure")
	mask := dispatch.MemPressureNormal | dispatch.MemPressureWarn | dispatch.MemPressureCritical
	w.queue = queue
	w.src = dispatch.NewMemoryPressureSource(mask, queue, func(events dispatch.MemoryPressureFlags) {
		if level, ok := levelFromFlags(events); ok {
			w.deliver(level)
		}
	})
	if w.src.Handle() != 0 {
		w.src.SetCancelHandler(func() {
			close(w.cancelDone)
		})
	} else {
		close(w.cancelDone)
	}
	return w
}

// Notify synchronously delivers a synthetic pressure event to the watcher's
// handler. It is a no-op if the watcher has been closed.
func (w *Watcher) Notify(level Level) {
	if w == nil {
		return
	}
	w.deliver(level)
}

func (w *Watcher) deliver(level Level) {
	if w.closed.Load() {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed.Load() {
		return
	}
	w.level.Store(uint32(level))
	if w.handler != nil {
		w.handler(level)
	}
}

// Level returns the most recently observed or simulated pressure level.
func (w *Watcher) Level() Level {
	if w == nil {
		return Normal
	}
	return Level(w.level.Load())
}

// Close cancels the underlying dispatch memory-pressure source and prevents
// further handler invocations. It is safe to call more than once.
func (w *Watcher) Close() error {
	if w == nil {
		return nil
	}
	w.closeOnce.Do(func() {
		w.closed.Store(true)
		if w.src.Handle() != 0 {
			w.src.Cancel()
			<-w.cancelDone
			w.src.Release()
		}
		if w.queue.Handle() != 0 {
			releaseDispatchObject(w.queue.Handle())
		}
	})
	return nil
}
