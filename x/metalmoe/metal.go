package metalmoe

import (
	_ "embed"
	"encoding/binary"
	"fmt"
	"time"
	"unsafe"

	"github.com/tmc/apple/metal"
)

//go:embed kernel.metal
var kernelSource string

// Mode selects the Metal execution strategy.
type Mode int

const (
	// ModePersistent executes the entire MoE layer in a single persistent
	// megakernel dispatch with concurrent stage-1 worker-group specialization.
	ModePersistent Mode = iota
	// ModeBaseline executes the same MoE layer as seven sequential dispatches
	// on a serial compute encoder.
	ModeBaseline
)

// String returns a human-readable name for m.
func (m Mode) String() string {
	switch m {
	case ModePersistent:
		return "persistent"
	case ModeBaseline:
		return "baseline"
	default:
		return fmt.Sprintf("Mode(%d)", int(m))
	}
}

// MutationFlags injects deliberate semantic bugs into the Metal kernels for
// mutation testing (TestMutationTurnsRed). Production callers leave this 0.
type MutationFlags uint32

const (
	MutateNone               MutationFlags = 0
	MutateSkipScalarGate     MutationFlags = 1 << 0
	MutateWrongTopKRouting   MutationFlags = 1 << 1
	MutateZeroRoutedWeights  MutationFlags = 1 << 2
	MutateSkipSharedExpert   MutationFlags = 1 << 3
	MutateCorruptT4Decode    MutationFlags = 1 << 4
)

// RunStats records timing and device telemetry for a single Engine.Run or
// Engine.RunBatch invocation.
type RunStats struct {
	Mode              Mode
	Iterations        int
	HostDuration      time.Duration
	GPUDuration       time.Duration
	HostPerLayer      time.Duration
	GPUPerLayer       time.Duration
	EffectiveGBsHost  float64
	EffectiveGBsGPU   float64
	DeviceName        string
	AllocatedBytes    uint64
	PersistentTGs     int
	ThreadsPerTG      int
}

// Engine holds compiled Metal compute pipelines and resident GPU buffers for
// one MoE layer. It is not safe for concurrent use by multiple goroutines.
type Engine struct {
	cfg           Config
	device        metal.MTLDeviceObject
	queue         metal.MTLCommandQueue
	persistentTGs  int
	threadsPerTG   int
	barrierCapIter int

	// Pipelines
	pPersistent        metal.MTLComputePipelineState
	pBaseRouterLogits  metal.MTLComputePipelineState
	pBaseRouterTopK    metal.MTLComputePipelineState
	pBaseScalarGate    metal.MTLComputePipelineState
	pBaseSharedGateUp  metal.MTLComputePipelineState
	pBaseSharedDown    metal.MTLComputePipelineState
	pBaseExpertsGateUp metal.MTLComputePipelineState
	pBaseExpertsDown   metal.MTLComputePipelineState

	// Weight buffers
	bufRouter           metal.MTLBuffer
	bufSharedScalarGate metal.MTLBuffer
	bufSharedGate       metal.MTLBuffer
	bufSharedUp         metal.MTLBuffer
	bufSharedDown       metal.MTLBuffer
	bufExpertGate       metal.MTLBuffer
	bufExpertUp         metal.MTLBuffer
	bufExpertDown       metal.MTLBuffer

	// Activation & scratch buffers
	bufInput            metal.MTLBuffer
	bufRouterLogits     metal.MTLBuffer
	bufTopKIdx          metal.MTLBuffer
	bufTopKW            metal.MTLBuffer
	bufSharedScalarOut  metal.MTLBuffer
	bufSharedH          metal.MTLBuffer
	bufSharedOut        metal.MTLBuffer
	bufExpertH          metal.MTLBuffer
	bufOutput           metal.MTLBuffer
	bufBarriers         metal.MTLBuffer
}

