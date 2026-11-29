//go:build darwin

package main

import (
	"errors"
	"fmt"
	"math"
	"runtime"
	"sort"
	"time"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/metal"
	mps "github.com/tmc/apple/metalperformanceshaders"
	mpsg "github.com/tmc/apple/metalperformanceshadersgraph"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var errSinksRequiresMacOS27 = errors.New("attention sinks require MPSGraphSDPADescriptor (macOS 27+)")

// hasSDPADescriptor reports whether the macOS 27+ MPSGraphSDPADescriptor API
// is present in the host MetalPerformanceShadersGraph runtime.
func hasSDPADescriptor() bool {
	return objc.GetClass("MPSGraphSDPADescriptor") != 0
}

// metalContext holds shared Metal and MPSGraph compilation/execution state.
type metalContext struct {
	device      metal.MTLDeviceObject
	queue       metal.MTLCommandQueue
	gdev        mpsg.MPSGraphDevice
	compileDesc mpsg.MPSGraphCompilationDescriptor
	execDesc    mpsg.MPSGraphExecutableExecutionDescriptor
}

func newMetalContext() (*metalContext, error) {
	device := metal.MTLCreateSystemDefaultDevice()
	if device.GetID() == 0 {
		return nil, fmt.Errorf("no Metal device available")
	}
	queue := device.NewCommandQueue()
	if queue.GetID() == 0 {
		return nil, fmt.Errorf("create Metal command queue failed")
	}
	gdev := mpsg.NewGraphDeviceWithMTLDevice(device)
	if gdev.GetID() == 0 {
		return nil, fmt.Errorf("create MPSGraphDevice failed")
	}
	compileDesc := mpsg.NewMPSGraphCompilationDescriptor()
	if compileDesc.GetID() == 0 {
		return nil, fmt.Errorf("create MPSGraphCompilationDescriptor failed")
	}
	compileDesc.SetOptimizationLevel(mpsg.MPSGraphOptimizationLevel1)
	compileDesc.SetWaitForCompilationCompletion(true)

	execDesc := mpsg.NewMPSGraphExecutableExecutionDescriptor()
	if execDesc.GetID() == 0 {
		return nil, fmt.Errorf("create MPSGraphExecutableExecutionDescriptor failed")
	}
	execDesc.SetWaitUntilCompleted(true)

	return &metalContext{
		device:      device,
		queue:       queue,
		gdev:        gdev,
		compileDesc: compileDesc,
		execDesc:    execDesc,
	}, nil
}

func (c *metalContext) deviceName() string {
	return c.device.Name()
}

// shapeNSArray constructs an NSArray of NSNumber for MPSGraph tensor shapes.
func shapeNSArray(dims ...int) foundation.NSArray {
	nums := make([]foundation.NSNumber, len(dims))
	for i, d := range dims {
		nums[i] = foundation.NewNumberWithInteger(d)
	}
	return foundation.NSArrayFromID(objectivec.IObjectSliceToNSArray(nums))
}

func newSharedBufferBytes(device metal.MTLDeviceObject, data []byte) (metal.MTLBuffer, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("cannot allocate empty Metal buffer")
	}
	buf := device.NewBufferWithBytesLengthOptions(unsafe.Pointer(&data[0]), uint(len(data)), metal.MTLResourceStorageModeShared)
	runtime.KeepAlive(data)
	if buf.GetID() == 0 {
		return nil, fmt.Errorf("allocate Metal buffer (%d bytes) failed", len(data))
	}
	return buf, nil
}

func newSharedBufferU16(device metal.MTLDeviceObject, vals []uint16) (metal.MTLBuffer, error) {
	if len(vals) == 0 {
		return nil, fmt.Errorf("cannot allocate empty uint16 Metal buffer")
	}
	buf := device.NewBufferWithBytesLengthOptions(unsafe.Pointer(&vals[0]), uint(len(vals)*2), metal.MTLResourceStorageModeShared)
	runtime.KeepAlive(vals)
	if buf.GetID() == 0 {
		return nil, fmt.Errorf("allocate Metal buffer (%d uint16s) failed", len(vals))
	}
	return buf, nil
}

