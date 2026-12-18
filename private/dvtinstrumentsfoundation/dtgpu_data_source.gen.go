// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTGPUDataSource] class.
var (
	_DTGPUDataSourceClass     DTGPUDataSourceClass
	_DTGPUDataSourceClassOnce sync.Once
)

func getDTGPUDataSourceClass() DTGPUDataSourceClass {
	_DTGPUDataSourceClassOnce.Do(func() {
		_DTGPUDataSourceClass = DTGPUDataSourceClass{class: objc.GetClass("DTGPUDataSource")}
	})
	return _DTGPUDataSourceClass
}

// GetDTGPUDataSourceClass returns the class object for DTGPUDataSource.
func GetDTGPUDataSourceClass() DTGPUDataSourceClass {
	return getDTGPUDataSourceClass()
}

type DTGPUDataSourceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTGPUDataSourceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTGPUDataSourceClass) Alloc() DTGPUDataSource {
	rv := objc.SendIfResponds[DTGPUDataSource](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTGPUDataSource._queryDisplayInfoDict]
//   - [DTGPUDataSource._sampleCounters]
//   - [DTGPUDataSource.CollectingProfile]
//   - [DTGPUDataSource.ConfigureIntervalWindowLimit]
//   - [DTGPUDataSource.CurrentConsistentGPUPerformanceState]
//   - [DTGPUDataSource.Delegate]
//   - [DTGPUDataSource.SetDelegate]
//   - [DTGPUDataSource.Device]
//   - [DTGPUDataSource.DeviceInfoDict]
//   - [DTGPUDataSource.DeviceName]
//   - [DTGPUDataSource.DisableConsistentGPUPerformanceState]
//   - [DTGPUDataSource.EnableCliquePositionTracing]
//   - [DTGPUDataSource.EnableConsistentGPUPerformanceState]
//   - [DTGPUDataSource.EnableShaderProfiler]
//   - [DTGPUDataSource.GetRemainingData]
//   - [DTGPUDataSource.MinSampleInterval]
//   - [DTGPUDataSource.OverideAPSConfig]
//   - [DTGPUDataSource.Reset]
//   - [DTGPUDataSource.Run]
//   - [DTGPUDataSource.SetAPSCounterConfig]
//   - [DTGPUDataSource.Stop]
//   - [DTGPUDataSource.SupportedCounterProfiles]
//   - [DTGPUDataSource.TimestampOfFirstSample]
//   - [DTGPUDataSource.WindowLimit]
//   - [DTGPUDataSource.InitWithImportAPSDataPathWorkQueue]
//   - [DTGPUDataSource.InitWithMTLDeviceWorkQueue]
type DTGPUDataSource struct {
	objectivec.Object
}

// DTGPUDataSourceFromID constructs a [DTGPUDataSource] from an objc.ID.
func DTGPUDataSourceFromID(id objc.ID) DTGPUDataSource {
	return DTGPUDataSource{objectivec.Object{ID: id}}
}

// Ensure DTGPUDataSource implements IDTGPUDataSource.
var _ IDTGPUDataSource = DTGPUDataSource{}

// An interface definition for the [DTGPUDataSource] class.
//
// # Methods
//
//   - [IDTGPUDataSource._queryDisplayInfoDict]
//   - [IDTGPUDataSource._sampleCounters]
//   - [IDTGPUDataSource.CollectingProfile]
//   - [IDTGPUDataSource.ConfigureIntervalWindowLimit]
//   - [IDTGPUDataSource.CurrentConsistentGPUPerformanceState]
//   - [IDTGPUDataSource.Delegate]
//   - [IDTGPUDataSource.SetDelegate]
//   - [IDTGPUDataSource.Device]
//   - [IDTGPUDataSource.DeviceInfoDict]
//   - [IDTGPUDataSource.DeviceName]
//   - [IDTGPUDataSource.DisableConsistentGPUPerformanceState]
//   - [IDTGPUDataSource.EnableCliquePositionTracing]
//   - [IDTGPUDataSource.EnableConsistentGPUPerformanceState]
//   - [IDTGPUDataSource.EnableShaderProfiler]
//   - [IDTGPUDataSource.GetRemainingData]
//   - [IDTGPUDataSource.MinSampleInterval]
//   - [IDTGPUDataSource.OverideAPSConfig]
//   - [IDTGPUDataSource.Reset]
//   - [IDTGPUDataSource.Run]
//   - [IDTGPUDataSource.SetAPSCounterConfig]
//   - [IDTGPUDataSource.Stop]
//   - [IDTGPUDataSource.SupportedCounterProfiles]
//   - [IDTGPUDataSource.TimestampOfFirstSample]
//   - [IDTGPUDataSource.WindowLimit]
//   - [IDTGPUDataSource.InitWithImportAPSDataPathWorkQueue]
//   - [IDTGPUDataSource.InitWithMTLDeviceWorkQueue]
type IDTGPUDataSource interface {
	objectivec.IObject

	// Topic: Methods

	_queryDisplayInfoDict() objectivec.IObject
	_sampleCounters()
	CollectingProfile() IDTGPUCounterProfile
	ConfigureIntervalWindowLimit(configure uint32, interval uint64, limit uint64) objectivec.IObject
	CurrentConsistentGPUPerformanceState() objectivec.IObject
	Delegate() unsafe.Pointer
	SetDelegate(value unsafe.Pointer)
	Device() unsafe.Pointer
	DeviceInfoDict() foundation.INSDictionary
	DeviceName() string
	DisableConsistentGPUPerformanceState() objectivec.IObject
	EnableCliquePositionTracing(tracing bool)
	EnableConsistentGPUPerformanceState(state uint64) bool
	EnableShaderProfiler(profiler bool)
	GetRemainingData(data VoidHandler)
	MinSampleInterval() uint64
	OverideAPSConfig(aPSConfig objectivec.IObject)
	Reset()
	Run() bool
	SetAPSCounterConfig(config objectivec.IObject)
	Stop()
	SupportedCounterProfiles() foundation.INSArray
	TimestampOfFirstSample() uint64
	WindowLimit() uint64
	InitWithImportAPSDataPathWorkQueue(path objectivec.IObject, queue objectivec.IObject) DTGPUDataSource
	InitWithMTLDeviceWorkQueue(mTLDevice objectivec.IObject, queue objectivec.IObject) DTGPUDataSource
}

// Init initializes the instance.
func (d DTGPUDataSource) Init() DTGPUDataSource {
	rv := objc.SendIfResponds[DTGPUDataSource](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTGPUDataSource) Autorelease() DTGPUDataSource {
	rv := objc.SendIfResponds[DTGPUDataSource](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTGPUDataSource creates a new DTGPUDataSource instance.
func NewDTGPUDataSource() DTGPUDataSource {
	class := getDTGPUDataSourceClass()
	rv := objc.SendIfResponds[DTGPUDataSource](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTGPUDataSourceWithImportAPSDataPathWorkQueue(path objectivec.IObject, queue objectivec.IObject) DTGPUDataSource {
	instance := getDTGPUDataSourceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithImportAPSDataPath:workQueue:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTGPUDataSource{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithImportAPSDataPath:workQueue:"), path, queue)
	return DTGPUDataSourceFromID(rv)
}

func NewDTGPUDataSourceWithMTLDeviceWorkQueue(mTLDevice objectivec.IObject, queue objectivec.IObject) DTGPUDataSource {
	instance := getDTGPUDataSourceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithMTLDevice:workQueue:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTGPUDataSource{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMTLDevice:workQueue:"), mTLDevice, queue)
	return DTGPUDataSourceFromID(rv)
}

func (d DTGPUDataSource) _queryDisplayInfoDict() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_queryDisplayInfoDict"))
	return objectivec.Object{ID: rv}
}

// QueryDisplayInfoDict is an exported wrapper for the private method _queryDisplayInfoDict.
func (d DTGPUDataSource) QueryDisplayInfoDict() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_queryDisplayInfoDict")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_queryDisplayInfoDict"}
		return nil, err
	}
	return d._queryDisplayInfoDict(), nil
}

// CanQueryDisplayInfoDict reports whether the receiver responds to the private selector _queryDisplayInfoDict.
func (d DTGPUDataSource) CanQueryDisplayInfoDict() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_queryDisplayInfoDict"))
}
func (d DTGPUDataSource) _sampleCounters() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_sampleCounters"))
}

// SampleCounters is an exported wrapper for the private method _sampleCounters.
func (d DTGPUDataSource) SampleCounters() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_sampleCounters")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_sampleCounters"}
		return err
	}
	d._sampleCounters()
	return nil
}

