//go:build darwin

package ane

import (
	"fmt"

	"github.com/tmc/apple/foundation"
	pe "github.com/tmc/apple/private/espresso"
)

// CompilerAnalytics wraps _ANECompilerAnalytics for inspecting the
// ANE compiler's layer-by-layer breakdown and task profiling data.
type CompilerAnalytics struct {
	raw pe.ANECompilerAnalytics
}

// AnalyticsGroup describes a group of compiled layers.
type AnalyticsGroup struct {
	GroupID int
	Layers  []AnalyticsLayer
}

// AnalyticsLayer describes a single compiled layer.
type AnalyticsLayer struct {
	Name   string
	Weight float64
}

// ParseAnalytics creates a CompilerAnalytics from a raw NSData buffer.
// The buffer is typically obtained from the ANE compiler output.
func ParseAnalytics(data []byte) (*CompilerAnalytics, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("ane analytics: empty buffer")
	}
	if err := EnsureEspressoLoaded(); err != nil {
		return nil, fmt.Errorf("ane analytics: %w", err)
	}
	nsData := foundation.NewDataFromBytes(data)
	if nsData.GetID() == 0 {
		return nil, fmt.Errorf("ane analytics: failed to allocate NSData")
	}
	raw := pe.NewANECompilerAnalyticsWithBuffer(nsData)
	if raw.GetID() == 0 {
		return nil, fmt.Errorf("ane analytics: failed to allocate _ANECompilerAnalytics")
	}
	return &CompilerAnalytics{raw: raw}, nil
}

// ParseAnalyticsFromObj creates a CompilerAnalytics from an existing
// _ANECompilerAnalytics ObjC object.
func ParseAnalyticsFromObj(raw pe.ANECompilerAnalytics) *CompilerAnalytics {
	return &CompilerAnalytics{raw: raw}
}

// Populate triggers the analytics engine to parse the buffer.
// Returns false if the buffer contains no valid analytics data.
func (a *CompilerAnalytics) Populate() bool {
	if a == nil || a.raw.GetID() == 0 {
		return false
	}
	return a.raw.PopulateAnalytics()
}

// Groups returns the analytics groups extracted from the compilation.
// Each group contains layers and associated task metrics.
func (a *CompilerAnalytics) Groups() []AnalyticsGroup {
	if a == nil || a.raw.GetID() == 0 {
		return nil
	}
	procs := a.raw.ProcedureAnalytics()
	if procs == nil || procs.GetID() == 0 {
		return nil
	}
	procCount := procs.Count()
	var groups []AnalyticsGroup
	for i := uint(0); i < procCount; i++ {
		pobj := procs.ObjectAtIndex(i)
		if pobj == nil || pobj.GetID() == 0 {
			continue
		}
		proc := pe.ANEAnalyticsProcedureFromID(pobj.GetID())
		groupArr := proc.GroupInfo()
		if groupArr == nil || groupArr.GetID() == 0 {
			continue
		}
		groupCount := groupArr.Count()
		for g := uint(0); g < groupCount; g++ {
			gobj := groupArr.ObjectAtIndex(g)
			if gobj == nil || gobj.GetID() == 0 {
				continue
			}
			grp := pe.ANEAnalyticsGroupFromID(gobj.GetID())
			ag := AnalyticsGroup{}
			if gid := grp.GroupID(); gid.GetID() != 0 {
				ag.GroupID = int(gid.IntValue())
			}
			layerArr := grp.LayerInfo()
			if layerArr != nil && layerArr.GetID() != 0 {
				layerCount := layerArr.Count()
				for j := uint(0); j < layerCount; j++ {
					lobj := layerArr.ObjectAtIndex(j)
					if lobj == nil || lobj.GetID() == 0 {
						continue
					}
					layer := pe.ANEAnalyticsLayerFromID(lobj.GetID())
					var weight float64
					if w := layer.Weight(); w.GetID() != 0 {
						weight = w.DoubleValue()
					}
					ag.Layers = append(ag.Layers, AnalyticsLayer{
						Name:   layer.LayerName(),
						Weight: weight,
					})
				}
			}
			groups = append(groups, ag)
		}
	}
	return groups
}

// Serialize returns the analytics data as a serialized ObjC object
// (typically an NSDictionary). Returns 0 if serialization fails.
func (a *CompilerAnalytics) Serialize() uintptr {
	if a == nil || a.raw.GetID() == 0 {
		return 0
	}
	obj := a.raw.Serialize()
	if obj == nil || obj.GetID() == 0 {
		return 0
	}
	return uintptr(obj.GetID())
}

// BufferSize returns the size of the analytics buffer in bytes.
func (a *CompilerAnalytics) BufferSize() int {
	if a == nil || a.raw.GetID() == 0 {
		return 0
	}
	sz := a.raw.BufferSizeInBytes()
	if sz.GetID() == 0 {
		return 0
	}
	return int(sz.IntValue())
}
