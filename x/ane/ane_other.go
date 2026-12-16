//go:build !darwin

package ane

import (
	"fmt"
	"math"
	"time"
	"unsafe"
)

// Client manages a connection to the ANE hardware.
type Client struct{}

// Probe returns device information about the ANE.
// On non-Darwin platforms, it always reports no ANE.
func Probe() (DeviceInfo, error) { return DeviceInfo{}, ErrNoANE }

// Open creates a new Client for ANE inference.
// On non-Darwin platforms, it always returns ErrNoANE.
func Open() (*Client, error) { return nil, ErrNoANE }

// Close releases the client resources.
func (c *Client) Close() error { return nil }

// Info returns the device information for this client.
func (c *Client) Info() DeviceInfo { return DeviceInfo{} }

// CompileCount returns the number of compilations performed.
func (c *Client) CompileCount() int64 { return 0 }

// Compile compiles a model and returns a ready-to-evaluate Model.
func (c *Client) Compile(opts CompileOptions) (*Model, error) { return nil, ErrNoANE }

// CompileWithStats compiles a model and returns a Model along with compilation timing.
func (c *Client) CompileWithStats(opts CompileOptions) (*Model, CompileStats, error) {
	return nil, CompileStats{}, ErrNoANE
}

// BeginRealTimeTask begins a real-time ANE evaluation task.
func (c *Client) BeginRealTimeTask() (*RealTimeTask, error) { return nil, ErrNoANE }

// RealTimeTask represents an active real-time ANE task.
type RealTimeTask struct{}

func (rt *RealTimeTask) Eval(_ *Model) error { return ErrNoANE }
func (rt *RealTimeTask) End() error          { return nil }

// TensorLayout describes the compiled model's memory layout for a single tensor.
type TensorLayout struct {
	Channels    int
	Width       int
	Height      int
	ElemSize    int
	RowStride   int
	PlaneStride int
}

func (l TensorLayout) AllocSize() int       { return l.Channels * l.PlaneStride }
func (l TensorLayout) LogicalBytes() int    { return l.Channels * l.Width * l.Height * l.ElemSize }
func (l TensorLayout) LogicalElements() int { return l.Channels * l.Width * l.Height }

// RowStrideFor computes the minimum 64-byte-aligned row stride.
func RowStrideFor(width, elemSize int) int {
	raw := width * elemSize
	const align = 64
	return (raw + align - 1) &^ (align - 1)
}

// Model represents a compiled and loaded model ready for evaluation.
type Model struct{}

func (m *Model) InputSurface(i int) uintptr      { return 0 }
func (m *Model) OutputSurface(i int) uintptr     { return 0 }
func (m *Model) InputSurfaces() []uintptr        { return nil }
func (m *Model) OutputSurfaces() []uintptr       { return nil }
func (m *Model) InputAllocSize(i int) int        { return 0 }
func (m *Model) OutputAllocSize(i int) int       { return 0 }
func (m *Model) NumInputs() int                  { return 0 }
func (m *Model) NumOutputs() int                 { return 0 }
func (m *Model) InputChannels(i int) int         { return 0 }
func (m *Model) OutputChannels(i int) int        { return 0 }
func (m *Model) Spatial(i int) int               { return 0 }
func (m *Model) InputLayout(i int) TensorLayout  { return TensorLayout{} }
func (m *Model) OutputLayout(i int) TensorLayout { return TensorLayout{} }
func (m *Model) InputName(i int) string          { return "" }
func (m *Model) OutputName(i int) string         { return "" }
func (m *Model) InputSymbol(i int) string        { return "" }
func (m *Model) OutputSymbol(i int) string       { return "" }
func (m *Model) InputSymbolIndex(i int) int      { return i }
func (m *Model) OutputSymbolIndex(i int) int     { return i }

