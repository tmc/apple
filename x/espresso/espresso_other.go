//go:build !darwin

package espresso

import (
	"errors"
	"fmt"
	"time"

	"github.com/tmc/apple/x/ane"
)

// ErrUnsupported is returned on platforms that do not support Espresso.
var ErrUnsupported = errors.New("espresso: unsupported platform")

// Context manages execution state for Espresso networks.
type Context struct{}

// Open creates a new Espresso execution context.
func Open(_ ...ContextOption) (*Context, error) {
	return nil, ErrUnsupported
}

// Close releases context resources.
func (c *Context) Close() error { return nil }

func (c *Context) isClosed() bool { return true }

// Platform returns the platform this context was created with.
func (c *Context) Platform() int { return 0 }

// Network is a loaded Espresso neural network ready for execution.
type Network struct {
	closed bool
}

// LoadNetwork loads a network from Espresso IR.
func (c *Context) LoadNetwork(_ []byte, _ ...NetworkOption) (*Network, error) {
	return nil, ErrUnsupported
}

// LoadNetworkFromFile loads a network from an Espresso net.json file.
func (c *Context) LoadNetworkFromFile(_ string, _ ...NetworkOption) (*Network, error) {
	return nil, ErrUnsupported
}

// LayerCount returns the number of layers.
func (n *Network) LayerCount() int { return 0 }

// LayerNames returns the names of all layers.
func (n *Network) LayerNames() []string { return nil }

// HasLayer reports whether the network contains a layer with the given name.
func (n *Network) HasLayer(_ string) bool { return false }

// Close releases network resources.
func (n *Network) Close() error { return nil }

// Eval executes the network on the given frame.
func (n *Network) Eval(_ *Frame) error { return ErrUnsupported }

// EvalAsync executes the network asynchronously.
func (n *Network) EvalAsync(_ *Frame) <-chan error {
	ch := make(chan error, 1)
	ch <- ErrUnsupported
	return ch
}

// EvalAsyncWithCallback executes the network asynchronously with a callback.
func (n *Network) EvalAsyncWithCallback(_ *Frame, fn func(error)) {
	fn(ErrUnsupported)
}

// EvalWithOptions executes with custom options.
func (n *Network) EvalWithOptions(_ *Frame, _ EvalOptions) error { return ErrUnsupported }

// EvalWithStorage executes the network using pre-allocated storage.
func (n *Network) EvalWithStorage(_ *FrameStorage, _ EvalOptions) error { return ErrUnsupported }

// FrameStorage holds reusable multi-frame storage.
type FrameStorage struct{}

// NewFrameStorage creates reusable storage from the given frames.
func NewFrameStorage(_ ...*Frame) *FrameStorage { return &FrameStorage{} }

// Frame holds named input and output tensors for network execution.
type Frame struct{}

// NewFrame creates an empty data frame.
func NewFrame() *Frame { return &Frame{} }

// SetInput attaches a named float32 input tensor.
func (f *Frame) SetInput(_ string, _ []float32, _ Shape) error { return ErrUnsupported }

// SetInputBytes attaches a named raw byte input.
func (f *Frame) SetInputBytes(_ string, _ []byte) error { return ErrUnsupported }

// SetInputIOSurface attaches a named input backed by an IOSurface.
func (f *Frame) SetInputIOSurface(_ string, _ uintptr) error { return ErrUnsupported }

// SetInputANESurface attaches a named input from an Espresso ANE surface frame.
func (f *Frame) SetInputANESurface(_ string, _ *ANESurface, _ uint64) error { return ErrUnsupported }

// SetInputCVPixelBuffer attaches a named input from a CVPixelBuffer.
func (f *Frame) SetInputCVPixelBuffer(_ string, _ uintptr) error { return ErrUnsupported }

// SetInputImage attaches a named image input with raw pixel data and channel count.
func (f *Frame) SetInputImage(_ string, _ []byte, _ int) error { return ErrUnsupported }

// SetGroundTruth attaches a named ground truth tensor.
func (f *Frame) SetGroundTruth(_ string, _ []float32, _ Shape) error { return ErrUnsupported }

