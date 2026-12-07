package metalmoe

import (
	"encoding/binary"
	"fmt"
	"math"
	"time"
	"unsafe"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/metalmoe/quant"
)

const (
	quantBarrierStrideBytes = 9216 // >= (1216 + 64*16)*4 bytes, 256B-aligned

	qflagHasXSigns          uint32 = 1 << 0
	qflagHasSharedDownSigns uint32 = 1 << 1
	qflagHasExpertDownSigns uint32 = 1 << 2
	qflagTrellisFusedUpGate uint32 = 1 << 3
)

// FromUzuMoELayer adapts a zero-copy mmap-backed *quant.UzuMoELayer (loaded
// from a real Uzu safetensors checkpoint such as trymirai/Qwen4-35B-A3B-S)
// into a Config and QuantWeights ready for QuantEngine and ForwardQuantCPU.
func FromUzuMoELayer(layer *quant.UzuMoELayer, topK int) (Config, *QuantWeights, error) {
	if layer == nil {
		return Config{}, nil, fmt.Errorf("metalmoe: nil UzuMoELayer")
	}
	if layer.Format != quant.UzuMoEMiraiS {
		return Config{}, nil, fmt.Errorf("metalmoe: FromUzuMoELayer currently supports mirai-s, got %q", layer.Format)
	}
	if layer.TrellisRoutedUp == nil || layer.TrellisRoutedDown == nil {
		return Config{}, nil, fmt.Errorf("metalmoe: missing routed trellis projections")
	}
	if layer.TrellisSharedUp == nil || layer.TrellisSharedDown == nil {
		return Config{}, nil, fmt.Errorf("metalmoe: missing shared trellis projections")
	}

	cfg := Config{
		HiddenDim:      layer.HiddenDim,
		NumExperts:     layer.NumRouted,
		TopK:           topK,
		MoEInterDim:    layer.InterDim,
		SharedInterDim: layer.TrellisSharedUp.Rows / 2,
		NormalizeTopK:  true,
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, nil, err
	}

	toBank := func(p *quant.UzuTrellisProjection) (*TrellisExpertBank, error) {
		meta := make([]TrellisExpertMeta, p.NumExperts)
		for ex := range p.NumExperts {
			meta[ex] = TrellisExpertMeta{
				ByteOffset:     p.ExpertByteOffsets[ex],
				TransitionBits: p.TransitionBits[ex],
			}
		}
		scales := make([]float32, p.NumExperts*p.Rows)
		for ex := range p.NumExperts {
			s, err := p.ExpertRowScales(ex)
			if err != nil {
				return nil, err
			}
			copy(scales[ex*p.Rows:(ex+1)*p.Rows], s)
		}
		// Pad codes by 4 bytes so branchless uint32 loads at the last byte stay in bounds.
		codes := p.Codes
		if len(codes) < 4 {
			return nil, fmt.Errorf("metalmoe: trellis codes too short (%d)", len(codes))
		}
		return &TrellisExpertBank{
			NumExperts:     p.NumExperts,
			Rows:           p.Rows,
			Cols:           p.Cols,
			VectorWidth:    p.VectorWidth,
			RestartColumns: p.RestartColumns,
			Codebook:       p.Codebook,
			Meta:           meta,
			Codes:          codes,
			RowScales:      scales,
			Signs:          p.Signs,
		}, nil
	}

	rUp, err := toBank(layer.TrellisRoutedUp)
	if err != nil {
		return Config{}, nil, err
	}
	rDn, err := toBank(layer.TrellisRoutedDown)
	if err != nil {
		return Config{}, nil, err
	}
	sUp, err := toBank(layer.TrellisSharedUp)
	if err != nil {
		return Config{}, nil, err
	}
	sDn, err := toBank(layer.TrellisSharedDown)
	if err != nil {
		return Config{}, nil, err
	}

	router := layer.RouterFloat32()
	scalarGate := layer.SharedGateFloat32()
	if scalarGate == nil {
		scalarGate = make([]float32, cfg.HiddenDim)
	}

	qw := &QuantWeights{
		Format:           QuantMiraiS,
		Router:           router,
		SharedScalarGate: scalarGate,
		// Uzu's fused up_projection has rows [0..MI-1] = up, [MI..2*MI-1] = gate.
		// Setting TrSharedGate == TrSharedUp and TrExpertGate == TrExpertUp signals
		// QFLAG_TRELLIS_FUSED_UP_GATE in QuantEngine and ForwardQuantCPU.
		TrSharedGate: sUp,
		TrSharedUp:   sUp,
		TrSharedDown: sDn,
		TrExpertGate: rUp,
		TrExpertUp:   rUp,
		TrExpertDown: rDn,
	}
	return cfg, qw, nil
}

