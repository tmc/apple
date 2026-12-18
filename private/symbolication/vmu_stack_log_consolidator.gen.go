// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUStackLogConsolidator] class.
var (
	_VMUStackLogConsolidatorClass     VMUStackLogConsolidatorClass
	_VMUStackLogConsolidatorClassOnce sync.Once
)

func getVMUStackLogConsolidatorClass() VMUStackLogConsolidatorClass {
	_VMUStackLogConsolidatorClassOnce.Do(func() {
		_VMUStackLogConsolidatorClass = VMUStackLogConsolidatorClass{class: objc.GetClass("VMUStackLogConsolidator")}
	})
	return _VMUStackLogConsolidatorClass
}

// GetVMUStackLogConsolidatorClass returns the class object for VMUStackLogConsolidator.
func GetVMUStackLogConsolidatorClass() VMUStackLogConsolidatorClass {
	return getVMUStackLogConsolidatorClass()
}

type VMUStackLogConsolidatorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUStackLogConsolidatorClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUStackLogConsolidatorClass) Alloc() VMUStackLogConsolidator {
	rv := objc.SendIfResponds[VMUStackLogConsolidator](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUStackLogConsolidator.CallTreeWithOptionsNodeFilter]
//   - [VMUStackLogConsolidator.DebugTimer]
//   - [VMUStackLogConsolidator.SetDebugTimer]
//   - [VMUStackLogConsolidator.StackIDsToNodesFilteredBy]
//   - [VMUStackLogConsolidator.InitWithGraphStackLogReader]
//   - [VMUStackLogConsolidator.InitWithScannerOrGraphStackLogReader]
type VMUStackLogConsolidator struct {
	objectivec.Object
}

// VMUStackLogConsolidatorFromID constructs a [VMUStackLogConsolidator] from an objc.ID.
func VMUStackLogConsolidatorFromID(id objc.ID) VMUStackLogConsolidator {
	return VMUStackLogConsolidator{objectivec.Object{ID: id}}
}

// Ensure VMUStackLogConsolidator implements IVMUStackLogConsolidator.
var _ IVMUStackLogConsolidator = VMUStackLogConsolidator{}

// An interface definition for the [VMUStackLogConsolidator] class.
//
// # Methods
//
//   - [IVMUStackLogConsolidator.CallTreeWithOptionsNodeFilter]
//   - [IVMUStackLogConsolidator.DebugTimer]
//   - [IVMUStackLogConsolidator.SetDebugTimer]
//   - [IVMUStackLogConsolidator.StackIDsToNodesFilteredBy]
//   - [IVMUStackLogConsolidator.InitWithGraphStackLogReader]
//   - [IVMUStackLogConsolidator.InitWithScannerOrGraphStackLogReader]
type IVMUStackLogConsolidator interface {
	objectivec.IObject

	// Topic: Methods

	CallTreeWithOptionsNodeFilter(options uint64, filter VoidHandler) objectivec.IObject
	DebugTimer() IVMUDebugTimer
	SetDebugTimer(value IVMUDebugTimer)
	StackIDsToNodesFilteredBy(by VoidHandler) objectivec.IObject
	InitWithGraphStackLogReader(graph objectivec.IObject, reader objectivec.IObject) VMUStackLogConsolidator
	InitWithScannerOrGraphStackLogReader(graph objectivec.IObject, reader objectivec.IObject) VMUStackLogConsolidator
}

// Init initializes the instance.
func (v VMUStackLogConsolidator) Init() VMUStackLogConsolidator {
	rv := objc.SendIfResponds[VMUStackLogConsolidator](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUStackLogConsolidator) Autorelease() VMUStackLogConsolidator {
	rv := objc.SendIfResponds[VMUStackLogConsolidator](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUStackLogConsolidator creates a new VMUStackLogConsolidator instance.
func NewVMUStackLogConsolidator() VMUStackLogConsolidator {
	class := getVMUStackLogConsolidatorClass()
	rv := objc.SendIfResponds[VMUStackLogConsolidator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUStackLogConsolidatorWithGraphStackLogReader(graph objectivec.IObject, reader objectivec.IObject) VMUStackLogConsolidator {
	instance := getVMUStackLogConsolidatorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:stackLogReader:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUStackLogConsolidator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:stackLogReader:"), graph, reader)
	return VMUStackLogConsolidatorFromID(rv)
}

func NewVMUStackLogConsolidatorWithScannerOrGraphStackLogReader(graph objectivec.IObject, reader objectivec.IObject) VMUStackLogConsolidator {
	instance := getVMUStackLogConsolidatorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithScannerOrGraph:stackLogReader:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUStackLogConsolidator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithScannerOrGraph:stackLogReader:"), graph, reader)
	return VMUStackLogConsolidatorFromID(rv)
}

func (v VMUStackLogConsolidator) CallTreeWithOptionsNodeFilter(options uint64, filter VoidHandler) objectivec.IObject {
	_block1, _cleanup1 := NewVoidBlock(filter)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("callTreeWithOptions:nodeFilter:"), options, _block1)
	return objectivec.Object{ID: rv}
}
func (v VMUStackLogConsolidator) StackIDsToNodesFilteredBy(by VoidHandler) objectivec.IObject {
	_block0, _cleanup0 := NewVoidBlock(by)
	defer _cleanup0()
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("stackIDsToNodesFilteredBy:"), _block0)
	return objectivec.Object{ID: rv}
}
func (v VMUStackLogConsolidator) InitWithGraphStackLogReader(graph objectivec.IObject, reader objectivec.IObject) VMUStackLogConsolidator {
	rv := objc.SendIfResponds[VMUStackLogConsolidator](v.ID, objc.Sel("initWithGraph:stackLogReader:"), graph, reader)
	return rv
}
func (v VMUStackLogConsolidator) InitWithScannerOrGraphStackLogReader(graph objectivec.IObject, reader objectivec.IObject) VMUStackLogConsolidator {
	rv := objc.SendIfResponds[VMUStackLogConsolidator](v.ID, objc.Sel("initWithScannerOrGraph:stackLogReader:"), graph, reader)
	return rv
}

func (v VMUStackLogConsolidator) DebugTimer() IVMUDebugTimer {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugTimer"))
	return VMUDebugTimerFromID(objc.ID(rv))
}
func (v VMUStackLogConsolidator) SetDebugTimer(value IVMUDebugTimer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDebugTimer:"), value)
}

// CallTreeWithOptionsNodeFilterSync is a synchronous wrapper around [VMUStackLogConsolidator.CallTreeWithOptionsNodeFilter].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUStackLogConsolidator) CallTreeWithOptionsNodeFilterSync(ctx context.Context, options uint64) error {
	done := objcresult.New(func(*struct{}) {})
	v.CallTreeWithOptionsNodeFilter(options, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// StackIDsToNodesFilteredBySync is a synchronous wrapper around [VMUStackLogConsolidator.StackIDsToNodesFilteredBy].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUStackLogConsolidator) StackIDsToNodesFilteredBySync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v.StackIDsToNodesFilteredBy(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
