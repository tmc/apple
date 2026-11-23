//go:build darwin

package ane

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"sync"

	"github.com/tmc/apple/foundation"
	pe "github.com/tmc/apple/private/espresso"
)

const (
	analyticsProcedureInfoSize = 48  // sizeof(_AnalyticsProcedureInfo)
	analyticsGroupInfoSize     = 32  // sizeof(_AnalyticsGroupInfo)
	analyticsLayerInfoSize     = 132 // sizeof(_AnalyticsLayerInfo)
	analyticsTaskInfoSize      = 16  // sizeof(_AnalyticsTaskInfo)
	analyticsDataHeaderSize    = 8   // sizeof(_AnalyticsData) header (type + len)
	analyticsDataMinSize       = 16  // header + 8-byte value read by getDataValueAt:
	analyticsTypeString        = 0x0f
	maxAnalyticsEntries        = 1 << 16
)

// CompilerAnalytics wraps _ANECompilerAnalytics for inspecting the
// ANE compiler's layer-by-layer breakdown and task profiling data.
type CompilerAnalytics struct {
	mu    sync.Mutex
	raw   pe.ANECompilerAnalytics
	owned bool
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

func checkAnalyticsRange(off, size, bufLen uint64) bool {
	return off <= bufLen && size <= bufLen-off
}

// validateAnalyticsBuffer verifies that data satisfies the binary layout
// expected by -[_ANECompilerAnalytics populateAnalytics] before passing it to
// Espresso. Espresso's parser passes count=0 to offsetTableAt:count: and omits
// several null/bounds checks, so malformed buffers >= 48 bytes would otherwise
// SIGSEGV the process.
func validateAnalyticsBuffer(data []byte) error {
	n := uint64(len(data))
	if n == 0 {
		return fmt.Errorf("ane analytics: empty buffer")
	}
	if n < analyticsProcedureInfoSize {
		return fmt.Errorf("ane analytics: buffer too short (%d bytes, need at least %d)", n, analyticsProcedureInfoSize)
	}

	groupCount := uint64(binary.LittleEndian.Uint32(data[0x10:0x14]))
	groupTableOff := binary.LittleEndian.Uint64(data[0x18:0x20])
	procMetricCount := uint64(binary.LittleEndian.Uint32(data[0x20:0x24]))
	procMetricTableOff := binary.LittleEndian.Uint64(data[0x28:0x30])

	var entries uint64
	addEntries := func(k uint64) error {
		if k > maxAnalyticsEntries || entries > maxAnalyticsEntries-k {
			return fmt.Errorf("ane analytics: entry count exceeds limit")
		}
		entries += k
		return nil
	}

	validateDataAt := func(off uint64) error {
		if !checkAnalyticsRange(off, analyticsDataMinSize, n) {
			return fmt.Errorf("ane analytics: data entry at offset %d out of bounds (len=%d)", off, n)
		}
		dataType := binary.LittleEndian.Uint32(data[off : off+4])
		dataLen := uint64(binary.LittleEndian.Uint32(data[off+4 : off+8]))
		if dataType == analyticsTypeString {
			if !checkAnalyticsRange(off+analyticsDataHeaderSize, dataLen, n) {
				return fmt.Errorf("ane analytics: string data at offset %d length %d out of bounds (len=%d)", off, dataLen, n)
			}
		}
		return nil
	}

	if err := addEntries(procMetricCount); err != nil {
		return err
	}
	if !checkAnalyticsRange(procMetricTableOff, procMetricCount*8, n) {
		return fmt.Errorf("ane analytics: procedure metric table out of bounds")
	}
	for i := uint64(0); i < procMetricCount; i++ {
		off := binary.LittleEndian.Uint64(data[procMetricTableOff+i*8:])
		if err := validateDataAt(off); err != nil {
			return err
		}
	}

	if err := addEntries(groupCount); err != nil {
		return err
	}
	if !checkAnalyticsRange(groupTableOff, groupCount*8, n) {
		return fmt.Errorf("ane analytics: group offset table out of bounds")
	}
	for g := uint64(0); g < groupCount; g++ {
		grpOff := binary.LittleEndian.Uint64(data[groupTableOff+g*8:])
		if !checkAnalyticsRange(grpOff, analyticsGroupInfoSize, n) {
			return fmt.Errorf("ane analytics: group[%d] at offset %d out of bounds (len=%d)", g, grpOff, n)
		}
		layerCount := uint64(binary.LittleEndian.Uint32(data[grpOff : grpOff+4]))
		layerTableOff := binary.LittleEndian.Uint64(data[grpOff+8 : grpOff+16])
		taskCount := uint64(binary.LittleEndian.Uint32(data[grpOff+16 : grpOff+20]))
		taskTableOff := binary.LittleEndian.Uint64(data[grpOff+24 : grpOff+32])

		if err := addEntries(layerCount); err != nil {
			return err
		}
		if !checkAnalyticsRange(layerTableOff, layerCount*8, n) {
			return fmt.Errorf("ane analytics: group[%d] layer offset table out of bounds", g)
		}
		for l := uint64(0); l < layerCount; l++ {
			layerOff := binary.LittleEndian.Uint64(data[layerTableOff+l*8:])
			if !checkAnalyticsRange(layerOff, analyticsLayerInfoSize, n) {
				return fmt.Errorf("ane analytics: group[%d] layer[%d] at offset %d out of bounds (len=%d)", g, l, layerOff, n)
			}
			if bytes.IndexByte(data[layerOff:layerOff+64], 0) < 0 {
				return fmt.Errorf("ane analytics: group[%d] layer[%d] name is not NUL-terminated", g, l)
			}
		}

		if err := addEntries(taskCount); err != nil {
			return err
		}
		if !checkAnalyticsRange(taskTableOff, taskCount*8, n) {
			return fmt.Errorf("ane analytics: group[%d] task offset table out of bounds", g)
		}
		for t := uint64(0); t < taskCount; t++ {
			taskOff := binary.LittleEndian.Uint64(data[taskTableOff+t*8:])
			if !checkAnalyticsRange(taskOff, analyticsTaskInfoSize, n) {
				return fmt.Errorf("ane analytics: group[%d] task[%d] at offset %d out of bounds (len=%d)", g, t, taskOff, n)
			}
			metricCount := uint64(binary.LittleEndian.Uint32(data[taskOff : taskOff+4]))
			metricTableOff := binary.LittleEndian.Uint64(data[taskOff+8 : taskOff+16])
			if err := addEntries(metricCount); err != nil {
				return err
			}
			if !checkAnalyticsRange(metricTableOff, metricCount*8, n) {
				return fmt.Errorf("ane analytics: group[%d] task[%d] metric table out of bounds", g, t)
			}
			for m := uint64(0); m < metricCount; m++ {
				mOff := binary.LittleEndian.Uint64(data[metricTableOff+m*8:])
				if err := validateDataAt(mOff); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

// ParseAnalytics creates a CompilerAnalytics from a raw ANE compiler analytics
// buffer. The buffer layout is validated before being passed to Espresso so
// malformed inputs return an error instead of crashing. Callers should call
// [CompilerAnalytics.Close] when done to release the underlying Objective-C
// object.
func ParseAnalytics(data []byte) (*CompilerAnalytics, error) {
	if err := validateAnalyticsBuffer(data); err != nil {
		return nil, err
	}
	if err := EnsureEspressoLoaded(); err != nil {
		return nil, fmt.Errorf("ane analytics: %w", err)
	}
	nsData := foundation.NewDataFromBytes(data)
	if nsData.GetID() == 0 {
		return nil, fmt.Errorf("ane analytics: failed to allocate NSData")
	}
	defer nsData.Release()
	raw := pe.NewANECompilerAnalyticsWithBuffer(nsData)
	if raw.GetID() == 0 {
		return nil, fmt.Errorf("ane analytics: failed to allocate _ANECompilerAnalytics")
	}
	return &CompilerAnalytics{raw: raw, owned: true}, nil
}

// ParseAnalyticsFromObj creates a CompilerAnalytics from an existing
// _ANECompilerAnalytics ObjC object. The caller retains ownership of raw.
func ParseAnalyticsFromObj(raw pe.ANECompilerAnalytics) *CompilerAnalytics {
	return &CompilerAnalytics{raw: raw}
}

// Close releases the underlying _ANECompilerAnalytics object if owned by this
// CompilerAnalytics. Safe to call multiple times.
func (a *CompilerAnalytics) Close() error {
	if a == nil {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.owned && a.raw.GetID() != 0 {
		a.raw.Release()
	}
	a.raw = pe.ANECompilerAnalytics{}
	a.owned = false
	return nil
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