// QuantEngine holds compiled Metal 4.0 compute pipelines and resident GPU
// buffers for one quantized MoE layer (Mirai-M U4+H32 or Mirai-S Trellis).
type QuantEngine struct {
	cfg            Config
	format         QuantFormat
	fusedUpGate    bool
	groupOrVecW    uint32
	restartCols    uint32
	qflags         uint32
	cbUp           quant.TrellisCodebook
	cbDn           quant.TrellisCodebook
	activeBytes    int64
	device         metal.MTLDeviceObject
	queue          metal.MTLCommandQueue
	persistentTGs  int
	threadsPerTG   int
	barrierCapIter int

	// Pipelines
	pPersistent       metal.MTLComputePipelineState
	pBaseRouterLogits metal.MTLComputePipelineState
	pBaseRouterTopK   metal.MTLComputePipelineState
	pBaseScalarGate   metal.MTLComputePipelineState
	pBaseRotateX      metal.MTLComputePipelineState
	pBaseSharedGateUp metal.MTLComputePipelineState
	pBaseExpertGateUp metal.MTLComputePipelineState
	pBaseRotateH      metal.MTLComputePipelineState
	pBaseDownCombine  metal.MTLComputePipelineState

	// Shared router & scalar gate buffers
	bufRouter           metal.MTLBuffer
	bufSharedScalarGate metal.MTLBuffer

	// Quantized weight buffers (3 buffers per matrix: W/Codes, S/Scales, Z/Meta)
	bufSG0, bufSG1, bufSG2 metal.MTLBuffer
	bufSU0, bufSU1, bufSU2 metal.MTLBuffer
	bufSD0, bufSD1, bufSD2 metal.MTLBuffer
	bufEG0, bufEG1, bufEG2 metal.MTLBuffer
	bufEU0, bufEU1, bufEU2 metal.MTLBuffer
	bufED0, bufED1, bufED2 metal.MTLBuffer

	// Incoherence sign buffers
	bufSignsX  metal.MTLBuffer
	bufSignsSD metal.MTLBuffer
	bufSignsED metal.MTLBuffer

	// Scratch & I/O buffers
	bufInput    metal.MTLBuffer
	bufScratch  metal.MTLBuffer
	bufOutput   metal.MTLBuffer
	bufBarriers metal.MTLBuffer
}

