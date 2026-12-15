//go:build darwin

package eventtap

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coregraphics"
)

// Handler receives each tapped CGEvent. Return the event to pass it through,
// a modified event, or 0 to drop it.
type Handler func(eventType coregraphics.CGEventType, event coregraphics.CGEvent) coregraphics.CGEvent

// Config configures a [Tap].
type Config struct {
	Location coregraphics.CGEventTapLocation
	Place    coregraphics.CGEventTapPlacement
	Options  coregraphics.CGEventTapOptions
	Mask     coregraphics.CGEventMask
	// PID, if > 0, creates a per-process tap via CGEventTapCreateForPid.
	PID int32
}

// Tap owns a CoreGraphics event tap and its dedicated CFRunLoop thread.
type Tap struct {
	id      uintptr
	cfg     Config
	handler Handler

	mu      sync.Mutex
	port    corefoundation.CFMachPortRef
	source  corefoundation.CFRunLoopSourceRef
	runLoop corefoundation.CFRunLoopRef
	stopped atomic.Bool
	done    chan struct{}
}

var (
	tapMu       sync.RWMutex
	tapNextID   atomic.Uintptr
	tapRegistry = make(map[uintptr]*Tap)
)

func cfPtr(u uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&u))
}

func tapCallback(_ coregraphics.CGEventTapProxy, eventType coregraphics.CGEventType, event coregraphics.CGEventRef, refcon unsafe.Pointer) coregraphics.CGEventRef {
	tapMu.RLock()
	t := tapRegistry[uintptr(refcon)]
	tapMu.RUnlock()
	if t == nil {
		return event
	}
	// Auto-reenable on timeout (0xFFFFFFFE) or user-input disable (0xFFFFFFFF).
	if uint32(eventType) == 0xFFFFFFFE || uint32(eventType) == 0xFFFFFFFF {
		t.mu.Lock()
		port := t.port
		t.mu.Unlock()
		if port != 0 && !t.stopped.Load() {
			coregraphics.CGEventTapEnable(port, true)
		}
		return event
	}
	if t.handler == nil {
		return event
	}
	return coregraphics.CGEventRef(t.handler(eventType, coregraphics.CGEvent(event)))
}

// Start creates and starts a CGEventTap on a dedicated OS-locked CFRunLoop
// thread. Cancel ctx or call [Tap.Close] to stop the tap cleanly.
func Start(ctx context.Context, cfg Config, handler Handler) (*Tap, error) {
	if handler == nil {
		return nil, errors.New("eventtap: nil handler")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	t := &Tap{
		id:      tapNextID.Add(1),
		cfg:     cfg,
		handler: handler,
		done:    make(chan struct{}),
	}

	tapMu.Lock()
	tapRegistry[t.id] = t
	tapMu.Unlock()

	ready := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(t.done)

		var port corefoundation.CFMachPortRef
		if cfg.PID > 0 {
			port = coregraphics.CGEventTapCreateForPid(cfg.PID, cfg.Place, cfg.Options, cfg.Mask, tapCallback, cfPtr(t.id))
		} else {
			port = coregraphics.CGEventTapCreate(cfg.Location, cfg.Place, cfg.Options, cfg.Mask, tapCallback, cfPtr(t.id))
		}
		if port == 0 {
			tapMu.Lock()
			delete(tapRegistry, t.id)
			tapMu.Unlock()
			ready <- errors.New("eventtap: CGEventTapCreate returned nil (check Accessibility / Input Monitoring permissions)")
			return
		}

		src := corefoundation.CFMachPortCreateRunLoopSource(0, port, 0)
		if src == 0 {
			corefoundation.CFRelease(corefoundation.CFTypeRef(cfPtr(uintptr(port))))
			tapMu.Lock()
			delete(tapRegistry, t.id)
			tapMu.Unlock()
			ready <- errors.New("eventtap: CFMachPortCreateRunLoopSource returned nil")
			return
		}

		rl := corefoundation.CFRunLoopGetCurrent()
		corefoundation.CFRunLoopAddSource(rl, src, corefoundation.KCFRunLoopCommonModes)
		coregraphics.CGEventTapEnable(port, true)

		t.mu.Lock()
		t.port = port
		t.source = src
		t.runLoop = rl
		t.mu.Unlock()

		ready <- nil

		stopDone := context.AfterFunc(ctx, func() { _ = t.Close() })
		corefoundation.CFRunLoopRun()
		stopDone()

		t.mu.Lock()
		t.port = 0
		t.source = 0
		t.runLoop = 0
		t.mu.Unlock()

		coregraphics.CGEventTapEnable(port, false)
		corefoundation.CFRunLoopRemoveSource(rl, src, corefoundation.KCFRunLoopCommonModes)
		corefoundation.CFRelease(corefoundation.CFTypeRef(cfPtr(uintptr(src))))
		corefoundation.CFRelease(corefoundation.CFTypeRef(cfPtr(uintptr(port))))

		tapMu.Lock()
		delete(tapRegistry, t.id)
		tapMu.Unlock()
	}()

	if err := <-ready; err != nil {
		return nil, err
	}
	return t, nil
}

// Enabled reports whether the underlying CGEventTap is currently enabled.
func (t *Tap) Enabled() bool {
	if t == nil {
		return false
	}
	t.mu.Lock()
	port := t.port
	t.mu.Unlock()
	if port == 0 {
		return false
	}
	return coregraphics.CGEventTapIsEnabled(port)
}

// Close disables the event tap, stops its CFRunLoop, and waits for cleanup.
func (t *Tap) Close() error {
	if t == nil {
		return nil
	}
	if !t.stopped.CompareAndSwap(false, true) {
		<-t.done
		return nil
	}
	t.mu.Lock()
	port := t.port
	rl := t.runLoop
	t.mu.Unlock()
	if port != 0 {
		coregraphics.CGEventTapEnable(port, false)
	}
	if rl != 0 {
		corefoundation.CFRunLoopStop(rl)
	}
	<-t.done
	return nil
}

// String formats a brief diagnostic summary of t.
func (t *Tap) String() string {
	if t == nil {
		return "eventtap(<nil>)"
	}
	return fmt.Sprintf("eventtap(id=%d, pid=%d)", t.id, t.cfg.PID)
}