// SetOutputIOSurface attaches a named output backed by an IOSurface.
func (f *Frame) SetOutputIOSurface(_ string, _ uintptr) error { return ErrUnsupported }

// SetOutputANESurface attaches a named output from an Espresso ANE surface frame.
func (f *Frame) SetOutputANESurface(_ string, _ *ANESurface, _ uint64) error { return ErrUnsupported }

// Output returns the named output tensor data.
func (f *Frame) Output(_ string) ([]float32, error) { return nil, ErrUnsupported }

// OutputInto copies the named output tensor data into the caller's buffer.
func (f *Frame) OutputInto(_ string, _ []float32) error { return ErrUnsupported }

// OutputFloat64 returns the named output as float64 values.
func (f *Frame) OutputFloat64(_ string) ([]float64, error) { return nil, ErrUnsupported }

// OutputRaw returns the raw bytes of a named output.
func (f *Frame) OutputRaw(_ string) ([]byte, error) { return nil, ErrUnsupported }

// InputNames returns the names of all input attachments.
func (f *Frame) InputNames() []string { return nil }

// OutputNames returns the names of all output attachments.
func (f *Frame) OutputNames() []string { return nil }

// FunctionName returns the function name set on this frame.
func (f *Frame) FunctionName() string { return "" }

// SetFunctionName sets the function name.
func (f *Frame) SetFunctionName(_ string) {}

// Optimize applies a standard set of optimization passes.
func Optimize(_ *Network) error { return ErrUnsupported }

// OptimizeWith applies the given passes in order.
func OptimizeWith(_ *Network, _ ...Pass) error { return ErrUnsupported }

type contextConfig struct{}

// ContextOption configures a Context.
type ContextOption func(*contextConfig)

// WithPlatform selects the execution backend.
func WithPlatform(_ Platform) ContextOption { return func(*contextConfig) {} }

// WithGPUPriority sets the GPU command buffer priority.
func WithGPUPriority(_ uint32) ContextOption { return func(*contextConfig) {} }

// WithLowPriority sets the max ms per command buffer for low priority.
func WithLowPriority(_ float32) ContextOption { return func(*contextConfig) {} }

type networkConfig struct{}

// NetworkOption configures network loading.
type NetworkOption func(*networkConfig)

// WithComputePath sets the compute path.
func WithComputePath(_ int) NetworkOption { return func(*networkConfig) {} }

// WithBinSerializerID sets the binary serializer ID.
func WithBinSerializerID(_ []byte) NetworkOption { return func(*networkConfig) {} }

// EvalOptions configures execution behavior.
type EvalOptions struct {
	UseCVPixelBuffers bool
	Timeout           time.Duration
}

// MetalDevice wraps a Metal GPU device for zero-copy interop with Espresso.
type MetalDevice struct{}

// OpenMetal opens the system default Metal device.
func OpenMetal() (*MetalDevice, error) { return nil, ErrUnsupported }

// Close releases the Metal device.
func (d *MetalDevice) Close() error { return nil }

// Device returns the underlying Metal device (nil on non-darwin).
func (d *MetalDevice) Device() any { return nil }

// IsMemoryTight returns whether Espresso's shared Metal singleton reports memory pressure.
func IsMemoryTight() bool { return false }

// ANESurface provides access to Espresso's ANE IOSurface for zero-copy
// Metal buffer creation and multi-buffer async execution.
type ANESurface struct{}

// NewANESurface creates a new ANE IOSurface wrapper.
func NewANESurface() *ANESurface { return nil }

// NewANESurfaceWithProperties creates an ANE IOSurface with specific properties and pixel formats.
func NewANESurfaceWithProperties(_, _ any) *ANESurface { return nil }

// SurfaceLayout describes the IOSurface dimensions required by a compiled model.
type SurfaceLayout struct {
	Width       int
	Height      int
	BytesPerRow int
	AllocSize   int
	ElemSize    int
}

// NewANESurfaceFromLayout creates an ANE IOSurface with explicit model-driven dimensions.
func NewANESurfaceFromLayout(_ SurfaceLayout) *ANESurface { return nil }