// NewQuantEngine compiles the Metal 4.0 quantized MoE shaders and uploads
// quantized weights into shared-storage Metal buffers.
func NewQuantEngine(cfg Config, qw *QuantWeights) (*QuantEngine, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if qw == nil {
		return nil, fmt.Errorf("metalmoe: nil QuantWeights")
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

	qe := &QuantEngine{
		cfg:          cfg,
		format:       qw.Format,
		activeBytes:  qw.ActiveBytes(cfg),
		device:       device,
		queue:        queue,
		threadsPerTG: 128,
	}
	if cfg.HiddenDim >= 1024 {
		qe.persistentTGs = 160
	} else {
		qe.persistentTGs = 8
	}

	if qe.pBaseRouterLogits, err = compile("baseline_router_logits"); err != nil {
		return nil, err
	}
	if qe.pBaseRouterTopK, err = compile("baseline_router_topk"); err != nil {
		return nil, err
	}
	if qe.pBaseScalarGate, err = compile("baseline_shared_scalar_gate"); err != nil {
		return nil, err
	}
	if qe.pBaseRotateX, err = compile("baseline_quant_rotate_x"); err != nil {
		return nil, err
	}
	if qe.pBaseRotateH, err = compile("baseline_quant_rotate_h"); err != nil {
		return nil, err
	}

	allocBytes := func(name string, data []byte, padExtra uint) (metal.MTLBuffer, error) {
		nbytes := uint(len(data)) + padExtra
		if nbytes == 0 {
			nbytes = 16
		}
		buf := device.NewBufferWithLengthOptions(nbytes, metal.MTLResourceStorageModeShared)
		if buf.GetID() == 0 {
			return nil, fmt.Errorf("metalmoe: allocate %s (%d bytes) failed", name, nbytes)
		}
		dst := unsafe.Slice((*byte)(buf.Contents()), nbytes)
		copy(dst, data)
		if padExtra > 0 {
			clear(dst[len(data):])
		}
		return buf, nil
	}
	allocF32 := func(name string, data []float32) (metal.MTLBuffer, error) {
		nbytes := uint(len(data)) * 4
		buf := device.NewBufferWithBytesLengthOptions(unsafe.Pointer(&data[0]), nbytes, metal.MTLResourceStorageModeShared)
		if buf.GetID() == 0 {
			return nil, fmt.Errorf("metalmoe: allocate %s (%d bytes) failed", name, nbytes)
		}
		return buf, nil
	}
	allocU16 := func(name string, data []uint16) (metal.MTLBuffer, error) {
		nbytes := uint(len(data)) * 2
		buf := device.NewBufferWithBytesLengthOptions(unsafe.Pointer(&data[0]), nbytes, metal.MTLResourceStorageModeShared)
		if buf.GetID() == 0 {
			return nil, fmt.Errorf("metalmoe: allocate %s (%d bytes) failed", name, nbytes)
		}
		return buf, nil
	}
	allocI32 := func(name string, data []int32) (metal.MTLBuffer, error) {
		if len(data) == 0 {
			return allocBytes(name, nil, 16)
		}
		nbytes := uint(len(data)) * 4
		buf := device.NewBufferWithBytesLengthOptions(unsafe.Pointer(&data[0]), nbytes, metal.MTLResourceStorageModeShared)
		if buf.GetID() == 0 {
			return nil, fmt.Errorf("metalmoe: allocate %s (%d bytes) failed", name, nbytes)
		}
		return buf, nil
	}
	allocMeta := func(name string, meta []TrellisExpertMeta) (metal.MTLBuffer, error) {
		nbytes := uint(len(meta)) * 8
		buf := device.NewBufferWithBytesLengthOptions(unsafe.Pointer(&meta[0]), nbytes, metal.MTLResourceStorageModeShared)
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

	if qe.bufRouter, err = allocF32("w_router", qw.Router); err != nil {
		return nil, err
	}
	if qe.bufSharedScalarGate, err = allocF32("w_shared_scalar_gate", qw.SharedScalarGate); err != nil {
		return nil, err
	}

	switch qw.Format {
	case QuantMiraiM:
		if qe.pPersistent, err = compile("persistent_moe_u4_megakernel"); err != nil {
			return nil, err
		}
		if qe.pBaseSharedGateUp, err = compile("baseline_u4_shared_gate_up"); err != nil {
			return nil, err
		}
		if qe.pBaseExpertGateUp, err = compile("baseline_u4_experts_gate_up"); err != nil {
			return nil, err
		}
		if qe.pBaseDownCombine, err = compile("baseline_u4_down_combine"); err != nil {
			return nil, err
		}
		qe.groupOrVecW = uint32(qw.U4SharedGate.GroupSize)
		if qw.U4SharedGate.Signs != nil {
			qe.qflags |= qflagHasXSigns
		}
		if qw.U4SharedDown.Signs != nil {
			qe.qflags |= qflagHasSharedDownSigns
		}
		if qw.U4ExpertDown.Signs != nil {
			qe.qflags |= qflagHasExpertDownSigns
		}

		uploadU4 := func(name string, m *U4Matrix) (metal.MTLBuffer, metal.MTLBuffer, metal.MTLBuffer, error) {
			b0, err := allocBytes(name+"_w", m.Weights, 4)
			if err != nil {
				return nil, nil, nil, err
			}
			b1, err := allocU16(name+"_s", m.Scales)
			if err != nil {
				return nil, nil, nil, err
			}
			b2, err := allocBytes(name+"_z", m.ZeroPoints, 4)
			if err != nil {
				return nil, nil, nil, err
			}
			return b0, b1, b2, nil
		}
		if qe.bufSG0, qe.bufSG1, qe.bufSG2, err = uploadU4("u4_sg", qw.U4SharedGate); err != nil {
			return nil, err
		}
		if qe.bufSU0, qe.bufSU1, qe.bufSU2, err = uploadU4("u4_su", qw.U4SharedUp); err != nil {
			return nil, err
		}
		if qe.bufSD0, qe.bufSD1, qe.bufSD2, err = uploadU4("u4_sd", qw.U4SharedDown); err != nil {
			return nil, err
		}
		if qe.bufEG0, qe.bufEG1, qe.bufEG2, err = uploadU4("u4_eg", qw.U4ExpertGate); err != nil {
			return nil, err
		}
		if qe.bufEU0, qe.bufEU1, qe.bufEU2, err = uploadU4("u4_eu", qw.U4ExpertUp); err != nil {
			return nil, err
		}
		if qe.bufED0, qe.bufED1, qe.bufED2, err = uploadU4("u4_ed", qw.U4ExpertDown); err != nil {
			return nil, err
		}
		if qe.bufSignsX, err = allocI32("signs_x", qw.U4SharedGate.Signs); err != nil {
			return nil, err
		}
		if qe.bufSignsSD, err = allocI32("signs_sd", qw.U4SharedDown.Signs); err != nil {
			return nil, err
		}
		if qe.bufSignsED, err = allocI32("signs_ed", qw.U4ExpertDown.Signs); err != nil {
			return nil, err
		}

	case QuantMiraiS:
		// The trellis row kernels consume 64 input columns per step.
		if cfg.HiddenDim%64 != 0 || cfg.MoEInterDim%64 != 0 || cfg.SharedInterDim%64 != 0 {
			return nil, fmt.Errorf("metalmoe: trellis input widths H=%d MI=%d SI=%d must be multiples of 64",
				cfg.HiddenDim, cfg.MoEInterDim, cfg.SharedInterDim)
		}
		if qe.pPersistent, err = compile("persistent_moe_trellis_megakernel"); err != nil {
			return nil, err
		}
		if qe.pBaseSharedGateUp, err = compile("baseline_trellis_shared_gate_up"); err != nil {
			return nil, err
		}
		if qe.pBaseExpertGateUp, err = compile("baseline_trellis_experts_gate_up"); err != nil {
			return nil, err
		}
		if qe.pBaseDownCombine, err = compile("baseline_trellis_down_combine"); err != nil {
			return nil, err
		}
		qe.groupOrVecW = uint32(qw.TrExpertGate.VectorWidth)
		qe.restartCols = uint32(qw.TrExpertGate.RestartColumns)
		qe.cbUp = qw.TrExpertGate.Codebook
		qe.cbDn = qw.TrExpertDown.Codebook
		if qw.TrSharedGate.Signs != nil {
			qe.qflags |= qflagHasXSigns
		}
		if qw.TrSharedDown.Signs != nil {
			qe.qflags |= qflagHasSharedDownSigns
		}
		if qw.TrExpertDown.Signs != nil {
			qe.qflags |= qflagHasExpertDownSigns
		}
		if qw.TrExpertGate == qw.TrExpertUp {
			qe.fusedUpGate = true
			qe.qflags |= qflagTrellisFusedUpGate
		}

		uploadTr := func(name string, b *TrellisExpertBank) (metal.MTLBuffer, metal.MTLBuffer, metal.MTLBuffer, error) {
			b0, err := allocBytes(name+"_codes", b.Codes, 16)
			if err != nil {
				return nil, nil, nil, err
			}
			b1, err := allocF32(name+"_scales", b.RowScales)
			if err != nil {
				return nil, nil, nil, err
			}
			b2, err := allocMeta(name+"_meta", b.Meta)
			if err != nil {
				return nil, nil, nil, err
			}
			return b0, b1, b2, nil
		}
		if qe.bufSG0, qe.bufSG1, qe.bufSG2, err = uploadTr("tr_sg", qw.TrSharedGate); err != nil {
			return nil, err
		}
		if qw.TrSharedUp == qw.TrSharedGate {
			qe.bufSU0, qe.bufSU1, qe.bufSU2 = qe.bufSG0, qe.bufSG1, qe.bufSG2
		} else if qe.bufSU0, qe.bufSU1, qe.bufSU2, err = uploadTr("tr_su", qw.TrSharedUp); err != nil {
			return nil, err
		}
		if qe.bufSD0, qe.bufSD1, qe.bufSD2, err = uploadTr("tr_sd", qw.TrSharedDown); err != nil {
			return nil, err
		}
		if qe.bufEG0, qe.bufEG1, qe.bufEG2, err = uploadTr("tr_eg", qw.TrExpertGate); err != nil {
			return nil, err
		}
		if qw.TrExpertUp == qw.TrExpertGate {
			qe.bufEU0, qe.bufEU1, qe.bufEU2 = qe.bufEG0, qe.bufEG1, qe.bufEG2
		} else if qe.bufEU0, qe.bufEU1, qe.bufEU2, err = uploadTr("tr_eu", qw.TrExpertUp); err != nil {
			return nil, err
		}
		if qe.bufED0, qe.bufED1, qe.bufED2, err = uploadTr("tr_ed", qw.TrExpertDown); err != nil {
			return nil, err
		}
		if qe.bufSignsX, err = allocI32("signs_x", qw.TrSharedGate.Signs); err != nil {
			return nil, err
		}
		if qe.bufSignsSD, err = allocI32("signs_sd", qw.TrSharedDown.Signs); err != nil {
			return nil, err
		}
		if qe.bufSignsED, err = allocI32("signs_ed", qw.TrExpertDown.Signs); err != nil {
			return nil, err
		}

	default:
		return nil, fmt.Errorf("metalmoe: unsupported QuantFormat %v", qw.Format)
	}

	if qe.bufInput, err = allocZero("q_input", uint(cfg.HiddenDim)*4); err != nil {
		return nil, err
	}
	scratchFloats := uint(336 + cfg.HiddenDim + cfg.SharedInterDim + cfg.TopK*cfg.MoEInterDim +
		16 + (cfg.TopK+1)*16 + (cfg.TopK+1)*cfg.HiddenDim)
	if qe.bufScratch, err = allocZero("q_scratch", scratchFloats*4); err != nil {
		return nil, err
	}
	if qe.bufOutput, err = allocZero("q_output", uint(cfg.HiddenDim)*4); err != nil {
		return nil, err
	}
	qe.barrierCapIter = 128
	if qe.bufBarriers, err = allocZero("q_barriers", uint(qe.barrierCapIter)*quantBarrierStrideBytes); err != nil {
		return nil, err
	}
	return qe, nil
}

// SetPersistentTGs overrides the persistent grid size P for tuning experiments.
func (qe *QuantEngine) SetPersistentTGs(p int) {
	if p > 0 {
		qe.persistentTGs = p
	}
}

// LastOutput returns a copy of the most recent GPU output buffer.
func (qe *QuantEngine) LastOutput() []float32 {
	out := make([]float32, qe.cfg.HiddenDim)
	copy(out, unsafe.Slice((*float32)(qe.bufOutput.Contents()), qe.cfg.HiddenDim))
	return out
}

// RunMultiLayerBatch executes sweeps sequential passes over engines[0..len-1]
// in a single Metal command buffer so multi-layer active weight footprints
// exceed the Apple9 SLC (DRAM-cold measurement).
func RunMultiLayerBatch(engines []*QuantEngine, x []float32, mode Mode, sweeps int) (time.Duration, error) {
	if len(engines) == 0 || sweeps <= 0 {
		return 0, fmt.Errorf("metalmoe: invalid multi-layer batch (n=%d, sweeps=%d)", len(engines), sweeps)
	}
	for _, qe := range engines {
		copy(unsafe.Slice((*float32)(qe.bufInput.Contents()), qe.cfg.HiddenDim), x)
		clear(unsafe.Slice((*float32)(qe.bufOutput.Contents()), qe.cfg.HiddenDim))
		if mode == ModePersistent {
			if sweeps > qe.barrierCapIter {
				nbytes := uint(sweeps) * quantBarrierStrideBytes
				buf := qe.device.NewBufferWithLengthOptions(nbytes, metal.MTLResourceStorageModeShared)
				if buf.GetID() == 0 {
					return 0, fmt.Errorf("metalmoe: grow barriers (%d bytes) failed", nbytes)
				}
				qe.bufBarriers = buf
				qe.barrierCapIter = sweeps
			}
			clear(unsafe.Slice((*byte)(qe.bufBarriers.Contents()), uint(sweeps)*quantBarrierStrideBytes))
		}
	}
	cb := engines[0].queue.CommandBuffer()
	if cb.GetID() == 0 {
		return 0, fmt.Errorf("metalmoe: failed to create multi-layer command buffer")
	}
	enc := cb.ComputeCommandEncoder()
	if enc.GetID() == 0 {
		return 0, fmt.Errorf("metalmoe: failed to create multi-layer compute encoder")
	}
	for s := range sweeps {
		for _, qe := range engines {
			switch mode {
			case ModePersistent:
				qe.encodePersistent(enc, s, MutateNone)
			case ModeBaseline:
				qe.encodeBaseline(enc, MutateNone)
			default:
				enc.EndEncoding()
				return 0, fmt.Errorf("metalmoe: unknown mode %v", mode)
			}
		}
	}
	enc.EndEncoding()
	cb.Commit()
	cb.WaitUntilCompleted()
	if cb.Status() == metal.MTLCommandBufferStatusError {
		return 0, fmt.Errorf("metalmoe: multi-layer command buffer failed (status=%d)", cb.Status())
	}
	gpuStart := float64(cb.GPUStartTime())
	gpuEnd := float64(cb.GPUEndTime())
	if gpuEnd > gpuStart && gpuStart > 0 {
		return time.Duration((gpuEnd - gpuStart) * float64(time.Second)), nil
	}
	return 0, nil
}

// Run executes one quantized MoE layer forward pass.
func (qe *QuantEngine) Run(x []float32, mode Mode) ([]float32, RunStats, error) {
	return qe.runInternal(x, mode, 1, MutateNone)
}

// RunWithMutation executes one quantized MoE layer forward pass with mutation flags.
func (qe *QuantEngine) RunWithMutation(x []float32, mode Mode, flags MutationFlags) ([]float32, RunStats, error) {
	return qe.runInternal(x, mode, 1, flags)
}

// RunBatch encodes iters consecutive executions into a single command buffer.
func (qe *QuantEngine) RunBatch(x []float32, mode Mode, iters int) ([]float32, RunStats, error) {
	if iters <= 0 {
		return nil, RunStats{}, fmt.Errorf("metalmoe: iterations (%d) must be > 0", iters)
	}
	return qe.runInternal(x, mode, iters, MutateNone)
}

func (qe *QuantEngine) packQuantParams(flags MutationFlags) [96]byte {
	var b [96]byte
	var norm uint32
	if qe.cfg.NormalizeTopK {
		norm = 1
	}
	putU32 := func(idx int, v uint32) {
		binary.LittleEndian.PutUint32(b[idx*4:(idx+1)*4], v)
	}
	putF32 := func(idx int, v float32) {
		binary.LittleEndian.PutUint32(b[idx*4:(idx+1)*4], math.Float32bits(v))
	}
	putU32(0, uint32(qe.cfg.HiddenDim))
	putU32(1, uint32(qe.cfg.NumExperts))
	putU32(2, uint32(qe.cfg.TopK))
	putU32(3, uint32(qe.cfg.MoEInterDim))
	putU32(4, uint32(qe.cfg.SharedInterDim))
	putU32(5, norm)
	putU32(6, uint32(qe.persistentTGs))
	putU32(7, qe.groupOrVecW)
	putU32(8, uint32(flags))
	putU32(9, qe.qflags)
	putU32(10, qe.restartCols)
	putF32(11, qe.cbUp.Scale)
	putF32(12, qe.cbUp.Offsets[0])
	putF32(13, qe.cbUp.Offsets[1])
	putF32(14, qe.cbUp.Offsets[2])
	putF32(15, qe.cbUp.Offsets[3])
	putF32(16, qe.cbDn.Scale)
	putF32(17, qe.cbDn.Offsets[0])
	putF32(18, qe.cbDn.Offsets[1])
	putF32(19, qe.cbDn.Offsets[2])
	putF32(20, qe.cbDn.Offsets[3])
	return b
}

func (qe *QuantEngine) packFP32RouterParams(flags MutationFlags) [40]byte {
	var b [40]byte
	var norm uint32
	if qe.cfg.NormalizeTopK {
		norm = 1
	}
	binary.LittleEndian.PutUint32(b[0:4], uint32(qe.cfg.HiddenDim))
	binary.LittleEndian.PutUint32(b[4:8], uint32(qe.cfg.NumExperts))
	binary.LittleEndian.PutUint32(b[8:12], uint32(qe.cfg.TopK))
	binary.LittleEndian.PutUint32(b[12:16], uint32(qe.cfg.MoEInterDim))
	binary.LittleEndian.PutUint32(b[16:20], uint32(qe.cfg.SharedInterDim))
	binary.LittleEndian.PutUint32(b[20:24], norm)
	binary.LittleEndian.PutUint32(b[24:28], uint32(qe.persistentTGs))
	binary.LittleEndian.PutUint32(b[32:36], uint32(flags))
	return b
}

func (qe *QuantEngine) runInternal(x []float32, mode Mode, iters int, flags MutationFlags) ([]float32, RunStats, error) {
	if len(x) != qe.cfg.HiddenDim {
		return nil, RunStats{}, fmt.Errorf("metalmoe: input length %d != HiddenDim %d", len(x), qe.cfg.HiddenDim)
	}
	copy(unsafe.Slice((*float32)(qe.bufInput.Contents()), qe.cfg.HiddenDim), x)
	outView := unsafe.Slice((*float32)(qe.bufOutput.Contents()), qe.cfg.HiddenDim)
	clear(outView)

	if mode == ModePersistent {
		if iters > qe.barrierCapIter {
			nbytes := uint(iters) * quantBarrierStrideBytes
			buf := qe.device.NewBufferWithLengthOptions(nbytes, metal.MTLResourceStorageModeShared)
			if buf.GetID() == 0 {
				return nil, RunStats{}, fmt.Errorf("metalmoe: grow quant barriers (%d bytes) failed", nbytes)
			}
			qe.bufBarriers = buf
			qe.barrierCapIter = iters
		}
		clear(unsafe.Slice((*byte)(qe.bufBarriers.Contents()), uint(iters)*quantBarrierStrideBytes))
	}

	cb := qe.queue.CommandBuffer()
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
			qe.encodePersistent(enc, iter, flags)
		case ModeBaseline:
			qe.encodeBaseline(enc, flags)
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
		return nil, RunStats{}, fmt.Errorf("metalmoe: quant command buffer failed (status=%d)", cb.Status())
	}

	var gpuDur time.Duration
	gpuStart := float64(cb.GPUStartTime())
	gpuEnd := float64(cb.GPUEndTime())
	if gpuEnd > gpuStart && gpuStart > 0 {
		gpuDur = time.Duration((gpuEnd - gpuStart) * float64(time.Second))
	}

	out := make([]float32, qe.cfg.HiddenDim)
	copy(out, outView)

	activeBytes := float64(qe.activeBytes)
	hostPerLayer := hostDur / time.Duration(iters)
	gpuPerLayer := gpuDur / time.Duration(iters)

	stats := RunStats{
		Mode:           mode,
		Iterations:     iters,
		HostDuration:   hostDur,
		GPUDuration:    gpuDur,
		HostPerLayer:   hostPerLayer,
		GPUPerLayer:    gpuPerLayer,
		DeviceName:     qe.device.Name(),
		AllocatedBytes: uint64(qe.device.CurrentAllocatedSize()),
		PersistentTGs:  qe.persistentTGs,
		ThreadsPerTG:   qe.threadsPerTG,
	}
	if hostPerLayer > 0 {
		stats.EffectiveGBsHost = activeBytes / hostPerLayer.Seconds() / 1e9
	}
	if gpuPerLayer > 0 {
		stats.EffectiveGBsGPU = activeBytes / gpuPerLayer.Seconds() / 1e9
	}
	return out, stats, nil
}

func (qe *QuantEngine) encodePersistent(enc metal.MTLComputeCommandEncoder, iter int, flags MutationFlags) {
	params := qe.packQuantParams(flags)
	enc.SetComputePipelineState(qe.pPersistent)
	enc.SetBytesLengthAtIndex(params[:], 0)
	enc.SetBufferWithOffsetAtIndex(qe.bufInput, 0, 1)
	enc.SetBufferWithOffsetAtIndex(qe.bufRouter, 0, 2)
	enc.SetBufferWithOffsetAtIndex(qe.bufSharedScalarGate, 0, 3)
	enc.SetBufferWithOffsetAtIndex(qe.bufSG0, 0, 4)
	enc.SetBufferWithOffsetAtIndex(qe.bufSG1, 0, 5)
	enc.SetBufferWithOffsetAtIndex(qe.bufSG2, 0, 6)
	enc.SetBufferWithOffsetAtIndex(qe.bufSU0, 0, 7)
	enc.SetBufferWithOffsetAtIndex(qe.bufSU1, 0, 8)
	enc.SetBufferWithOffsetAtIndex(qe.bufSU2, 0, 9)
	enc.SetBufferWithOffsetAtIndex(qe.bufSD0, 0, 10)
	enc.SetBufferWithOffsetAtIndex(qe.bufSD1, 0, 11)
	enc.SetBufferWithOffsetAtIndex(qe.bufSD2, 0, 12)
	enc.SetBufferWithOffsetAtIndex(qe.bufEG0, 0, 13)
	enc.SetBufferWithOffsetAtIndex(qe.bufEG1, 0, 14)
	enc.SetBufferWithOffsetAtIndex(qe.bufEG2, 0, 15)
	enc.SetBufferWithOffsetAtIndex(qe.bufEU0, 0, 16)
	enc.SetBufferWithOffsetAtIndex(qe.bufEU1, 0, 17)
	enc.SetBufferWithOffsetAtIndex(qe.bufEU2, 0, 18)
	enc.SetBufferWithOffsetAtIndex(qe.bufED0, 0, 19)
	enc.SetBufferWithOffsetAtIndex(qe.bufED1, 0, 20)
	enc.SetBufferWithOffsetAtIndex(qe.bufED2, 0, 21)
	enc.SetBufferWithOffsetAtIndex(qe.bufSignsX, 0, 22)
	enc.SetBufferWithOffsetAtIndex(qe.bufSignsSD, 0, 23)
	enc.SetBufferWithOffsetAtIndex(qe.bufSignsED, 0, 24)
	enc.SetBufferWithOffsetAtIndex(qe.bufScratch, 0, 25)
	enc.SetBufferWithOffsetAtIndex(qe.bufOutput, 0, 26)
	enc.SetBufferWithOffsetAtIndex(qe.bufBarriers, uint(iter)*quantBarrierStrideBytes, 27)
	enc.DispatchThreadgroupsThreadsPerThreadgroup(
		metal.MTLSize{Width: uint(qe.persistentTGs), Height: 1, Depth: 1},
		metal.MTLSize{Width: uint(qe.threadsPerTG), Height: 1, Depth: 1},
	)
}

func (qe *QuantEngine) encodeBaseline(enc metal.MTLComputeCommandEncoder, flags MutationFlags) {
	rparams := qe.packFP32RouterParams(flags)
	qparams := qe.packQuantParams(flags)
	simdsPerTG := uint(qe.threadsPerTG / 32)
	tg := metal.MTLSize{Width: uint(qe.threadsPerTG), Height: 1, Depth: 1}
	ceilDiv := func(n int) uint {
		return (uint(n) + simdsPerTG - 1) / simdsPerTG
	}

	offRouterLogits := uint(0)
	offTopKIdx := uint(256 * 4)
	offTopKW := uint(288 * 4)
	offScalarGate := uint(320 * 4)
	offXRot := uint(336 * 4)
	offSharedH := uint((336 + qe.cfg.HiddenDim) * 4)
	offExpertH := uint((336 + qe.cfg.HiddenDim + qe.cfg.SharedInterDim) * 4)

	// 1. Router logits
	enc.SetComputePipelineState(qe.pBaseRouterLogits)
	enc.SetBytesLengthAtIndex(rparams[:], 0)
	enc.SetBufferWithOffsetAtIndex(qe.bufInput, 0, 1)
	enc.SetBufferWithOffsetAtIndex(qe.bufRouter, 0, 2)
	enc.SetBufferWithOffsetAtIndex(qe.bufScratch, offRouterLogits, 3)
	enc.DispatchThreadgroupsThreadsPerThreadgroup(metal.MTLSize{Width: ceilDiv(qe.cfg.NumExperts), Height: 1, Depth: 1}, tg)

	// 2. Router softmax + top-k
	enc.SetComputePipelineState(qe.pBaseRouterTopK)
	enc.SetBytesLengthAtIndex(rparams[:], 0)
	enc.SetBufferWithOffsetAtIndex(qe.bufScratch, offRouterLogits, 1)
	enc.SetBufferWithOffsetAtIndex(qe.bufScratch, offTopKIdx, 2)
	enc.SetBufferWithOffsetAtIndex(qe.bufScratch, offTopKW, 3)
	enc.DispatchThreadgroupsThreadsPerThreadgroup(metal.MTLSize{Width: 1, Height: 1, Depth: 1}, metal.MTLSize{Width: 32, Height: 1, Depth: 1})

	// 3. Shared scalar gate
	enc.SetComputePipelineState(qe.pBaseScalarGate)
	enc.SetBytesLengthAtIndex(rparams[:], 0)
	enc.SetBufferWithOffsetAtIndex(qe.bufInput, 0, 1)
	enc.SetBufferWithOffsetAtIndex(qe.bufSharedScalarGate, 0, 2)
	enc.SetBufferWithOffsetAtIndex(qe.bufScratch, offScalarGate, 3)
	enc.DispatchThreadgroupsThreadsPerThreadgroup(metal.MTLSize{Width: 1, Height: 1, Depth: 1}, metal.MTLSize{Width: 32, Height: 1, Depth: 1})

	// 4. Rotate x -> x_rot
	enc.SetComputePipelineState(qe.pBaseRotateX)
	enc.SetBytesLengthAtIndex(qparams[:], 0)
	enc.SetBufferWithOffsetAtIndex(qe.bufInput, 0, 1)
	enc.SetBufferWithOffsetAtIndex(qe.bufSignsX, 0, 2)
	enc.SetBufferWithOffsetAtIndex(qe.bufScratch, offXRot, 3)
	enc.DispatchThreadgroupsThreadsPerThreadgroup(metal.MTLSize{Width: 1, Height: 1, Depth: 1}, tg)

	// 5. Shared gate+up
	enc.SetComputePipelineState(qe.pBaseSharedGateUp)
	enc.SetBytesLengthAtIndex(qparams[:], 0)
	enc.SetBufferWithOffsetAtIndex(qe.bufScratch, offXRot, 1)
	enc.SetBufferWithOffsetAtIndex(qe.bufSG0, 0, 2)
	enc.SetBufferWithOffsetAtIndex(qe.bufSG1, 0, 3)
	enc.SetBufferWithOffsetAtIndex(qe.bufSG2, 0, 4)
	enc.SetBufferWithOffsetAtIndex(qe.bufSU0, 0, 5)
	enc.SetBufferWithOffsetAtIndex(qe.bufSU1, 0, 6)
	enc.SetBufferWithOffsetAtIndex(qe.bufSU2, 0, 7)
	enc.SetBufferWithOffsetAtIndex(qe.bufScratch, offSharedH, 8)
	sharedWork := qe.cfg.SharedInterDim
	if qe.format == QuantMiraiM {
		sharedWork /= 2
	}
	enc.DispatchThreadgroupsThreadsPerThreadgroup(metal.MTLSize{Width: ceilDiv(sharedWork), Height: 1, Depth: 1}, tg)

	// 6. Routed experts gate+up
	enc.SetComputePipelineState(qe.pBaseExpertGateUp)
	enc.SetBytesLengthAtIndex(qparams[:], 0)
	enc.SetBufferWithOffsetAtIndex(qe.bufScratch, offXRot, 1)
	enc.SetBufferWithOffsetAtIndex(qe.bufScratch, offTopKIdx, 2)
	enc.SetBufferWithOffsetAtIndex(qe.bufEG0, 0, 3)
	enc.SetBufferWithOffsetAtIndex(qe.bufEG1, 0, 4)
	enc.SetBufferWithOffsetAtIndex(qe.bufEG2, 0, 5)
	enc.SetBufferWithOffsetAtIndex(qe.bufEU0, 0, 6)
	enc.SetBufferWithOffsetAtIndex(qe.bufEU1, 0, 7)
	enc.SetBufferWithOffsetAtIndex(qe.bufEU2, 0, 8)
	enc.SetBufferWithOffsetAtIndex(qe.bufScratch, offExpertH, 9)
	expertWork := qe.cfg.TopK * qe.cfg.MoEInterDim
	if qe.format == QuantMiraiM {
		expertWork /= 2
	}
	enc.DispatchThreadgroupsThreadsPerThreadgroup(metal.MTLSize{Width: ceilDiv(expertWork), Height: 1, Depth: 1}, tg)

	// 7. Rotate shared_h and expert_h[0..K-1] in-place
	enc.SetComputePipelineState(qe.pBaseRotateH)
	enc.SetBytesLengthAtIndex(qparams[:], 0)
	enc.SetBufferWithOffsetAtIndex(qe.bufScratch, offSharedH, 1)
	enc.SetBufferWithOffsetAtIndex(qe.bufScratch, offExpertH, 2)
	enc.SetBufferWithOffsetAtIndex(qe.bufSignsSD, 0, 3)
	enc.SetBufferWithOffsetAtIndex(qe.bufSignsED, 0, 4)
	enc.DispatchThreadgroupsThreadsPerThreadgroup(metal.MTLSize{Width: uint(qe.cfg.TopK + 1), Height: 1, Depth: 1}, metal.MTLSize{Width: 32, Height: 1, Depth: 1})

	// 8. Fused down projection + weighted sum + shared combine
	enc.SetComputePipelineState(qe.pBaseDownCombine)
	enc.SetBytesLengthAtIndex(qparams[:], 0)
	enc.SetBufferWithOffsetAtIndex(qe.bufScratch, offSharedH, 1)
	enc.SetBufferWithOffsetAtIndex(qe.bufScratch, offExpertH, 2)
	enc.SetBufferWithOffsetAtIndex(qe.bufScratch, offTopKIdx, 3)
	enc.SetBufferWithOffsetAtIndex(qe.bufScratch, offTopKW, 4)
	enc.SetBufferWithOffsetAtIndex(qe.bufScratch, offScalarGate, 5)
	enc.SetBufferWithOffsetAtIndex(qe.bufSD0, 0, 6)
	enc.SetBufferWithOffsetAtIndex(qe.bufSD1, 0, 7)
	enc.SetBufferWithOffsetAtIndex(qe.bufSD2, 0, 8)
	enc.SetBufferWithOffsetAtIndex(qe.bufED0, 0, 9)
	enc.SetBufferWithOffsetAtIndex(qe.bufED1, 0, 10)
	enc.SetBufferWithOffsetAtIndex(qe.bufED2, 0, 11)
	enc.SetBufferWithOffsetAtIndex(qe.bufOutput, 0, 12)
	downWork := qe.cfg.HiddenDim
	if qe.format == QuantMiraiM {
		downWork /= 2
	}
	enc.DispatchThreadgroupsThreadsPerThreadgroup(metal.MTLSize{Width: ceilDiv(downWork), Height: 1, Depth: 1}, tg)
}