// NewEngine compiles the embedded Metal shaders and uploads weights into
// shared-storage Metal buffers on the system default GPU.
func NewEngine(cfg Config, w *Weights) (*Engine, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if w == nil {
		return nil, fmt.Errorf("metalmoe: nil weights")
	}

	device := metal.MTLCreateSystemDefaultDevice()
	if device.GetID() == 0 {
		return nil, fmt.Errorf("metalmoe: no Metal device available")
	}

	queue := device.NewCommandQueue()
	if queue.GetID() == 0 {
		return nil, fmt.Errorf("metalmoe: failed to create Metal command queue")
	}

	compileOpts := metal.NewMTLCompileOptions()
	compileOpts.SetLanguageVersion(metal.MTLLanguageVersion4_0)
	lib, err := device.NewLibraryWithSourceOptionsError(kernelSource, compileOpts)
	if err != nil {
		return nil, fmt.Errorf("metalmoe: compile kernel.metal (Metal 4.0): %w", err)
	}

	compile := func(name string) (metal.MTLComputePipelineState, error) {
		fn := lib.NewFunctionWithName(name)
		if fn.GetID() == 0 {
			return nil, fmt.Errorf("metalmoe: kernel function %q not found", name)
		}
		pso, err := device.NewComputePipelineStateWithFunctionError(fn)
		if err != nil {
			return nil, fmt.Errorf("metalmoe: pipeline %q: %w", name, err)
		}
		return pso, nil
	}

	e := &Engine{
		cfg:          cfg,
		device:       device,
		queue:        queue,
		threadsPerTG: 128, // 4 SIMDgroups of 32 lanes (Apple9 occupancy optimum)
	}

	// Choose a hardware-resident persistent TG count.
	// On M4 Max (40 GPU cores), 4 TGs/core = 160 resident TGs (640 SIMDgroups),
	// matching Uzu's MoeMega persistent grid to saturate unified memory bandwidth.
	// For small test shapes, 8 TGs avoids spinning idle workers.
	if cfg.HiddenDim >= 1024 {
		e.persistentTGs = 160
	} else {
		e.persistentTGs = 8
	}

	if e.pPersistent, err = compile("persistent_moe_megakernel"); err != nil {
		return nil, err
	}
	if e.pBaseRouterLogits, err = compile("baseline_router_logits"); err != nil {
		return nil, err
	}
	if e.pBaseRouterTopK, err = compile("baseline_router_topk"); err != nil {
		return nil, err
	}
	if e.pBaseScalarGate, err = compile("baseline_shared_scalar_gate"); err != nil {
		return nil, err
	}
	if e.pBaseSharedGateUp, err = compile("baseline_shared_gate_up"); err != nil {
		return nil, err
	}
	if e.pBaseSharedDown, err = compile("baseline_shared_down"); err != nil {
		return nil, err
	}
	if e.pBaseExpertsGateUp, err = compile("baseline_experts_gate_up"); err != nil {
		return nil, err
	}
	if e.pBaseExpertsDown, err = compile("baseline_experts_down_combine"); err != nil {
		return nil, err
	}

	allocF32 := func(name string, data []float32) (metal.MTLBuffer, error) {
		nbytes := uint(len(data)) * 4
		buf := device.NewBufferWithBytesLengthOptions(
			unsafe.Pointer(&data[0]), nbytes, metal.MTLResourceStorageModeShared,
		)
		if buf.GetID() == 0 {
			return nil, fmt.Errorf("metalmoe: allocate %s (%d bytes) failed", name, nbytes)
		}
		return buf, nil
	}
	allocZero := func(name string, nbytes uint) (metal.MTLBuffer, error) {
		buf := device.NewBufferWithLengthOptions(nbytes, metal.MTLResourceStorageModeShared)
		if buf.GetID() == 0 {
			return nil, fmt.Errorf("metalmoe: allocate %s (%d bytes) failed", name, nbytes)
		}
		clear(unsafe.Slice((*byte)(buf.Contents()), nbytes))
		return buf, nil
	}

	if e.bufRouter, err = allocF32("w_router", w.Router); err != nil {
		return nil, err
	}
	if e.bufSharedScalarGate, err = allocF32("w_shared_scalar_gate", w.SharedScalarGate); err != nil {
		return nil, err
	}
	if e.bufSharedGate, err = allocF32("w_shared_gate", w.SharedGate); err != nil {
		return nil, err
	}
	if e.bufSharedUp, err = allocF32("w_shared_up", w.SharedUp); err != nil {
		return nil, err
	}
	if e.bufSharedDown, err = allocF32("w_shared_down", w.SharedDown); err != nil {
		return nil, err
	}
	if e.bufExpertGate, err = allocF32("w_expert_gate", w.ExpertGate); err != nil {
		return nil, err
	}
	if e.bufExpertUp, err = allocF32("w_expert_up", w.ExpertUp); err != nil {
		return nil, err
	}
	if e.bufExpertDown, err = allocF32("w_expert_down", w.ExpertDown); err != nil {
		return nil, err
	}

	if e.bufInput, err = allocZero("input", uint(cfg.HiddenDim)*4); err != nil {
		return nil, err
	}
	if e.bufRouterLogits, err = allocZero("router_logits", uint(cfg.NumExperts)*4); err != nil {
		return nil, err
	}
	if e.bufTopKIdx, err = allocZero("topk_idx", uint(cfg.TopK)*4); err != nil {
		return nil, err
	}
	if e.bufTopKW, err = allocZero("topk_w", uint(cfg.TopK)*4); err != nil {
		return nil, err
	}
	if e.bufSharedScalarOut, err = allocZero("shared_scalar_gate", 64); err != nil {
		return nil, err
	}
	if e.bufSharedH, err = allocZero("shared_h", uint(cfg.SharedInterDim)*4); err != nil {
		return nil, err
	}
	if e.bufSharedOut, err = allocZero("shared_out", uint(cfg.HiddenDim)*4); err != nil {
		return nil, err
	}
	if e.bufExpertH, err = allocZero("expert_h", uint(cfg.TopK*cfg.MoEInterDim)*4); err != nil {
		return nil, err
	}
	if e.bufOutput, err = allocZero("output", uint(cfg.HiddenDim)*4); err != nil {
		return nil, err
	}
	// Per-dispatch 64B-aligned barrier & queue slab (2560 bytes per iter,
	// enough for 5 control counters + up to 33 per-slot arrival counters).
	e.barrierCapIter = 128
	if e.bufBarriers, err = allocZero("barriers", uint(e.barrierCapIter)*barrierStrideBytes); err != nil {
		return nil, err
	}

	return e, nil
}

