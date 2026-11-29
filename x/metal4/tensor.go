//go:build darwin

package metal4

import (
	"errors"
	"fmt"
	"slices"
	"unsafe"

	"github.com/tmc/apple/metal"
)

// TensorOptions configures a [Tensor]. The zero value selects shared storage
// with both compute and machine learning usage enabled.
type TensorOptions struct {
	// Usage specifies the Metal tensor usage flags. Zero defaults to
	// MTLTensorUsageMachineLearning | MTLTensorUsageCompute.
	Usage metal.MTLTensorUsage

	// StorageMode specifies the storage mode of the tensor. Zero defaults to
	// MTLStorageModeShared.
	StorageMode metal.MTLStorageMode

	// BufferBacked allocates an explicit backing MTLBuffer and creates the
	// tensor as a strided view over it, making [Tensor.Buffer] non-nil and
	// [Tensor.Bytes] zero-copy when StorageMode is MTLStorageModeShared.
	//
	// When Usage includes MTLTensorUsageMachineLearning and rank >= 2, Metal
	// requires the second stride (row stride) to be aligned to 64 bytes;
	// NewTensor computes that stride automatically.
	BufferBacked bool

	// Label assigns an optional Metal debug label to the tensor.
	Label string
}

// Tensor wraps a Metal 4 [metal.MTLTensor] and its optional backing
// [metal.MTLBuffer], registering both in the owning [CommandContext]'s
// residency set.
//
// Shapes use standard row-major ordering (outermost dimension first, e.g.
// [batch, features]). Internally, Metal's [metal.MTLTensorExtents] stores the
// innermost (contiguous) dimension at index 0; Tensor converts automatically.
//
// Call [Tensor.Close] when finished to remove the tensor from the residency
// set. A Tensor's zero value is not usable.
type Tensor struct {
	ctx          *CommandContext
	raw          metal.MTLTensor
	buf          metal.MTLBuffer
	shape        []int
	dtype        metal.MTLTensorDataType
	elemSize     int
	numElements  int
	usage        metal.MTLTensorUsage
	storageMode  metal.MTLStorageMode
	dimExt       metal.MTLTensorExtents
	denseStrides metal.MTLTensorExtents
	originExt    metal.MTLTensorExtents
	closed       bool
}

// NewTensor creates a Metal 4 tensor registered with ctx's residency set.
//
// shape is in row-major order (outermost dimension first). Every dimension
// must be positive; an empty shape creates a rank-0 scalar tensor.
func NewTensor(ctx *CommandContext, shape []int, dtype metal.MTLTensorDataType, opts TensorOptions) (*Tensor, error) {
	if ctx == nil || ctx.closed {
		return nil, ErrClosed
	}
	elemSize, err := tensorDataTypeSize(dtype)
	if err != nil {
		return nil, err
	}
	numElems := 1
	for i, d := range shape {
		if d <= 0 {
			return nil, fmt.Errorf("metal4: invalid tensor dimension %d at axis %d", d, i)
		}
		numElems *= d
	}

	usage := opts.Usage
	if usage == 0 {
		usage = metal.MTLTensorUsageMachineLearning | metal.MTLTensorUsageCompute
	}
	storageMode := opts.StorageMode
	// MTLStorageModeShared is 0, so zero value is already shared.

	dimExt, err := makeMetalExtents(shape)
	if err != nil {
		return nil, err
	}
	denseStridesSlice := denseMetalStrides(shape)
	denseStrides, err := makeRawExtents(denseStridesSlice)
	if err != nil {
		return nil, err
	}
	originSlice := make([]int, len(shape))
	originExt, err := makeRawExtents(originSlice)
	if err != nil {
		return nil, err
	}

	desc := metal.NewMTLTensorDescriptor()
	if desc.GetID() == 0 {
		return nil, errors.New("metal4: create MTLTensorDescriptor failed")
	}
	desc.SetDataType(dtype)
	desc.SetDimensions(dimExt)
	desc.SetUsage(usage)
	desc.SetStorageMode(storageMode)

	var (
		raw metal.MTLTensor
		buf metal.MTLBuffer
	)
	if opts.BufferBacked {
		bufStridesSlice := bufferMetalStrides(shape, elemSize, usage)
		bufStrides, err := makeRawExtents(bufStridesSlice)
		if err != nil {
			return nil, err
		}
		desc.SetStrides(bufStrides)

		bufBytes := bufferByteLength(shape, bufStridesSlice, elemSize)
		resOpts := storageModeToResourceOptions(storageMode)
		buf = ctx.device.NewBufferWithLengthOptions(bufBytes, resOpts)
		if buf == nil || buf.GetID() == 0 {
			return nil, fmt.Errorf("metal4: allocate backing buffer (%d bytes) failed", bufBytes)
		}
		if opts.Label != "" {
			buf.SetLabel(opts.Label + "-buf")
		}
		raw, err = buf.NewTensorWithDescriptorOffsetError(desc, 0)
		if err != nil {
			return nil, fmt.Errorf("metal4: create buffer-backed MTLTensor: %w", err)
		}
	} else {
		raw, err = ctx.device.NewTensorWithDescriptorError(desc)
		if err != nil {
			return nil, fmt.Errorf("metal4: create MTLTensor: %w", err)
		}
	}
	if raw == nil || raw.GetID() == 0 {
		return nil, errors.New("metal4: create MTLTensor returned nil")
	}
	if opts.Label != "" {
		raw.SetLabel(opts.Label)
	}

	if buf != nil && buf.GetID() != 0 {
		if err := ctx.AddAllocations(buf, raw); err != nil {
			return nil, err
		}
	} else {
		if err := ctx.AddAllocations(raw); err != nil {
			return nil, err
		}
	}

	return &Tensor{
		ctx:          ctx,
		raw:          raw,
		buf:          buf,
		shape:        slices.Clone(shape),
		dtype:        dtype,
		elemSize:     elemSize,
		numElements:  numElems,
		usage:        usage,
		storageMode:  storageMode,
		dimExt:       dimExt,
		denseStrides: denseStrides,
		originExt:    originExt,
	}, nil
}

