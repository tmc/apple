// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLQLDuetInMemoryCache] class.
var (
	_PLQLDuetInMemoryCacheClass     PLQLDuetInMemoryCacheClass
	_PLQLDuetInMemoryCacheClassOnce sync.Once
)

func getPLQLDuetInMemoryCacheClass() PLQLDuetInMemoryCacheClass {
	_PLQLDuetInMemoryCacheClassOnce.Do(func() {
		_PLQLDuetInMemoryCacheClass = PLQLDuetInMemoryCacheClass{class: objc.GetClass("PLQLDuetInMemoryCache")}
	})
	return _PLQLDuetInMemoryCacheClass
}

// GetPLQLDuetInMemoryCacheClass returns the class object for PLQLDuetInMemoryCache.
func GetPLQLDuetInMemoryCacheClass() PLQLDuetInMemoryCacheClass {
	return getPLQLDuetInMemoryCacheClass()
}

type PLQLDuetInMemoryCacheClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLQLDuetInMemoryCacheClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLQLDuetInMemoryCacheClass) Alloc() PLQLDuetInMemoryCache {
	rv := objc.SendIfResponds[PLQLDuetInMemoryCache](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLQLDuetInMemoryCache.AddDataWithCellInWithCellOutWithWifiInWithWifiOut]
//   - [PLQLDuetInMemoryCache.AddStartEventWithArgs]
//   - [PLQLDuetInMemoryCache.AddStopEventWithArgs]
//   - [PLQLDuetInMemoryCache.CellIn]
//   - [PLQLDuetInMemoryCache.SetCellIn]
//   - [PLQLDuetInMemoryCache.CellOut]
//   - [PLQLDuetInMemoryCache.SetCellOut]
//   - [PLQLDuetInMemoryCache.ClearStop]
//   - [PLQLDuetInMemoryCache.IsStartPresent]
//   - [PLQLDuetInMemoryCache.IsStopPresent]
//   - [PLQLDuetInMemoryCache.RefCount]
//   - [PLQLDuetInMemoryCache.SetRefCount]
//   - [PLQLDuetInMemoryCache.StartArgs]
//   - [PLQLDuetInMemoryCache.SetStartArgs]
//   - [PLQLDuetInMemoryCache.StartTime]
//   - [PLQLDuetInMemoryCache.SetStartTime]
//   - [PLQLDuetInMemoryCache.StopArgs]
//   - [PLQLDuetInMemoryCache.SetStopArgs]
//   - [PLQLDuetInMemoryCache.StopTime]
//   - [PLQLDuetInMemoryCache.SetStopTime]
//   - [PLQLDuetInMemoryCache.UpdateDataStats]
//   - [PLQLDuetInMemoryCache.WifiIn]
//   - [PLQLDuetInMemoryCache.SetWifiIn]
//   - [PLQLDuetInMemoryCache.WifiOut]
//   - [PLQLDuetInMemoryCache.SetWifiOut]
//   - [PLQLDuetInMemoryCache.InitWithStartTimeWithStartargs]
type PLQLDuetInMemoryCache struct {
	objectivec.Object
}

// PLQLDuetInMemoryCacheFromID constructs a [PLQLDuetInMemoryCache] from an objc.ID.
func PLQLDuetInMemoryCacheFromID(id objc.ID) PLQLDuetInMemoryCache {
	return PLQLDuetInMemoryCache{objectivec.Object{ID: id}}
}

// Ensure PLQLDuetInMemoryCache implements IPLQLDuetInMemoryCache.
var _ IPLQLDuetInMemoryCache = PLQLDuetInMemoryCache{}

// An interface definition for the [PLQLDuetInMemoryCache] class.
//
// # Methods
//
//   - [IPLQLDuetInMemoryCache.AddDataWithCellInWithCellOutWithWifiInWithWifiOut]
//   - [IPLQLDuetInMemoryCache.AddStartEventWithArgs]
//   - [IPLQLDuetInMemoryCache.AddStopEventWithArgs]
//   - [IPLQLDuetInMemoryCache.CellIn]
//   - [IPLQLDuetInMemoryCache.SetCellIn]
//   - [IPLQLDuetInMemoryCache.CellOut]
//   - [IPLQLDuetInMemoryCache.SetCellOut]
//   - [IPLQLDuetInMemoryCache.ClearStop]
//   - [IPLQLDuetInMemoryCache.IsStartPresent]
//   - [IPLQLDuetInMemoryCache.IsStopPresent]
//   - [IPLQLDuetInMemoryCache.RefCount]
//   - [IPLQLDuetInMemoryCache.SetRefCount]
//   - [IPLQLDuetInMemoryCache.StartArgs]
//   - [IPLQLDuetInMemoryCache.SetStartArgs]
//   - [IPLQLDuetInMemoryCache.StartTime]
//   - [IPLQLDuetInMemoryCache.SetStartTime]
//   - [IPLQLDuetInMemoryCache.StopArgs]
//   - [IPLQLDuetInMemoryCache.SetStopArgs]
//   - [IPLQLDuetInMemoryCache.StopTime]
//   - [IPLQLDuetInMemoryCache.SetStopTime]
//   - [IPLQLDuetInMemoryCache.UpdateDataStats]
//   - [IPLQLDuetInMemoryCache.WifiIn]
//   - [IPLQLDuetInMemoryCache.SetWifiIn]
//   - [IPLQLDuetInMemoryCache.WifiOut]
//   - [IPLQLDuetInMemoryCache.SetWifiOut]
//   - [IPLQLDuetInMemoryCache.InitWithStartTimeWithStartargs]
type IPLQLDuetInMemoryCache interface {
	objectivec.IObject

	// Topic: Methods

	AddDataWithCellInWithCellOutWithWifiInWithWifiOut(in float64, out float64, in2 float64, out2 float64)
	AddStartEventWithArgs(event float64, args objectivec.IObject)
	AddStopEventWithArgs(event float64, args objectivec.IObject)
	CellIn() float64
	SetCellIn(value float64)
	CellOut() float64
	SetCellOut(value float64)
	ClearStop()
	IsStartPresent() bool
	IsStopPresent() bool
	RefCount() int32
	SetRefCount(value int32)
	StartArgs() foundation.INSDictionary
	SetStartArgs(value foundation.INSDictionary)
	StartTime() float64
	SetStartTime(value float64)
	StopArgs() foundation.INSDictionary
	SetStopArgs(value foundation.INSDictionary)
	StopTime() float64
	SetStopTime(value float64)
	UpdateDataStats(stats objectivec.IObject)
	WifiIn() float64
	SetWifiIn(value float64)
	WifiOut() float64
	SetWifiOut(value float64)
	InitWithStartTimeWithStartargs(time float64, startargs objectivec.IObject) PLQLDuetInMemoryCache
}

// Init initializes the instance.
func (p PLQLDuetInMemoryCache) Init() PLQLDuetInMemoryCache {
	rv := objc.SendIfResponds[PLQLDuetInMemoryCache](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLQLDuetInMemoryCache) Autorelease() PLQLDuetInMemoryCache {
	rv := objc.SendIfResponds[PLQLDuetInMemoryCache](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLQLDuetInMemoryCache creates a new PLQLDuetInMemoryCache instance.
func NewPLQLDuetInMemoryCache() PLQLDuetInMemoryCache {
	class := getPLQLDuetInMemoryCacheClass()
	rv := objc.SendIfResponds[PLQLDuetInMemoryCache](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLQLDuetInMemoryCacheWithStartTimeWithStartargs(time float64, startargs objectivec.IObject) PLQLDuetInMemoryCache {
	instance := getPLQLDuetInMemoryCacheClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStartTime:withStartargs:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLQLDuetInMemoryCache{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStartTime:withStartargs:"), time, startargs)
	return PLQLDuetInMemoryCacheFromID(rv)
}

func (p PLQLDuetInMemoryCache) AddDataWithCellInWithCellOutWithWifiInWithWifiOut(in float64, out float64, in2 float64, out2 float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("addDataWithCellIn:withCellOut:withWifiIn:withWifiOut:"), in, out, in2, out2)
}
func (p PLQLDuetInMemoryCache) AddStartEventWithArgs(event float64, args objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("addStartEvent:withArgs:"), event, args)
}
func (p PLQLDuetInMemoryCache) AddStopEventWithArgs(event float64, args objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("addStopEvent:withArgs:"), event, args)
}
func (p PLQLDuetInMemoryCache) ClearStop() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("clearStop"))
}
func (p PLQLDuetInMemoryCache) IsStartPresent() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isStartPresent"))
	return rv
}
func (p PLQLDuetInMemoryCache) IsStopPresent() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isStopPresent"))
	return rv
}
func (p PLQLDuetInMemoryCache) UpdateDataStats(stats objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("updateDataStats:"), stats)
}
func (p PLQLDuetInMemoryCache) InitWithStartTimeWithStartargs(time float64, startargs objectivec.IObject) PLQLDuetInMemoryCache {
	rv := objc.SendIfResponds[PLQLDuetInMemoryCache](p.ID, objc.Sel("initWithStartTime:withStartargs:"), time, startargs)
	return rv
}