// MetalBuffer returns a Metal buffer backed by the ANE IOSurface.
func (a *ANESurface) MetalBuffer(_ *MetalDevice, _ uint64) (any, error) { return nil, ErrUnsupported }

// NFrames returns the number of allocated multi-buffer frames.
func (a *ANESurface) NFrames() uint64 { return 0 }

// ResizeForAsync resizes the surface for multiple async buffer frames.
func (a *ANESurface) ResizeForAsync(_ uint64) {}

// PixelFormat returns the surface pixel format.
func (a *ANESurface) PixelFormat() uint32 { return 0 }

// IOSurfaceForFrame returns the IOSurface backing the given multi-buffer frame.
func (a *ANESurface) IOSurfaceForFrame(_ uint64) (uintptr, error) { return 0, ErrUnsupported }

// SetExternalStorage replaces the IOSurface backing a storage slot.
func (a *ANESurface) SetExternalStorage(_ uint64, _ uintptr) {}

// RestoreInternalStorage restores internal storage for a single slot.
func (a *ANESurface) RestoreInternalStorage(_ uint64) {}

// RestoreAllInternalStorage restores internal storage for all multi-buffer frames.
func (a *ANESurface) RestoreAllInternalStorage() {}

// CreateIOSurface creates a new IOSurface with optional extra properties.
func (a *ANESurface) CreateIOSurface(_ any) uintptr { return 0 }

// LazilyAllocFrame lazily allocates an IOSurface for the given frame.
func (a *ANESurface) LazilyAllocFrame(_ uint64) {}

// ForceAlloc forces non-lazy allocation.
func (a *ANESurface) ForceAlloc(_ any) {}

// MatchesCVImageBuffer returns whether the surface matches a CVImageBuffer.
func (a *ANESurface) MatchesCVImageBuffer(_ uintptr) bool { return false }

// MatchesIOSurface returns whether the surface matches an IOSurfaceRef.
func (a *ANESurface) MatchesIOSurface(_ uintptr) bool { return false }

// AliasingMem returns the external storage blob used for aliasing memory.
func (a *ANESurface) AliasingMem() any { return nil }

// SetAliasingMem sets the external storage blob for aliasing memory.
func (a *ANESurface) SetAliasingMem(_ any) {}

// WriteFrame writes raw bytes to the IOSurface backing the given frame.
func (a *ANESurface) WriteFrame(_ uint64, _ []byte) error { return ErrUnsupported }

// ReadFrame reads raw bytes from the IOSurface backing the given frame.
func (a *ANESurface) ReadFrame(_ uint64, _ []byte) error { return ErrUnsupported }

// WriteFrameF32 writes float32 data to the IOSurface backing the given frame.
func (a *ANESurface) WriteFrameF32(_ uint64, _ []float32) error { return ErrUnsupported }

// ReadFrameF32 reads float32 data from the IOSurface backing the given frame.
func (a *ANESurface) ReadFrameF32(_ uint64, _ []float32) error { return ErrUnsupported }

// Cleanup releases surface resources.
func (a *ANESurface) Cleanup() {}

// ANEProfile contains ANE-specific profiling data.
type ANEProfile struct {
	ANETimePerEvalNS  uint64
	TotalANETimeNS    uint64
	CompilerFileNames []string
}

// Profile contains execution profiling data for a network.
type Profile struct {
	Path   string
	Layers []LayerProfile
	ANE    *ANEProfile
}

// LayerProfile contains profiling data for a single layer.
type LayerProfile struct {
	Name           string
	DebugName      string
	AvgRuntimeMS   float64
	RuntimeSamples []float64
	Engine         Engine
	Supported      bool
	HasPerfWarning bool
	LayerType      string
}

// TotalRuntimeMS returns the sum of average runtimes across all layers.
func (p *Profile) TotalRuntimeMS() float64 { return 0 }

// LayersByEngine returns layers grouped by their execution engine.
func (p *Profile) LayersByEngine() map[Engine][]LayerProfile { return nil }

// UnsupportedLayers returns layers that are not supported by the main engine.
func (p *Profile) UnsupportedLayers() []LayerProfile { return nil }