// Raw returns the underlying [metal.MTLTensor].
func (t *Tensor) Raw() metal.MTLTensor {
	if t == nil {
		return nil
	}
	return t.raw
}

// ResourceID returns the tensor's [metal.MTLResourceID] for binding into an
// [metal.MTL4ArgumentTable].
func (t *Tensor) ResourceID() metal.MTLResourceID {
	if t == nil || t.raw == nil || t.raw.GetID() == 0 {
		return metal.MTLResourceID{}
	}
	return t.raw.GpuResourceID()
}

// Shape returns a copy of the tensor's logical row-major shape.
func (t *Tensor) Shape() []int {
	if t == nil {
		return nil
	}
	return slices.Clone(t.shape)
}

// DType returns the tensor's element data type.
func (t *Tensor) DType() metal.MTLTensorDataType {
	if t == nil {
		return metal.MTLTensorDataTypeNone
	}
	return t.dtype
}

// Usage returns the tensor's Metal usage flags.
func (t *Tensor) Usage() metal.MTLTensorUsage {
	if t == nil {
		return 0
	}
	return t.usage
}

// NumElements returns the total number of elements in the tensor.
func (t *Tensor) NumElements() int {
	if t == nil {
		return 0
	}
	return t.numElements
}

// ByteSize returns the packed byte size of the tensor's logical elements.
func (t *Tensor) ByteSize() int {
	if t == nil {
		return 0
	}
	return t.numElements * t.elemSize
}

// AllocatedSize returns the GPU memory footprint reported by Metal in bytes.
func (t *Tensor) AllocatedSize() uint {
	if t == nil || t.raw == nil || t.raw.GetID() == 0 {
		return 0
	}
	return t.raw.AllocatedSize()
}

// Buffer returns the underlying [metal.MTLBuffer] if the tensor was created
// with [TensorOptions.BufferBacked], or nil for standalone tensors.
func (t *Tensor) Buffer() metal.MTLBuffer {
	if t == nil || t.buf == nil || t.buf.GetID() == 0 {
		return nil
	}
	return t.buf
}

// Bytes returns the tensor's byte contents for shared-storage tensors.
//
// For buffer-backed shared tensors, Bytes returns a direct zero-copy slice over
// the backing MTLBuffer's shared memory (note that ML-usage buffer-backed
// tensors with rank >= 2 may include 64-byte row alignment padding; use
// [Tensor.ReadBytes] or [Tensor.ReadFloat32] for dense row-major access).
// For standalone shared tensors, Bytes reads and returns a dense copy of length
// [Tensor.ByteSize]. For private or closed tensors, Bytes returns nil.
func (t *Tensor) Bytes() []byte {
	if t == nil || t.closed || t.storageMode != metal.MTLStorageModeShared {
		return nil
	}
	if t.buf != nil && t.buf.GetID() != 0 {
		ptr := t.buf.Contents()
		if ptr == nil {
			return nil
		}
		return unsafe.Slice((*byte)(ptr), int(t.buf.Length()))
	}
	out := make([]byte, t.ByteSize())
	if len(out) > 0 {
		t.raw.GetBytesStridesFromSliceOriginSliceDimensions(
			unsafe.Pointer(&out[0]),
			t.denseStrides,
			t.originExt,
			t.dimExt,
		)
	}
	return out
}

