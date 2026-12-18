// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUHeapAndVMAggregator] class.
var (
	_DvtVMUHeapAndVMAggregatorClass     DvtVMUHeapAndVMAggregatorClass
	_DvtVMUHeapAndVMAggregatorClassOnce sync.Once
)

func getDvtVMUHeapAndVMAggregatorClass() DvtVMUHeapAndVMAggregatorClass {
	_DvtVMUHeapAndVMAggregatorClassOnce.Do(func() {
		_DvtVMUHeapAndVMAggregatorClass = DvtVMUHeapAndVMAggregatorClass{class: objc.GetClass("DVT_VMUHeapAndVMAggregator")}
	})
	return _DvtVMUHeapAndVMAggregatorClass
}

// GetDvtVMUHeapAndVMAggregatorClass returns the class object for DVT_VMUHeapAndVMAggregator.
func GetDvtVMUHeapAndVMAggregatorClass() DvtVMUHeapAndVMAggregatorClass {
	return getDvtVMUHeapAndVMAggregatorClass()
}

type DvtVMUHeapAndVMAggregatorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUHeapAndVMAggregatorClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUHeapAndVMAggregatorClass) Alloc() DvtVMUHeapAndVMAggregator {
	rv := objc.SendIfResponds[DvtVMUHeapAndVMAggregator](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUHeapAndVMAggregator._classDisplayName]
//   - [DvtVMUHeapAndVMAggregator.AllZonesAggregate]
//   - [DvtVMUHeapAndVMAggregator.AnalyzeMemgraph]
//   - [DvtVMUHeapAndVMAggregator.EnumerateBinaryCountDataSortedByWithBlock]
//   - [DvtVMUHeapAndVMAggregator.EnumerateHeapAndVMSortedByWithBlock]
//   - [DvtVMUHeapAndVMAggregator.HeapZoneAggregates]
//   - [DvtVMUHeapAndVMAggregator.InitWithGraphOptions]
type DvtVMUHeapAndVMAggregator struct {
	objectivec.Object
}

// DvtVMUHeapAndVMAggregatorFromID constructs a [DvtVMUHeapAndVMAggregator] from an objc.ID.
func DvtVMUHeapAndVMAggregatorFromID(id objc.ID) DvtVMUHeapAndVMAggregator {
	return DvtVMUHeapAndVMAggregator{objectivec.Object{ID: id}}
}

// DVT_VMUHeapAndVMAggregatorFromID is an alias for [DvtVMUHeapAndVMAggregatorFromID] for cross-framework compatibility.
func DVT_VMUHeapAndVMAggregatorFromID(id objc.ID) DvtVMUHeapAndVMAggregator {
	return DvtVMUHeapAndVMAggregatorFromID(id)
}

// Ensure DvtVMUHeapAndVMAggregator implements IDvtVMUHeapAndVMAggregator.
var _ IDvtVMUHeapAndVMAggregator = DvtVMUHeapAndVMAggregator{}

// An interface definition for the [DvtVMUHeapAndVMAggregator] class.
//
// # Methods
//
//   - [IDvtVMUHeapAndVMAggregator._classDisplayName]
//   - [IDvtVMUHeapAndVMAggregator.AllZonesAggregate]
//   - [IDvtVMUHeapAndVMAggregator.AnalyzeMemgraph]
//   - [IDvtVMUHeapAndVMAggregator.EnumerateBinaryCountDataSortedByWithBlock]
//   - [IDvtVMUHeapAndVMAggregator.EnumerateHeapAndVMSortedByWithBlock]
//   - [IDvtVMUHeapAndVMAggregator.HeapZoneAggregates]
//   - [IDvtVMUHeapAndVMAggregator.InitWithGraphOptions]
type IDvtVMUHeapAndVMAggregator interface {
	objectivec.IObject

	// Topic: Methods

	_classDisplayName(name objectivec.IObject) objectivec.IObject
	AllZonesAggregate() IDvtVMUMallocZoneAggregate
	AnalyzeMemgraph()
	EnumerateBinaryCountDataSortedByWithBlock(by uint32, block VoidHandler)
	EnumerateHeapAndVMSortedByWithBlock(by uint32, block VoidHandler)
	HeapZoneAggregates() foundation.INSArray
	InitWithGraphOptions(graph objectivec.IObject, options objectivec.IObject) DvtVMUHeapAndVMAggregator
}

// Init initializes the instance.
func (d DvtVMUHeapAndVMAggregator) Init() DvtVMUHeapAndVMAggregator {
	rv := objc.SendIfResponds[DvtVMUHeapAndVMAggregator](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUHeapAndVMAggregator) Autorelease() DvtVMUHeapAndVMAggregator {
	rv := objc.SendIfResponds[DvtVMUHeapAndVMAggregator](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUHeapAndVMAggregator creates a new DvtVMUHeapAndVMAggregator instance.
func NewDvtVMUHeapAndVMAggregator() DvtVMUHeapAndVMAggregator {
	class := getDvtVMUHeapAndVMAggregatorClass()
	rv := objc.SendIfResponds[DvtVMUHeapAndVMAggregator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUHeapAndVMAggregatorWithGraphOptions(graph objectivec.IObject, options objectivec.IObject) DvtVMUHeapAndVMAggregator {
	instance := getDvtVMUHeapAndVMAggregatorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUHeapAndVMAggregator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:options:"), graph, options)
	return DvtVMUHeapAndVMAggregatorFromID(rv)
}

func (d DvtVMUHeapAndVMAggregator) _classDisplayName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_classDisplayName:"), name)
	return objectivec.Object{ID: rv}
}

// ClassDisplayName is an exported wrapper for the private method _classDisplayName.
func (d DvtVMUHeapAndVMAggregator) ClassDisplayName(name objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_classDisplayName:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_classDisplayName:"}
		return nil, err
	}
	return d._classDisplayName(name), nil
}

// CanClassDisplayName reports whether the receiver responds to the private selector _classDisplayName:.
func (d DvtVMUHeapAndVMAggregator) CanClassDisplayName() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_classDisplayName:"))
}
func (d DvtVMUHeapAndVMAggregator) AnalyzeMemgraph() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("analyzeMemgraph"))
}
func (d DvtVMUHeapAndVMAggregator) EnumerateBinaryCountDataSortedByWithBlock(by uint32, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enumerateBinaryCountDataSortedBy:withBlock:"), by, _block1)
}
func (d DvtVMUHeapAndVMAggregator) EnumerateHeapAndVMSortedByWithBlock(by uint32, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enumerateHeapAndVMSortedBy:withBlock:"), by, _block1)
}
func (d DvtVMUHeapAndVMAggregator) InitWithGraphOptions(graph objectivec.IObject, options objectivec.IObject) DvtVMUHeapAndVMAggregator {
	rv := objc.SendIfResponds[DvtVMUHeapAndVMAggregator](d.ID, objc.Sel("initWithGraph:options:"), graph, options)
	return rv
}

func (d DvtVMUHeapAndVMAggregator) AllZonesAggregate() IDvtVMUMallocZoneAggregate {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("allZonesAggregate"))
	return DvtVMUMallocZoneAggregateFromID(objc.ID(rv))
}
func (d DvtVMUHeapAndVMAggregator) HeapZoneAggregates() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("heapZoneAggregates"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// EnumerateBinaryCountDataSortedByWithBlockSync is a synchronous wrapper around [DvtVMUHeapAndVMAggregator.EnumerateBinaryCountDataSortedByWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUHeapAndVMAggregator) EnumerateBinaryCountDataSortedByWithBlockSync(ctx context.Context, by uint32) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateBinaryCountDataSortedByWithBlock(by, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateHeapAndVMSortedByWithBlockSync is a synchronous wrapper around [DvtVMUHeapAndVMAggregator.EnumerateHeapAndVMSortedByWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUHeapAndVMAggregator) EnumerateHeapAndVMSortedByWithBlockSync(ctx context.Context, by uint32) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateHeapAndVMSortedByWithBlock(by, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
