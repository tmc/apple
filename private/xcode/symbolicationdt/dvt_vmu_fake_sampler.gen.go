// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUFakeSampler] class.
var (
	_DvtVMUFakeSamplerClass     DvtVMUFakeSamplerClass
	_DvtVMUFakeSamplerClassOnce sync.Once
)

func getDvtVMUFakeSamplerClass() DvtVMUFakeSamplerClass {
	_DvtVMUFakeSamplerClassOnce.Do(func() {
		_DvtVMUFakeSamplerClass = DvtVMUFakeSamplerClass{class: objc.GetClass("DVT_VMUFakeSampler")}
	})
	return _DvtVMUFakeSamplerClass
}

// GetDvtVMUFakeSamplerClass returns the class object for DVT_VMUFakeSampler.
func GetDvtVMUFakeSamplerClass() DvtVMUFakeSamplerClass {
	return getDvtVMUFakeSamplerClass()
}

type DvtVMUFakeSamplerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUFakeSamplerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUFakeSamplerClass) Alloc() DvtVMUFakeSampler {
	rv := objc.SendIfResponds[DvtVMUFakeSampler](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUFakeSampler.InitWithProcessObjectGraph]
type DvtVMUFakeSampler struct {
	DvtVMUSampler
}

// DvtVMUFakeSamplerFromID constructs a [DvtVMUFakeSampler] from an objc.ID.
func DvtVMUFakeSamplerFromID(id objc.ID) DvtVMUFakeSampler {
	return DvtVMUFakeSampler{DvtVMUSampler: DvtVMUSamplerFromID(id)}
}

// DVT_VMUFakeSamplerFromID is an alias for [DvtVMUFakeSamplerFromID] for cross-framework compatibility.
func DVT_VMUFakeSamplerFromID(id objc.ID) DvtVMUFakeSampler { return DvtVMUFakeSamplerFromID(id) }

// Ensure DvtVMUFakeSampler implements IDvtVMUFakeSampler.
var _ IDvtVMUFakeSampler = DvtVMUFakeSampler{}

// An interface definition for the [DvtVMUFakeSampler] class.
//
// # Methods
//
//   - [IDvtVMUFakeSampler.InitWithProcessObjectGraph]
type IDvtVMUFakeSampler interface {
	IDvtVMUSampler

	// Topic: Methods

	InitWithProcessObjectGraph(graph objectivec.IObject) DvtVMUFakeSampler
}

// Init initializes the instance.
func (d DvtVMUFakeSampler) Init() DvtVMUFakeSampler {
	rv := objc.SendIfResponds[DvtVMUFakeSampler](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUFakeSampler) Autorelease() DvtVMUFakeSampler {
	rv := objc.SendIfResponds[DvtVMUFakeSampler](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUFakeSampler creates a new DvtVMUFakeSampler instance.
func NewDvtVMUFakeSampler() DvtVMUFakeSampler {
	class := getDvtVMUFakeSamplerClass()
	rv := objc.SendIfResponds[DvtVMUFakeSampler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUFakeSamplerWithPID(pid int32) DvtVMUFakeSampler {
	instance := getDvtVMUFakeSamplerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPID:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUFakeSampler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPID:"), pid)
	return DvtVMUFakeSamplerFromID(rv)
}

func NewDvtVMUFakeSamplerWithPIDOptions(pid int32, options uint64) DvtVMUFakeSampler {
	instance := getDvtVMUFakeSamplerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPID:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUFakeSampler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPID:options:"), pid, options)
	return DvtVMUFakeSamplerFromID(rv)
}

func NewDvtVMUFakeSamplerWithPIDOrTaskOptions(pid int32, task uint32, options uint64) DvtVMUFakeSampler {
	instance := getDvtVMUFakeSamplerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPID:orTask:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUFakeSampler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPID:orTask:options:"), pid, task, options)
	return DvtVMUFakeSamplerFromID(rv)
}

func NewDvtVMUFakeSamplerWithPIDTaskProcessNameIs64BitOptions(pid int32, task uint32, name objectivec.IObject, bit bool, options uint64) DvtVMUFakeSampler {
	instance := getDvtVMUFakeSamplerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPID:task:processName:is64Bit:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUFakeSampler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPID:task:processName:is64Bit:options:"), pid, task, name, bit, options)
	return DvtVMUFakeSamplerFromID(rv)
}

func NewDvtVMUFakeSamplerWithProcessObjectGraph(graph objectivec.IObject) DvtVMUFakeSampler {
	instance := getDvtVMUFakeSamplerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithProcessObjectGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUFakeSampler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithProcessObjectGraph:"), graph)
	return DvtVMUFakeSamplerFromID(rv)
}

func NewDvtVMUFakeSamplerWithTask(task uint32) DvtVMUFakeSampler {
	instance := getDvtVMUFakeSamplerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUFakeSampler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:"), task)
	return DvtVMUFakeSamplerFromID(rv)
}

func NewDvtVMUFakeSamplerWithTaskOptions(task uint32, options uint64) DvtVMUFakeSampler {
	instance := getDvtVMUFakeSamplerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUFakeSampler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:options:"), task, options)
	return DvtVMUFakeSamplerFromID(rv)
}

func (d DvtVMUFakeSampler) InitWithProcessObjectGraph(graph objectivec.IObject) DvtVMUFakeSampler {
	rv := objc.SendIfResponds[DvtVMUFakeSampler](d.ID, objc.Sel("initWithProcessObjectGraph:"), graph)
	return rv
}