func (m *Model) WriteInput(i int, data []byte) error        { return ErrNoANE }
func (m *Model) ReadOutput(i int, data []byte) error        { return ErrNoANE }
func (m *Model) WriteInputF32(i int, data []float32) error  { return ErrNoANE }
func (m *Model) ReadOutputF32(i int, data []float32) error  { return ErrNoANE }
func (m *Model) WriteInputFP16(i int, data []float32) error { return ErrNoANE }
func (m *Model) WriteInputFP16Channels(i, channel int, data []float32) error {
	return ErrNoANE
}
func (m *Model) ReadOutputFP16(i int, data []float32) error { return ErrNoANE }
func (m *Model) ReadOutputFP16Channels(i, channel int, data []float32) error {
	return ErrNoANE
}

func (m *Model) Eval() error { return ErrNoANE }

func (m *Model) ModelObjcID() uintptr        { return 0 }
func (m *Model) InMemModelObjcID() uintptr   { return 0 }
func (m *Model) CompileModelType() ModelType { return 0 }
func (m *Model) RawRequest() uintptr         { return 0 }
func (m *Model) RawPerfStatsMask() uint32    { return 0 }

func (c *Client) ClientObjcID() uintptr { return 0 }
func (m *Model) Close() error           { return nil }

func (m *Model) EvalWithSignalEvent(signalPort uint32, signalValue uint64, cfg SharedEventEvalOptions) error {
	return ErrNoANE
}
func (m *Model) EvalWithWaitEvent(waitPort uint32, waitValue uint64, cfg SharedEventEvalOptions) error {
	return ErrNoANE
}
func (m *Model) EvalBidirectional(waitPort uint32, waitValue uint64, signalPort uint32, signalValue uint64, cfg SharedEventEvalOptions) error {
	return ErrNoANE
}
func (m *Model) EvalWithSignal(_ *SharedEvent, _ uint64, _ SharedEventEvalOptions) error {
	return ErrNoANE
}
func (m *Model) EvalWithWait(_ *SharedEvent, _ uint64, _ SharedEventEvalOptions) error {
	return ErrNoANE
}
func (m *Model) EvalBidirectionalEvents(_ *SharedEvent, _ uint64, _ *SharedEvent, _ uint64, _ SharedEventEvalOptions) error {
	return ErrNoANE
}

// ShareSurface shares an output surface from src as an input surface to dst.
func ShareSurface(_ *Model, _ int, _ *Model, _ int) error { return ErrNoANE }

// ChainLink describes a loopback link in an ANE model chain.
type ChainLink struct {
	ProcedureIndex    int
	LoopbackInputIdx  int
	LoopbackOutputIdx int
	EnqueueDelay      uint64
}

// PrepareChain prepares an ANE chaining request for the model.
func (m *Model) PrepareChain(_ []ChainLink) error { return ErrNoANE }

// SharedEvent wraps an IOSurfaceSharedEvent for ANE↔GPU/CPU synchronization.
type SharedEvent struct{}

func NewSharedEvent() (*SharedEvent, error)                          { return nil, ErrNoANE }
func SharedEventFromPort(port uint32) (*SharedEvent, error)          { return nil, ErrNoANE }
func (e *SharedEvent) Port() uint32                                  { return 0 }
func (e *SharedEvent) SignaledValue() uint64                         { return 0 }
func (e *SharedEvent) Signal(value uint64)                           {}
func (e *SharedEvent) Wait(value uint64, timeout time.Duration) bool { return false }
func (e *SharedEvent) TimeWait(value uint64, timeout time.Duration) (bool, time.Duration) {
	return false, 0
}
func (e *SharedEvent) Close() error { return nil }

