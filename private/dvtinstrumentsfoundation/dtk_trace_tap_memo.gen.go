// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTKTraceTapMemo] class.
var (
	_DTKTraceTapMemoClass     DTKTraceTapMemoClass
	_DTKTraceTapMemoClassOnce sync.Once
)

func getDTKTraceTapMemoClass() DTKTraceTapMemoClass {
	_DTKTraceTapMemoClassOnce.Do(func() {
		_DTKTraceTapMemoClass = DTKTraceTapMemoClass{class: objc.GetClass("DTKTraceTapMemo")}
	})
	return _DTKTraceTapMemoClass
}

// GetDTKTraceTapMemoClass returns the class object for DTKTraceTapMemo.
func GetDTKTraceTapMemoClass() DTKTraceTapMemoClass {
	return getDTKTraceTapMemoClass()
}

type DTKTraceTapMemoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTKTraceTapMemoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTKTraceTapMemoClass) Alloc() DTKTraceTapMemo {
	rv := objc.SendIfResponds[DTKTraceTapMemo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTKTraceTapMemo.Containers]
//   - [DTKTraceTapMemo.SetContainers]
//   - [DTKTraceTapMemo.Datastream]
//   - [DTKTraceTapMemo.SetDatastream]
//   - [DTKTraceTapMemo.IsRawKtraceFile]
//   - [DTKTraceTapMemo.SetIsRawKtraceFile]
//   - [DTKTraceTapMemo.IsSession]
//   - [DTKTraceTapMemo.SetIsSession]
//   - [DTKTraceTapMemo.Stackshot]
//   - [DTKTraceTapMemo.SetStackshot]
//   - [DTKTraceTapMemo.TriggerCount]
//   - [DTKTraceTapMemo.SetTriggerCount]
//   - [DTKTraceTapMemo.TriggerIDs]
//   - [DTKTraceTapMemo.SetTriggerIDs]
type DTKTraceTapMemo struct {
	DTTapDataMemo
}

// DTKTraceTapMemoFromID constructs a [DTKTraceTapMemo] from an objc.ID.
func DTKTraceTapMemoFromID(id objc.ID) DTKTraceTapMemo {
	return DTKTraceTapMemo{DTTapDataMemo: DTTapDataMemoFromID(id)}
}

// Ensure DTKTraceTapMemo implements IDTKTraceTapMemo.
var _ IDTKTraceTapMemo = DTKTraceTapMemo{}

// An interface definition for the [DTKTraceTapMemo] class.
//
// # Methods
//
//   - [IDTKTraceTapMemo.Containers]
//   - [IDTKTraceTapMemo.SetContainers]
//   - [IDTKTraceTapMemo.Datastream]
//   - [IDTKTraceTapMemo.SetDatastream]
//   - [IDTKTraceTapMemo.IsRawKtraceFile]
//   - [IDTKTraceTapMemo.SetIsRawKtraceFile]
//   - [IDTKTraceTapMemo.IsSession]
//   - [IDTKTraceTapMemo.SetIsSession]
//   - [IDTKTraceTapMemo.Stackshot]
//   - [IDTKTraceTapMemo.SetStackshot]
//   - [IDTKTraceTapMemo.TriggerCount]
//   - [IDTKTraceTapMemo.SetTriggerCount]
//   - [IDTKTraceTapMemo.TriggerIDs]
//   - [IDTKTraceTapMemo.SetTriggerIDs]
type IDTKTraceTapMemo interface {
	IDTTapDataMemo

	// Topic: Methods

	Containers() foundation.NSValue
	SetContainers(value foundation.NSValue)
	Datastream() unsafe.Pointer
	SetDatastream(value unsafe.Pointer)
	IsRawKtraceFile() bool
	SetIsRawKtraceFile(value bool)
	IsSession() bool
	SetIsSession(value bool)
	Stackshot() objectivec.Object
	SetStackshot(value objectivec.Object)
	TriggerCount() uint32
	SetTriggerCount(value uint32)
	TriggerIDs() foundation.NSData
	SetTriggerIDs(value foundation.NSData)
}

// Init initializes the instance.
func (d DTKTraceTapMemo) Init() DTKTraceTapMemo {
	rv := objc.SendIfResponds[DTKTraceTapMemo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTKTraceTapMemo) Autorelease() DTKTraceTapMemo {
	rv := objc.SendIfResponds[DTKTraceTapMemo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTKTraceTapMemo creates a new DTKTraceTapMemo instance.
func NewDTKTraceTapMemo() DTKTraceTapMemo {
	class := getDTKTraceTapMemoClass()
	rv := objc.SendIfResponds[DTKTraceTapMemo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTKTraceTapMemo) Containers() foundation.NSValue {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("containers"))
	return foundation.NSValueFromID(objc.ID(rv))
}
func (d DTKTraceTapMemo) SetContainers(value foundation.NSValue) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setContainers:"), value)
}
func (d DTKTraceTapMemo) Datastream() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("datastream"))
	return rv
}
func (d DTKTraceTapMemo) SetDatastream(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDatastream:"), value)
}
func (d DTKTraceTapMemo) IsRawKtraceFile() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isRawKtraceFile"))
	return rv
}
func (d DTKTraceTapMemo) SetIsRawKtraceFile(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIsRawKtraceFile:"), value)
}
func (d DTKTraceTapMemo) IsSession() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isSession"))
	return rv
}
func (d DTKTraceTapMemo) SetIsSession(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIsSession:"), value)
}
func (d DTKTraceTapMemo) Stackshot() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("stackshot"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (d DTKTraceTapMemo) SetStackshot(value objectivec.Object) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setStackshot:"), value)
}
func (d DTKTraceTapMemo) TriggerCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("triggerCount"))
	return rv
}
func (d DTKTraceTapMemo) SetTriggerCount(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTriggerCount:"), value)
}
func (d DTKTraceTapMemo) TriggerIDs() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("triggerIDs"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (d DTKTraceTapMemo) SetTriggerIDs(value foundation.NSData) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTriggerIDs:"), value)
}