func newEmptySharedBuffer(device metal.MTLDeviceObject, byteLen int) (metal.MTLBuffer, error) {
	buf := device.NewBufferWithLengthOptions(uint(byteLen), metal.MTLResourceStorageModeShared)
	if buf.GetID() == 0 {
		return nil, fmt.Errorf("allocate output Metal buffer (%d bytes) failed", byteLen)
	}
	return buf, nil
}

func readU16Buffer(buf metal.MTLBuffer, n int) []uint16 {
	out := make([]uint16, n)
	copy(out, unsafe.Slice((*uint16)(buf.Contents()), n))
	return out
}

// orderedInputs arranges tensorData to match exec.FeedTensors() order.
func orderedInputs(exec mpsg.MPSGraphExecutable, byID map[objc.ID]mpsg.MPSGraphTensorData) ([]mpsg.MPSGraphTensorData, error) {
	feeds := exec.FeedTensors()
	if len(feeds) != len(byID) {
		return nil, fmt.Errorf("executable expects %d feeds, have %d", len(feeds), len(byID))
	}
	ordered := make([]mpsg.MPSGraphTensorData, len(feeds))
	for i, ft := range feeds {
		td, ok := byID[ft.GetID()]
		if !ok {
			return nil, fmt.Errorf("feed tensor %d (id=%v) not found in input map", i, ft.GetID())
		}
		ordered[i] = td
	}
	return ordered, nil
}

// timingResult holds steady-state timing statistics.
type timingResult struct {
	medianMs float64
	minMs    float64
	meanMs   float64
	tflops   float64
}

func benchmarkExecutable(ctx *metalContext, exec mpsg.MPSGraphExecutable, inputs, results []mpsg.MPSGraphTensorData, warmup, iters int, flops float64) (timingResult, error) {
	for range warmup {
		got := exec.RunWithMTLCommandQueueInputsArrayResultsArrayExecutionDescriptor(ctx.queue, inputs, results, ctx.execDesc)
		if len(got) != len(results) {
			return timingResult{}, fmt.Errorf("warmup run returned %d results, want %d", len(got), len(results))
		}
	}
	samples := make([]float64, iters)
	var sum float64
	for i := range iters {
		t0 := time.Now()
		got := exec.RunWithMTLCommandQueueInputsArrayResultsArrayExecutionDescriptor(ctx.queue, inputs, results, ctx.execDesc)
		dt := float64(time.Since(t0).Nanoseconds()) / 1e6
		if len(got) != len(results) {
			return timingResult{}, fmt.Errorf("timed run %d returned %d results, want %d", i, len(got), len(results))
		}
		samples[i] = dt
		sum += dt
	}
	sort.Float64s(samples)
	med := samples[len(samples)/2]
	if len(samples)%2 == 0 && len(samples) > 1 {
		med = 0.5 * (samples[len(samples)/2-1] + samples[len(samples)/2])
	}
	tflops := 0.0
	if med > 0 {
		tflops = flops / (med * 1e-3) / 1e12
	}
	return timingResult{
		medianMs: med,
		minMs:    samples[0],
		meanMs:   sum / float64(len(samples)),
		tflops:   tflops,
	}, nil
}

// sdpaConfig configures a compiled SDPA executable.
type sdpaConfig struct {
	batch    int
	heads    int
	seqLen   int
	headDim  int
	dtype    floatDType
	causal   bool
	useSinks bool
}

// compiledSDPA wraps a compiled MPSGraphExecutable for ScaledDotProductAttention
// together with its pre-allocated Metal buffers.
type compiledSDPA struct {
	cfg      sdpaConfig
	exec     mpsg.MPSGraphExecutable
	inputs   []mpsg.MPSGraphTensorData
	results  []mpsg.MPSGraphTensorData
	outBuf   metal.MTLBuffer
	outElems int
	// Keep buffers alive for the lifetime of MPSGraphTensorData.
	keepBuffers []metal.MTLBuffer
}

