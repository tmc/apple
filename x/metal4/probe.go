//go:build darwin

package metal4

import (
	"fmt"

	"github.com/tmc/apple/metal"
)

// Capabilities reports the Metal 4 compute and ML features supported by a device.
type Capabilities struct {
	DeviceName                   string
	UnifiedMemory                bool
	MaxBufferLength              uint64
	RecommendedMaxWorkingSetSize uint64

	SupportsApple9 bool
	SupportsMetal3 bool
	SupportsMetal4 bool

	CommandQueue           bool
	CommandAllocator       bool
	ArgumentTable          bool
	ComputeEncoder         bool
	ResidencySet           bool
	Tensor                 bool
	MachineLearningEncoder bool

	// Notes records non-fatal probe diagnostics returned by the driver.
	Notes []string
}

// Ready reports whether the device supports the core Metal 4 compute fast path
// (command queue, allocator, argument table, compute encoder, and residency set).
func (c Capabilities) Ready() bool {
	return c.SupportsMetal4 &&
		c.CommandQueue &&
		c.CommandAllocator &&
		c.ArgumentTable &&
		c.ComputeEncoder &&
		c.ResidencySet
}

// Probe inspects dev and tests each Metal 4 and ML primitive without panicking
// on nil devices or hosts that do not support Metal 4.
func Probe(dev metal.MTLDevice) Capabilities {
	if dev == nil || dev.GetID() == 0 {
		return Capabilities{
			Notes: []string{"no Metal device provided"},
		}
	}

	caps := Capabilities{
		DeviceName:                   dev.Name(),
		UnifiedMemory:                dev.HasUnifiedMemory(),
		MaxBufferLength:              uint64(dev.MaxBufferLength()),
		RecommendedMaxWorkingSetSize: dev.RecommendedMaxWorkingSetSize(),
		SupportsApple9:               dev.SupportsFamily(metal.MTLGPUFamilyApple9),
		SupportsMetal3:               dev.SupportsFamily(metal.MTLGPUFamilyMetal3),
		SupportsMetal4:               dev.SupportsFamily(metal.MTLGPUFamilyMetal4),
	}

	// Probe MTLResidencySet (available on macOS 15+ / Metal 3.2+ and Metal 4).
	if rsDesc := metal.NewMTLResidencySetDescriptor(); rsDesc.GetID() != 0 {
		rsDesc.SetLabel("metal4-probe-residency")
		rsDesc.SetInitialCapacity(4)
		if rs, err := dev.NewResidencySetWithDescriptorError(rsDesc); err == nil && rs != nil && rs.GetID() != 0 {
			caps.ResidencySet = true
		} else if err != nil {
			caps.Notes = append(caps.Notes, fmt.Sprintf("MTLResidencySet: %v", err))
		}
	}

	if !caps.SupportsMetal4 {
		caps.Notes = append(caps.Notes, "device does not support MTLGPUFamilyMetal4")
		return caps
	}

	// Probe MTL4CommandQueue.
	if q := dev.NewMTL4CommandQueue(); q != nil && q.GetID() != 0 {
		caps.CommandQueue = true
	}

	// Probe MTL4CommandAllocator.
	alloc := dev.NewCommandAllocator()
	if alloc != nil && alloc.GetID() != 0 {
		caps.CommandAllocator = true
	}

	// Probe MTL4ArgumentTable.
	if atDesc := metal.NewMTL4ArgumentTableDescriptor(); atDesc.GetID() != 0 {
		atDesc.SetMaxBufferBindCount(4)
		if at, err := dev.NewArgumentTableWithDescriptorError(atDesc); err == nil && at != nil && at.GetID() != 0 {
			caps.ArgumentTable = true
		} else if err != nil {
			caps.Notes = append(caps.Notes, fmt.Sprintf("MTL4ArgumentTable: %v", err))
		}
	}

	// Probe MTLTensor.
	dims := []int{16, 4}
	if extents := metal.NewTensorExtentsWithRankValues(uint(len(dims)), &dims[0]); extents.GetID() != 0 {
		tDesc := metal.NewMTLTensorDescriptor()
		tDesc.SetDataType(metal.MTLTensorDataTypeFloat32)
		tDesc.SetDimensions(extents)
		tDesc.SetUsage(metal.MTLTensorUsageCompute)
		tDesc.SetStorageMode(metal.MTLStorageModeShared)
		if t, err := dev.NewTensorWithDescriptorError(tDesc); err == nil && t != nil && t.GetID() != 0 {
			caps.Tensor = true
		} else if err != nil {
			caps.Notes = append(caps.Notes, fmt.Sprintf("MTLTensor: %v", err))
		}
	}

	// Probe MTL4ComputeCommandEncoder and MTL4MachineLearningCommandEncoder on a live MTL4CommandBuffer.
	if caps.CommandAllocator {
		if cb := dev.NewCommandBuffer(); cb != nil && cb.GetID() != 0 {
			cb.BeginCommandBufferWithAllocator(alloc)
			if enc := cb.ComputeCommandEncoder(); enc != nil && enc.GetID() != 0 {
				caps.ComputeEncoder = true
				enc.EndEncoding()
			}
			if mlEnc := cb.MachineLearningCommandEncoder(); mlEnc != nil && mlEnc.GetID() != 0 {
				caps.MachineLearningEncoder = true
				mlEnc.EndEncoding()
			}
			cb.EndCommandBuffer()
			alloc.Reset()
		}
	}

	return caps
}
