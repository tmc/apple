//go:build darwin

package metalicb

import (
	"errors"
	"fmt"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objectivec"
)

var (
	// ErrUnsupported is returned when the Metal device does not support
	// compute indirect command buffers.
	ErrUnsupported = errors.New("metalicb: compute indirect command buffers unsupported")

	// ErrClosed is returned when a method is called on a nil or closed Graph.
	ErrClosed = errors.New("metalicb: graph closed")

	// ErrInvalidConfig is returned when Config contains invalid parameters.
	ErrInvalidConfig = errors.New("metalicb: invalid config")

	// ErrIndexOutOfRange is returned when a command index or range exceeds
	// the graph's capacity.
	ErrIndexOutOfRange = errors.New("metalicb: command index out of range")

	// ErrPipelineUnsupported is returned when a compute pipeline state was not
	// created with SupportIndirectCommandBuffers enabled.
	ErrPipelineUnsupported = errors.New("metalicb: pipeline does not support indirect command buffers")
)

// Config configures a compute [Graph] backed by a [metal.MTLIndirectCommandBuffer].
type Config struct {
	// MaxCommands is the fixed number of command slots allocated in the
	// indirect command buffer. Must be positive.
	MaxCommands int

	// MaxKernelBuffers is the maximum number of buffer arguments bound per
	// compute command. Ignored when InheritBuffers is true.
	MaxKernelBuffers int

	// InheritBuffers causes commands to inherit buffer bindings from the
	// parent compute command encoder instead of storing them per command.
	InheritBuffers bool

	// InheritPipelineState causes commands to inherit the compute pipeline
	// state from the parent encoder instead of storing it per command.
	InheritPipelineState bool

	// ConcurrentDispatch allows commands in the graph to overlap concurrently
	// on the GPU without automatic inter-command barriers. When false (the
	// default), SetComputeDispatch places a barrier before every command at
	// index > 0 so sequential pipelines observe prior writes.
	ConcurrentDispatch bool

	// DispatchThreads, when true, encodes grid dimensions as threads-per-grid
	// (MTLIndirectCommandTypeConcurrentDispatchThreads) instead of
	// threadgroups-per-grid (MTLIndirectCommandTypeConcurrentDispatch).
	DispatchThreads bool

	// Label is an optional debug label attached to the underlying
	// MTLIndirectCommandBuffer.
	Label string
}

// BufferBinding associates a Metal buffer and byte offset with a kernel
// argument slot when encoding a compute dispatch.
type BufferBinding struct {
	Buffer metal.MTLBuffer
	Offset uint
}

// ResourceUsage declares a Metal resource and its access mode so [Graph.Replay]
// can mark it resident on the parent compute command encoder via
// UseResourceUsage.
type ResourceUsage struct {
	Resource metal.MTLResource
	Usage    metal.MTLResourceUsage
}

// Graph wraps a [metal.MTLIndirectCommandBuffer] for reusable compute dispatch
// sequences.
type Graph struct {
	mu           sync.Mutex
	cfg          Config
	icb          metal.MTLIndirectCommandBuffer
	size         int
	encodedCount int
	closed       bool
}

// SupportsComputeICB reports whether dev supports compute indirect command
// buffers (Apple GPU family 3+ or Mac GPU family 2+).
func SupportsComputeICB(dev metal.MTLDevice) bool {
	if dev == nil || dev.GetID() == 0 {
		return false
	}
	return dev.SupportsFamily(metal.MTLGPUFamilyApple3) ||
		dev.SupportsFamily(metal.MTLGPUFamilyMac2)
}

