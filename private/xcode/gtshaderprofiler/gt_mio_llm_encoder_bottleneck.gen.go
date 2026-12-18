// Code generated from Apple documentation for gtshaderprofiler. DO NOT EDIT.

package gtshaderprofiler

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMioLLMEncoderBottleneck] class.
var (
	_GTMioLLMEncoderBottleneckClass     GTMioLLMEncoderBottleneckClass
	_GTMioLLMEncoderBottleneckClassOnce sync.Once
)

func getGTMioLLMEncoderBottleneckClass() GTMioLLMEncoderBottleneckClass {
	_GTMioLLMEncoderBottleneckClassOnce.Do(func() {
		_GTMioLLMEncoderBottleneckClass = GTMioLLMEncoderBottleneckClass{class: objc.GetClass("GTMioLLMEncoderBottleneck")}
	})
	return _GTMioLLMEncoderBottleneckClass
}

// GetGTMioLLMEncoderBottleneckClass returns the class object for GTMioLLMEncoderBottleneck.
func GetGTMioLLMEncoderBottleneckClass() GTMioLLMEncoderBottleneckClass {
	return getGTMioLLMEncoderBottleneckClass()
}

type GTMioLLMEncoderBottleneckClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMioLLMEncoderBottleneckClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMioLLMEncoderBottleneckClass) Alloc() GTMioLLMEncoderBottleneck {
	rv := objc.SendIfResponds[GTMioLLMEncoderBottleneck](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMioLLMEncoderBottleneck.Bottleneck]
//   - [GTMioLLMEncoderBottleneck.Cost]
//   - [GTMioLLMEncoderBottleneck.DataMaster]
//   - [GTMioLLMEncoderBottleneck.EncoderCost]
//   - [GTMioLLMEncoderBottleneck.FunctionIndex]
//   - [GTMioLLMEncoderBottleneck.InitWithFunctionIndexDataMasterCostEncoderCostBottneck]
type GTMioLLMEncoderBottleneck struct {
	objectivec.Object
}

// GTMioLLMEncoderBottleneckFromID constructs a [GTMioLLMEncoderBottleneck] from an objc.ID.
func GTMioLLMEncoderBottleneckFromID(id objc.ID) GTMioLLMEncoderBottleneck {
	return GTMioLLMEncoderBottleneck{objectivec.Object{ID: id}}
}

// Ensure GTMioLLMEncoderBottleneck implements IGTMioLLMEncoderBottleneck.
var _ IGTMioLLMEncoderBottleneck = GTMioLLMEncoderBottleneck{}

// An interface definition for the [GTMioLLMEncoderBottleneck] class.
//
// # Methods
//
//   - [IGTMioLLMEncoderBottleneck.Bottleneck]
//   - [IGTMioLLMEncoderBottleneck.Cost]
//   - [IGTMioLLMEncoderBottleneck.DataMaster]
//   - [IGTMioLLMEncoderBottleneck.EncoderCost]
//   - [IGTMioLLMEncoderBottleneck.FunctionIndex]
//   - [IGTMioLLMEncoderBottleneck.InitWithFunctionIndexDataMasterCostEncoderCostBottneck]
type IGTMioLLMEncoderBottleneck interface {
	objectivec.IObject

	// Topic: Methods

	Bottleneck() IGTMioLLMBottleneckContext
	Cost() float64
	DataMaster() uint16
	EncoderCost() float64
	FunctionIndex() uint32
	InitWithFunctionIndexDataMasterCostEncoderCostBottneck(index uint64, master uint16, cost float64, cost2 float64, bottneck objectivec.IObject) GTMioLLMEncoderBottleneck
}

// Init initializes the instance.
func (g GTMioLLMEncoderBottleneck) Init() GTMioLLMEncoderBottleneck {
	rv := objc.SendIfResponds[GTMioLLMEncoderBottleneck](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMioLLMEncoderBottleneck) Autorelease() GTMioLLMEncoderBottleneck {
	rv := objc.SendIfResponds[GTMioLLMEncoderBottleneck](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMioLLMEncoderBottleneck creates a new GTMioLLMEncoderBottleneck instance.
func NewGTMioLLMEncoderBottleneck() GTMioLLMEncoderBottleneck {
	class := getGTMioLLMEncoderBottleneckClass()
	rv := objc.SendIfResponds[GTMioLLMEncoderBottleneck](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMioLLMEncoderBottleneckWithFunctionIndexDataMasterCostEncoderCostBottneck(index uint64, master uint16, cost float64, cost2 float64, bottneck objectivec.IObject) GTMioLLMEncoderBottleneck {
	instance := getGTMioLLMEncoderBottleneckClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFunctionIndex:dataMaster:cost:encoderCost:bottneck:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMioLLMEncoderBottleneck{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFunctionIndex:dataMaster:cost:encoderCost:bottneck:"), index, master, cost, cost2, bottneck)
	return GTMioLLMEncoderBottleneckFromID(rv)
}

func (g GTMioLLMEncoderBottleneck) InitWithFunctionIndexDataMasterCostEncoderCostBottneck(index uint64, master uint16, cost float64, cost2 float64, bottneck objectivec.IObject) GTMioLLMEncoderBottleneck {
	rv := objc.SendIfResponds[GTMioLLMEncoderBottleneck](g.ID, objc.Sel("initWithFunctionIndex:dataMaster:cost:encoderCost:bottneck:"), index, master, cost, cost2, bottneck)
	return rv
}

func (g GTMioLLMEncoderBottleneck) Bottleneck() IGTMioLLMBottleneckContext {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("bottleneck"))
	return GTMioLLMBottleneckContextFromID(objc.ID(rv))
}
func (g GTMioLLMEncoderBottleneck) Cost() float64 {
	rv := objc.SendIfResponds[float64](g.ID, objc.Sel("cost"))
	return rv
}
func (g GTMioLLMEncoderBottleneck) DataMaster() uint16 {
	rv := objc.SendIfResponds[uint16](g.ID, objc.Sel("dataMaster"))
	return rv
}
func (g GTMioLLMEncoderBottleneck) EncoderCost() float64 {
	rv := objc.SendIfResponds[float64](g.ID, objc.Sel("encoderCost"))
	return rv
}
func (g GTMioLLMEncoderBottleneck) FunctionIndex() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("functionIndex"))
	return rv
}
