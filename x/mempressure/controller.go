//go:build darwin

package mempressure

import (
	"runtime/debug"
	"sync"
)

// Config configures a [Controller].
type Config struct {
	// BaseLimit is the Go heap soft memory limit (bytes) applied via
	// debug.SetMemoryLimit on creation and restored on Normal and Close.
	// If <= 0, the controller does not modify debug.SetMemoryLimit unless
	// WarnLimit or CriticalLimit is explicitly set.
	BaseLimit int64

	// WarnLimit is the Go memory limit applied on Warn.
	// If <= 0 and BaseLimit > 0, it defaults to 75% of BaseLimit.
	WarnLimit int64

	// CriticalLimit is the Go memory limit applied on Critical.
	// If <= 0 and BaseLimit > 0, it defaults to 50% of BaseLimit.
	CriticalLimit int64

	// DisableFreeOSMemory suppresses calling debug.FreeOSMemory on Warn and
	// Critical transitions.
	DisableFreeOSMemory bool

	// OnReport, if non-nil, is called after each Handle completes.
	OnReport func(Report)
}

// Report summarizes one memory-pressure response executed by a [Controller].
type Report struct {
	Level           Level
	FreedBytes      uint64
	FootprintBefore uint64
	FootprintAfter  uint64
	OldMemoryLimit  int64
	NewMemoryLimit  int64
}

type callbackEntry struct {
	id uint64
	fn func(Level) uint64
}

// Controller coordinates eviction callbacks, [runtime/debug.SetMemoryLimit],
// and [runtime/debug.FreeOSMemory] in response to memory-pressure transitions.
//
// The zero value is not usable; construct a Controller with [NewController]
// and call [Controller.Close] to restore the prior Go memory limit.
type Controller struct {
	handleMu sync.Mutex

	mu                  sync.Mutex
	nextID              uint64
	callbacks           []callbackEntry
	manageLimit         bool
	origLimit           int64
	baseLimit           int64
	warnLimit           int64
	criticalLimit       int64
	curLimit            int64
	disableFreeOSMemory bool
	onReport            func(Report)
	closed              bool
}

// NewController creates a Controller configured by cfg.
// If cfg.BaseLimit > 0, debug.SetMemoryLimit is set immediately and the prior
// limit is restored by [Controller.Close].
func NewController(cfg Config) *Controller {
	c := &Controller{
		baseLimit:           cfg.BaseLimit,
		warnLimit:           cfg.WarnLimit,
		criticalLimit:       cfg.CriticalLimit,
		disableFreeOSMemory: cfg.DisableFreeOSMemory,
		onReport:            cfg.OnReport,
	}

	if cfg.BaseLimit > 0 {
		c.manageLimit = true
		if c.warnLimit <= 0 {
			c.warnLimit = (cfg.BaseLimit * 3) / 4
		}
		if c.criticalLimit <= 0 {
			c.criticalLimit = cfg.BaseLimit / 2
		}
		c.origLimit = debug.SetMemoryLimit(cfg.BaseLimit)
		c.curLimit = cfg.BaseLimit
	} else if cfg.WarnLimit > 0 || cfg.CriticalLimit > 0 {
		c.manageLimit = true
		c.origLimit = debug.SetMemoryLimit(-1)
		c.baseLimit = c.origLimit
		c.curLimit = c.origLimit
		if c.warnLimit <= 0 {
			c.warnLimit = c.origLimit
		}
		if c.criticalLimit <= 0 {
			c.criticalLimit = c.origLimit
		}
	} else {
		c.origLimit = debug.SetMemoryLimit(-1)
		c.curLimit = c.origLimit
	}

	return c
}

// Register adds an eviction callback invoked on pressure transitions.
// The callback should return the number of bytes freed (or 0 if unknown).
// The returned function unregisters the callback and is safe to call more than once.
func (c *Controller) Register(fn func(Level) uint64) (unregister func()) {
	if fn == nil {
		return func() {}
	}
	c.mu.Lock()
	c.nextID++
	id := c.nextID
	c.callbacks = append(c.callbacks, callbackEntry{id: id, fn: fn})
	c.mu.Unlock()

	var once sync.Once
	return func() {
		once.Do(func() {
			c.mu.Lock()
			defer c.mu.Unlock()
			for i, entry := range c.callbacks {
				if entry.id == id {
					c.callbacks = append(c.callbacks[:i], c.callbacks[i+1:]...)
					return
				}
			}
		})
	}
}

// Handle executes the configured shedding policy for level:
//
//  1. Captures the process physical footprint via [Snapshot].
//  2. Invokes all registered eviction callbacks in registration order.
//  3. Adjusts [runtime/debug.SetMemoryLimit] according to [Config].
//  4. Calls [runtime/debug.FreeOSMemory] on [Warn] and [Critical] (unless disabled).
//  5. Captures the updated physical footprint and notifies [Config.OnReport].
func (c *Controller) Handle(level Level) Report {
	c.handleMu.Lock()
	defer c.handleMu.Unlock()

	before, _ := Snapshot()

	c.mu.Lock()
	cbs := make([]func(Level) uint64, len(c.callbacks))
	for i, entry := range c.callbacks {
		cbs[i] = entry.fn
	}
	manageLimit := c.manageLimit
	oldLimit := c.curLimit
	if !manageLimit {
		oldLimit = debug.SetMemoryLimit(-1)
	}
	newLimit := oldLimit
	if manageLimit {
		switch level {
		case Critical:
			newLimit = c.criticalLimit
		case Warn:
			newLimit = c.warnLimit
		case Normal:
			newLimit = c.baseLimit
		}
	}
	disableFree := c.disableFreeOSMemory
	onReport := c.onReport
	c.mu.Unlock()

	var freed uint64
	for _, fn := range cbs {
		freed += fn(level)
	}

	if manageLimit {
		debug.SetMemoryLimit(newLimit)
		c.mu.Lock()
		c.curLimit = newLimit
		c.mu.Unlock()
	}

	if !disableFree && (level == Warn || level == Critical) {
		debug.FreeOSMemory()
	}

	after, _ := Snapshot()
	rep := Report{
		Level:           level,
		FreedBytes:      freed,
		FootprintBefore: before.PhysFootprint,
		FootprintAfter:  after.PhysFootprint,
		OldMemoryLimit:  oldLimit,
		NewMemoryLimit:  newLimit,
	}
	if onReport != nil {
		onReport(rep)
	}
	return rep
}

// MemoryLimit returns the current Go memory limit tracked by the controller,
// or the runtime's current limit if limit management is disabled.
func (c *Controller) MemoryLimit() int64 {
	c.mu.Lock()
	manage := c.manageLimit
	cur := c.curLimit
	c.mu.Unlock()
	if !manage {
		return debug.SetMemoryLimit(-1)
	}
	return cur
}

// Close restores the Go memory limit that was active before [NewController]
// was called. It is safe to call more than once.
func (c *Controller) Close() error {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	manage := c.manageLimit
	orig := c.origLimit
	c.curLimit = orig
	c.mu.Unlock()

	if manage {
		debug.SetMemoryLimit(orig)
	}
	return nil
}
