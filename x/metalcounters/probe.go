//go:build darwin

package metalcounters

import (
	"fmt"

	"github.com/tmc/apple/metal"
)

// Capabilities reports the GPU timestamp counter features supported by a device.
type Capabilities struct {
	DeviceName string

	// CounterSets lists the names of all MTLCounterSet instances reported by the device.
	CounterSets []string

	// TimestampCounterSet reports whether the device exposes the common timestamp counter set.
	TimestampCounterSet bool

	// Sampling points supported by Metal 3 counter sample buffers.
	StageBoundary    bool
	DispatchBoundary bool
	BlitBoundary     bool
	DrawBoundary     bool

	// Metal3SampleBuffer reports whether allocating a shared MTLCounterSampleBuffer
	// for the timestamp counter set succeeds.
	Metal3SampleBuffer bool

	// Metal4CounterHeap reports whether the device supports Metal 4 and allocating
	// an MTL4CounterHeap of type MTL4CounterHeapTypeTimestamp succeeds.
	Metal4CounterHeap        bool
	Metal4TimestampEntrySize uint
	TimestampFrequency       uint64

	// Notes records non-fatal probe diagnostics returned by the driver.
	Notes []string
}

// Ready reports whether at least one GPU timestamp sampling backend is usable.
func (c Capabilities) Ready() bool {
	return c.Metal3SampleBuffer || c.Metal4CounterHeap
}

// Probe inspects dev for Metal 3 and Metal 4 timestamp counter support without
// panicking on nil devices or hosts without timestamp counters.
func Probe(dev metal.MTLDevice) Capabilities {
	if dev == nil || dev.GetID() == 0 {
		return Capabilities{
			Notes: []string{"no Metal device provided"},
		}
	}

	caps := Capabilities{
		DeviceName:       dev.Name(),
		StageBoundary:    dev.SupportsCounterSampling(metal.MTLCounterSamplingPointAtStageBoundary),
		DispatchBoundary: dev.SupportsCounterSampling(metal.MTLCounterSamplingPointAtDispatchBoundary),
		BlitBoundary:     dev.SupportsCounterSampling(metal.MTLCounterSamplingPointAtBlitBoundary),
		DrawBoundary:     dev.SupportsCounterSampling(metal.MTLCounterSamplingPointAtDrawBoundary),
	}

	var tsSet metal.MTLCounterSet
	wantName := timestampCounterSetName()
	for _, obj := range dev.CounterSets() {
		if obj == nil || obj.GetID() == 0 {
			continue
		}
		cs := metal.MTLCounterSetObjectFromID(obj.GetID())
		name := cs.Name()
		caps.CounterSets = append(caps.CounterSets, name)
		if name == wantName {
			caps.TimestampCounterSet = true
			tsSet = cs
		}
	}

	if tsSet != nil {
		desc := metal.NewMTLCounterSampleBufferDescriptor()
		if desc.GetID() != 0 {
			desc.SetCounterSet(tsSet)
			desc.SetSampleCount(2)
			desc.SetStorageMode(metal.MTLStorageModeShared)
			desc.SetLabel("metalcounters-probe")
			sb, err := dev.NewCounterSampleBufferWithDescriptorError(desc)
			desc.Release()
			if err == nil && sb != nil && sb.GetID() != 0 {
				caps.Metal3SampleBuffer = true
				releaseObject(sb)
			} else if err != nil {
				caps.Notes = append(caps.Notes, fmt.Sprintf("MTLCounterSampleBuffer: %v", err))
			}
		}
	} else {
		caps.Notes = append(caps.Notes, fmt.Sprintf("counter set %q not found", wantName))
	}

	if dev.SupportsFamily(metal.MTLGPUFamilyMetal4) {
		caps.Metal4TimestampEntrySize = dev.SizeOfCounterHeapEntry(metal.MTL4CounterHeapTypeTimestamp)
		caps.TimestampFrequency = dev.QueryTimestampFrequency()
		hDesc := metal.NewMTL4CounterHeapDescriptor()
		if hDesc.GetID() != 0 {
			hDesc.SetType(metal.MTL4CounterHeapTypeTimestamp)
			hDesc.SetCount(2)
			heap, err := dev.NewCounterHeapWithDescriptorError(hDesc)
			hDesc.Release()
			if err == nil && heap != nil && heap.GetID() != 0 {
				caps.Metal4CounterHeap = true
				releaseObject(heap)
			} else if err != nil {
				caps.Notes = append(caps.Notes, fmt.Sprintf("MTL4CounterHeap: %v", err))
			}
		}
	}

	return caps
}

// timestampCounterSetName returns Apple's common timestamp counter set name
// ("timestamp", matching MTLCommonCounterSetTimestamp).
func timestampCounterSetName() string {
	return "timestamp"
}

func findTimestampCounterSet(dev metal.MTLDevice) metal.MTLCounterSet {
	want := timestampCounterSetName()
	for _, obj := range dev.CounterSets() {
		if obj == nil || obj.GetID() == 0 {
			continue
		}
		cs := metal.MTLCounterSetObjectFromID(obj.GetID())
		if cs.Name() == want {
			return cs
		}
	}
	return nil
}