// Float32ToFP16 converts a float32 to IEEE 754 half-precision.
func Float32ToFP16(f float32) uint16 {
	b := math.Float32bits(f)
	sign := uint16(b>>16) & 0x8000
	exp := int32((b>>23)&0xFF) - 127
	frac := b & 0x7FFFFF

	switch {
	case exp == 128:
		if frac == 0 {
			return sign | 0x7C00
		}
		return sign | 0x7E00 | uint16(frac>>13)&0x01FF
	case exp >= 16:
		return sign | 0x7C00
	case exp >= -14:
		e := uint32(exp + 15)
		m := frac >> 13
		if r := frac & 0x1FFF; r > 0x1000 || (r == 0x1000 && m&1 == 1) {
			m++
			if m == 0x400 {
				m = 0
				e++
				if e == 31 {
					return sign | 0x7C00
				}
			}
		}
		return sign | uint16(e<<10) | uint16(m)
	case exp >= -25:
		m := frac | 0x800000
		shift := uint32(-exp - 1)
		q := m >> shift
		half := uint32(1) << (shift - 1)
		if r := m & (half<<1 - 1); r > half || (r == half && q&1 == 1) {
			q++
		}
		return sign | uint16(q)
	default:
		return sign
	}
}

// FP16ToFloat32 converts an IEEE 754 half-precision value to float32.
func FP16ToFloat32(h uint16) float32 {
	sign := uint32(h>>15) & 1
	exp := uint32(h>>10) & 0x1F
	frac := uint32(h) & 0x3FF

	switch {
	case exp == 0:
		if frac == 0 {
			return math.Float32frombits(sign << 31)
		}
		for frac&0x400 == 0 {
			frac <<= 1
			exp--
		}
		exp++
		frac &= 0x3FF
		fallthrough
	case exp < 31:
		return math.Float32frombits(sign<<31 | (exp+127-15)<<23 | frac<<13)
	case frac == 0:
		return math.Float32frombits(sign<<31 | 0x7F800000)
	default:
		return math.Float32frombits(sign<<31 | 0x7FC00000 | frac<<13)
	}
}

// MetalDevice wraps a Metal GPU device for zero-copy interop with ANE.
type MetalDevice struct{}

func OpenMetal() (*MetalDevice, error) { return nil, ErrNoANE }
func (d *MetalDevice) Device() any     { return nil }
func (d *MetalDevice) Close() error    { return nil }

func (m *Model) MetalInputBuffer(d *MetalDevice, i int) (any, error)  { return nil, ErrNoANE }
func (m *Model) MetalOutputBuffer(d *MetalDevice, i int) (any, error) { return nil, ErrNoANE }

func (d *MetalDevice) MetalSharedEvent(ev *SharedEvent) (any, error) { return nil, ErrNoANE }
func (d *MetalDevice) NewMetalSharedEvent() (any, *SharedEvent, error) {
	return nil, nil, ErrNoANE
}

func (m *Model) EvalAsync() <-chan error {
	ch := make(chan error, 1)
	ch <- ErrNoANE
	return ch
}
func (m *Model) EvalAsyncWithCallback(fn func(error)) {
	if fn != nil {
		fn(ErrNoANE)
	}
}

// RequestPool pre-allocates a ring of ANE requests for pipelined evaluation.
type RequestPool struct{}

// PooledRequest is a request checked out from a pool.
type PooledRequest struct{}

func NewRequestPool(m *Model, depth int) (*RequestPool, error) { return nil, ErrNoANE }
func (p *RequestPool) Acquire() *PooledRequest                 { return nil }
func (p *RequestPool) Close() error                            { return nil }
func (pr *PooledRequest) Eval() error                          { return ErrNoANE }
func (pr *PooledRequest) Release()                             {}

// StateHandle manages KV cache state for stateful MIL models.
type StateHandle struct{}

func NewStateHandle(_ *Model, _ int) *StateHandle { return &StateHandle{} }
func (s *StateHandle) Model() *Model              { return nil }
func (s *StateHandle) Position() int              { return 0 }
func (s *StateHandle) MaxSeq() int                { return 0 }
func (s *StateHandle) Reset()                     {}
func (s *StateHandle) Advance(_ int)              {}
func (s *StateHandle) Remaining() int             { return 0 }
func (s *StateHandle) Close() error               { return nil }