// NewComputePipeline compiles fn into a [metal.MTLComputePipelineState] with
// SupportIndirectCommandBuffers enabled so it can be bound inside a [Graph].
func NewComputePipeline(dev metal.MTLDevice, fn metal.MTLFunction) (metal.MTLComputePipelineState, error) {
	if dev == nil || dev.GetID() == 0 {
		return nil, fmt.Errorf("new compute pipeline: %w", ErrUnsupported)
	}
	if fn == nil || fn.GetID() == 0 {
		return nil, errors.New("metalicb: nil compute function")
	}

	desc := metal.NewMTLComputePipelineDescriptor()
	if desc.GetID() == 0 {
		return nil, errors.New("metalicb: allocate compute pipeline descriptor failed")
	}
	defer desc.Release()

	desc.SetComputeFunction(fn)
	desc.SetSupportIndirectCommandBuffers(true)

	pso, err := dev.NewComputePipelineStateWithDescriptorOptionsReflectionError(desc, metal.MTLPipelineOptionNone, nil)
	if err != nil {
		return nil, fmt.Errorf("new compute pipeline: %w", err)
	}
	if pso == nil || pso.GetID() == 0 {
		return nil, errors.New("metalicb: driver returned nil compute pipeline state")
	}
	return pso, nil
}

// NewGraph allocates a compute [Graph] backed by a shared
// [metal.MTLIndirectCommandBuffer] on dev.
//
// It returns [ErrUnsupported] if dev is nil or does not support compute
// indirect command buffers, and [ErrInvalidConfig] if cfg is invalid.
func NewGraph(dev metal.MTLDevice, cfg Config) (*Graph, error) {
	if !SupportsComputeICB(dev) {
		return nil, fmt.Errorf("new graph: %w", ErrUnsupported)
	}
	if cfg.MaxCommands <= 0 {
		return nil, fmt.Errorf("max commands %d: %w", cfg.MaxCommands, ErrInvalidConfig)
	}
	if !cfg.InheritBuffers && cfg.MaxKernelBuffers < 0 {
		return nil, fmt.Errorf("max kernel buffers %d: %w", cfg.MaxKernelBuffers, ErrInvalidConfig)
	}

	desc := metal.NewMTLIndirectCommandBufferDescriptor()
	if desc.GetID() == 0 {
		return nil, fmt.Errorf("allocate indirect command buffer descriptor: %w", ErrUnsupported)
	}
	defer desc.Release()

	cmdType := metal.MTLIndirectCommandTypeConcurrentDispatch
	if cfg.DispatchThreads {
		cmdType = metal.MTLIndirectCommandTypeConcurrentDispatchThreads
	}
	desc.SetCommandTypes(cmdType)
	desc.SetInheritBuffers(cfg.InheritBuffers)
	desc.SetInheritPipelineState(cfg.InheritPipelineState)
	if !cfg.InheritBuffers {
		desc.SetMaxKernelBufferBindCount(uint(cfg.MaxKernelBuffers))
	}

	icb := dev.NewIndirectCommandBufferWithDescriptorMaxCommandCountOptions(
		desc,
		uint(cfg.MaxCommands),
		metal.MTLResourceStorageModeShared,
	)
	if icb == nil || icb.GetID() == 0 {
		return nil, fmt.Errorf("allocate indirect command buffer: %w", ErrUnsupported)
	}

	label := cfg.Label
	if label == "" {
		label = "metalicb.Graph"
	}
	icb.SetLabel(label)

	return &Graph{
		cfg:  cfg,
		icb:  icb,
		size: int(icb.Size()),
	}, nil
}

