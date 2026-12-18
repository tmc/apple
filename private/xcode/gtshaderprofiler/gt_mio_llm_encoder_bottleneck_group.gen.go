// Code generated from Apple documentation for gtshaderprofiler. DO NOT EDIT.

package gtshaderprofiler

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMioLLMEncoderBottleneckGroup] class.
var (
	_GTMioLLMEncoderBottleneckGroupClass     GTMioLLMEncoderBottleneckGroupClass
	_GTMioLLMEncoderBottleneckGroupClassOnce sync.Once
)

func getGTMioLLMEncoderBottleneckGroupClass() GTMioLLMEncoderBottleneckGroupClass {
	_GTMioLLMEncoderBottleneckGroupClassOnce.Do(func() {
		_GTMioLLMEncoderBottleneckGroupClass = GTMioLLMEncoderBottleneckGroupClass{class: objc.GetClass("GTMioLLMEncoderBottleneckGroup")}
	})
	return _GTMioLLMEncoderBottleneckGroupClass
}

// GetGTMioLLMEncoderBottleneckGroupClass returns the class object for GTMioLLMEncoderBottleneckGroup.
func GetGTMioLLMEncoderBottleneckGroupClass() GTMioLLMEncoderBottleneckGroupClass {
	return getGTMioLLMEncoderBottleneckGroupClass()
}

type GTMioLLMEncoderBottleneckGroupClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMioLLMEncoderBottleneckGroupClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMioLLMEncoderBottleneckGroupClass) Alloc() GTMioLLMEncoderBottleneckGroup {
	rv := objc.SendIfResponds[GTMioLLMEncoderBottleneckGroup](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMioLLMEncoderBottleneckGroup.BottleneckingBlockName]
//   - [GTMioLLMEncoderBottleneckGroup.Bottnecks]
//   - [GTMioLLMEncoderBottleneckGroup.InitWithBlockBottlenecks]
type GTMioLLMEncoderBottleneckGroup struct {
	objectivec.Object
}

// GTMioLLMEncoderBottleneckGroupFromID constructs a [GTMioLLMEncoderBottleneckGroup] from an objc.ID.
func GTMioLLMEncoderBottleneckGroupFromID(id objc.ID) GTMioLLMEncoderBottleneckGroup {
	return GTMioLLMEncoderBottleneckGroup{objectivec.Object{ID: id}}
}

// Ensure GTMioLLMEncoderBottleneckGroup implements IGTMioLLMEncoderBottleneckGroup.
var _ IGTMioLLMEncoderBottleneckGroup = GTMioLLMEncoderBottleneckGroup{}

// An interface definition for the [GTMioLLMEncoderBottleneckGroup] class.
//
// # Methods
//
//   - [IGTMioLLMEncoderBottleneckGroup.BottleneckingBlockName]
//   - [IGTMioLLMEncoderBottleneckGroup.Bottnecks]
//   - [IGTMioLLMEncoderBottleneckGroup.InitWithBlockBottlenecks]
type IGTMioLLMEncoderBottleneckGroup interface {
	objectivec.IObject

	// Topic: Methods

	BottleneckingBlockName() string
	Bottnecks() foundation.INSArray
	InitWithBlockBottlenecks(block objectivec.IObject, bottlenecks objectivec.IObject) GTMioLLMEncoderBottleneckGroup
}

// Init initializes the instance.
func (g GTMioLLMEncoderBottleneckGroup) Init() GTMioLLMEncoderBottleneckGroup {
	rv := objc.SendIfResponds[GTMioLLMEncoderBottleneckGroup](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMioLLMEncoderBottleneckGroup) Autorelease() GTMioLLMEncoderBottleneckGroup {
	rv := objc.SendIfResponds[GTMioLLMEncoderBottleneckGroup](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMioLLMEncoderBottleneckGroup creates a new GTMioLLMEncoderBottleneckGroup instance.
func NewGTMioLLMEncoderBottleneckGroup() GTMioLLMEncoderBottleneckGroup {
	class := getGTMioLLMEncoderBottleneckGroupClass()
	rv := objc.SendIfResponds[GTMioLLMEncoderBottleneckGroup](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMioLLMEncoderBottleneckGroupWithBlockBottlenecks(block objectivec.IObject, bottlenecks objectivec.IObject) GTMioLLMEncoderBottleneckGroup {
	instance := getGTMioLLMEncoderBottleneckGroupClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBlock:bottlenecks:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMioLLMEncoderBottleneckGroup{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBlock:bottlenecks:"), block, bottlenecks)
	return GTMioLLMEncoderBottleneckGroupFromID(rv)
}

func (g GTMioLLMEncoderBottleneckGroup) InitWithBlockBottlenecks(block objectivec.IObject, bottlenecks objectivec.IObject) GTMioLLMEncoderBottleneckGroup {
	rv := objc.SendIfResponds[GTMioLLMEncoderBottleneckGroup](g.ID, objc.Sel("initWithBlock:bottlenecks:"), block, bottlenecks)
	return rv
}

func (g GTMioLLMEncoderBottleneckGroup) BottleneckingBlockName() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("bottleneckingBlockName"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTMioLLMEncoderBottleneckGroup) Bottnecks() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("bottnecks"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