// Pipeline manages SharedEvent synchronization between ANE and Metal.
type Pipeline struct{}

func NewPipeline(_ *MetalDevice) (*Pipeline, error) { return nil, ErrNoANE }
func (p *Pipeline) Counter() uint64                 { return 0 }
func (p *Pipeline) ANEToMetal(_ *Model) error       { return ErrNoANE }
func (p *Pipeline) WaitOnANE(_ *Model) error        { return ErrNoANE }
func (p *Pipeline) Bidirectional(_ *Model) error    { return ErrNoANE }
func (p *Pipeline) Metal() *MetalDevice             { return nil }
func (p *Pipeline) MetalEvent() any                 { return nil }
func (p *Pipeline) ANEEvent() *SharedEvent          { return nil }
func (p *Pipeline) Close() error                    { return nil }

// PipelinedIO manages pipelined input/output notification for a model.
type PipelinedIO struct{}

func NewPipelinedIO(_ *Model) (*PipelinedIO, error)               { return nil, ErrNoANE }
func (p *PipelinedIO) NotifyInputsReady(_ int) error              { return ErrNoANE }
func (p *PipelinedIO) EnqueueOutputSet(_, _ int, _ uint64) error  { return ErrNoANE }
func (p *PipelinedIO) SetOpenLoop(_ bool)                         {}
func (p *PipelinedIO) Close() error                               { return nil }

// Procedure is a named entry point in a loaded MIL model.
type Procedure struct{}

func (m *Model) ProcedureNames() ([]string, error)          { return nil, ErrNoANE }
func (m *Model) Procedure(name string) (*Procedure, error)  { return nil, ErrNoANE }
func (p *Procedure) InputLayouts() []TensorLayout           { return nil }
func (p *Procedure) OutputLayouts() []TensorLayout          { return nil }
func (p *Procedure) WriteInput(i int, data []float32) error { return ErrNoANE }
func (p *Procedure) ReadOutput(i int, data []float32) error { return ErrNoANE }
func (p *Procedure) Eval(links ...ProcedureLink) error      { return ErrNoANE }

// CompilerAnalytics wraps parsed ANE compiler analytics data.
type CompilerAnalytics struct{}

// AnalyticsGroup describes a group of layers in compiler analytics.
type AnalyticsGroup struct {
	GroupID int
	Layers  []AnalyticsLayer
}

// AnalyticsLayer describes a single layer in compiler analytics.
type AnalyticsLayer struct {
	Name   string
	Weight float64
}

func ParseAnalytics(_ []byte) (*CompilerAnalytics, error) { return nil, ErrNoANE }
func ParseAnalyticsFromObj(_ any) *CompilerAnalytics      { return nil }
func (a *CompilerAnalytics) Close() error                 { return nil }
func (a *CompilerAnalytics) Populate() bool               { return false }
func (a *CompilerAnalytics) Groups() []AnalyticsGroup     { return nil }
func (a *CompilerAnalytics) Serialize() uintptr           { return 0 }
func (a *CompilerAnalytics) BufferSize() int              { return 0 }

var (
	// ErrDaemonClosed is returned when a DaemonClient has been closed.
	ErrDaemonClosed = fmt.Errorf("ane: daemon client closed")
	// ErrDaemonTimeout is returned when a DaemonClient request times out.
	ErrDaemonTimeout = fmt.Errorf("ane: daemon request timed out")
)

// DaemonClient communicates directly with the ANE daemon.
type DaemonClient struct{}

// DaemonOptions configures DaemonClient requests.
type DaemonOptions struct {
	QoS     uint32
	Timeout time.Duration
}

