//go:build darwin

package main

import (
	"fmt"
	"unsafe"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/metal4"
)

// TensorMLProbeResult records live verification of MTLTensor GPU copy and
// MTL4MachineLearningCommandEncoder availability.
type TensorMLProbeResult struct {
	Shape              [2]int
	AllocatedBytes     uint
	GPUCopyExactMatch  bool
	BufferBackedTensor bool
	MLEncoderCreated   bool
	MLDispatchNote     string
}

// ProbeTensorAndML creates standalone and buffer-backed MTLTensor instances,
// performs a GPU-side tensor copy via MTL4ComputeCommandEncoder, verifies
// bit-exact readback, and exercises MTL4MachineLearningCommandEncoder creation.
func ProbeTensorAndML(device metal.MTLDevice) (*TensorMLProbeResult, error) {
	ctx, err := metal4.NewCommandContext(device, metal4.Options{
		RingDepth:         1,
		ResidencyCapacity: 2,
		Label:             "tensor-probe",
	})
	if err != nil {
		return nil, err
	}
	defer ctx.Close()

	// Metal tensor extents put the innermost (contiguous) dimension at index 0.
	const cols = 64
	const rows = 4
	const count = cols * rows

	dims := []int{cols, rows}
	strides := []int{1, cols}
	origin := []int{0, 0}

	dimExt := metal.NewTensorExtentsWithRankValues(2, &dims[0])
	strideExt := metal.NewTensorExtentsWithRankValues(2, &strides[0])
	originExt := metal.NewTensorExtentsWithRankValues(2, &origin[0])
	if dimExt.GetID() == 0 || strideExt.GetID() == 0 || originExt.GetID() == 0 {
		return nil, fmt.Errorf("failed to create MTLTensorExtents")
	}

	desc := metal.NewMTLTensorDescriptor()
	desc.SetDataType(metal.MTLTensorDataTypeFloat32)
	desc.SetDimensions(dimExt)
	desc.SetUsage(metal.MTLTensorUsageCompute)
	desc.SetStorageMode(metal.MTLStorageModeShared)

	srcTensor, err := device.NewTensorWithDescriptorError(desc)
	if err != nil {
		return nil, fmt.Errorf("new source MTLTensor: %w", err)
	}
	dstTensor, err := device.NewTensorWithDescriptorError(desc)
	if err != nil {
		return nil, fmt.Errorf("new destination MTLTensor: %w", err)
	}

	want := make([]float32, count)
	for i := range want {
		want[i] = float32(i)*0.25 - 10.0
	}
	srcTensor.ReplaceSliceOriginSliceDimensionsWithBytesStrides(
		originExt, dimExt, unsafe.Pointer(&want[0]), strideExt,
	)

	if err := ctx.AddAllocations(srcTensor, dstTensor); err != nil {
		return nil, fmt.Errorf("register tensors: %w", err)
	}

	slot, err := ctx.Acquire(metal4.DefaultTimeout)
	if err != nil {
		return nil, err
	}
	slot.Begin()

	enc := slot.CommandBuffer.ComputeCommandEncoder()
	if enc == nil || enc.GetID() == 0 {
		slot.End()
		return nil, fmt.Errorf("failed to create MTL4ComputeCommandEncoder")
	}
	enc.CopyFromTensorSourceOriginSourceDimensionsToTensorDestinationOriginDestinationDimensions(
		srcTensor, originExt, dimExt,
		dstTensor, originExt, dimExt,
	)
	enc.EndEncoding()

	mlEnc := slot.CommandBuffer.MachineLearningCommandEncoder()
	mlCreated := mlEnc != nil && mlEnc.GetID() != 0
	if mlCreated {
		mlEnc.EndEncoding()
	}

	slot.End()
	if err := ctx.CommitAndWait(slot, metal4.DefaultTimeout); err != nil {
		return nil, fmt.Errorf("tensor GPU copy: %w", err)
	}

	got := make([]float32, count)
	dstTensor.GetBytesStridesFromSliceOriginSliceDimensions(
		unsafe.Pointer(&got[0]), strideExt, originExt, dimExt,
	)

	exact := true
	for i := range want {
		if got[i] != want[i] {
			exact = false
			break
		}
	}

	// Probe buffer-backed MTLTensor (aliasing an MTLBuffer with explicit strides).
	bufBacked := false
	backingBuf := device.NewBufferWithLengthOptions(uint(count*4), metal.MTLResourceStorageModeShared)
	if backingBuf != nil && backingBuf.GetID() != 0 {
		bufDesc := metal.NewMTLTensorDescriptor()
		bufDesc.SetDataType(metal.MTLTensorDataTypeFloat32)
		bufDesc.SetDimensions(dimExt)
		bufDesc.SetStrides(strideExt)
		bufDesc.SetUsage(metal.MTLTensorUsageCompute)
		bufDesc.SetStorageMode(metal.MTLStorageModeShared)
		if bt, err := backingBuf.NewTensorWithDescriptorOffsetError(bufDesc, 0); err == nil && bt != nil && bt.GetID() != 0 {
			bufBacked = true
		}
	}

	return &TensorMLProbeResult{
		Shape:              [2]int{rows, cols},
		AllocatedBytes:     srcTensor.AllocatedSize(),
		GPUCopyExactMatch:  exact,
		BufferBackedTensor: bufBacked,
		MLEncoderCreated:   mlCreated,
		MLDispatchNote:     "MTL4MachineLearningCommandEncoder created and ended cleanly; DispatchNetworkWithIntermediatesHeap requires a compiled CoreML/MIL MTL4MachineLearningPipelineState package.",
	}, nil
}