// CanSampleCounters reports whether the receiver responds to the private selector _sampleCounters.
func (d DTGPUDataSource) CanSampleCounters() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_sampleCounters"))
}
func (d DTGPUDataSource) ConfigureIntervalWindowLimit(configure uint32, interval uint64, limit uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("configure:interval:windowLimit:"), configure, interval, limit)
	return objectivec.Object{ID: rv}
}
func (d DTGPUDataSource) CurrentConsistentGPUPerformanceState() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("currentConsistentGPUPerformanceState"))
	return objectivec.Object{ID: rv}
}
func (d DTGPUDataSource) DisableConsistentGPUPerformanceState() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("disableConsistentGPUPerformanceState"))
	return objectivec.Object{ID: rv}
}
func (d DTGPUDataSource) EnableCliquePositionTracing(tracing bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enableCliquePositionTracing:"), tracing)
}
func (d DTGPUDataSource) EnableConsistentGPUPerformanceState(state uint64) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("enableConsistentGPUPerformanceState:"), state)
	return rv
}
func (d DTGPUDataSource) EnableShaderProfiler(profiler bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enableShaderProfiler:"), profiler)
}
func (d DTGPUDataSource) GetRemainingData(data VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(data)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("getRemainingData:"), _block0)
}
func (d DTGPUDataSource) OverideAPSConfig(aPSConfig objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("overideAPSConfig:"), aPSConfig)
}
func (d DTGPUDataSource) Reset() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("reset"))
}
func (d DTGPUDataSource) Run() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("run"))
	return rv
}
func (d DTGPUDataSource) SetAPSCounterConfig(config objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAPSCounterConfig:"), config)
}
func (d DTGPUDataSource) Stop() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("stop"))
}
func (d DTGPUDataSource) TimestampOfFirstSample() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("timestampOfFirstSample"))
	return rv
}
func (d DTGPUDataSource) InitWithImportAPSDataPathWorkQueue(path objectivec.IObject, queue objectivec.IObject) DTGPUDataSource {
	rv := objc.SendIfResponds[DTGPUDataSource](d.ID, objc.Sel("initWithImportAPSDataPath:workQueue:"), path, queue)
	return rv
}
func (d DTGPUDataSource) InitWithMTLDeviceWorkQueue(mTLDevice objectivec.IObject, queue objectivec.IObject) DTGPUDataSource {
	rv := objc.SendIfResponds[DTGPUDataSource](d.ID, objc.Sel("initWithMTLDevice:workQueue:"), mTLDevice, queue)
	return rv
}

func (d DTGPUDataSource) CollectingProfile() IDTGPUCounterProfile {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("collectingProfile"))
	return DTGPUCounterProfileFromID(objc.ID(rv))
}
func (d DTGPUDataSource) Delegate() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("delegate"))
	return rv
}
func (d DTGPUDataSource) SetDelegate(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDelegate:"), value)
}
func (d DTGPUDataSource) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("device"))
	return rv
}
func (d DTGPUDataSource) DeviceInfoDict() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("deviceInfoDict"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DTGPUDataSource) DeviceName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("deviceName"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTGPUDataSource) MinSampleInterval() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("minSampleInterval"))
	return rv
}
func (d DTGPUDataSource) SupportedCounterProfiles() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("supportedCounterProfiles"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DTGPUDataSource) WindowLimit() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("windowLimit"))
	return rv
}

// GetRemainingDataSync is a synchronous wrapper around [DTGPUDataSource.GetRemainingData].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTGPUDataSource) GetRemainingDataSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.GetRemainingData(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