func ConnectDaemon() (*DaemonClient, error)                                       { return nil, ErrNoANE }
func (d *DaemonClient) SetTimeout(_ time.Duration)                                {}
func (d *DaemonClient) CompileModel(_ any, _ *DaemonOptions) error                { return ErrNoANE }
func (d *DaemonClient) LoadModel(_ any, _ *DaemonOptions) error                   { return ErrNoANE }
func (d *DaemonClient) CompiledModelExists(_ any) (bool, error)                   { return false, ErrNoANE }
func (d *DaemonClient) CompiledModelExistsHash(_ string) (bool, error)            { return false, ErrNoANE }
func (d *DaemonClient) PurgeModel(_ any) (bool, error)                            { return false, ErrNoANE }
func (d *DaemonClient) PurgeModelHash(_ string) (bool, error)                     { return false, ErrNoANE }
func (d *DaemonClient) UnloadModel(_ any, _ *DaemonOptions) error                 { return ErrNoANE }
func (d *DaemonClient) PrepareChainingReq(_, _ any, _ *DaemonOptions) error       { return ErrNoANE }
func (d *DaemonClient) Close() error                                              { return nil }

// SurfaceBinding binds an IOSurface to a model symbol index.
type SurfaceBinding struct {
	Surface     uintptr
	SymbolIndex int
}

// MultiSurfaceEvalPlanConfig controls reusable mapped-request construction.
type MultiSurfaceEvalPlanConfig struct {
	ProcedureIndex      int
	QoS                 uint32
	DisableCacheMapping bool
	PreferDirect        bool
	EnableMetalWait     bool
	EnableMetalSignal   bool
	WaitValue           uint64
	SignalValue         uint64
	EnableFWToFWSignal  bool
	SignalOutputBinding int
}

// DefaultMultiSurfaceEvalPlanConfig returns conservative defaults.
func DefaultMultiSurfaceEvalPlanConfig() MultiSurfaceEvalPlanConfig {
	return MultiSurfaceEvalPlanConfig{
		ProcedureIndex:      0,
		PreferDirect:        true,
		WaitValue:           1,
		SignalValue:         1,
		SignalOutputBinding: 0,
	}
}

// MultiSurfaceEvalPlan keeps a mapped ANE request alive across evals.
type MultiSurfaceEvalPlan struct{}

func NewMultiSurfaceEvalPlan(_ *Model, _, _ []SurfaceBinding, _ MultiSurfaceEvalPlanConfig) (*MultiSurfaceEvalPlan, error) {
	return nil, ErrNoANE
}
func (p *MultiSurfaceEvalPlan) Eval() error             { return ErrNoANE }
func (p *MultiSurfaceEvalPlan) WaitEventPort() uint32   { return 0 }
func (p *MultiSurfaceEvalPlan) SignalEventPort() uint32 { return 0 }
func (p *MultiSurfaceEvalPlan) WaitValue() uint64       { return 0 }
func (p *MultiSurfaceEvalPlan) SignalValue() uint64     { return 0 }
func (p *MultiSurfaceEvalPlan) WaitEvent() *SharedEvent { return nil }
func (p *MultiSurfaceEvalPlan) SignalEvent() *SharedEvent {
	return nil
}
func (p *MultiSurfaceEvalPlan) Close() error { return nil }

// IOSurfaceFloat32 wraps a float32-backed IOSurface.
type IOSurfaceFloat32 struct{}

