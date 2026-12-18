// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUFakeSampler] class.
var (
	_VMUFakeSamplerClass     VMUFakeSamplerClass
	_VMUFakeSamplerClassOnce sync.Once
)

func getVMUFakeSamplerClass() VMUFakeSamplerClass {
	_VMUFakeSamplerClassOnce.Do(func() {
		_VMUFakeSamplerClass = VMUFakeSamplerClass{class: objc.GetClass("VMUFakeSampler")}
	})
	return _VMUFakeSamplerClass
}

// GetVMUFakeSamplerClass returns the class object for VMUFakeSampler.
func GetVMUFakeSamplerClass() VMUFakeSamplerClass {
	return getVMUFakeSamplerClass()
}

type VMUFakeSamplerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUFakeSamplerClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUFakeSamplerClass) Alloc() VMUFakeSampler {
	rv := objc.SendIfResponds[VMUFakeSampler](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUFakeSampler.InitWithProcessObjectGraph]
type VMUFakeSampler struct {
	VMUSampler
}

// VMUFakeSamplerFromID constructs a [VMUFakeSampler] from an objc.ID.
func VMUFakeSamplerFromID(id objc.ID) VMUFakeSampler {
	return VMUFakeSampler{VMUSampler: VMUSamplerFromID(id)}
}

// Ensure VMUFakeSampler implements IVMUFakeSampler.
var _ IVMUFakeSampler = VMUFakeSampler{}

// An interface definition for the [VMUFakeSampler] class.
//
// # Methods
//
//   - [IVMUFakeSampler.InitWithProcessObjectGraph]
type IVMUFakeSampler interface {
	IVMUSampler

	// Topic: Methods

	InitWithProcessObjectGraph(graph objectivec.IObject) VMUFakeSampler
}

// Init initializes the instance.
func (v VMUFakeSampler) Init() VMUFakeSampler {
	rv := objc.SendIfResponds[VMUFakeSampler](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUFakeSampler) Autorelease() VMUFakeSampler {
	rv := objc.SendIfResponds[VMUFakeSampler](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUFakeSampler creates a new VMUFakeSampler instance.
func NewVMUFakeSampler() VMUFakeSampler {
	class := getVMUFakeSamplerClass()
	rv := objc.SendIfResponds[VMUFakeSampler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUFakeSamplerWithPID(pid int32) VMUFakeSampler {
	instance := getVMUFakeSamplerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPID:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUFakeSampler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPID:"), pid)
	return VMUFakeSamplerFromID(rv)
}

func NewVMUFakeSamplerWithPIDOptions(pid int32, options uint64) VMUFakeSampler {
	instance := getVMUFakeSamplerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPID:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUFakeSampler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPID:options:"), pid, options)
	return VMUFakeSamplerFromID(rv)
}

func NewVMUFakeSamplerWithPIDOrTaskOptions(pid int32, task uint32, options uint64) VMUFakeSampler {
	instance := getVMUFakeSamplerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPID:orTask:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUFakeSampler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPID:orTask:options:"), pid, task, options)
	return VMUFakeSamplerFromID(rv)
}

func NewVMUFakeSamplerWithPIDTaskProcessNameIs64BitOptions(pid int32, task uint32, name objectivec.IObject, bit bool, options uint64) VMUFakeSampler {
	instance := getVMUFakeSamplerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPID:task:processName:is64Bit:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUFakeSampler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPID:task:processName:is64Bit:options:"), pid, task, name, bit, options)
	return VMUFakeSamplerFromID(rv)
}

func NewVMUFakeSamplerWithProcessObjectGraph(graph objectivec.IObject) VMUFakeSampler {
	instance := getVMUFakeSamplerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithProcessObjectGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUFakeSampler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithProcessObjectGraph:"), graph)
	return VMUFakeSamplerFromID(rv)
}

func NewVMUFakeSamplerWithTask(task uint32) VMUFakeSampler {
	instance := getVMUFakeSamplerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUFakeSampler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:"), task)
	return VMUFakeSamplerFromID(rv)
}

func NewVMUFakeSamplerWithTaskOptions(task uint32, options uint64) VMUFakeSampler {
	instance := getVMUFakeSamplerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUFakeSampler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:options:"), task, options)
	return VMUFakeSamplerFromID(rv)
}

func (v VMUFakeSampler) InitWithProcessObjectGraph(graph objectivec.IObject) VMUFakeSampler {
	rv := objc.SendIfResponds[VMUFakeSampler](v.ID, objc.Sel("initWithProcessObjectGraph:"), graph)
	return rv
}