// IsANEResident reports whether this layer runs on the ANE.
func (l *LayerProfile) IsANEResident() bool { return false }

// ANEResidentLayers returns layers that are resident on the ANE.
func (p *Profile) ANEResidentLayers() []LayerProfile { return nil }

// IsFullyANEResident reports whether all supported layers run on the ANE.
func (p *Profile) IsFullyANEResident() bool { return false }

// CPUFallbackLayers returns supported layers that fell back to CPU instead of ANE.
func (p *Profile) CPUFallbackLayers() []LayerProfile { return nil }

// ReadProfile extracts profiling data from an EspressoProfilingNetworkInfo.
func ReadProfile(_ any) *Profile { return nil }

// ProfileNetwork attempts to extract profiling data directly from a loaded
// network. This is not possible because EspressoNetwork does not expose
// profiling selectors. Use ReadProfile with an externally obtained
// EspressoProfilingNetworkInfo instead.
func ProfileNetwork(_ *Network) (*Profile, error) { return nil, ErrUnsupported }

// Plan manages an Espresso C-API execution plan.
type Plan struct{}

// PlanNetwork identifies a network added to a Plan.
type PlanNetwork struct{}

// Buffer wraps a bound Espresso C-API tensor buffer.
type Buffer struct{}

// OpenPlan creates a new Espresso C-API execution plan.
func OpenPlan(_ ...ContextOption) (*Plan, error) { return nil, ErrUnsupported }

// Platform returns the resolved platform code used by the plan.
func (p *Plan) Platform() int { return 0 }

// AddNetwork loads an Espresso network into the plan.
func (p *Plan) AddNetwork(_ string, _ StorageType) (*PlanNetwork, error) { return nil, ErrUnsupported }

// Build compiles and finalizes all networks added to the plan.
func (p *Plan) Build() error { return ErrUnsupported }

// ExecuteSync executes the built plan synchronously.
func (p *Plan) ExecuteSync() error { return ErrUnsupported }

// ErrorInfo returns the plan's last error phase, status, and description.
func (p *Plan) ErrorInfo() (int32, int32, string) { return 0, 0, "" }

// Close destroys the Espresso plan and its backing C context.
func (p *Plan) Close() error { return nil }

// RawStruct returns the underlying espresso_network_t handle (nil on non-darwin).
func (n *PlanNetwork) RawStruct() any { return nil }

// QueryBlobDimensions returns the 4D dimensions of the named tensor blob.
func (n *PlanNetwork) QueryBlobDimensions(_ string) ([4]uint64, error) {
	return [4]uint64{}, ErrUnsupported
}

// BindInputBuffer binds a named input blob to an Espresso-managed CPU buffer.
func (n *PlanNetwork) BindInputBuffer(_ string) (*Buffer, error) { return nil, ErrUnsupported }

// BindOutputBuffer binds a named output blob to an Espresso-managed CPU buffer.
func (n *PlanNetwork) BindOutputBuffer(_ string) (*Buffer, error) { return nil, ErrUnsupported }

// BindBuffer binds a named blob to an Espresso-managed CPU buffer.
func (n *PlanNetwork) BindBuffer(_ string) (*Buffer, error) { return nil, ErrUnsupported }

// Dimensions returns the 4D dimensions of the buffer.
func (b *Buffer) Dimensions() [4]uint64 { return [4]uint64{} }

// Count returns the total number of elements in the buffer.
func (b *Buffer) Count() int { return 0 }

// Float32 returns a float32 slice backed by the buffer's memory.
func (b *Buffer) Float32() []float32 { return nil }

// Bytes returns a byte slice backed by the buffer's memory.
func (b *Buffer) Bytes() []byte { return nil }

// CompiledPackage owns the ANE client and loaded package-backed model returned
// by CompileAndLoadPackage.
type CompiledPackage struct {
	Client *ane.Client
	Model  *ane.Model
}

// CompileAndLoadPackage compiles and loads an ANE package model.
func CompileAndLoadPackage(_ string, _ ane.CompileOptions) (*CompiledPackage, error) {
	return nil, ErrUnsupported
}

// Close releases the model and its client.
func (p *CompiledPackage) Close() error { return nil }

