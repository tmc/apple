// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSVMStatsAggregation] class.
var (
	_SSVMStatsAggregationClass     SSVMStatsAggregationClass
	_SSVMStatsAggregationClassOnce sync.Once
)

func getSSVMStatsAggregationClass() SSVMStatsAggregationClass {
	_SSVMStatsAggregationClassOnce.Do(func() {
		_SSVMStatsAggregationClass = SSVMStatsAggregationClass{class: objc.GetClass("SSVMStatsAggregation")}
	})
	return _SSVMStatsAggregationClass
}

// GetSSVMStatsAggregationClass returns the class object for SSVMStatsAggregation.
func GetSSVMStatsAggregationClass() SSVMStatsAggregationClass {
	return getSSVMStatsAggregationClass()
}

type SSVMStatsAggregationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSVMStatsAggregationClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSVMStatsAggregationClass) Alloc() SSVMStatsAggregation {
	rv := objc.SendIfResponds[SSVMStatsAggregation](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSVMStatsAggregation._addVMStatsDurationSeconds]
//   - [SSVMStatsAggregation._init]
//   - [SSVMStatsAggregation.ActiveExternalPageCount]
//   - [SSVMStatsAggregation.SetActiveExternalPageCount]
//   - [SSVMStatsAggregation.ActiveInternalPageCount]
//   - [SSVMStatsAggregation.SetActiveInternalPageCount]
//   - [SSVMStatsAggregation.ActivePageCount]
//   - [SSVMStatsAggregation.SetActivePageCount]
//   - [SSVMStatsAggregation.CompressedInCorePageCount]
//   - [SSVMStatsAggregation.SetCompressedInCorePageCount]
//   - [SSVMStatsAggregation.CompressorPageCount]
//   - [SSVMStatsAggregation.SetCompressorPageCount]
//   - [SSVMStatsAggregation.DictionaryRepresentation]
//   - [SSVMStatsAggregation.ExecutableCount]
//   - [SSVMStatsAggregation.SetExecutableCount]
//   - [SSVMStatsAggregation.ExternalPageCount]
//   - [SSVMStatsAggregation.SetExternalPageCount]
//   - [SSVMStatsAggregation.FreePageCount]
//   - [SSVMStatsAggregation.SetFreePageCount]
//   - [SSVMStatsAggregation.InactiveExternalPageCount]
//   - [SSVMStatsAggregation.SetInactiveExternalPageCount]
//   - [SSVMStatsAggregation.InactiveInternalPageCount]
//   - [SSVMStatsAggregation.SetInactiveInternalPageCount]
//   - [SSVMStatsAggregation.InactivePageCount]
//   - [SSVMStatsAggregation.SetInactivePageCount]
//   - [SSVMStatsAggregation.InternalPageCount]
//   - [SSVMStatsAggregation.SetInternalPageCount]
//   - [SSVMStatsAggregation.JsonDescription]
//   - [SSVMStatsAggregation.PageinsIntervalDelta]
//   - [SSVMStatsAggregation.SetPageinsIntervalDelta]
//   - [SSVMStatsAggregation.PurgeablePageableCount]
//   - [SSVMStatsAggregation.SetPurgeablePageableCount]
//   - [SSVMStatsAggregation.PurgeableWiredCount]
//   - [SSVMStatsAggregation.SetPurgeableWiredCount]
//   - [SSVMStatsAggregation.RealtimePageCount]
//   - [SSVMStatsAggregation.SetRealtimePageCount]
//   - [SSVMStatsAggregation.SharedRegionPageCount]
//   - [SSVMStatsAggregation.SetSharedRegionPageCount]
//   - [SSVMStatsAggregation.SpeculativePageCount]
//   - [SSVMStatsAggregation.SetSpeculativePageCount]
//   - [SSVMStatsAggregation.SwapPageCount]
//   - [SSVMStatsAggregation.SetSwapPageCount]
//   - [SSVMStatsAggregation.SwappedPageCount]
//   - [SSVMStatsAggregation.SetSwappedPageCount]
//   - [SSVMStatsAggregation.UncompressedPageCountInCompressor]
//   - [SSVMStatsAggregation.SetUncompressedPageCountInCompressor]
//   - [SSVMStatsAggregation.WirePageCount]
//   - [SSVMStatsAggregation.SetWirePageCount]
//   - [SSVMStatsAggregation.DebugDescription]
//   - [SSVMStatsAggregation.Description]
//   - [SSVMStatsAggregation.Hash]
//   - [SSVMStatsAggregation.Superclass]
type SSVMStatsAggregation struct {
	objectivec.Object
}

// SSVMStatsAggregationFromID constructs a [SSVMStatsAggregation] from an objc.ID.
func SSVMStatsAggregationFromID(id objc.ID) SSVMStatsAggregation {
	return SSVMStatsAggregation{objectivec.Object{ID: id}}
}

// Ensure SSVMStatsAggregation implements ISSVMStatsAggregation.
var _ ISSVMStatsAggregation = SSVMStatsAggregation{}

// An interface definition for the [SSVMStatsAggregation] class.
//
// # Methods
//
//   - [ISSVMStatsAggregation._addVMStatsDurationSeconds]
//   - [ISSVMStatsAggregation._init]
//   - [ISSVMStatsAggregation.ActiveExternalPageCount]
//   - [ISSVMStatsAggregation.SetActiveExternalPageCount]
//   - [ISSVMStatsAggregation.ActiveInternalPageCount]
//   - [ISSVMStatsAggregation.SetActiveInternalPageCount]
//   - [ISSVMStatsAggregation.ActivePageCount]
//   - [ISSVMStatsAggregation.SetActivePageCount]
//   - [ISSVMStatsAggregation.CompressedInCorePageCount]
//   - [ISSVMStatsAggregation.SetCompressedInCorePageCount]
//   - [ISSVMStatsAggregation.CompressorPageCount]
//   - [ISSVMStatsAggregation.SetCompressorPageCount]
//   - [ISSVMStatsAggregation.DictionaryRepresentation]
//   - [ISSVMStatsAggregation.ExecutableCount]
//   - [ISSVMStatsAggregation.SetExecutableCount]
//   - [ISSVMStatsAggregation.ExternalPageCount]
//   - [ISSVMStatsAggregation.SetExternalPageCount]
//   - [ISSVMStatsAggregation.FreePageCount]
//   - [ISSVMStatsAggregation.SetFreePageCount]
//   - [ISSVMStatsAggregation.InactiveExternalPageCount]
//   - [ISSVMStatsAggregation.SetInactiveExternalPageCount]
//   - [ISSVMStatsAggregation.InactiveInternalPageCount]
//   - [ISSVMStatsAggregation.SetInactiveInternalPageCount]
//   - [ISSVMStatsAggregation.InactivePageCount]
//   - [ISSVMStatsAggregation.SetInactivePageCount]
//   - [ISSVMStatsAggregation.InternalPageCount]
//   - [ISSVMStatsAggregation.SetInternalPageCount]
//   - [ISSVMStatsAggregation.JsonDescription]
//   - [ISSVMStatsAggregation.PageinsIntervalDelta]
//   - [ISSVMStatsAggregation.SetPageinsIntervalDelta]
//   - [ISSVMStatsAggregation.PurgeablePageableCount]
//   - [ISSVMStatsAggregation.SetPurgeablePageableCount]
//   - [ISSVMStatsAggregation.PurgeableWiredCount]
//   - [ISSVMStatsAggregation.SetPurgeableWiredCount]
//   - [ISSVMStatsAggregation.RealtimePageCount]
//   - [ISSVMStatsAggregation.SetRealtimePageCount]
//   - [ISSVMStatsAggregation.SharedRegionPageCount]
//   - [ISSVMStatsAggregation.SetSharedRegionPageCount]
//   - [ISSVMStatsAggregation.SpeculativePageCount]
//   - [ISSVMStatsAggregation.SetSpeculativePageCount]
//   - [ISSVMStatsAggregation.SwapPageCount]
//   - [ISSVMStatsAggregation.SetSwapPageCount]
//   - [ISSVMStatsAggregation.SwappedPageCount]
//   - [ISSVMStatsAggregation.SetSwappedPageCount]
//   - [ISSVMStatsAggregation.UncompressedPageCountInCompressor]
//   - [ISSVMStatsAggregation.SetUncompressedPageCountInCompressor]
//   - [ISSVMStatsAggregation.WirePageCount]
//   - [ISSVMStatsAggregation.SetWirePageCount]
//   - [ISSVMStatsAggregation.DebugDescription]
//   - [ISSVMStatsAggregation.Description]
//   - [ISSVMStatsAggregation.Hash]
//   - [ISSVMStatsAggregation.Superclass]
type ISSVMStatsAggregation interface {
	objectivec.IObject

	// Topic: Methods

	_addVMStatsDurationSeconds(vMStats objectivec.IObject, seconds float64)
	_init() objectivec.IObject
	ActiveExternalPageCount() ISignpostSupportValueStats
	SetActiveExternalPageCount(value ISignpostSupportValueStats)
	ActiveInternalPageCount() ISignpostSupportValueStats
	SetActiveInternalPageCount(value ISignpostSupportValueStats)
	ActivePageCount() ISignpostSupportValueStats
	SetActivePageCount(value ISignpostSupportValueStats)
	CompressedInCorePageCount() ISignpostSupportValueStats
	SetCompressedInCorePageCount(value ISignpostSupportValueStats)
	CompressorPageCount() ISignpostSupportValueStats
	SetCompressorPageCount(value ISignpostSupportValueStats)
	DictionaryRepresentation() objectivec.IObject
	ExecutableCount() ISignpostSupportValueStats
	SetExecutableCount(value ISignpostSupportValueStats)
	ExternalPageCount() ISignpostSupportValueStats
	SetExternalPageCount(value ISignpostSupportValueStats)
	FreePageCount() ISignpostSupportValueStats
	SetFreePageCount(value ISignpostSupportValueStats)
	InactiveExternalPageCount() ISignpostSupportValueStats
	SetInactiveExternalPageCount(value ISignpostSupportValueStats)
	InactiveInternalPageCount() ISignpostSupportValueStats
	SetInactiveInternalPageCount(value ISignpostSupportValueStats)
	InactivePageCount() ISignpostSupportValueStats
	SetInactivePageCount(value ISignpostSupportValueStats)
	InternalPageCount() ISignpostSupportValueStats
	SetInternalPageCount(value ISignpostSupportValueStats)
	JsonDescription(description uint64) objectivec.IObject
	PageinsIntervalDelta() ISignpostSupportValueStats
	SetPageinsIntervalDelta(value ISignpostSupportValueStats)
	PurgeablePageableCount() ISignpostSupportValueStats
	SetPurgeablePageableCount(value ISignpostSupportValueStats)
	PurgeableWiredCount() ISignpostSupportValueStats
	SetPurgeableWiredCount(value ISignpostSupportValueStats)
	RealtimePageCount() ISignpostSupportValueStats
	SetRealtimePageCount(value ISignpostSupportValueStats)
	SharedRegionPageCount() ISignpostSupportValueStats
	SetSharedRegionPageCount(value ISignpostSupportValueStats)
	SpeculativePageCount() ISignpostSupportValueStats
	SetSpeculativePageCount(value ISignpostSupportValueStats)
	SwapPageCount() ISignpostSupportValueStats
	SetSwapPageCount(value ISignpostSupportValueStats)
	SwappedPageCount() ISignpostSupportValueStats
	SetSwappedPageCount(value ISignpostSupportValueStats)
	UncompressedPageCountInCompressor() ISignpostSupportValueStats
	SetUncompressedPageCountInCompressor(value ISignpostSupportValueStats)
	WirePageCount() ISignpostSupportValueStats
	SetWirePageCount(value ISignpostSupportValueStats)
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SSVMStatsAggregation) Init() SSVMStatsAggregation {
	rv := objc.SendIfResponds[SSVMStatsAggregation](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSVMStatsAggregation) Autorelease() SSVMStatsAggregation {
	rv := objc.SendIfResponds[SSVMStatsAggregation](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSVMStatsAggregation creates a new SSVMStatsAggregation instance.
func NewSSVMStatsAggregation() SSVMStatsAggregation {
	class := getSSVMStatsAggregationClass()
	rv := objc.SendIfResponds[SSVMStatsAggregation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SSVMStatsAggregation) _addVMStatsDurationSeconds(vMStats objectivec.IObject, seconds float64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_addVMStats:durationSeconds:"), vMStats, seconds)
}

// AddVMStatsDurationSeconds is an exported wrapper for the private method _addVMStatsDurationSeconds.
func (s SSVMStatsAggregation) AddVMStatsDurationSeconds(vMStats objectivec.IObject, seconds float64) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_addVMStats:durationSeconds:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addVMStats:durationSeconds:"}
		return err
	}
	s._addVMStatsDurationSeconds(vMStats, seconds)
	return nil
}

// CanAddVMStatsDurationSeconds reports whether the receiver responds to the private selector _addVMStats:durationSeconds:.
func (s SSVMStatsAggregation) CanAddVMStatsDurationSeconds() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_addVMStats:durationSeconds:"))
}
func (s SSVMStatsAggregation) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}
func (s SSVMStatsAggregation) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSVMStatsAggregation) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}