// WriteBytes copies packed row-major bytes from src into the tensor.
// The tensor must have shared storage mode and len(src) must equal [Tensor.ByteSize].
func (t *Tensor) WriteBytes(src []byte) error {
	if t == nil || t.closed {
		return ErrClosed
	}
	if t.storageMode != metal.MTLStorageModeShared {
		return errors.New("metal4: WriteBytes requires MTLStorageModeShared")
	}
	if len(src) != t.ByteSize() {
		return fmt.Errorf("metal4: WriteBytes length %d != tensor byte size %d", len(src), t.ByteSize())
	}
	if len(src) == 0 {
		return nil
	}
	t.raw.ReplaceSliceOriginSliceDimensionsWithBytesStrides(
		t.originExt,
		t.dimExt,
		unsafe.Pointer(&src[0]),
		t.denseStrides,
	)
	return nil
}

// ReadBytes copies packed row-major bytes from the tensor into dst.
// The tensor must have shared storage mode and len(dst) must equal [Tensor.ByteSize].
func (t *Tensor) ReadBytes(dst []byte) error {
	if t == nil || t.closed {
		return ErrClosed
	}
	if t.storageMode != metal.MTLStorageModeShared {
		return errors.New("metal4: ReadBytes requires MTLStorageModeShared")
	}
	if len(dst) != t.ByteSize() {
		return fmt.Errorf("metal4: ReadBytes length %d != tensor byte size %d", len(dst), t.ByteSize())
	}
	if len(dst) == 0 {
		return nil
	}
	t.raw.GetBytesStridesFromSliceOriginSliceDimensions(
		unsafe.Pointer(&dst[0]),
		t.denseStrides,
		t.originExt,
		t.dimExt,
	)
	return nil
}

// WriteFloat32 copies a row-major float32 slice into a float32 shared tensor.
func (t *Tensor) WriteFloat32(src []float32) error {
	if t == nil || t.closed {
		return ErrClosed
	}
	if t.dtype != metal.MTLTensorDataTypeFloat32 {
		return fmt.Errorf("metal4: WriteFloat32 requires Float32 tensor, got %s", t.dtype)
	}
	if len(src) != t.numElements {
		return fmt.Errorf("metal4: WriteFloat32 length %d != tensor elements %d", len(src), t.numElements)
	}
	if len(src) == 0 {
		return nil
	}
	return t.WriteBytes(unsafe.Slice((*byte)(unsafe.Pointer(&src[0])), len(src)*4))
}

// ReadFloat32 copies a float32 shared tensor into dst in row-major order.
func (t *Tensor) ReadFloat32(dst []float32) error {
	if t == nil || t.closed {
		return ErrClosed
	}
	if t.dtype != metal.MTLTensorDataTypeFloat32 {
		return fmt.Errorf("metal4: ReadFloat32 requires Float32 tensor, got %s", t.dtype)
	}
	if len(dst) != t.numElements {
		return fmt.Errorf("metal4: ReadFloat32 length %d != tensor elements %d", len(dst), t.numElements)
	}
	if len(dst) == 0 {
		return nil
	}
	return t.ReadBytes(unsafe.Slice((*byte)(unsafe.Pointer(&dst[0])), len(dst)*4))
}

// Close removes the tensor (and its backing buffer, if any) from the owning
// [CommandContext]'s residency set. Close is idempotent and safe on nil.
func (t *Tensor) Close() error {
	if t == nil || t.closed {
		return nil
	}
	t.closed = true
	if t.ctx == nil || t.ctx.closed {
		return nil
	}
	if t.buf != nil && t.buf.GetID() != 0 {
		return t.ctx.RemoveAllocations(t.raw, t.buf)
	}
	return t.ctx.RemoveAllocations(t.raw)
}