// DeviceName returns the Metal GPU device name.
func (e *Engine) DeviceName() string {
	return e.device.Name()
}

// AllocatedBytes returns the Metal device's CurrentAllocatedSize in bytes.
func (e *Engine) AllocatedBytes() uint64 {
	return uint64(e.device.CurrentAllocatedSize())
}

// SetPersistentThreadgroups overrides the persistent threadgroup grid size.
// Must be >= 2 and within the GPU's hardware-resident threadgroup capacity.
func (e *Engine) SetPersistentThreadgroups(n int) error {
	if n < 2 {
		return fmt.Errorf("metalmoe: persistent threadgroups (%d) must be >= 2", n)
	}
	e.persistentTGs = n
	return nil
}

// Run executes one MoE layer forward pass on the GPU in the selected mode.
func (e *Engine) Run(x []float32, mode Mode) ([]float32, RunStats, error) {
	return e.runInternal(x, mode, 1, MutateNone)
}

// RunWithMutation executes one MoE layer forward pass with the given mutation
// flags enabled. Intended for mutation testing (TestMutationTurnsRed).
func (e *Engine) RunWithMutation(x []float32, mode Mode, flags MutationFlags) ([]float32, RunStats, error) {
	return e.runInternal(x, mode, 1, flags)
}

// RunBatch encodes iters consecutive executions of the MoE layer into a single
// Metal command buffer, commits it, waits for completion, and returns the final
// output vector along with host-to-sync and GPU-side timing statistics.
func (e *Engine) RunBatch(x []float32, mode Mode, iters int) ([]float32, RunStats, error) {
	if iters <= 0 {
		return nil, RunStats{}, fmt.Errorf("metalmoe: iterations (%d) must be > 0", iters)
	}
	return e.runInternal(x, mode, iters, MutateNone)
}

