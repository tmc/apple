// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLContextualizedMetrics] class.
var (
	_PLContextualizedMetricsClass     PLContextualizedMetricsClass
	_PLContextualizedMetricsClassOnce sync.Once
)

func getPLContextualizedMetricsClass() PLContextualizedMetricsClass {
	_PLContextualizedMetricsClassOnce.Do(func() {
		_PLContextualizedMetricsClass = PLContextualizedMetricsClass{class: objc.GetClass("PLContextualizedMetrics")}
	})
	return _PLContextualizedMetricsClass
}

// GetPLContextualizedMetricsClass returns the class object for PLContextualizedMetrics.
func GetPLContextualizedMetricsClass() PLContextualizedMetricsClass {
	return getPLContextualizedMetricsClass()
}

type PLContextualizedMetricsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLContextualizedMetricsClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLContextualizedMetricsClass) Alloc() PLContextualizedMetrics {
	rv := objc.SendIfResponds[PLContextualizedMetrics](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLContextualizedMetrics.ChunkMetrics]
//   - [PLContextualizedMetrics.EncodeWithCoder]
//   - [PLContextualizedMetrics.StateMetrics]
//   - [PLContextualizedMetrics.ToDictionary]
//   - [PLContextualizedMetrics.InitWithCoder]
//   - [PLContextualizedMetrics.InitWithStateMetricsChunkMetrics]
type PLContextualizedMetrics struct {
	objectivec.Object
}

// PLContextualizedMetricsFromID constructs a [PLContextualizedMetrics] from an objc.ID.
func PLContextualizedMetricsFromID(id objc.ID) PLContextualizedMetrics {
	return PLContextualizedMetrics{objectivec.Object{ID: id}}
}

// Ensure PLContextualizedMetrics implements IPLContextualizedMetrics.
var _ IPLContextualizedMetrics = PLContextualizedMetrics{}

// An interface definition for the [PLContextualizedMetrics] class.
//
// # Methods
//
//   - [IPLContextualizedMetrics.ChunkMetrics]
//   - [IPLContextualizedMetrics.EncodeWithCoder]
//   - [IPLContextualizedMetrics.StateMetrics]
//   - [IPLContextualizedMetrics.ToDictionary]
//   - [IPLContextualizedMetrics.InitWithCoder]
//   - [IPLContextualizedMetrics.InitWithStateMetricsChunkMetrics]
type IPLContextualizedMetrics interface {
	objectivec.IObject

	// Topic: Methods

	ChunkMetrics() foundation.INSDictionary
	EncodeWithCoder(coder foundation.INSCoder)
	StateMetrics() foundation.INSDictionary
	ToDictionary() objectivec.IObject
	InitWithCoder(coder foundation.INSCoder) PLContextualizedMetrics
	InitWithStateMetricsChunkMetrics(metrics objectivec.IObject, metrics2 objectivec.IObject) PLContextualizedMetrics
}

// Init initializes the instance.
func (p PLContextualizedMetrics) Init() PLContextualizedMetrics {
	rv := objc.SendIfResponds[PLContextualizedMetrics](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLContextualizedMetrics) Autorelease() PLContextualizedMetrics {
	rv := objc.SendIfResponds[PLContextualizedMetrics](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLContextualizedMetrics creates a new PLContextualizedMetrics instance.
func NewPLContextualizedMetrics() PLContextualizedMetrics {
	class := getPLContextualizedMetricsClass()
	rv := objc.SendIfResponds[PLContextualizedMetrics](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLContextualizedMetricsWithCoder(coder objectivec.IObject) PLContextualizedMetrics {
	instance := getPLContextualizedMetricsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLContextualizedMetrics{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return PLContextualizedMetricsFromID(rv)
}

func NewPLContextualizedMetricsWithStateMetricsChunkMetrics(metrics objectivec.IObject, metrics2 objectivec.IObject) PLContextualizedMetrics {
	instance := getPLContextualizedMetricsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStateMetrics:chunkMetrics:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLContextualizedMetrics{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStateMetrics:chunkMetrics:"), metrics, metrics2)
	return PLContextualizedMetricsFromID(rv)
}

func (p PLContextualizedMetrics) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (p PLContextualizedMetrics) ToDictionary() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("toDictionary"))
	return objectivec.Object{ID: rv}
}
func (p PLContextualizedMetrics) InitWithCoder(coder foundation.INSCoder) PLContextualizedMetrics {
	rv := objc.SendIfResponds[PLContextualizedMetrics](p.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (p PLContextualizedMetrics) InitWithStateMetricsChunkMetrics(metrics objectivec.IObject, metrics2 objectivec.IObject) PLContextualizedMetrics {
	rv := objc.SendIfResponds[PLContextualizedMetrics](p.ID, objc.Sel("initWithStateMetrics:chunkMetrics:"), metrics, metrics2)
	return rv
}

func (_PLContextualizedMetricsClass PLContextualizedMetricsClass) FromDictionary(dictionary objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLContextualizedMetricsClass.class), objc.Sel("fromDictionary:"), dictionary)
	return objectivec.Object{ID: rv}
}
func (_PLContextualizedMetricsClass PLContextualizedMetricsClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLContextualizedMetricsClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (p PLContextualizedMetrics) ChunkMetrics() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("chunkMetrics"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLContextualizedMetrics) StateMetrics() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stateMetrics"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