func compileSDPA(ctx *metalContext, cfg sdpaConfig, qVals, kVals, vVals, sinksVals []uint16) (*compiledSDPA, error) {
	if cfg.useSinks && !hasSDPADescriptor() {
		return nil, errSinksRequiresMacOS27
	}

	graph := mpsg.NewMPSGraph()
	if graph.GetID() == 0 {
		return nil, fmt.Errorf("create MPSGraph failed")
	}

	dt := cfg.dtype.mpsDataType()
	qkvShape := shapeNSArray(cfg.batch, cfg.heads, cfg.seqLen, cfg.headDim)
	qT := graph.PlaceholderWithShapeDataTypeName(qkvShape, dt, "q")
	kT := graph.PlaceholderWithShapeDataTypeName(qkvShape, dt, "k")
	vT := graph.PlaceholderWithShapeDataTypeName(qkvShape, dt, "v")

	scale := float32(1.0 / math.Sqrt(float64(cfg.headDim)))

	qkvType := mpsg.NewGraphShapedTypeWithShapeDataType(qkvShape, dt)
	feedObjs := []objectivec.IObject{qkvType, qkvType, qkvType}
	feedKeys := []objectivec.IObject{
		mpsg.MPSGraphTensorFromID(qT.GetID()),
		mpsg.MPSGraphTensorFromID(kT.GetID()),
		mpsg.MPSGraphTensorFromID(vT.GetID()),
	}

	var sinksT mpsg.IMPSGraphTensor
	var sinksShape foundation.NSArray
	var outT mpsg.IMPSGraphTensor

	if hasSDPADescriptor() {
		cls := objc.GetClass("MPSGraphSDPADescriptor")
		descID := objc.Send[objc.ID](objc.ID(cls), objc.Sel("descriptorWithScale:"), scale)
		if descID == 0 {
			return nil, fmt.Errorf("create MPSGraphSDPADescriptor failed")
		}
		objc.Send[struct{}](descID, objc.Sel("setIsCausal:"), cfg.causal)
		if cfg.useSinks {
			sinksShape = shapeNSArray(cfg.heads)
			sinksT = graph.PlaceholderWithShapeDataTypeName(sinksShape, dt, "sinks")
			objc.Send[struct{}](descID, objc.Sel("setSinksTensor:"), sinksT.GetID())
			sinksType := mpsg.NewGraphShapedTypeWithShapeDataType(sinksShape, dt)
			feedObjs = append(feedObjs, sinksType)
			feedKeys = append(feedKeys, mpsg.MPSGraphTensorFromID(sinksT.GetID()))
		}
		outID := objc.Send[objc.ID](
			graph.GetID(),
			objc.Sel("scaledDotProductAttentionWithQueryTensor:keyTensor:valueTensor:descriptor:name:"),
			qT.GetID(), kT.GetID(), vT.GetID(), descID, objc.String("sdpa"),
		)
		outT = mpsg.MPSGraphTensorFromID(outID)
	} else if cfg.causal {
		maskT := causalMaskConstant(graph, cfg.seqLen, cfg.dtype)
		outT = graph.ScaledDotProductAttentionWithQueryTensorKeyTensorValueTensorMaskTensorScaleName(qT, kT, vT, maskT, scale, "sdpa_causal")
	} else {
		outT = graph.ScaledDotProductAttentionWithQueryTensorKeyTensorValueTensorScaleName(qT, kT, vT, scale, "sdpa")
	}
	if outT.GetID() == 0 {
		return nil, fmt.Errorf("build SDPA op failed")
	}

	compileFeeds := foundation.NewDictionaryWithObjectsForKeys(feedObjs, feedKeys)
	if compileFeeds.GetID() == 0 {
		return nil, fmt.Errorf("create SDPA compile feeds failed")
	}
	execIface := graph.CompileWithDeviceFeedsTargetTensorsTargetOperationsCompilationDescriptor(
		ctx.gdev,
		compileFeeds,
		[]mpsg.MPSGraphTensor{mpsg.MPSGraphTensorFromID(outT.GetID())},
		nil,
		ctx.compileDesc,
	)
	if execIface.GetID() == 0 {
		return nil, fmt.Errorf("compile SDPA graph failed")
	}
	exec := mpsg.MPSGraphExecutableFromID(execIface.GetID())

	qBuf, err := newSharedBufferU16(ctx.device, qVals)
	if err != nil {
		return nil, err
	}
	kBuf, err := newSharedBufferU16(ctx.device, kVals)
	if err != nil {
		return nil, err
	}
	vBuf, err := newSharedBufferU16(ctx.device, vVals)
	if err != nil {
		return nil, err
	}
	keep := []metal.MTLBuffer{qBuf, kBuf, vBuf}

	byID := map[objc.ID]mpsg.MPSGraphTensorData{
		qT.GetID(): mpsg.NewGraphTensorDataWithMTLBufferShapeDataType(qBuf, qkvShape, dt),
		kT.GetID(): mpsg.NewGraphTensorDataWithMTLBufferShapeDataType(kBuf, qkvShape, dt),
		vT.GetID(): mpsg.NewGraphTensorDataWithMTLBufferShapeDataType(vBuf, qkvShape, dt),
	}
	if cfg.useSinks {
		sBuf, err := newSharedBufferU16(ctx.device, sinksVals)
		if err != nil {
			return nil, err
		}
		keep = append(keep, sBuf)
		byID[sinksT.GetID()] = mpsg.NewGraphTensorDataWithMTLBufferShapeDataType(sBuf, sinksShape, dt)
	}

	inputs, err := orderedInputs(exec, byID)
	if err != nil {
		return nil, err
	}

	outElems := cfg.batch * cfg.heads * cfg.seqLen * cfg.headDim
	outBuf, err := newEmptySharedBuffer(ctx.device, outElems*2)
	if err != nil {
		return nil, err
	}
	outTD := mpsg.NewGraphTensorDataWithMTLBufferShapeDataType(outBuf, qkvShape, dt)

	return &compiledSDPA{
		cfg:         cfg,
		exec:        exec,
		inputs:      inputs,
		results:     []mpsg.MPSGraphTensorData{outTD},
		outBuf:      outBuf,
		outElems:    outElems,
		keepBuffers: keep,
	}, nil
}