func (e *Engine) runInternal(x []float32, mode Mode, iters int, flags MutationFlags) ([]float32, RunStats, error) {
	if len(x) != e.cfg.HiddenDim {
		return nil, RunStats{}, fmt.Errorf("metalmoe: input length %d != HiddenDim %d", len(x), e.cfg.HiddenDim)
	}

	// Copy input vector into shared Metal buffer before starting the timer.
	inDst := unsafe.Slice((*float32)(e.bufInput.Contents()), e.cfg.HiddenDim)
	copy(inDst, x)

	// Zero output buffer before dispatch so stale outputs cannot mask failures.
	outView := unsafe.Slice((*float32)(e.bufOutput.Contents()), e.cfg.HiddenDim)
	clear(outView)

	// Ensure barrier slab covers all iterations and zero it cleanly before dispatch.
	if mode == ModePersistent {
		if iters > e.barrierCapIter {
			nbytes := uint(iters) * barrierStrideBytes
			buf := e.device.NewBufferWithLengthOptions(nbytes, metal.MTLResourceStorageModeShared)
			if buf.GetID() == 0 {
				return nil, RunStats{}, fmt.Errorf("metalmoe: grow barriers (%d bytes) failed", nbytes)
			}
			e.bufBarriers = buf
			e.barrierCapIter = iters
		}
		clear(unsafe.Slice((*byte)(e.bufBarriers.Contents()), uint(iters)*barrierStrideBytes))
	}

	cb := e.queue.CommandBuffer()
	if cb.GetID() == 0 {
		return nil, RunStats{}, fmt.Errorf("metalmoe: failed to create command buffer")
	}
	enc := cb.ComputeCommandEncoder()
	if enc.GetID() == 0 {
		return nil, RunStats{}, fmt.Errorf("metalmoe: failed to create compute command encoder")
	}

	for iter := range iters {
		switch mode {
		case ModePersistent:
			e.encodePersistent(enc, iter, flags)
		case ModeBaseline:
			e.encodeBaseline(enc, flags)
		default:
			enc.EndEncoding()
			return nil, RunStats{}, fmt.Errorf("metalmoe: unknown mode %v", mode)
		}
	}
	enc.EndEncoding()

	start := time.Now()
	cb.Commit()
	cb.WaitUntilCompleted()
	hostDur := time.Since(start)

	if cb.Status() == metal.MTLCommandBufferStatusError {
		return nil, RunStats{}, fmt.Errorf("metalmoe: command buffer execution failed (status=%d)", cb.Status())
	}

	var gpuDur time.Duration
	gpuStart := float64(cb.GPUStartTime())
	gpuEnd := float64(cb.GPUEndTime())
	if gpuEnd > gpuStart && gpuStart > 0 {
		gpuDur = time.Duration((gpuEnd - gpuStart) * float64(time.Second))
	}

	out := make([]float32, e.cfg.HiddenDim)
	copy(out, outView)

	activeBytes := float64(e.cfg.ActiveBytes())
	hostPerLayer := hostDur / time.Duration(iters)
	gpuPerLayer := gpuDur / time.Duration(iters)

	stats := RunStats{
		Mode:           mode,
		Iterations:     iters,
		HostDuration:   hostDur,
		GPUDuration:    gpuDur,
		HostPerLayer:   hostPerLayer,
		GPUPerLayer:    gpuPerLayer,
		DeviceName:     e.device.Name(),
		AllocatedBytes: uint64(e.device.CurrentAllocatedSize()),
		PersistentTGs:  e.persistentTGs,
		ThreadsPerTG:   e.threadsPerTG,
	}
	if hostPerLayer > 0 {
		stats.EffectiveGBsHost = activeBytes / hostPerLayer.Seconds() / 1e9
	}
	if gpuPerLayer > 0 {
		stats.EffectiveGBsGPU = activeBytes / gpuPerLayer.Seconds() / 1e9
	}
	return out, stats, nil
}

func (e *Engine) packParams(barrierTarget uint32, flags MutationFlags) [40]byte {
	var b [40]byte
	var norm uint32
	if e.cfg.NormalizeTopK {
		norm = 1
	}
	binary.LittleEndian.PutUint32(b[0:4], uint32(e.cfg.HiddenDim))
	binary.LittleEndian.PutUint32(b[4:8], uint32(e.cfg.NumExperts))
	binary.LittleEndian.PutUint32(b[8:12], uint32(e.cfg.TopK))
	binary.LittleEndian.PutUint32(b[12:16], uint32(e.cfg.MoEInterDim))
	binary.LittleEndian.PutUint32(b[16:20], uint32(e.cfg.SharedInterDim))
	binary.LittleEndian.PutUint32(b[20:24], norm)
	binary.LittleEndian.PutUint32(b[24:28], uint32(e.persistentTGs))
	binary.LittleEndian.PutUint32(b[28:32], barrierTarget)
	binary.LittleEndian.PutUint32(b[32:36], uint32(flags))
	binary.LittleEndian.PutUint32(b[36:40], 0)
	return b
}

