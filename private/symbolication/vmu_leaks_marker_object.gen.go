// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMULeaksMarkerObject] class.
var (
	_VMULeaksMarkerObjectClass     VMULeaksMarkerObjectClass
	_VMULeaksMarkerObjectClassOnce sync.Once
)

func getVMULeaksMarkerObjectClass() VMULeaksMarkerObjectClass {
	_VMULeaksMarkerObjectClassOnce.Do(func() {
		_VMULeaksMarkerObjectClass = VMULeaksMarkerObjectClass{class: objc.GetClass("__VMULeaksMarkerObject")}
	})
	return _VMULeaksMarkerObjectClass
}

// GetVMULeaksMarkerObjectClass returns the class object for __VMULeaksMarkerObject.
func GetVMULeaksMarkerObjectClass() VMULeaksMarkerObjectClass {
	return getVMULeaksMarkerObjectClass()
}

type VMULeaksMarkerObjectClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMULeaksMarkerObjectClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMULeaksMarkerObjectClass) Alloc() VMULeaksMarkerObject {
	rv := objc.SendIfResponds[VMULeaksMarkerObject](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMULeaksMarkerObject.Dealloc]
//   - [VMULeaksMarkerObject.Region]
//   - [VMULeaksMarkerObject.SetRegion]
//   - [VMULeaksMarkerObject.EntryIndex]
//   - [VMULeaksMarkerObject.SetEntryIndex]
type VMULeaksMarkerObject struct {
	objectivec.Object
}

// VMULeaksMarkerObjectFromID constructs a [VMULeaksMarkerObject] from an objc.ID.
func VMULeaksMarkerObjectFromID(id objc.ID) VMULeaksMarkerObject {
	return VMULeaksMarkerObject{objectivec.Object{ID: id}}
}

// Ensure VMULeaksMarkerObject implements IVMULeaksMarkerObject.
var _ IVMULeaksMarkerObject = VMULeaksMarkerObject{}

// An interface definition for the [VMULeaksMarkerObject] class.
//
// # Methods
//
//   - [IVMULeaksMarkerObject.Dealloc]
//   - [IVMULeaksMarkerObject.Region]
//   - [IVMULeaksMarkerObject.SetRegion]
//   - [IVMULeaksMarkerObject.EntryIndex]
//   - [IVMULeaksMarkerObject.SetEntryIndex]
type IVMULeaksMarkerObject interface {
	objectivec.IObject

	// Topic: Methods

	Dealloc()
	Region() unsafe.Pointer
	SetRegion(value unsafe.Pointer)
	EntryIndex() uint32
	SetEntryIndex(value uint32)
}

// Init initializes the instance.
func (v VMULeaksMarkerObject) Init() VMULeaksMarkerObject {
	rv := objc.SendIfResponds[VMULeaksMarkerObject](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMULeaksMarkerObject) Autorelease() VMULeaksMarkerObject {
	rv := objc.SendIfResponds[VMULeaksMarkerObject](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMULeaksMarkerObject creates a new VMULeaksMarkerObject instance.
func NewVMULeaksMarkerObject() VMULeaksMarkerObject {
	class := getVMULeaksMarkerObjectClass()
	rv := objc.SendIfResponds[VMULeaksMarkerObject](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VMULeaksMarkerObject) Dealloc() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("dealloc"))
}

func (v VMULeaksMarkerObject) Region() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("region"))
	return rv
}
func (v VMULeaksMarkerObject) SetRegion(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setRegion:"), value)
}
func (v VMULeaksMarkerObject) EntryIndex() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("entryIndex"))
	return rv
}
func (v VMULeaksMarkerObject) SetEntryIndex(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setEntryIndex:"), value)
}
