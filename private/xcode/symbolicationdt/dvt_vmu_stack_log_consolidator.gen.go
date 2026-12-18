// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUStackLogConsolidator] class.
var (
	_DvtVMUStackLogConsolidatorClass     DvtVMUStackLogConsolidatorClass
	_DvtVMUStackLogConsolidatorClassOnce sync.Once
)

func getDvtVMUStackLogConsolidatorClass() DvtVMUStackLogConsolidatorClass {
	_DvtVMUStackLogConsolidatorClassOnce.Do(func() {
		_DvtVMUStackLogConsolidatorClass = DvtVMUStackLogConsolidatorClass{class: objc.GetClass("DVT_VMUStackLogConsolidator")}
	})
	return _DvtVMUStackLogConsolidatorClass
}

// GetDvtVMUStackLogConsolidatorClass returns the class object for DVT_VMUStackLogConsolidator.
func GetDvtVMUStackLogConsolidatorClass() DvtVMUStackLogConsolidatorClass {
	return getDvtVMUStackLogConsolidatorClass()
}

type DvtVMUStackLogConsolidatorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUStackLogConsolidatorClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUStackLogConsolidatorClass) Alloc() DvtVMUStackLogConsolidator {
	rv := objc.SendIfResponds[DvtVMUStackLogConsolidator](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUStackLogConsolidator.CallTreeWithOptionsNodeFilter]
//   - [DvtVMUStackLogConsolidator.DebugTimer]
//   - [DvtVMUStackLogConsolidator.SetDebugTimer]
//   - [DvtVMUStackLogConsolidator.StackIDsToNodesFilteredBy]
//   - [DvtVMUStackLogConsolidator.InitWithGraphStackLogReader]
//   - [DvtVMUStackLogConsolidator.InitWithScannerOrGraphStackLogReader]
type DvtVMUStackLogConsolidator struct {
	objectivec.Object
}

// DvtVMUStackLogConsolidatorFromID constructs a [DvtVMUStackLogConsolidator] from an objc.ID.
func DvtVMUStackLogConsolidatorFromID(id objc.ID) DvtVMUStackLogConsolidator {
	return DvtVMUStackLogConsolidator{objectivec.Object{ID: id}}
}

// DVT_VMUStackLogConsolidatorFromID is an alias for [DvtVMUStackLogConsolidatorFromID] for cross-framework compatibility.
func DVT_VMUStackLogConsolidatorFromID(id objc.ID) DvtVMUStackLogConsolidator {
	return DvtVMUStackLogConsolidatorFromID(id)
}

// Ensure DvtVMUStackLogConsolidator implements IDvtVMUStackLogConsolidator.
var _ IDvtVMUStackLogConsolidator = DvtVMUStackLogConsolidator{}

// An interface definition for the [DvtVMUStackLogConsolidator] class.
//
// # Methods
//
//   - [IDvtVMUStackLogConsolidator.CallTreeWithOptionsNodeFilter]
//   - [IDvtVMUStackLogConsolidator.DebugTimer]
//   - [IDvtVMUStackLogConsolidator.SetDebugTimer]
//   - [IDvtVMUStackLogConsolidator.StackIDsToNodesFilteredBy]
//   - [IDvtVMUStackLogConsolidator.InitWithGraphStackLogReader]
//   - [IDvtVMUStackLogConsolidator.InitWithScannerOrGraphStackLogReader]
type IDvtVMUStackLogConsolidator interface {
	objectivec.IObject

	// Topic: Methods

	CallTreeWithOptionsNodeFilter(options uint64, filter VoidHandler) objectivec.IObject
	DebugTimer() IDvtVMUDebugTimer
	SetDebugTimer(value IDvtVMUDebugTimer)
	StackIDsToNodesFilteredBy(by VoidHandler) objectivec.IObject
	InitWithGraphStackLogReader(graph objectivec.IObject, reader objectivec.IObject) DvtVMUStackLogConsolidator
	InitWithScannerOrGraphStackLogReader(graph objectivec.IObject, reader objectivec.IObject) DvtVMUStackLogConsolidator
}

// Init initializes the instance.
func (d DvtVMUStackLogConsolidator) Init() DvtVMUStackLogConsolidator {
	rv := objc.SendIfResponds[DvtVMUStackLogConsolidator](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUStackLogConsolidator) Autorelease() DvtVMUStackLogConsolidator {
	rv := objc.SendIfResponds[DvtVMUStackLogConsolidator](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUStackLogConsolidator creates a new DvtVMUStackLogConsolidator instance.
func NewDvtVMUStackLogConsolidator() DvtVMUStackLogConsolidator {
	class := getDvtVMUStackLogConsolidatorClass()
	rv := objc.SendIfResponds[DvtVMUStackLogConsolidator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUStackLogConsolidatorWithGraphStackLogReader(graph objectivec.IObject, reader objectivec.IObject) DvtVMUStackLogConsolidator {
	instance := getDvtVMUStackLogConsolidatorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:stackLogReader:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUStackLogConsolidator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:stackLogReader:"), graph, reader)
	return DvtVMUStackLogConsolidatorFromID(rv)
}

func NewDvtVMUStackLogConsolidatorWithScannerOrGraphStackLogReader(graph objectivec.IObject, reader objectivec.IObject) DvtVMUStackLogConsolidator {
	instance := getDvtVMUStackLogConsolidatorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithScannerOrGraph:stackLogReader:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUStackLogConsolidator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithScannerOrGraph:stackLogReader:"), graph, reader)
	return DvtVMUStackLogConsolidatorFromID(rv)
}

func (d DvtVMUStackLogConsolidator) CallTreeWithOptionsNodeFilter(options uint64, filter VoidHandler) objectivec.IObject {
	_block1, _cleanup1 := NewVoidBlock(filter)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("callTreeWithOptions:nodeFilter:"), options, _block1)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUStackLogConsolidator) StackIDsToNodesFilteredBy(by VoidHandler) objectivec.IObject {
	_block0, _cleanup0 := NewVoidBlock(by)
	defer _cleanup0()
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("stackIDsToNodesFilteredBy:"), _block0)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUStackLogConsolidator) InitWithGraphStackLogReader(graph objectivec.IObject, reader objectivec.IObject) DvtVMUStackLogConsolidator {
	rv := objc.SendIfResponds[DvtVMUStackLogConsolidator](d.ID, objc.Sel("initWithGraph:stackLogReader:"), graph, reader)
	return rv
}
func (d DvtVMUStackLogConsolidator) InitWithScannerOrGraphStackLogReader(graph objectivec.IObject, reader objectivec.IObject) DvtVMUStackLogConsolidator {
	rv := objc.SendIfResponds[DvtVMUStackLogConsolidator](d.ID, objc.Sel("initWithScannerOrGraph:stackLogReader:"), graph, reader)
	return rv
}

func (d DvtVMUStackLogConsolidator) DebugTimer() IDvtVMUDebugTimer {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugTimer"))
	return DvtVMUDebugTimerFromID(objc.ID(rv))
}
func (d DvtVMUStackLogConsolidator) SetDebugTimer(value IDvtVMUDebugTimer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDebugTimer:"), value)
}

// CallTreeWithOptionsNodeFilterSync is a synchronous wrapper around [DvtVMUStackLogConsolidator.CallTreeWithOptionsNodeFilter].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUStackLogConsolidator) CallTreeWithOptionsNodeFilterSync(ctx context.Context, options uint64) error {
	done := objcresult.New(func(*struct{}) {})
	d.CallTreeWithOptionsNodeFilter(options, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// StackIDsToNodesFilteredBySync is a synchronous wrapper around [DvtVMUStackLogConsolidator.StackIDsToNodesFilteredBy].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUStackLogConsolidator) StackIDsToNodesFilteredBySync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.StackIDsToNodesFilteredBy(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