const barrierStrideBytes = 2560 // 64B-aligned control + up to 33 slot counters, 256B-aligned

func (e *Engine) encodePersistent(enc metal.MTLComputeCommandEncoder, iter int, flags MutationFlags) {
	params := e.packParams(0, flags)

	enc.SetComputePipelineState(e.pPersistent)
	enc.SetBytesLengthAtIndex(params[:], 0)
	enc.SetBufferWithOffsetAtIndex(e.bufInput, 0, 1)
	enc.SetBufferWithOffsetAtIndex(e.bufRouter, 0, 2)
	enc.SetBufferWithOffsetAtIndex(e.bufSharedScalarGate, 0, 3)
	enc.SetBufferWithOffsetAtIndex(e.bufSharedGate, 0, 4)
	enc.SetBufferWithOffsetAtIndex(e.bufSharedUp, 0, 5)
	enc.SetBufferWithOffsetAtIndex(e.bufSharedDown, 0, 6)
	enc.SetBufferWithOffsetAtIndex(e.bufExpertGate, 0, 7)
	enc.SetBufferWithOffsetAtIndex(e.bufExpertUp, 0, 8)
	enc.SetBufferWithOffsetAtIndex(e.bufExpertDown, 0, 9)
	enc.SetBufferWithOffsetAtIndex(e.bufRouterLogits, 0, 10)
	enc.SetBufferWithOffsetAtIndex(e.bufTopKIdx, 0, 11)
	enc.SetBufferWithOffsetAtIndex(e.bufTopKW, 0, 12)
	enc.SetBufferWithOffsetAtIndex(e.bufSharedScalarOut, 0, 13)
	enc.SetBufferWithOffsetAtIndex(e.bufSharedH, 0, 14)
	enc.SetBufferWithOffsetAtIndex(e.bufExpertH, 0, 15)
	enc.SetBufferWithOffsetAtIndex(e.bufOutput, 0, 16)
	enc.SetBufferWithOffsetAtIndex(e.bufBarriers, uint(iter)*barrierStrideBytes, 17)

	enc.DispatchThreadgroupsThreadsPerThreadgroup(
		metal.MTLSize{Width: uint(e.persistentTGs), Height: 1, Depth: 1},
		metal.MTLSize{Width: uint(e.threadsPerTG), Height: 1, Depth: 1},
	)
}

