// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMULeaksMarkerObject] class.
var (
	_DvtVMULeaksMarkerObjectClass     DvtVMULeaksMarkerObjectClass
	_DvtVMULeaksMarkerObjectClassOnce sync.Once
)

func getDvtVMULeaksMarkerObjectClass() DvtVMULeaksMarkerObjectClass {
	_DvtVMULeaksMarkerObjectClassOnce.Do(func() {
		_DvtVMULeaksMarkerObjectClass = DvtVMULeaksMarkerObjectClass{class: objc.GetClass("DVT___VMULeaksMarkerObject")}
	})
	return _DvtVMULeaksMarkerObjectClass
}

// GetDvtVMULeaksMarkerObjectClass returns the class object for DVT___VMULeaksMarkerObject.
func GetDvtVMULeaksMarkerObjectClass() DvtVMULeaksMarkerObjectClass {
	return getDvtVMULeaksMarkerObjectClass()
}

type DvtVMULeaksMarkerObjectClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMULeaksMarkerObjectClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMULeaksMarkerObjectClass) Alloc() DvtVMULeaksMarkerObject {
	rv := objc.SendIfResponds[DvtVMULeaksMarkerObject](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMULeaksMarkerObject.EntryIndex]
//   - [DvtVMULeaksMarkerObject.SetEntryIndex]
//   - [DvtVMULeaksMarkerObject.Region]
//   - [DvtVMULeaksMarkerObject.SetRegion]
type DvtVMULeaksMarkerObject struct {
	objectivec.Object
}

// DvtVMULeaksMarkerObjectFromID constructs a [DvtVMULeaksMarkerObject] from an objc.ID.
func DvtVMULeaksMarkerObjectFromID(id objc.ID) DvtVMULeaksMarkerObject {
	return DvtVMULeaksMarkerObject{objectivec.Object{ID: id}}
}

// DVT___VMULeaksMarkerObjectFromID is an alias for [DvtVMULeaksMarkerObjectFromID] for cross-framework compatibility.
func DVT___VMULeaksMarkerObjectFromID(id objc.ID) DvtVMULeaksMarkerObject {
	return DvtVMULeaksMarkerObjectFromID(id)
}

// Ensure DvtVMULeaksMarkerObject implements IDvtVMULeaksMarkerObject.
var _ IDvtVMULeaksMarkerObject = DvtVMULeaksMarkerObject{}

// An interface definition for the [DvtVMULeaksMarkerObject] class.
//
// # Methods
//
//   - [IDvtVMULeaksMarkerObject.EntryIndex]
//   - [IDvtVMULeaksMarkerObject.SetEntryIndex]
//   - [IDvtVMULeaksMarkerObject.Region]
//   - [IDvtVMULeaksMarkerObject.SetRegion]
type IDvtVMULeaksMarkerObject interface {
	objectivec.IObject

	// Topic: Methods

	EntryIndex() uint32
	SetEntryIndex(value uint32)
	Region() unsafe.Pointer
	SetRegion(value unsafe.Pointer)
}

// Init initializes the instance.
func (d DvtVMULeaksMarkerObject) Init() DvtVMULeaksMarkerObject {
	rv := objc.SendIfResponds[DvtVMULeaksMarkerObject](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMULeaksMarkerObject) Autorelease() DvtVMULeaksMarkerObject {
	rv := objc.SendIfResponds[DvtVMULeaksMarkerObject](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMULeaksMarkerObject creates a new DvtVMULeaksMarkerObject instance.
func NewDvtVMULeaksMarkerObject() DvtVMULeaksMarkerObject {
	class := getDvtVMULeaksMarkerObjectClass()
	rv := objc.SendIfResponds[DvtVMULeaksMarkerObject](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DvtVMULeaksMarkerObject) EntryIndex() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("entryIndex"))
	return rv
}
func (d DvtVMULeaksMarkerObject) SetEntryIndex(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEntryIndex:"), value)
}
func (d DvtVMULeaksMarkerObject) Region() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("region"))
	return rv
}
func (d DvtVMULeaksMarkerObject) SetRegion(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRegion:"), value)
}