func NewIOSurfaceFloat32(_ int) (*IOSurfaceFloat32, error)                       { return nil, ErrNoANE }
func NewIOSurfaceFloat32WithLayout(_ TensorLayout) (*IOSurfaceFloat32, error)    { return nil, ErrNoANE }
func WrapIOSurfaceFloat32(_ uintptr, _ int) (*IOSurfaceFloat32, error)           { return nil, ErrNoANE }
func WrapIOSurfaceFloat32WithLayout(_ uintptr, _ TensorLayout) (*IOSurfaceFloat32, error) {
	return nil, ErrNoANE
}
func (s *IOSurfaceFloat32) Ref() uintptr                                         { return 0 }
func (s *IOSurfaceFloat32) Count() int                                           { return 0 }
func (s *IOSurfaceFloat32) ByteLen() int                                         { return 0 }
func (s *IOSurfaceFloat32) Layout() (TensorLayout, bool)                         { return TensorLayout{}, false }
func (s *IOSurfaceFloat32) Binding(symbolIndex int) SurfaceBinding               { return SurfaceBinding{SymbolIndex: symbolIndex} }
func (s *IOSurfaceFloat32) LayoutBinding() (SurfaceBinding, error)               { return SurfaceBinding{}, ErrNoANE }
func (s *IOSurfaceFloat32) Write(_ []float32) error                              { return ErrNoANE }
func (s *IOSurfaceFloat32) WriteAt(_ int, _ []float32) error                     { return ErrNoANE }
func (s *IOSurfaceFloat32) Read() ([]float32, error)                             { return nil, ErrNoANE }
func (s *IOSurfaceFloat32) ReadAt(_, _ int) ([]float32, error)                   { return nil, ErrNoANE }
func (s *IOSurfaceFloat32) Fill(_ float32) error                                 { return ErrNoANE }
func (s *IOSurfaceFloat32) FillNaN() error                                       { return ErrNoANE }
func (s *IOSurfaceFloat32) LockReadOnly() (unsafe.Pointer, int, error)           { return nil, 0, ErrNoANE }
func (s *IOSurfaceFloat32) UnlockReadOnly() error                                { return ErrNoANE }
func (s *IOSurfaceFloat32) LockWritable() (unsafe.Pointer, int, error)           { return nil, 0, ErrNoANE }
func (s *IOSurfaceFloat32) UnlockWritable() error                                { return ErrNoANE }
func (s *IOSurfaceFloat32) Close() error                                         { return nil }
func (s *IOSurfaceFloat32) NewMetalBufferBinding(_ *MetalDevice) (*MetalBufferBinding, error) {
	return nil, ErrNoANE
}

// MetalBufferBinding binds an IOSurfaceFloat32 to a Metal buffer.
type MetalBufferBinding struct{}

func (b *MetalBufferBinding) Buffer() any             { return nil }
func (b *MetalBufferBinding) Pointer() unsafe.Pointer { return nil }
func (b *MetalBufferBinding) ByteLen() int            { return 0 }
func (b *MetalBufferBinding) LockReadOnly() error     { return ErrNoANE }
func (b *MetalBufferBinding) UnlockReadOnly() error   { return ErrNoANE }
func (b *MetalBufferBinding) Close() error            { return nil }

// IOSurfaceTensor wraps a CVPixelBuffer-backed IOSurface tensor.
type IOSurfaceTensor struct{}

func NewIOSurfaceTensor(_ []int) (*IOSurfaceTensor, error)        { return nil, ErrNoANE }
func (t *IOSurfaceTensor) Close()                                 {}
func (t *IOSurfaceTensor) Shape() []int                           { return nil }
func (t *IOSurfaceTensor) PixelBuffer() uintptr                   { return 0 }
func (t *IOSurfaceTensor) MLMultiArray() (any, error)             { return nil, ErrNoANE }
func (t *IOSurfaceTensor) WriteFloat32(_ []float32) error         { return ErrNoANE }
func (t *IOSurfaceTensor) ReadFloat32(_ []float32) error          { return ErrNoANE }
func (t *IOSurfaceTensor) DataPointer() (unsafe.Pointer, func(), error) {
	return nil, nil, ErrNoANE
}
func (t *IOSurfaceTensor) IOSurface() uintptr           { return 0 }
func (t *IOSurfaceTensor) NumElements() int             { return 0 }
func (t *IOSurfaceTensor) ByteLen() int                 { return 0 }
func (t *IOSurfaceTensor) MLFeatureValue() (any, error) { return nil, ErrNoANE }
func (t *IOSurfaceTensor) Retain() func()               { return func() {} }

