//go:build darwin

package espresso

import (
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/private/espresso"
)

// Context manages execution state for Espresso networks.
type Context struct {
	ctx              espresso.EspressoContext
	resolvedPlatform int32

	mu     sync.Mutex
	closed bool
}

type contextConfig struct {
	platform                     Platform
	gpuPriority                  uint32
	lowPriorityMaxMsPerCmdBuffer float32
	setPriority                  bool
}

// ContextOption configures a Context.
type ContextOption func(*contextConfig)

// WithPlatform selects the execution backend.
// [PlatformAuto] (the default) tries backends in order: ANE first, then GPU, then CPU.
func WithPlatform(p Platform) ContextOption {
	return func(c *contextConfig) {
		c.platform = p
	}
}

// WithGPUPriority sets the GPU command buffer priority.
func WithGPUPriority(priority uint32) ContextOption {
	return func(c *contextConfig) {
		c.gpuPriority = priority
		c.setPriority = true
	}
}

// WithLowPriority sets the maximum milliseconds per command buffer for low-priority execution.
func WithLowPriority(maxMsPerCommandBuffer float32) ContextOption {
	return func(c *contextConfig) {
		c.lowPriorityMaxMsPerCmdBuffer = maxMsPerCommandBuffer
		c.setPriority = true
	}
}

// espressoPlatformCandidates maps a high-level Platform to the ordered list of
// live macOS Espresso::platform values to try.
func espressoPlatformCandidates(p Platform) []int32 {
	switch p {
	case PlatformAuto:
		return []int32{
			espresso.EspressoPlatformANE,
			espresso.EspressoPlatformGPU,
			espresso.EspressoPlatformCPU,
		}
	case PlatformCPU:
		return []int32{espresso.EspressoPlatformCPU}
	case PlatformGPU:
		return []int32{espresso.EspressoPlatformGPU, espresso.EspressoPlatformMPS}
	case PlatformANE:
		return []int32{espresso.EspressoPlatformANE}
	default:
		return []int32{int32(p)}
	}
}

// contextInitialized checks that an EspressoContext has a non-nil backing
// C++ abstract_context (_ctx.__ptr_). Calling methods like Platform() on a
// context whose _ctx.__ptr_ is nil dereferences NULL and SIGSEGVs.
func contextInitialized(ctx espresso.EspressoContext) bool {
	id := ctx.GetID()
	if id == 0 {
		return false
	}
	obj := objectivec.Object{ID: id}
	cls := objectivec.Object_getClass(obj)
	if uintptr(cls) == 0 {
		return false
	}
	ivar := objectivec.Class_getInstanceVariable(cls, "_ctx")
	if ivar == 0 {
		return true
	}
	offset := objectivec.Ivar_getOffset(ivar)
	ptr := *(*uintptr)(unsafe.Add(objcPointer(id), offset))
	return ptr != 0
}

// Open creates a new Espresso execution context.
// If no [WithPlatform] option is provided, [PlatformAuto] is used, which
// prefers ANE first, then GPU, then CPU.
func Open(opts ...ContextOption) (*Context, error) {
	var cfg contextConfig
	for _, o := range opts {
		o(&cfg)
	}

	var (
		ctx          espresso.EspressoContext
		resolvedPlat int32
	)
	for _, plat := range espressoPlatformCandidates(cfg.platform) {
		cand := espresso.NewEspressoContextWithPlatform(plat)
		if cand.GetID() == 0 {
			continue
		}
		if contextInitialized(cand) {
			ctx = cand
			resolvedPlat = plat
			break
		}
		objc.Send[struct{}](cand.GetID(), objc.Sel("release"))
	}

	if ctx.GetID() == 0 {
		return nil, fmt.Errorf("%w: failed to initialize context for platform %s", ErrFramework, cfg.platform)
	}

	if cfg.setPriority {
		ctx.Set_priorityLow_priority_max_ms_per_command_bufferGpu_priority(
			true,
			cfg.lowPriorityMaxMsPerCmdBuffer,
			cfg.gpuPriority,
		)
	}

	c := &Context{
		ctx:              ctx,
		resolvedPlatform: resolvedPlat,
	}
	runtime.SetFinalizer(c, (*Context).Close)
	return c, nil
}

// Close releases context resources.
func (c *Context) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil
	}
	c.closed = true
	if c.ctx.GetID() != 0 {
		objc.Send[struct{}](c.ctx.GetID(), objc.Sel("release"))
		c.ctx = espresso.EspressoContext{}
	}
	runtime.SetFinalizer(c, nil)
	return nil
}

func (c *Context) isClosed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.closed
}

// Platform returns the platform this context was created with.
func (c *Context) Platform() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed || c.ctx.GetID() == 0 {
		return 0
	}
	return int(c.ctx.Platform())
}
