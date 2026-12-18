// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUSymbolicator] class.
var (
	_VMUSymbolicatorClass     VMUSymbolicatorClass
	_VMUSymbolicatorClassOnce sync.Once
)

func getVMUSymbolicatorClass() VMUSymbolicatorClass {
	_VMUSymbolicatorClassOnce.Do(func() {
		_VMUSymbolicatorClass = VMUSymbolicatorClass{class: objc.GetClass("VMUSymbolicator")}
	})
	return _VMUSymbolicatorClass
}

// GetVMUSymbolicatorClass returns the class object for VMUSymbolicator.
func GetVMUSymbolicatorClass() VMUSymbolicatorClass {
	return getVMUSymbolicatorClass()
}

type VMUSymbolicatorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUSymbolicatorClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUSymbolicatorClass) Alloc() VMUSymbolicator {
	rv := objc.SendIfResponds[VMUSymbolicator](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUSymbolicator.SourceInfoForAddress]
//   - [VMUSymbolicator.SymbolForAddress]
//   - [VMUSymbolicator.InitWithTask]
type VMUSymbolicator struct {
	objectivec.Object
}

// VMUSymbolicatorFromID constructs a [VMUSymbolicator] from an objc.ID.
func VMUSymbolicatorFromID(id objc.ID) VMUSymbolicator {
	return VMUSymbolicator{objectivec.Object{ID: id}}
}

// Ensure VMUSymbolicator implements IVMUSymbolicator.
var _ IVMUSymbolicator = VMUSymbolicator{}

// An interface definition for the [VMUSymbolicator] class.
//
// # Methods
//
//   - [IVMUSymbolicator.SourceInfoForAddress]
//   - [IVMUSymbolicator.SymbolForAddress]
//   - [IVMUSymbolicator.InitWithTask]
type IVMUSymbolicator interface {
	objectivec.IObject

	// Topic: Methods

	SourceInfoForAddress(address uint64) objectivec.IObject
	SymbolForAddress(address uint64) objectivec.IObject
	InitWithTask(task uint32) VMUSymbolicator
}

// Init initializes the instance.
func (v VMUSymbolicator) Init() VMUSymbolicator {
	rv := objc.SendIfResponds[VMUSymbolicator](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUSymbolicator) Autorelease() VMUSymbolicator {
	rv := objc.SendIfResponds[VMUSymbolicator](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUSymbolicator creates a new VMUSymbolicator instance.
func NewVMUSymbolicator() VMUSymbolicator {
	class := getVMUSymbolicatorClass()
	rv := objc.SendIfResponds[VMUSymbolicator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUSymbolicatorWithTask(task uint32) VMUSymbolicator {
	instance := getVMUSymbolicatorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUSymbolicator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:"), task)
	return VMUSymbolicatorFromID(rv)
}

func (v VMUSymbolicator) SourceInfoForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("sourceInfoForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUSymbolicator) SymbolForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("symbolForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUSymbolicator) InitWithTask(task uint32) VMUSymbolicator {
	rv := objc.SendIfResponds[VMUSymbolicator](v.ID, objc.Sel("initWithTask:"), task)
	return rv
}

func (_VMUSymbolicatorClass VMUSymbolicatorClass) SymbolicatorForPid(pid int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUSymbolicatorClass.class), objc.Sel("symbolicatorForPid:"), pid)
	return objectivec.Object{ID: rv}
}
func (_VMUSymbolicatorClass VMUSymbolicatorClass) SymbolicatorForTask(task uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUSymbolicatorClass.class), objc.Sel("symbolicatorForTask:"), task)
	return objectivec.Object{ID: rv}
}