// DataSource wraps an Espresso data source for training or inference.
type DataSource struct{}

// NewBufferDataSource creates an in-memory data source.
func NewBufferDataSource() *DataSource { return &DataSource{} }

// FromFolder creates a data source from a directory of images.
func FromFolder(_ string, _ bool) *DataSource { return &DataSource{} }

// WithCache wraps a data source with caching.
func (d *DataSource) WithCache() *DataSource { return &DataSource{} }

// Count returns the number of data points.
func (d *DataSource) Count() int { return 0 }

// NumClasses returns the number of classes.
func (d *DataSource) NumClasses() int { return 0 }

// ClassNames returns the class label names.
func (d *DataSource) ClassNames() []string { return nil }

// ObjcID returns the underlying ObjC object pointer.
func (d *DataSource) ObjcID() uintptr { return 0 }

// LossType identifies the loss function.
type LossType int

const (
	LossCrossEntropy LossType = iota
	LossL2
)

// LossDef wraps an Espresso loss definition for training.
type LossDef struct{}

// LossConfig specifies loss function parameters.
type LossConfig struct {
	Type           LossType
	InputName      string
	TargetName     string
	LossOutputName string
}

// NewLoss creates a loss definition from the given config.
func NewLoss(_ LossConfig) *LossDef { return &LossDef{} }

// CrossEntropyLoss creates a cross-entropy loss function.
func CrossEntropyLoss(_, _, _ string) *LossDef { return &LossDef{} }

// L2Loss creates an L2 loss function.
func L2Loss(_, _, _ string) *LossDef { return &LossDef{} }

// InputName returns the network output tensor name.
func (l *LossDef) InputName() string { return "" }

// TargetName returns the ground truth tensor name.
func (l *LossDef) TargetName() string { return "" }

// LossOutputName returns the loss output tensor name.
func (l *LossDef) LossOutputName() string { return "" }

// Close releases the loss definition resources.
func (l *LossDef) Close() error { return nil }

// ModelDef describes a network topology for training or inference.
type ModelDef struct{}

// FromNetworkPath creates a ModelDef from an Espresso network file path.
func FromNetworkPath(_ string) (*ModelDef, error) { return nil, ErrUnsupported }

// FromNetworkPathWithIO creates a ModelDef with explicit input/output names.
func FromNetworkPathWithIO(_ string, _, _ []string) (*ModelDef, error) { return nil, ErrUnsupported }

// MLPConfig describes a multi-layer perceptron architecture.
type MLPConfig struct {
	InputSize  int
	HiddenSize int
	OutputSize int
}

// NewMLP creates a predefined MLP model.
func NewMLP(_ MLPConfig) (*ModelDef, error) { return nil, ErrUnsupported }

// Inputs returns the inference input tensor names.
func (m *ModelDef) Inputs() []string { return nil }

// Outputs returns the inference output tensor names.
func (m *ModelDef) Outputs() []string { return nil }

// LayerNames returns the layer names in the network.
func (m *ModelDef) LayerNames() []string { return nil }

// OptimizerDef wraps an Espresso optimizer definition for training.
type OptimizerDef struct{}

// SGDConfig configures a stochastic gradient descent optimizer.
type SGDConfig struct {
	LearningRate float32
	Momentum     float32
	WeightDecay  float32
	LRDecayEpoch float32
}

// NewSGD creates an SGD optimizer with the given configuration.
func NewSGD(_ SGDConfig) *OptimizerDef { return &OptimizerDef{} }

// LearningRate returns the current learning rate.
func (o *OptimizerDef) LearningRate() float32 { return 0 }

// Momentum returns the momentum factor.
func (o *OptimizerDef) Momentum() float32 { return 0 }

// WeightDecay returns the L2 regularization strength.
func (o *OptimizerDef) WeightDecay() float32 { return 0 }

// SetLearningRate updates the learning rate.
func (o *OptimizerDef) SetLearningRate(_ float32) {}

var (
	ErrTrainerInit = fmt.Errorf("espresso: trainer initialization failed")
	ErrTrainerFit  = fmt.Errorf("espresso: training fit failed")
	ErrInference   = fmt.Errorf("espresso: inference failed")
)