// ScatterParams describes parameters for planar Metal scatter kernels.
type ScatterParams struct {
	Channels    uint32
	Width       uint32
	Height      uint32
	ElemSize    uint32
	RowStride   uint32
	PlaneStride uint32
	Count       uint32
}

// ScatterParamsForSurface computes ScatterParams for an IOSurfaceFloat32.
func ScatterParamsForSurface(_ *IOSurfaceFloat32) (ScatterParams, bool) {
	return ScatterParams{}, false
}

// PlanarScatterPipeline runs a Metal compute kernel to scatter planar surfaces.
type PlanarScatterPipeline struct{}

func NewPlanarScatterPipeline(_ *MetalDevice) (*PlanarScatterPipeline, error) {
	return nil, ErrNoANE
}
func (p *PlanarScatterPipeline) ScatterToBuffers(_, _ any, _ ScatterParams) error {
	return ErrNoANE
}
func (p *PlanarScatterPipeline) ScatterToBuffersSignalEvent(_, _ any, _ ScatterParams, _ any, _ uint64) error {
	return ErrNoANE
}
func (p *PlanarScatterPipeline) Close() error { return nil }

// Dtype describes the element type of a TensorView.
type Dtype uint8

const (
	DtypeFloat16 Dtype = iota
	DtypeFloat32
	DtypeFloat64
	DtypeInt32
)

// ByteSize returns the number of bytes per element.
func (d Dtype) ByteSize() int {
	switch d {
	case DtypeFloat16:
		return 2
	case DtypeFloat32, DtypeInt32:
		return 4
	case DtypeFloat64:
		return 8
	default:
		return 0
	}
}

func (d Dtype) String() string {
	switch d {
	case DtypeFloat16:
		return "float16"
	case DtypeFloat32:
		return "float32"
	case DtypeFloat64:
		return "float64"
	case DtypeInt32:
		return "int32"
	default:
		return fmt.Sprintf("dtype(%d)", d)
	}
}

// TensorView is a read-only, non-owning view over contiguous or strided tensor memory.
type TensorView struct {
	Ptr     unsafe.Pointer
	Shape   []int
	Strides []int
	Dtype   Dtype
	ByteLen int
}

// IsContiguous reports whether the tensor is laid out in row-major order.
func (v *TensorView) IsContiguous() bool {
	if len(v.Shape) == 0 {
		return true
	}
	expected := 1
	for i := len(v.Shape) - 1; i >= 0; i-- {
		if v.Strides[i] != expected {
			return false
		}
		expected *= v.Shape[i]
	}
	return true
}

// NumElements returns the product of the shape dimensions.
func (v *TensorView) NumElements() int {
	n := 1
	for _, d := range v.Shape {
		n *= d
	}
	return n
}

// Float32Slice returns the view's data as a []float32 slice.
func (v *TensorView) Float32Slice() []float32 {
	if v.Dtype != DtypeFloat32 {
		panic(fmt.Sprintf("ane: Float32Slice called on %s tensor", v.Dtype))
	}
	if !v.IsContiguous() {
		panic("ane: Float32Slice called on non-contiguous tensor")
	}
	n := v.NumElements()
	return unsafe.Slice((*float32)(v.Ptr), n)
}

func WithMultiArrayBytes(_ any, _ func(view *TensorView)) error        { return ErrNoANE }
func WithMultiArrayMutableBytes(_ any, _ func(view *TensorView)) error { return ErrNoANE }
func OutputTensorView(_ any) (*TensorView, func(), error)              { return nil, nil, ErrNoANE }
func DeprecatedTensorViewFromMultiArray(_ any) (*TensorView, error)    { return nil, ErrNoANE }
func DeprecatedRetainedTensorView(_ any) (*TensorView, func(), error)  { return nil, nil, ErrNoANE }

var (
	TensorViewFromMultiArray = DeprecatedTensorViewFromMultiArray
	RetainedTensorView       = DeprecatedRetainedTensorView
)