func tensorDataTypeSize(dtype metal.MTLTensorDataType) (int, error) {
	switch dtype {
	case metal.MTLTensorDataTypeFloat32, metal.MTLTensorDataTypeInt32, metal.MTLTensorDataTypeUInt32:
		return 4, nil
	case metal.MTLTensorDataTypeFloat16, metal.MTLTensorDataTypeBFloat16, metal.MTLTensorDataTypeInt16, metal.MTLTensorDataTypeUInt16:
		return 2, nil
	case metal.MTLTensorDataTypeInt8, metal.MTLTensorDataTypeUInt8:
		return 1, nil
	default:
		return 0, fmt.Errorf("metal4: unsupported tensor data type %s", dtype)
	}
}

// makeMetalExtents converts a logical row-major shape [d0, ..., d_{k-1}] into
// Metal's innermost-first MTLTensorExtents [d_{k-1}, ..., d0].
func makeMetalExtents(shape []int) (metal.MTLTensorExtents, error) {
	if len(shape) == 0 {
		ext := metal.NewTensorExtentsWithRankValues(0, nil)
		if ext.GetID() == 0 {
			return metal.MTLTensorExtents{}, errors.New("metal4: create rank-0 MTLTensorExtents failed")
		}
		return ext, nil
	}
	rev := make([]int, len(shape))
	for i, d := range shape {
		rev[len(shape)-1-i] = d
	}
	return makeRawExtents(rev)
}

func makeRawExtents(vals []int) (metal.MTLTensorExtents, error) {
	if len(vals) == 0 {
		ext := metal.NewTensorExtentsWithRankValues(0, nil)
		if ext.GetID() == 0 {
			return metal.MTLTensorExtents{}, errors.New("metal4: create rank-0 MTLTensorExtents failed")
		}
		return ext, nil
	}
	ext := metal.NewTensorExtentsWithRankValues(uint(len(vals)), &vals[0])
	if ext.GetID() == 0 {
		return metal.MTLTensorExtents{}, fmt.Errorf("metal4: create rank-%d MTLTensorExtents failed", len(vals))
	}
	return ext, nil
}

// extentsToLogicalShape reverses Metal's innermost-first MTLTensorExtents into
// a logical row-major shape slice.
func extentsToLogicalShape(ext metal.IMTLTensorExtents) []int {
	if ext == nil || ext.GetID() == 0 {
		return nil
	}
	rank := int(ext.Rank())
	shape := make([]int, rank)
	for i := range rank {
		shape[rank-1-i] = ext.ExtentAtDimensionIndex(uint(i))
	}
	return shape
}

func denseMetalStrides(shape []int) []int {
	rank := len(shape)
	if rank == 0 {
		return nil
	}
	strides := make([]int, rank)
	strides[0] = 1
	for i := 1; i < rank; i++ {
		prevDim := shape[rank-i]
		strides[i] = strides[i-1] * prevDim
	}
	return strides
}

func bufferMetalStrides(shape []int, elemSize int, usage metal.MTLTensorUsage) []int {
	rank := len(shape)
	if rank == 0 {
		return nil
	}
	strides := make([]int, rank)
	strides[0] = 1
	if rank == 1 {
		return strides
	}
	innerDim := shape[rank-1]
	s1 := innerDim
	if usage&metal.MTLTensorUsageMachineLearning != 0 {
		alignElems := 64 / elemSize
		if alignElems < 1 {
			alignElems = 1
		}
		if rem := s1 % alignElems; rem != 0 {
			s1 += alignElems - rem
		}
	}
	strides[1] = s1
	for i := 2; i < rank; i++ {
		prevDim := shape[rank-i]
		strides[i] = strides[i-1] * prevDim
	}
	return strides
}

func bufferByteLength(shape, strides []int, elemSize int) uint {
	if len(shape) == 0 {
		return 64
	}
	rank := len(shape)
	outerDim := shape[0]
	totalElems := strides[rank-1] * outerDim
	n := uint(totalElems * elemSize)
	if n < 64 {
		n = 64
	}
	if rem := n % 64; rem != 0 {
		n += 64 - rem
	}
	return n
}

func storageModeToResourceOptions(mode metal.MTLStorageMode) metal.MTLResourceOptions {
	switch mode {
	case metal.MTLStorageModePrivate:
		return metal.MTLResourceStorageModePrivate
	case metal.MTLStorageModeMemoryless:
		return metal.MTLResourceStorageModeMemoryless
	default:
		return metal.MTLResourceStorageModeShared
	}
}