// causalMaskConstant builds a [1, 1, seqLen, seqLen] additive causal mask
// containing 0 on and below the diagonal and -Inf strictly above it.
func causalMaskConstant(graph mpsg.MPSGraph, seqLen int, dtype floatDType) mpsg.IMPSGraphTensor {
	negInf := float32(math.Inf(-1))
	vals := make([]float32, seqLen*seqLen)
	for i := range seqLen {
		row := vals[i*seqLen : (i+1)*seqLen]
		for j := i + 1; j < seqLen; j++ {
			row[j] = negInf
		}
	}
	enc := dtype.encode(vals)
	raw := unsafe.Slice((*byte)(unsafe.Pointer(&enc[0])), len(enc)*2)
	data := foundation.NewDataFromBytes(raw)
	runtime.KeepAlive(enc)
	return graph.ConstantWithDataShapeDataType(data, shapeNSArray(1, 1, seqLen, seqLen), dtype.mpsDataType())
}

func (s *compiledSDPA) run(ctx *metalContext) ([]uint16, error) {
	got := s.exec.RunWithMTLCommandQueueInputsArrayResultsArrayExecutionDescriptor(ctx.queue, s.inputs, s.results, ctx.execDesc)
	if len(got) != 1 {
		return nil, fmt.Errorf("SDPA executable returned %d tensors, want 1", len(got))
	}
	return readU16Buffer(s.outBuf, s.outElems), nil
}

func (s *compiledSDPA) flops() float64 {
	// Standard SDPA is 4*B*H*S^2*D (2 for QK^T, 2 for PV).
	// Causal masking computes the lower triangle (~half the pairs).
	f := 4.0 * float64(s.cfg.batch) * float64(s.cfg.heads) * float64(s.cfg.seqLen) * float64(s.cfg.seqLen) * float64(s.cfg.headDim)
	if s.cfg.causal {
		f *= 0.5
	}
	return f
}

// quantBits selects int4 or int8 weight quantization.
type quantBits int

const (
	quantInt4 quantBits = 4
	quantInt8 quantBits = 8
)

func (q quantBits) String() string {
	return fmt.Sprintf("int%d", int(q))
}

func (q quantBits) mpsDataType() uint32 {
	if q == quantInt4 {
		return uint32(mps.MPSDataTypeInt4)
	}
	return uint32(mps.MPSDataTypeInt8)
}

// dequantMatmulConfig configures a compiled dequantize + matmul executable.
type dequantMatmulConfig struct {
	m      int
	k      int
	n      int
	axis   int // 0 (per-row of W) or 1 (per-column of W)
	qbits  quantBits
	dtype  floatDType
}