// SetComputeDispatch encodes compute dispatch slot idx into g.
//
// When [Config.InheritPipelineState] is false, pipeline must be non-nil and
// compiled with SupportIndirectCommandBuffers enabled. When
// [Config.InheritBuffers] is false, len(buffers) must not exceed
// [Config.MaxKernelBuffers]; nil entries in buffers leave that buffer slot
// unbound.
//
// When [Config.ConcurrentDispatch] is false and idx > 0, SetComputeDispatch
// automatically inserts a barrier before the command so prior dispatches in
// the graph complete before slot idx executes.
func (g *Graph) SetComputeDispatch(
	idx int,
	pipeline metal.MTLComputePipelineState,
	buffers []BufferBinding,
	grid, tg metal.MTLSize,
) error {
	if g == nil {
		return ErrClosed
	}
	if grid.Width == 0 || grid.Height == 0 || grid.Depth == 0 {
		return fmt.Errorf("grid size (%d,%d,%d): %w", grid.Width, grid.Height, grid.Depth, ErrInvalidConfig)
	}
	if tg.Width == 0 || tg.Height == 0 || tg.Depth == 0 {
		return fmt.Errorf("threadgroup size (%d,%d,%d): %w", tg.Width, tg.Height, tg.Depth, ErrInvalidConfig)
	}

	g.mu.Lock()
	defer g.mu.Unlock()
	if g.closed || g.icb == nil {
		return ErrClosed
	}
	if idx < 0 || idx >= g.size {
		return fmt.Errorf("index %d (size %d): %w", idx, g.size, ErrIndexOutOfRange)
	}

	if !g.cfg.InheritPipelineState {
		if pipeline == nil || pipeline.GetID() == 0 {
			return errors.New("metalicb: nil compute pipeline state")
		}
		if !pipeline.SupportIndirectCommandBuffers() {
			return fmt.Errorf("slot %d: %w", idx, ErrPipelineUnsupported)
		}
	}

	if !g.cfg.InheritBuffers && len(buffers) > g.cfg.MaxKernelBuffers {
		return fmt.Errorf("slot %d: %d buffers exceeds MaxKernelBuffers %d: %w",
			idx, len(buffers), g.cfg.MaxKernelBuffers, ErrInvalidConfig)
	}

	cmd := g.icb.IndirectComputeCommandAtIndex(uint(idx))
	if cmd == nil || cmd.GetID() == 0 {
		return fmt.Errorf("metalicb: nil indirect compute command at index %d", idx)
	}

	cmd.Reset()
	if !g.cfg.InheritPipelineState {
		cmd.SetComputePipelineState(pipeline)
	}
	if !g.cfg.InheritBuffers {
		for i, b := range buffers {
			if b.Buffer != nil && b.Buffer.GetID() != 0 {
				cmd.SetKernelBufferOffsetAtIndex(b.Buffer, b.Offset, uint(i))
			}
		}
	}

	if !g.cfg.ConcurrentDispatch && idx > 0 {
		cmd.SetBarrier()
	}

	if g.cfg.DispatchThreads {
		cmd.ConcurrentDispatchThreadsThreadsPerThreadgroup(grid, tg)
	} else {
		cmd.ConcurrentDispatchThreadgroupsThreadsPerThreadgroup(grid, tg)
	}

	if idx+1 > g.encodedCount {
		g.encodedCount = idx + 1
	}
	return nil
}

