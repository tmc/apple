// Code generated from Apple documentation for espresso. DO NOT EDIT.

package espresso

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [EspressoContext] class.
var (
	_EspressoContextClass     EspressoContextClass
	_EspressoContextClassOnce sync.Once
)

func getEspressoContextClass() EspressoContextClass {
	_EspressoContextClassOnce.Do(func() {
		_EspressoContextClass = EspressoContextClass{class: objc.GetClass("EspressoContext")}
	})
	return _EspressoContextClass
}

// GetEspressoContextClass returns the class object for EspressoContext.
func GetEspressoContextClass() EspressoContextClass {
	return getEspressoContextClass()
}

type EspressoContextClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ec EspressoContextClass) Class() objc.Class {
	return ec.class
}

// Alloc allocates memory for a new instance of the class.
func (ec EspressoContextClass) Alloc() EspressoContext {
	rv := objc.SendIfResponds[EspressoContext](objc.ID(ec.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [EspressoContext.Platform]
//   - [EspressoContext.Set_priorityLow_priority_max_ms_per_command_bufferGpu_priority]
//   - [EspressoContext.InitWithDeviceAndWisdomParams]
//   - [EspressoContext.InitWithNetworkContext]
//   - [EspressoContext.InitWithPlatform]
type EspressoContext struct {
	objectivec.Object
}

// EspressoContextFromID constructs a [EspressoContext] from an objc.ID.
func EspressoContextFromID(id objc.ID) EspressoContext {
	return EspressoContext{objectivec.Object{ID: id}}
}

// Ensure EspressoContext implements IEspressoContext.
var _ IEspressoContext = EspressoContext{}

// An interface definition for the [EspressoContext] class.
//
// # Methods
//
//   - [IEspressoContext.Platform]
//   - [IEspressoContext.Set_priorityLow_priority_max_ms_per_command_bufferGpu_priority]
//   - [IEspressoContext.InitWithDeviceAndWisdomParams]
//   - [IEspressoContext.InitWithNetworkContext]
//   - [IEspressoContext.InitWithPlatform]
type IEspressoContext interface {
	objectivec.IObject

	// Topic: Methods

	Platform() int32
	Set_priorityLow_priority_max_ms_per_command_bufferGpu_priority(set_priority bool, low_priority_max_ms_per_command_buffer float32, gpu_priority uint32)
	InitWithDeviceAndWisdomParams(device objectivec.IObject, params objectivec.IObject) EspressoContext
	InitWithNetworkContext(context objectivec.IObject) EspressoContext
	InitWithPlatform(platform int32) EspressoContext
}

// Init initializes the instance.
func (e EspressoContext) Init() EspressoContext {
	rv := objc.SendIfResponds[EspressoContext](e.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (e EspressoContext) Autorelease() EspressoContext {
	rv := objc.SendIfResponds[EspressoContext](e.ID, objc.Sel("autorelease"))
	return rv
}

// NewEspressoContext creates a new EspressoContext instance.
func NewEspressoContext() EspressoContext {
	class := getEspressoContextClass()
	rv := objc.SendIfResponds[EspressoContext](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewEspressoContextWithDeviceAndWisdomParams(device objectivec.IObject, params objectivec.IObject) EspressoContext {
	instance := getEspressoContextClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDevice:andWisdomParams:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return EspressoContext{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:andWisdomParams:"), device, params)
	return EspressoContextFromID(rv)
}

func NewEspressoContextWithNetworkContext(context objectivec.IObject) EspressoContext {
	instance := getEspressoContextClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithNetworkContext:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return EspressoContext{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNetworkContext:"), context)
	return EspressoContextFromID(rv)
}

func NewEspressoContextWithPlatform(platform int32) EspressoContext {
	instance := getEspressoContextClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPlatform:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return EspressoContext{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlatform:"), platform)
	return EspressoContextFromID(rv)
}

func (e EspressoContext) Set_priorityLow_priority_max_ms_per_command_bufferGpu_priority(set_priority bool, low_priority_max_ms_per_command_buffer float32, gpu_priority uint32) {
	objc.SendIfResponds[struct{}](e.ID, objc.Sel("set_priority:low_priority_max_ms_per_command_buffer:gpu_priority:"), set_priority, low_priority_max_ms_per_command_buffer, gpu_priority)
}
func (e EspressoContext) InitWithDeviceAndWisdomParams(device objectivec.IObject, params objectivec.IObject) EspressoContext {
	rv := objc.SendIfResponds[EspressoContext](e.ID, objc.Sel("initWithDevice:andWisdomParams:"), device, params)
	return rv
}
func (e EspressoContext) InitWithNetworkContext(context objectivec.IObject) EspressoContext {
	rv := objc.SendIfResponds[EspressoContext](e.ID, objc.Sel("initWithNetworkContext:"), context)
	return rv
}
func (e EspressoContext) InitWithPlatform(platform int32) EspressoContext {
	rv := objc.SendIfResponds[EspressoContext](e.ID, objc.Sel("initWithPlatform:"), platform)
	return rv
}

func (e EspressoContext) Platform() int32 {
	rv := objc.SendIfResponds[int32](e.ID, objc.Sel("platform"))
	return rv
}