// compiledDequantMatmul wraps a compiled MPSGraphExecutable that dequantizes
// an int4 or int8 weight matrix W[k, n] via DequantizeTensorScaleTensorZeroPointTensorDataTypeAxisName
// and multiplies A[m, k] * W_deq[k, n].
type compiledDequantMatmul struct {
	cfg         dequantMatmulConfig
	exec        mpsg.MPSGraphExecutable
	inputs      []mpsg.MPSGraphTensorData
	results     []mpsg.MPSGraphTensorData
	outBuf      metal.MTLBuffer
	outElems    int
	keepBuffers []metal.MTLBuffer
}

func compileDequantMatmul(ctx *metalContext, cfg dequantMatmulConfig, aVals []uint16, wBytes []byte, scaleBytes []byte, zpBytes []byte) (*compiledDequantMatmul, error) {
	graph := mpsg.NewMPSGraph()
	if graph.GetID() == 0 {
		return nil, fmt.Errorf("create MPSGraph failed")
	}

	fdt := cfg.dtype.mpsDataType()
	qdt := cfg.qbits.mpsDataType()
	// MPSNDArrayQuantizedMatrixMultiplication requires float16 or float32 scales
	// for fused int4 dequant+matmul (bfloat16 scale triggers an MPS assertion),
	// and on macOS 27 float16 scales with bfloat16 output produce wrong results.
	// Using float32 scales avoids both issues.
	scaleDT := fdt
	if cfg.qbits == quantInt4 && cfg.dtype == dtypeBF16 {
		scaleDT = uint32(mps.MPSDataTypeFloat32)
	}

	aShape := shapeNSArray(cfg.m, cfg.k)
	wShape := shapeNSArray(cfg.k, cfg.n)
	var paramShape foundation.NSArray
	if cfg.qbits == quantInt4 {
		// Group-aware dequantizeTensor:scaleTensor:zeroPointTensor:dataType:name:
		// supports int4/uint4 and expects rank-matched broadcastable shapes.
		if cfg.axis == 0 {
			paramShape = shapeNSArray(cfg.k, 1)
		} else {
			paramShape = shapeNSArray(1, cfg.n)
		}
	} else {
		// Per-axis dequantizeTensor:scaleTensor:zeroPointTensor:dataType:axis:name:
		// expects a 1D tensor of length tensor.shape[axis] for int8/uint8.
		axisLen := cfg.n
		if cfg.axis == 0 {
			axisLen = cfg.k
		}
		paramShape = shapeNSArray(axisLen)
	}
	outShape := shapeNSArray(cfg.m, cfg.n)

	aT := graph.PlaceholderWithShapeDataTypeName(aShape, fdt, "a")
	wT := graph.PlaceholderWithShapeDataTypeName(wShape, qdt, "w_quant")
	scaleT := graph.PlaceholderWithShapeDataTypeName(paramShape, scaleDT, "scale")
	zpT := graph.PlaceholderWithShapeDataTypeName(paramShape, qdt, "zero_point")

	var wDeq mpsg.IMPSGraphTensor
	if cfg.qbits == quantInt4 {
		if cfg.dtype == dtypeBF16 {
			// On macOS 27.2.1, fused int4 dequant->bf16->matmul silently writes zeros.
			// Dequantizing to float32 and casting to bf16 avoids the broken fusion.
			wDeq = graph.DequantizeTensorScaleTensorZeroPointTensorDataTypeName(wT, scaleT, zpT, uint32(mps.MPSDataTypeFloat32), "dequant_w_i4")
			wDeq = graph.CastTensorToTypeName(wDeq, fdt, "cast_w_bf16")
		} else {
			wDeq = graph.DequantizeTensorScaleTensorZeroPointTensorDataTypeName(wT, scaleT, zpT, fdt, "dequant_w_i4")
		}
	} else {
		wDeq = graph.DequantizeTensorScaleTensorZeroPointTensorDataTypeAxisName(wT, scaleT, zpT, fdt, cfg.axis, "dequant_w_i8")
	}
	if wDeq.GetID() == 0 {
		return nil, fmt.Errorf("build DequantizeTensor op failed")
	}
	outT := graph.MatrixMultiplicationWithPrimaryTensorSecondaryTensorName(aT, wDeq, "matmul")
	if outT.GetID() == 0 {
		return nil, fmt.Errorf("build MatrixMultiplication op failed")
	}

	aType := mpsg.NewGraphShapedTypeWithShapeDataType(aShape, fdt)
	wType := mpsg.NewGraphShapedTypeWithShapeDataType(wShape, qdt)
	scaleType := mpsg.NewGraphShapedTypeWithShapeDataType(paramShape, scaleDT)
	zpType := mpsg.NewGraphShapedTypeWithShapeDataType(paramShape, qdt)

	compileFeeds := foundation.NewDictionaryWithObjectsForKeys(
		[]objectivec.IObject{aType, wType, scaleType, zpType},
		[]objectivec.IObject{
			mpsg.MPSGraphTensorFromID(aT.GetID()),
			mpsg.MPSGraphTensorFromID(wT.GetID()),
			mpsg.MPSGraphTensorFromID(scaleT.GetID()),
			mpsg.MPSGraphTensorFromID(zpT.GetID()),
		},
	)
	execIface := graph.CompileWithDeviceFeedsTargetTensorsTargetOperationsCompilationDescriptor(
		ctx.gdev,
		compileFeeds,
		[]mpsg.MPSGraphTensor{mpsg.MPSGraphTensorFromID(outT.GetID())},
		nil,
		ctx.compileDesc,
	)
	if execIface.GetID() == 0 {
		return nil, fmt.Errorf("compile dequant+matmul graph failed")
	}
	exec := mpsg.MPSGraphExecutableFromID(execIface.GetID())

	aBuf, err := newSharedBufferU16(ctx.device, aVals)
	if err != nil {
		return nil, err
	}
	wBuf, err := newSharedBufferBytes(ctx.device, wBytes)
	if err != nil {
		return nil, err
	}
	scaleBuf, err := newSharedBufferBytes(ctx.device, scaleBytes)
	if err != nil {
		return nil, err
	}
	zpBuf, err := newSharedBufferBytes(ctx.device, zpBytes)
	if err != nil {
		return nil, err
	}

	byID := map[objc.ID]mpsg.MPSGraphTensorData{
		aT.GetID():     mpsg.NewGraphTensorDataWithMTLBufferShapeDataType(aBuf, aShape, fdt),
		wT.GetID():     mpsg.NewGraphTensorDataWithMTLBufferShapeDataType(wBuf, wShape, qdt),
		scaleT.GetID(): mpsg.NewGraphTensorDataWithMTLBufferShapeDataType(scaleBuf, paramShape, scaleDT),
		zpT.GetID():    mpsg.NewGraphTensorDataWithMTLBufferShapeDataType(zpBuf, paramShape, qdt),
	}
	inputs, err := orderedInputs(exec, byID)
	if err != nil {
		return nil, err
	}

	outElems := cfg.m * cfg.n
	outBuf, err := newEmptySharedBuffer(ctx.device, outElems*2)
	if err != nil {
		return nil, err
	}
	outTD := mpsg.NewGraphTensorDataWithMTLBufferShapeDataType(outBuf, outShape, fdt)

	return &compiledDequantMatmul{
		cfg:         cfg,
		exec:        exec,
		inputs:      inputs,
		results:     []mpsg.MPSGraphTensorData{outTD},
		outBuf:      outBuf,
		outElems:    outElems,
		keepBuffers: []metal.MTLBuffer{aBuf, wBuf, scaleBuf, zpBuf},
	}, nil
}

func (d *compiledDequantMatmul) run(ctx *metalContext) ([]uint16, error) {
	got := d.exec.RunWithMTLCommandQueueInputsArrayResultsArrayExecutionDescriptor(ctx.queue, d.inputs, d.results, ctx.execDesc)
	if len(got) != 1 {
		return nil, fmt.Errorf("dequant+matmul executable returned %d tensors, want 1", len(got))
	}
	return readU16Buffer(d.outBuf, d.outElems), nil
}

func (d *compiledDequantMatmul) flops() float64 {
	return 2.0 * float64(d.cfg.m) * float64(d.cfg.k) * float64(d.cfg.n)
}