// SetBarrier explicitly enables or clears the execution barrier on command
// slot idx.
func (g *Graph) SetBarrier(idx int, enable bool) error {
	if g == nil {
		return ErrClosed
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.closed || g.icb == nil {
		return ErrClosed
	}
	if idx < 0 || idx >= g.size {
		return fmt.Errorf("index %d (size %d): %w", idx, g.size, ErrIndexOutOfRange)
	}
	cmd := g.icb.IndirectComputeCommandAtIndex(uint(idx))
	if cmd == nil || cmd.GetID() == 0 {
		return fmt.Errorf("metalicb: nil indirect compute command at index %d", idx)
	}
	if enable {
		cmd.SetBarrier()
	} else {
		cmd.ClearBarrier()
	}
	return nil
}

// Optimize encodes a blit pass on cmdBuf that optimizes the indirect command
// buffer for repeated GPU execution via OptimizeIndirectCommandBufferWithRange.
//
// Callers must commit cmdBuf (and wait or sequence it before replay) for the
// optimization to take effect.
func (g *Graph) Optimize(cmdBuf metal.MTLCommandBuffer) error {
	if g == nil {
		return ErrClosed
	}
	if cmdBuf == nil || cmdBuf.GetID() == 0 {
		return errors.New("metalicb: nil command buffer")
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.closed || g.icb == nil {
		return ErrClosed
	}

	count := g.encodedCount
	if count == 0 {
		count = g.size
	}
	if count == 0 {
		return nil
	}

	blit := cmdBuf.BlitCommandEncoder()
	if blit == nil || blit.GetID() == 0 {
		return errors.New("metalicb: create blit command encoder failed")
	}
	blit.OptimizeIndirectCommandBufferWithRange(g.icb, foundation.NSRange{
		Location: 0,
		Length:   uint(count),
	})
	blit.EndEncoding()
	return nil
}

// Replay declares resources resident on encoder via UseResourceUsage and
// executes all encoded commands in g with a single
// ExecuteCommandsInBufferWithRange call.
//
// If no commands were encoded via [Graph.SetComputeDispatch] (for example,
// when commands were encoded by a GPU kernel), Replay executes the full
// [0, Size()) range.
func (g *Graph) Replay(encoder metal.MTLComputeCommandEncoder, resources []ResourceUsage) error {
	if g == nil {
		return ErrClosed
	}
	g.mu.Lock()
	if g.closed || g.icb == nil {
		g.mu.Unlock()
		return ErrClosed
	}
	count := g.encodedCount
	if count == 0 {
		count = g.size
	}
	g.mu.Unlock()
	return g.ReplayRange(encoder, 0, count, resources)
}

// ReplayRange declares resources resident on encoder via UseResourceUsage and
// executes commands in [start, start+count).
func (g *Graph) ReplayRange(encoder metal.MTLComputeCommandEncoder, start, count int, resources []ResourceUsage) error {
	if g == nil {
		return ErrClosed
	}
	if encoder == nil || encoder.GetID() == 0 {
		return errors.New("metalicb: nil compute command encoder")
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.closed || g.icb == nil {
		return ErrClosed
	}
	if start < 0 || count < 0 || start+count > g.size {
		return fmt.Errorf("range [%d, %d) (size %d): %w", start, start+count, g.size, ErrIndexOutOfRange)
	}
	if count == 0 {
		return nil
	}

	for _, r := range resources {
		if r.Resource != nil && r.Resource.GetID() != 0 {
			encoder.UseResourceUsage(r.Resource, r.Usage)
		}
	}
	encoder.ExecuteCommandsInBufferWithRange(g.icb, foundation.NSRange{
		Location: uint(start),
		Length:   uint(count),
	})
	return nil
}

// Reset clears all command slots in g to their default empty state via
// ResetWithRange and resets [Graph.EncodedCount] to 0.
func (g *Graph) Reset() error {
	if g == nil {
		return ErrClosed
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.closed || g.icb == nil {
		return ErrClosed
	}
	if g.size > 0 {
		g.icb.ResetWithRange(foundation.NSRange{
			Location: 0,
			Length:   uint(g.size),
		})
	}
	g.encodedCount = 0
	return nil
}

// Size returns the total number of command slots allocated in g, or 0 if g is
// nil or closed.
func (g *Graph) Size() int {
	if g == nil {
		return 0
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.closed {
		return 0
	}
	return g.size
}

// EncodedCount returns the high-water count of command slots encoded via
// [Graph.SetComputeDispatch] since creation or the last [Graph.Reset].
func (g *Graph) EncodedCount() int {
	if g == nil {
		return 0
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.closed {
		return 0
	}
	return g.encodedCount
}

// Buffer returns the underlying [metal.MTLIndirectCommandBuffer], or nil if g
// is nil or closed.
func (g *Graph) Buffer() metal.MTLIndirectCommandBuffer {
	if g == nil {
		return nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.closed {
		return nil
	}
	return g.icb
}

// Close releases the underlying [metal.MTLIndirectCommandBuffer].
// Close is idempotent.
func (g *Graph) Close() error {
	if g == nil {
		return nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.closed {
		return nil
	}
	g.closed = true
	if g.icb != nil {
		releaseObject(g.icb)
		g.icb = nil
	}
	return nil
}

func releaseObject(obj objectivec.IObject) {
	if obj != nil && obj.GetID() != 0 {
		objectivec.ObjectFromID(obj.GetID()).Release()
	}
}