func (s SSVMStatsAggregation) ActiveExternalPageCount() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("activeExternalPageCount"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSVMStatsAggregation) SetActiveExternalPageCount(value ISignpostSupportValueStats) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setActiveExternalPageCount:"), value)
}
func (s SSVMStatsAggregation) ActiveInternalPageCount() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("activeInternalPageCount"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSVMStatsAggregation) SetActiveInternalPageCount(value ISignpostSupportValueStats) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setActiveInternalPageCount:"), value)
}
func (s SSVMStatsAggregation) ActivePageCount() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("activePageCount"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSVMStatsAggregation) SetActivePageCount(value ISignpostSupportValueStats) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setActivePageCount:"), value)
}
func (s SSVMStatsAggregation) CompressedInCorePageCount() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("compressedInCorePageCount"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSVMStatsAggregation) SetCompressedInCorePageCount(value ISignpostSupportValueStats) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setCompressedInCorePageCount:"), value)
}
func (s SSVMStatsAggregation) CompressorPageCount() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("compressorPageCount"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSVMStatsAggregation) SetCompressorPageCount(value ISignpostSupportValueStats) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setCompressorPageCount:"), value)
}
func (s SSVMStatsAggregation) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSVMStatsAggregation) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSVMStatsAggregation) ExecutableCount() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("executableCount"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSVMStatsAggregation) SetExecutableCount(value ISignpostSupportValueStats) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setExecutableCount:"), value)
}
func (s SSVMStatsAggregation) ExternalPageCount() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("externalPageCount"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSVMStatsAggregation) SetExternalPageCount(value ISignpostSupportValueStats) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setExternalPageCount:"), value)
}
func (s SSVMStatsAggregation) FreePageCount() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("freePageCount"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSVMStatsAggregation) SetFreePageCount(value ISignpostSupportValueStats) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setFreePageCount:"), value)
}
func (s SSVMStatsAggregation) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSVMStatsAggregation) InactiveExternalPageCount() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("inactiveExternalPageCount"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSVMStatsAggregation) SetInactiveExternalPageCount(value ISignpostSupportValueStats) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setInactiveExternalPageCount:"), value)
}
func (s SSVMStatsAggregation) InactiveInternalPageCount() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("inactiveInternalPageCount"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSVMStatsAggregation) SetInactiveInternalPageCount(value ISignpostSupportValueStats) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setInactiveInternalPageCount:"), value)
}
func (s SSVMStatsAggregation) InactivePageCount() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("inactivePageCount"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSVMStatsAggregation) SetInactivePageCount(value ISignpostSupportValueStats) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setInactivePageCount:"), value)
}
func (s SSVMStatsAggregation) InternalPageCount() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("internalPageCount"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSVMStatsAggregation) SetInternalPageCount(value ISignpostSupportValueStats) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setInternalPageCount:"), value)
}
func (s SSVMStatsAggregation) PageinsIntervalDelta() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("pageinsIntervalDelta"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSVMStatsAggregation) SetPageinsIntervalDelta(value ISignpostSupportValueStats) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setPageinsIntervalDelta:"), value)
}
func (s SSVMStatsAggregation) PurgeablePageableCount() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("purgeablePageableCount"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSVMStatsAggregation) SetPurgeablePageableCount(value ISignpostSupportValueStats) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setPurgeablePageableCount:"), value)
}
func (s SSVMStatsAggregation) PurgeableWiredCount() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("purgeableWiredCount"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSVMStatsAggregation) SetPurgeableWiredCount(value ISignpostSupportValueStats) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setPurgeableWiredCount:"), value)
}
func (s SSVMStatsAggregation) RealtimePageCount() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("realtimePageCount"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSVMStatsAggregation) SetRealtimePageCount(value ISignpostSupportValueStats) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setRealtimePageCount:"), value)
}
func (s SSVMStatsAggregation) SharedRegionPageCount() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("sharedRegionPageCount"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSVMStatsAggregation) SetSharedRegionPageCount(value ISignpostSupportValueStats) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSharedRegionPageCount:"), value)
}
func (s SSVMStatsAggregation) SpeculativePageCount() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("speculativePageCount"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSVMStatsAggregation) SetSpeculativePageCount(value ISignpostSupportValueStats) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSpeculativePageCount:"), value)
}
func (s SSVMStatsAggregation) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
func (s SSVMStatsAggregation) SwapPageCount() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("swapPageCount"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSVMStatsAggregation) SetSwapPageCount(value ISignpostSupportValueStats) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSwapPageCount:"), value)
}
func (s SSVMStatsAggregation) SwappedPageCount() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("swappedPageCount"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSVMStatsAggregation) SetSwappedPageCount(value ISignpostSupportValueStats) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSwappedPageCount:"), value)
}
func (s SSVMStatsAggregation) UncompressedPageCountInCompressor() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("uncompressedPageCountInCompressor"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSVMStatsAggregation) SetUncompressedPageCountInCompressor(value ISignpostSupportValueStats) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setUncompressedPageCountInCompressor:"), value)
}
func (s SSVMStatsAggregation) WirePageCount() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("wirePageCount"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSVMStatsAggregation) SetWirePageCount(value ISignpostSupportValueStats) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setWirePageCount:"), value)
}