// Trainer wraps ETTask for Espresso on-device training.
type Trainer struct{}

// TrainerConfig configures trainer creation.
type TrainerConfig struct {
	Model     *ModelDef
	Optimizer *OptimizerDef
	Loss      *LossDef
}

// NewTrainer creates a training task from the given configuration.
func NewTrainer(_ TrainerConfig) (*Trainer, error) { return nil, ErrUnsupported }

// Fit trains the model for the given number of epochs.
func (t *Trainer) Fit(_ int, _ *DataSource, _ func()) error { return ErrUnsupported }

// FitBatches trains for the given number of batches.
func (t *Trainer) FitBatches(_ uint32, _ *DataSource, _ func()) error { return ErrUnsupported }

// Predict runs inference on the data source.
func (t *Trainer) Predict(_ *DataSource, _ func()) error { return ErrUnsupported }

// MoveToGPU transfers the model to GPU memory.
func (t *Trainer) MoveToGPU(_ int) error { return ErrUnsupported }

// SaveWeights saves the current model weights to the given path.
func (t *Trainer) SaveWeights(_ string) {}

// SaveWeightsInferenceMode saves the weights and reverts to inference mode.
func (t *Trainer) SaveWeightsInferenceMode(_ string) {}

// SetDumpData enables or disables data dumping for debugging.
func (t *Trainer) SetDumpData(_ bool) {}

// Close releases the trainer resources.
func (t *Trainer) Close() error { return nil }

type stubPass string

func (p stubPass) Name() string        { return string(p) }
func (p stubPass) Run(_ *Network) bool { return false }

func FuseConvBatchNorm() Pass              { return stubPass("fuse_conv_batchnorm") }
func FuseAddReLU() Pass                    { return stubPass("fuse_add_and_relu") }
func FuseGELU() Pass                       { return stubPass("fuse_gelu_with_erf") }
func FuseFastGELU() Pass                   { return stubPass("fuse_fast_gelu") }
func FusePad() Pass                        { return stubPass("fuse_pad") }
func FuseAffineScale() Pass                { return stubPass("fuse_affine_scale") }
func FuseGRUActivation() Pass              { return stubPass("fuse_gru_activation") }
func ReduceBatchMatMulToInnerProduct() Pass { return stubPass("strength_reduction_batch_matmul_to_inner_product") }
func ReduceGatherToSlice() Pass            { return stubPass("strength_reduction_gather_to_slice") }
func ReduceGatherToLookup() Pass           { return stubPass("strength_reduction_gather_to_lookup") }
func RemoveIdentityTransposes() Pass       { return stubPass("strength_reduction_remove_identity_transposes") }
func RemoveReshapeChain() Pass             { return stubPass("remove_reshape_chain") }
func ReduceReshapeToFlatten() Pass         { return stubPass("strength_reduction_reshape_to_flatten") }
func QuantizeGathers() Pass                { return stubPass("quantize_gathers") }
func TransformQuantizeKernel() Pass        { return stubPass("transform_quantize_kernel") }
func TransformStaticQuantizeKernel() Pass  { return stubPass("transform_static_quantize_kernel") }
func MergePyTorchLayerNorm() Pass          { return stubPass("merge_pytorch_layernorm") }
func MergeTFLayerNorm() Pass               { return stubPass("merge_tf_layernorm") }
func MergeChannelNorm() Pass               { return stubPass("merge_channel_norm") }
func MergeTFNormalization() Pass           { return stubPass("merge_tf_normalization") }
func RemoveNHWCNCHWTransposes() Pass       { return stubPass("remove_nhwc_nchw_transposes") }
func RemoveSeqWWSeqTransposes() Pass       { return stubPass("remove_seqw_wseq_transposes") }
func FoldConstants() Pass                  { return stubPass("fold_constants") }
func FindSharedWeights() Pass              { return stubPass("find_shared_weights") }
func CompressSegments() Pass               { return stubPass("compress_segments") }
func TransposeInnerProductWeights() Pass   { return stubPass("transpose_inner_product_weights") }