func (p PLQLDuetInMemoryCache) CellIn() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("cellIn"))
	return rv
}
func (p PLQLDuetInMemoryCache) SetCellIn(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCellIn:"), value)
}
func (p PLQLDuetInMemoryCache) CellOut() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("cellOut"))
	return rv
}
func (p PLQLDuetInMemoryCache) SetCellOut(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCellOut:"), value)
}
func (p PLQLDuetInMemoryCache) RefCount() int32 {
	rv := objc.SendIfResponds[int32](p.ID, objc.Sel("refCount"))
	return rv
}
func (p PLQLDuetInMemoryCache) SetRefCount(value int32) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setRefCount:"), value)
}
func (p PLQLDuetInMemoryCache) StartArgs() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("startArgs"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLQLDuetInMemoryCache) SetStartArgs(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStartArgs:"), value)
}
func (p PLQLDuetInMemoryCache) StartTime() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("startTime"))
	return rv
}
func (p PLQLDuetInMemoryCache) SetStartTime(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStartTime:"), value)
}
func (p PLQLDuetInMemoryCache) StopArgs() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stopArgs"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLQLDuetInMemoryCache) SetStopArgs(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStopArgs:"), value)
}
func (p PLQLDuetInMemoryCache) StopTime() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("stopTime"))
	return rv
}
func (p PLQLDuetInMemoryCache) SetStopTime(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStopTime:"), value)
}
func (p PLQLDuetInMemoryCache) WifiIn() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("wifiIn"))
	return rv
}
func (p PLQLDuetInMemoryCache) SetWifiIn(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setWifiIn:"), value)
}
func (p PLQLDuetInMemoryCache) WifiOut() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("wifiOut"))
	return rv
}
func (p PLQLDuetInMemoryCache) SetWifiOut(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setWifiOut:"), value)
}