func (e *Engine) encodeBaseline(enc metal.MTLComputeCommandEncoder, flags MutationFlags) {
	params := e.packParams(0, flags)
	simdsPerTG := uint(e.threadsPerTG / 32)
	tg := metal.MTLSize{Width: uint(e.threadsPerTG), Height: 1, Depth: 1}
	ceilDiv := func(n int) uint {
		return (uint(n) + simdsPerTG - 1) / simdsPerTG
	}

	// 1. Router logits
	enc.SetComputePipelineState(e.pBaseRouterLogits)
	enc.SetBytesLengthAtIndex(params[:], 0)
	enc.SetBufferWithOffsetAtIndex(e.bufInput, 0, 1)
	enc.SetBufferWithOffsetAtIndex(e.bufRouter, 0, 2)
	enc.SetBufferWithOffsetAtIndex(e.bufRouterLogits, 0, 3)
	enc.DispatchThreadgroupsThreadsPerThreadgroup(metal.MTLSize{Width: ceilDiv(e.cfg.NumExperts), Height: 1, Depth: 1}, tg)

	// 2. Router softmax + top-k
	enc.SetComputePipelineState(e.pBaseRouterTopK)
	enc.SetBytesLengthAtIndex(params[:], 0)
	enc.SetBufferWithOffsetAtIndex(e.bufRouterLogits, 0, 1)
	enc.SetBufferWithOffsetAtIndex(e.bufTopKIdx, 0, 2)
	enc.SetBufferWithOffsetAtIndex(e.bufTopKW, 0, 3)
	enc.DispatchThreadgroupsThreadsPerThreadgroup(metal.MTLSize{Width: 1, Height: 1, Depth: 1}, metal.MTLSize{Width: 32, Height: 1, Depth: 1})

	// 3. Shared-expert scalar gate
	enc.SetComputePipelineState(e.pBaseScalarGate)
	enc.SetBytesLengthAtIndex(params[:], 0)
	enc.SetBufferWithOffsetAtIndex(e.bufInput, 0, 1)
	enc.SetBufferWithOffsetAtIndex(e.bufSharedScalarGate, 0, 2)
	enc.SetBufferWithOffsetAtIndex(e.bufSharedScalarOut, 0, 3)
	enc.DispatchThreadgroupsThreadsPerThreadgroup(metal.MTLSize{Width: 1, Height: 1, Depth: 1}, metal.MTLSize{Width: 32, Height: 1, Depth: 1})

	// 4. Shared-expert gate + up SwiGLU
	enc.SetComputePipelineState(e.pBaseSharedGateUp)
	enc.SetBytesLengthAtIndex(params[:], 0)
	enc.SetBufferWithOffsetAtIndex(e.bufInput, 0, 1)
	enc.SetBufferWithOffsetAtIndex(e.bufSharedGate, 0, 2)
	enc.SetBufferWithOffsetAtIndex(e.bufSharedUp, 0, 3)
	enc.SetBufferWithOffsetAtIndex(e.bufSharedH, 0, 4)
	enc.DispatchThreadgroupsThreadsPerThreadgroup(metal.MTLSize{Width: ceilDiv(e.cfg.SharedInterDim), Height: 1, Depth: 1}, tg)

	// 5. Shared-expert down projection
	enc.SetComputePipelineState(e.pBaseSharedDown)
	enc.SetBytesLengthAtIndex(params[:], 0)
	enc.SetBufferWithOffsetAtIndex(e.bufSharedH, 0, 1)
	enc.SetBufferWithOffsetAtIndex(e.bufSharedDown, 0, 2)
	enc.SetBufferWithOffsetAtIndex(e.bufSharedOut, 0, 3)
	enc.DispatchThreadgroupsThreadsPerThreadgroup(metal.MTLSize{Width: ceilDiv(e.cfg.HiddenDim), Height: 1, Depth: 1}, tg)

	// 6. Routed top-k experts gate + up SwiGLU
	enc.SetComputePipelineState(e.pBaseExpertsGateUp)
	enc.SetBytesLengthAtIndex(params[:], 0)
	enc.SetBufferWithOffsetAtIndex(e.bufInput, 0, 1)
	enc.SetBufferWithOffsetAtIndex(e.bufTopKIdx, 0, 2)
	enc.SetBufferWithOffsetAtIndex(e.bufExpertGate, 0, 3)
	enc.SetBufferWithOffsetAtIndex(e.bufExpertUp, 0, 4)
	enc.SetBufferWithOffsetAtIndex(e.bufExpertH, 0, 5)
	enc.DispatchThreadgroupsThreadsPerThreadgroup(metal.MTLSize{Width: ceilDiv(e.cfg.TopK * e.cfg.MoEInterDim), Height: 1, Depth: 1}, tg)

	// 7. Routed down projection + weighted sum + scalar-gated shared combine
	enc.SetComputePipelineState(e.pBaseExpertsDown)
	enc.SetBytesLengthAtIndex(params[:], 0)
	enc.SetBufferWithOffsetAtIndex(e.bufExpertH, 0, 1)
	enc.SetBufferWithOffsetAtIndex(e.bufTopKIdx, 0, 2)
	enc.SetBufferWithOffsetAtIndex(e.bufTopKW, 0, 3)
	enc.SetBufferWithOffsetAtIndex(e.bufExpertDown, 0, 4)
	enc.SetBufferWithOffsetAtIndex(e.bufSharedOut, 0, 5)
	enc.SetBufferWithOffsetAtIndex(e.bufSharedScalarOut, 0, 6)
	enc.SetBufferWithOffsetAtIndex(e.bufOutput, 0, 7)
	enc.DispatchThreadgroupsThreadsPerThreadgroup(metal.MTLSize{Width: ceilDiv(e.cfg.HiddenDim), Height: 1, Depth: 1}, tg)
}
