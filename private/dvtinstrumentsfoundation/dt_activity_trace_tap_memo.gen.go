// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTActivityTraceTapMemo] class.
var (
	_DTActivityTraceTapMemoClass     DTActivityTraceTapMemoClass
	_DTActivityTraceTapMemoClassOnce sync.Once
)

func getDTActivityTraceTapMemoClass() DTActivityTraceTapMemoClass {
	_DTActivityTraceTapMemoClassOnce.Do(func() {
		_DTActivityTraceTapMemoClass = DTActivityTraceTapMemoClass{class: objc.GetClass("DTActivityTraceTapMemo")}
	})
	return _DTActivityTraceTapMemoClass
}

// GetDTActivityTraceTapMemoClass returns the class object for DTActivityTraceTapMemo.
func GetDTActivityTraceTapMemoClass() DTActivityTraceTapMemoClass {
	return getDTActivityTraceTapMemoClass()
}

type DTActivityTraceTapMemoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTActivityTraceTapMemoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTActivityTraceTapMemoClass) Alloc() DTActivityTraceTapMemo {
	rv := objc.SendIfResponds[DTActivityTraceTapMemo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTActivityTraceTapMemo.GetBufferWithLength]
//   - [DTActivityTraceTapMemo.LastMachContinuousTimeSeen]
//   - [DTActivityTraceTapMemo.SetLastMachContinuousTimeSeen]
//   - [DTActivityTraceTapMemo.InitWithData]
//   - [DTActivityTraceTapMemo.InitWithMessage]
type DTActivityTraceTapMemo struct {
	DTTapDataMemo
}

// DTActivityTraceTapMemoFromID constructs a [DTActivityTraceTapMemo] from an objc.ID.
func DTActivityTraceTapMemoFromID(id objc.ID) DTActivityTraceTapMemo {
	return DTActivityTraceTapMemo{DTTapDataMemo: DTTapDataMemoFromID(id)}
}

// Ensure DTActivityTraceTapMemo implements IDTActivityTraceTapMemo.
var _ IDTActivityTraceTapMemo = DTActivityTraceTapMemo{}

// An interface definition for the [DTActivityTraceTapMemo] class.
//
// # Methods
//
//   - [IDTActivityTraceTapMemo.GetBufferWithLength]
//   - [IDTActivityTraceTapMemo.LastMachContinuousTimeSeen]
//   - [IDTActivityTraceTapMemo.SetLastMachContinuousTimeSeen]
//   - [IDTActivityTraceTapMemo.InitWithData]
//   - [IDTActivityTraceTapMemo.InitWithMessage]
type IDTActivityTraceTapMemo interface {
	IDTTapDataMemo

	// Topic: Methods

	GetBufferWithLength(length *uint64) unsafe.Pointer
	LastMachContinuousTimeSeen() uint64
	SetLastMachContinuousTimeSeen(value uint64)
	InitWithData(data objectivec.IObject) DTActivityTraceTapMemo
	InitWithMessage(message objectivec.IObject) DTActivityTraceTapMemo
}

// Init initializes the instance.
func (d DTActivityTraceTapMemo) Init() DTActivityTraceTapMemo {
	rv := objc.SendIfResponds[DTActivityTraceTapMemo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTActivityTraceTapMemo) Autorelease() DTActivityTraceTapMemo {
	rv := objc.SendIfResponds[DTActivityTraceTapMemo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTActivityTraceTapMemo creates a new DTActivityTraceTapMemo instance.
func NewDTActivityTraceTapMemo() DTActivityTraceTapMemo {
	class := getDTActivityTraceTapMemoClass()
	rv := objc.SendIfResponds[DTActivityTraceTapMemo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTActivityTraceTapMemoWithData(data objectivec.IObject) DTActivityTraceTapMemo {
	instance := getDTActivityTraceTapMemoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithData:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTActivityTraceTapMemo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithData:"), data)
	return DTActivityTraceTapMemoFromID(rv)
}

func NewDTActivityTraceTapMemoWithMessage(message objectivec.IObject) DTActivityTraceTapMemo {
	instance := getDTActivityTraceTapMemoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithMessage:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTActivityTraceTapMemo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMessage:"), message)
	return DTActivityTraceTapMemoFromID(rv)
}

func (d DTActivityTraceTapMemo) GetBufferWithLength(length *uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("getBufferWithLength:"), unsafe.Pointer(length))
	return rv
}
func (d DTActivityTraceTapMemo) InitWithData(data objectivec.IObject) DTActivityTraceTapMemo {
	rv := objc.SendIfResponds[DTActivityTraceTapMemo](d.ID, objc.Sel("initWithData:"), data)
	return rv
}
func (d DTActivityTraceTapMemo) InitWithMessage(message objectivec.IObject) DTActivityTraceTapMemo {
	rv := objc.SendIfResponds[DTActivityTraceTapMemo](d.ID, objc.Sel("initWithMessage:"), message)
	return rv
}

func (d DTActivityTraceTapMemo) LastMachContinuousTimeSeen() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("lastMachContinuousTimeSeen"))
	return rv
}
func (d DTActivityTraceTapMemo) SetLastMachContinuousTimeSeen(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setLastMachContinuousTimeSeen:"), value)
}
