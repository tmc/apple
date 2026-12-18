// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [XRNetworkingServiceObservationTuple] class.
var (
	_XRNetworkingServiceObservationTupleClass     XRNetworkingServiceObservationTupleClass
	_XRNetworkingServiceObservationTupleClassOnce sync.Once
)

func getXRNetworkingServiceObservationTupleClass() XRNetworkingServiceObservationTupleClass {
	_XRNetworkingServiceObservationTupleClassOnce.Do(func() {
		_XRNetworkingServiceObservationTupleClass = XRNetworkingServiceObservationTupleClass{class: objc.GetClass("XRNetworkingServiceObservationTuple")}
	})
	return _XRNetworkingServiceObservationTupleClass
}

// GetXRNetworkingServiceObservationTupleClass returns the class object for XRNetworkingServiceObservationTuple.
func GetXRNetworkingServiceObservationTupleClass() XRNetworkingServiceObservationTupleClass {
	return getXRNetworkingServiceObservationTupleClass()
}

type XRNetworkingServiceObservationTupleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (xc XRNetworkingServiceObservationTupleClass) Class() objc.Class {
	return xc.class
}

// Alloc allocates memory for a new instance of the class.
func (xc XRNetworkingServiceObservationTupleClass) Alloc() XRNetworkingServiceObservationTuple {
	rv := objc.SendIfResponds[XRNetworkingServiceObservationTuple](objc.ID(xc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [XRNetworkingServiceObservationTuple.Count]
//   - [XRNetworkingServiceObservationTuple.SetCount]
//   - [XRNetworkingServiceObservationTuple.Kind]
//   - [XRNetworkingServiceObservationTuple.SetKind]
//   - [XRNetworkingServiceObservationTuple.InitWithKindCount]
//   - [XRNetworkingServiceObservationTuple.InitWithKindCountSourceIndexToKeyMap]
type XRNetworkingServiceObservationTuple struct {
	objectivec.Object
}

// XRNetworkingServiceObservationTupleFromID constructs a [XRNetworkingServiceObservationTuple] from an objc.ID.
func XRNetworkingServiceObservationTupleFromID(id objc.ID) XRNetworkingServiceObservationTuple {
	return XRNetworkingServiceObservationTuple{objectivec.Object{ID: id}}
}

// Ensure XRNetworkingServiceObservationTuple implements IXRNetworkingServiceObservationTuple.
var _ IXRNetworkingServiceObservationTuple = XRNetworkingServiceObservationTuple{}

// An interface definition for the [XRNetworkingServiceObservationTuple] class.
//
// # Methods
//
//   - [IXRNetworkingServiceObservationTuple.Count]
//   - [IXRNetworkingServiceObservationTuple.SetCount]
//   - [IXRNetworkingServiceObservationTuple.Kind]
//   - [IXRNetworkingServiceObservationTuple.SetKind]
//   - [IXRNetworkingServiceObservationTuple.InitWithKindCount]
//   - [IXRNetworkingServiceObservationTuple.InitWithKindCountSourceIndexToKeyMap]
type IXRNetworkingServiceObservationTuple interface {
	objectivec.IObject

	// Topic: Methods

	Count() byte
	SetCount(value byte)
	Kind() int32
	SetKind(value int32)
	InitWithKindCount(kind int32, count byte) XRNetworkingServiceObservationTuple
	InitWithKindCountSourceIndexToKeyMap(kind int32, count byte, source corefoundation.CFDictionaryRef, map_ *corefoundation.CFStringRef) XRNetworkingServiceObservationTuple
}

// Init initializes the instance.
func (x XRNetworkingServiceObservationTuple) Init() XRNetworkingServiceObservationTuple {
	rv := objc.SendIfResponds[XRNetworkingServiceObservationTuple](x.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (x XRNetworkingServiceObservationTuple) Autorelease() XRNetworkingServiceObservationTuple {
	rv := objc.SendIfResponds[XRNetworkingServiceObservationTuple](x.ID, objc.Sel("autorelease"))
	return rv
}

// NewXRNetworkingServiceObservationTuple creates a new XRNetworkingServiceObservationTuple instance.
func NewXRNetworkingServiceObservationTuple() XRNetworkingServiceObservationTuple {
	class := getXRNetworkingServiceObservationTupleClass()
	rv := objc.SendIfResponds[XRNetworkingServiceObservationTuple](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewXRNetworkingServiceObservationTupleWithKindCount(kind int32, count byte) XRNetworkingServiceObservationTuple {
	instance := getXRNetworkingServiceObservationTupleClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithKind:count:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return XRNetworkingServiceObservationTuple{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithKind:count:"), kind, count)
	return XRNetworkingServiceObservationTupleFromID(rv)
}

func NewXRNetworkingServiceObservationTupleWithKindCountSourceIndexToKeyMap(kind int32, count byte, source corefoundation.CFDictionaryRef, map_ *corefoundation.CFStringRef) XRNetworkingServiceObservationTuple {
	instance := getXRNetworkingServiceObservationTupleClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithKind:count:source:indexToKeyMap:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return XRNetworkingServiceObservationTuple{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithKind:count:source:indexToKeyMap:"), kind, count, source, unsafe.Pointer(map_))
	return XRNetworkingServiceObservationTupleFromID(rv)
}

func (x XRNetworkingServiceObservationTuple) InitWithKindCount(kind int32, count byte) XRNetworkingServiceObservationTuple {
	rv := objc.SendIfResponds[XRNetworkingServiceObservationTuple](x.ID, objc.Sel("initWithKind:count:"), kind, count)
	return rv
}
func (x XRNetworkingServiceObservationTuple) InitWithKindCountSourceIndexToKeyMap(kind int32, count byte, source corefoundation.CFDictionaryRef, map_ *corefoundation.CFStringRef) XRNetworkingServiceObservationTuple {
	rv := objc.SendIfResponds[XRNetworkingServiceObservationTuple](x.ID, objc.Sel("initWithKind:count:source:indexToKeyMap:"), kind, count, source, unsafe.Pointer(map_))
	return rv
}

func (x XRNetworkingServiceObservationTuple) Count() byte {
	rv := objc.SendIfResponds[byte](x.ID, objc.Sel("count"))
	return rv
}
func (x XRNetworkingServiceObservationTuple) SetCount(value byte) {
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("setCount:"), value)
}
func (x XRNetworkingServiceObservationTuple) Kind() int32 {
	rv := objc.SendIfResponds[int32](x.ID, objc.Sel("kind"))
	return rv
}
func (x XRNetworkingServiceObservationTuple) SetKind(value int32) {
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("setKind:"), value)
}
