// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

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
//   - [VMUStackLogConsolidator.StackIDsToNodesFilteredBy]
//   - [VMUStackLogConsolidator.InitWithGraphStackLogReader]
//   - [VMUStackLogConsolidator.InitWithScannerOrGraphStackLogReader]
//   - [VMUStackLogConsolidator.DebugTimer]
//   - [VMUStackLogConsolidator.SetDebugTimer]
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
//   - [IVMUStackLogConsolidator.StackIDsToNodesFilteredBy]
//   - [IVMUStackLogConsolidator.InitWithGraphStackLogReader]
//   - [IVMUStackLogConsolidator.InitWithScannerOrGraphStackLogReader]
//   - [IVMUStackLogConsolidator.DebugTimer]
//   - [IVMUStackLogConsolidator.SetDebugTimer]
type IVMUStackLogConsolidator interface {
	objectivec.IObject

	// Topic: Methods

	CallTreeWithOptionsNodeFilter(options uint64, filter unsafe.Pointer) objectivec.IObject
	StackIDsToNodesFilteredBy(by unsafe.Pointer) objectivec.IObject
	InitWithGraphStackLogReader(graph objectivec.IObject, reader objectivec.IObject) VMUStackLogConsolidator
	InitWithScannerOrGraphStackLogReader(graph objectivec.IObject, reader objectivec.IObject) VMUStackLogConsolidator
	DebugTimer() IVMUDebugTimer
	SetDebugTimer(value IVMUDebugTimer)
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
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:stackLogReader:"), graph, reader)
	return VMUStackLogConsolidatorFromID(rv)
}

func NewVMUStackLogConsolidatorWithScannerOrGraphStackLogReader(graph objectivec.IObject, reader objectivec.IObject) VMUStackLogConsolidator {
	instance := getVMUStackLogConsolidatorClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithScannerOrGraph:stackLogReader:"), graph, reader)
	return VMUStackLogConsolidatorFromID(rv)
}

func (v VMUStackLogConsolidator) CallTreeWithOptionsNodeFilter(options uint64, filter unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("callTreeWithOptions:nodeFilter:"), options, filter)
	return objectivec.Object{ID: rv}
}
func (v VMUStackLogConsolidator) StackIDsToNodesFilteredBy(by unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("stackIDsToNodesFilteredBy:"), by)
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
