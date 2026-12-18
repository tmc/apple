// Code generated from Apple documentation for gtshaderprofiler. DO NOT EDIT.

package gtshaderprofiler

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTBatchRawCounterAccumulator] class.
var (
	_GTBatchRawCounterAccumulatorClass     GTBatchRawCounterAccumulatorClass
	_GTBatchRawCounterAccumulatorClassOnce sync.Once
)

func getGTBatchRawCounterAccumulatorClass() GTBatchRawCounterAccumulatorClass {
	_GTBatchRawCounterAccumulatorClassOnce.Do(func() {
		_GTBatchRawCounterAccumulatorClass = GTBatchRawCounterAccumulatorClass{class: objc.GetClass("GTBatchRawCounterAccumulator")}
	})
	return _GTBatchRawCounterAccumulatorClass
}

// GetGTBatchRawCounterAccumulatorClass returns the class object for GTBatchRawCounterAccumulator.
func GetGTBatchRawCounterAccumulatorClass() GTBatchRawCounterAccumulatorClass {
	return getGTBatchRawCounterAccumulatorClass()
}

type GTBatchRawCounterAccumulatorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTBatchRawCounterAccumulatorClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTBatchRawCounterAccumulatorClass) Alloc() GTBatchRawCounterAccumulator {
	rv := objc.SendIfResponds[GTBatchRawCounterAccumulator](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTBatchRawCounterAccumulator._buildDrawIndexMap]
//   - [GTBatchRawCounterAccumulator._initializeFromParsedResultBatchDict]
//   - [GTBatchRawCounterAccumulator.FinalizeAndArchive]
//   - [GTBatchRawCounterAccumulator.ProcessBatchDict]
//   - [GTBatchRawCounterAccumulator.InitWithStreamData]
type GTBatchRawCounterAccumulator struct {
	objectivec.Object
}

// GTBatchRawCounterAccumulatorFromID constructs a [GTBatchRawCounterAccumulator] from an objc.ID.
func GTBatchRawCounterAccumulatorFromID(id objc.ID) GTBatchRawCounterAccumulator {
	return GTBatchRawCounterAccumulator{objectivec.Object{ID: id}}
}

// Ensure GTBatchRawCounterAccumulator implements IGTBatchRawCounterAccumulator.
var _ IGTBatchRawCounterAccumulator = GTBatchRawCounterAccumulator{}

// An interface definition for the [GTBatchRawCounterAccumulator] class.
//
// # Methods
//
//   - [IGTBatchRawCounterAccumulator._buildDrawIndexMap]
//   - [IGTBatchRawCounterAccumulator._initializeFromParsedResultBatchDict]
//   - [IGTBatchRawCounterAccumulator.FinalizeAndArchive]
//   - [IGTBatchRawCounterAccumulator.ProcessBatchDict]
//   - [IGTBatchRawCounterAccumulator.InitWithStreamData]
type IGTBatchRawCounterAccumulator interface {
	objectivec.IObject

	// Topic: Methods

	_buildDrawIndexMap()
	_initializeFromParsedResultBatchDict(result unsafe.Pointer, dict objectivec.IObject)
	FinalizeAndArchive() objectivec.IObject
	ProcessBatchDict(dict objectivec.IObject) bool
	InitWithStreamData(data objectivec.IObject) GTBatchRawCounterAccumulator
}

// Init initializes the instance.
func (g GTBatchRawCounterAccumulator) Init() GTBatchRawCounterAccumulator {
	rv := objc.SendIfResponds[GTBatchRawCounterAccumulator](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTBatchRawCounterAccumulator) Autorelease() GTBatchRawCounterAccumulator {
	rv := objc.SendIfResponds[GTBatchRawCounterAccumulator](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTBatchRawCounterAccumulator creates a new GTBatchRawCounterAccumulator instance.
func NewGTBatchRawCounterAccumulator() GTBatchRawCounterAccumulator {
	class := getGTBatchRawCounterAccumulatorClass()
	rv := objc.SendIfResponds[GTBatchRawCounterAccumulator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTBatchRawCounterAccumulatorWithStreamData(data objectivec.IObject) GTBatchRawCounterAccumulator {
	instance := getGTBatchRawCounterAccumulatorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStreamData:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTBatchRawCounterAccumulator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStreamData:"), data)
	return GTBatchRawCounterAccumulatorFromID(rv)
}

func (g GTBatchRawCounterAccumulator) _buildDrawIndexMap() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_buildDrawIndexMap"))
}

// BuildDrawIndexMap is an exported wrapper for the private method _buildDrawIndexMap.
func (g GTBatchRawCounterAccumulator) BuildDrawIndexMap() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_buildDrawIndexMap")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_buildDrawIndexMap"}
		return err
	}
	g._buildDrawIndexMap()
	return nil
}

// CanBuildDrawIndexMap reports whether the receiver responds to the private selector _buildDrawIndexMap.
func (g GTBatchRawCounterAccumulator) CanBuildDrawIndexMap() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_buildDrawIndexMap"))
}
func (g GTBatchRawCounterAccumulator) _initializeFromParsedResultBatchDict(result unsafe.Pointer, dict objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_initializeFromParsedResult:batchDict:"), result, dict)
}

// InitializeFromParsedResultBatchDict is an exported wrapper for the private method _initializeFromParsedResultBatchDict.
func (g GTBatchRawCounterAccumulator) InitializeFromParsedResultBatchDict(result unsafe.Pointer, dict objectivec.IObject) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_initializeFromParsedResult:batchDict:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initializeFromParsedResult:batchDict:"}
		return err
	}
	g._initializeFromParsedResultBatchDict(result, dict)
	return nil
}

// CanInitializeFromParsedResultBatchDict reports whether the receiver responds to the private selector _initializeFromParsedResult:batchDict:.
func (g GTBatchRawCounterAccumulator) CanInitializeFromParsedResultBatchDict() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_initializeFromParsedResult:batchDict:"))
}
func (g GTBatchRawCounterAccumulator) FinalizeAndArchive() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("finalizeAndArchive"))
	return objectivec.Object{ID: rv}
}
func (g GTBatchRawCounterAccumulator) ProcessBatchDict(dict objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("processBatchDict:"), dict)
	return rv
}
func (g GTBatchRawCounterAccumulator) InitWithStreamData(data objectivec.IObject) GTBatchRawCounterAccumulator {
	rv := objc.SendIfResponds[GTBatchRawCounterAccumulator](g.ID, objc.Sel("initWithStreamData:"), data)
	return rv
}
