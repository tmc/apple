// Code generated from Apple documentation for gpurawcounter. DO NOT EDIT.

package gpurawcounter

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GPURawCounterSourceGroup] class.
var (
	_GPURawCounterSourceGroupClass     GPURawCounterSourceGroupClass
	_GPURawCounterSourceGroupClassOnce sync.Once
)

func getGPURawCounterSourceGroupClass() GPURawCounterSourceGroupClass {
	_GPURawCounterSourceGroupClassOnce.Do(func() {
		_GPURawCounterSourceGroupClass = GPURawCounterSourceGroupClass{class: objc.GetClass("_GPURawCounterSourceGroup")}
	})
	return _GPURawCounterSourceGroupClass
}

// GetGPURawCounterSourceGroupClass returns the class object for _GPURawCounterSourceGroup.
func GetGPURawCounterSourceGroupClass() GPURawCounterSourceGroupClass {
	return getGPURawCounterSourceGroupClass()
}

type GPURawCounterSourceGroupClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GPURawCounterSourceGroupClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GPURawCounterSourceGroupClass) Alloc() GPURawCounterSourceGroup {
	rv := objc.SendIfResponds[GPURawCounterSourceGroup](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GPURawCounterSourceGroup.AcceleratorPort]
//   - [GPURawCounterSourceGroup.Features]
//   - [GPURawCounterSourceGroup.Name]
//   - [GPURawCounterSourceGroup.Options]
//   - [GPURawCounterSourceGroup.SetOptions]
//   - [GPURawCounterSourceGroup.SampleMarker]
//   - [GPURawCounterSourceGroup.SourceList]
//   - [GPURawCounterSourceGroup.StartSampling]
//   - [GPURawCounterSourceGroup.StartSamplingWithError]
//   - [GPURawCounterSourceGroup.StopSampling]
//   - [GPURawCounterSourceGroup.StopSamplingWithError]
//   - [GPURawCounterSourceGroup.SubDivideCounterListWithOptions]
//   - [GPURawCounterSourceGroup.InitWithAcceleratorPort]
//   - [GPURawCounterSourceGroup.DebugDescription]
//   - [GPURawCounterSourceGroup.Description]
//   - [GPURawCounterSourceGroup.Hash]
//   - [GPURawCounterSourceGroup.Superclass]
type GPURawCounterSourceGroup struct {
	objectivec.Object
}

// GPURawCounterSourceGroupFromID constructs a [GPURawCounterSourceGroup] from an objc.ID.
func GPURawCounterSourceGroupFromID(id objc.ID) GPURawCounterSourceGroup {
	return GPURawCounterSourceGroup{objectivec.Object{ID: id}}
}

// Ensure GPURawCounterSourceGroup implements IGPURawCounterSourceGroup.
var _ IGPURawCounterSourceGroup = GPURawCounterSourceGroup{}

// An interface definition for the [GPURawCounterSourceGroup] class.
//
// # Methods
//
//   - [IGPURawCounterSourceGroup.AcceleratorPort]
//   - [IGPURawCounterSourceGroup.Features]
//   - [IGPURawCounterSourceGroup.Name]
//   - [IGPURawCounterSourceGroup.Options]
//   - [IGPURawCounterSourceGroup.SetOptions]
//   - [IGPURawCounterSourceGroup.SampleMarker]
//   - [IGPURawCounterSourceGroup.SourceList]
//   - [IGPURawCounterSourceGroup.StartSampling]
//   - [IGPURawCounterSourceGroup.StartSamplingWithError]
//   - [IGPURawCounterSourceGroup.StopSampling]
//   - [IGPURawCounterSourceGroup.StopSamplingWithError]
//   - [IGPURawCounterSourceGroup.SubDivideCounterListWithOptions]
//   - [IGPURawCounterSourceGroup.InitWithAcceleratorPort]
//   - [IGPURawCounterSourceGroup.DebugDescription]
//   - [IGPURawCounterSourceGroup.Description]
//   - [IGPURawCounterSourceGroup.Hash]
//   - [IGPURawCounterSourceGroup.Superclass]
type IGPURawCounterSourceGroup interface {
	objectivec.IObject

	// Topic: Methods

	AcceleratorPort() uint32
	Features() foundation.INSDictionary
	Name() string
	Options() foundation.INSDictionary
	SetOptions(value foundation.INSDictionary)
	SampleMarker() uint64
	SourceList() foundation.INSArray
	StartSampling() bool
	StartSamplingWithError() (bool, error)
	StopSampling() bool
	StopSamplingWithError() (bool, error)
	SubDivideCounterListWithOptions(list objectivec.IObject, options objectivec.IObject) objectivec.IObject
	InitWithAcceleratorPort(port uint32) GPURawCounterSourceGroup
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (g GPURawCounterSourceGroup) Init() GPURawCounterSourceGroup {
	rv := objc.SendIfResponds[GPURawCounterSourceGroup](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GPURawCounterSourceGroup) Autorelease() GPURawCounterSourceGroup {
	rv := objc.SendIfResponds[GPURawCounterSourceGroup](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGPURawCounterSourceGroup creates a new GPURawCounterSourceGroup instance.
func NewGPURawCounterSourceGroup() GPURawCounterSourceGroup {
	class := getGPURawCounterSourceGroupClass()
	rv := objc.SendIfResponds[GPURawCounterSourceGroup](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGPURawCounterSourceGroupWithAcceleratorPort(port uint32) GPURawCounterSourceGroup {
	instance := getGPURawCounterSourceGroupClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithAcceleratorPort:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GPURawCounterSourceGroup{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithAcceleratorPort:"), port)
	return GPURawCounterSourceGroupFromID(rv)
}

func (g GPURawCounterSourceGroup) StartSampling() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("startSampling"))
	return rv
}
func (g GPURawCounterSourceGroup) StartSamplingWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("startSamplingWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("startSamplingWithError: returned NO with nil NSError")
	}
	return rv, nil

}
func (g GPURawCounterSourceGroup) StopSampling() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("stopSampling"))
	return rv
}
func (g GPURawCounterSourceGroup) StopSamplingWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("stopSamplingWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("stopSamplingWithError: returned NO with nil NSError")
	}
	return rv, nil

}
func (g GPURawCounterSourceGroup) SubDivideCounterListWithOptions(list objectivec.IObject, options objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("subDivideCounterList:withOptions:"), list, options)
	return objectivec.Object{ID: rv}
}
func (g GPURawCounterSourceGroup) InitWithAcceleratorPort(port uint32) GPURawCounterSourceGroup {
	rv := objc.SendIfResponds[GPURawCounterSourceGroup](g.ID, objc.Sel("initWithAcceleratorPort:"), port)
	return rv
}

func (g GPURawCounterSourceGroup) AcceleratorPort() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("acceleratorPort"))
	return rv
}
func (g GPURawCounterSourceGroup) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (g GPURawCounterSourceGroup) Description() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (g GPURawCounterSourceGroup) Features() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("features"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (g GPURawCounterSourceGroup) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("hash"))
	return rv
}
func (g GPURawCounterSourceGroup) Name() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (g GPURawCounterSourceGroup) Options() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("options"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (g GPURawCounterSourceGroup) SetOptions(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOptions:"), value)
}
func (g GPURawCounterSourceGroup) SampleMarker() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("sampleMarker"))
	return rv
}
func (g GPURawCounterSourceGroup) SourceList() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sourceList"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GPURawCounterSourceGroup) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](g.ID, objc.Sel("superclass"))
	return rv
}
