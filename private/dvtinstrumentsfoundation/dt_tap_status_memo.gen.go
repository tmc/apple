// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTTapStatusMemo] class.
var (
	_DTTapStatusMemoClass     DTTapStatusMemoClass
	_DTTapStatusMemoClassOnce sync.Once
)

func getDTTapStatusMemoClass() DTTapStatusMemoClass {
	_DTTapStatusMemoClassOnce.Do(func() {
		_DTTapStatusMemoClass = DTTapStatusMemoClass{class: objc.GetClass("DTTapStatusMemo")}
	})
	return _DTTapStatusMemoClass
}

// GetDTTapStatusMemoClass returns the class object for DTTapStatusMemo.
func GetDTTapStatusMemoClass() DTTapStatusMemoClass {
	return getDTTapStatusMemoClass()
}

type DTTapStatusMemoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTTapStatusMemoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTTapStatusMemoClass) Alloc() DTTapStatusMemo {
	rv := objc.SendIfResponds[DTTapStatusMemo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTTapStatusMemo.Info]
//   - [DTTapStatusMemo.SetInfo]
//   - [DTTapStatusMemo.Notice]
//   - [DTTapStatusMemo.SetNotice]
//   - [DTTapStatusMemo.Status]
//   - [DTTapStatusMemo.SetStatus]
//   - [DTTapStatusMemo.Timestamp]
//   - [DTTapStatusMemo.SetTimestamp]
//   - [DTTapStatusMemo.InitWithStatusNotice]
//   - [DTTapStatusMemo.InitWithStatusNoticeInfo]
//   - [DTTapStatusMemo.InitWithStatusNoticeInfoTimestamp]
type DTTapStatusMemo struct {
	DTTapMemo
}

// DTTapStatusMemoFromID constructs a [DTTapStatusMemo] from an objc.ID.
func DTTapStatusMemoFromID(id objc.ID) DTTapStatusMemo {
	return DTTapStatusMemo{DTTapMemo: DTTapMemoFromID(id)}
}

// Ensure DTTapStatusMemo implements IDTTapStatusMemo.
var _ IDTTapStatusMemo = DTTapStatusMemo{}

// An interface definition for the [DTTapStatusMemo] class.
//
// # Methods
//
//   - [IDTTapStatusMemo.Info]
//   - [IDTTapStatusMemo.SetInfo]
//   - [IDTTapStatusMemo.Notice]
//   - [IDTTapStatusMemo.SetNotice]
//   - [IDTTapStatusMemo.Status]
//   - [IDTTapStatusMemo.SetStatus]
//   - [IDTTapStatusMemo.Timestamp]
//   - [IDTTapStatusMemo.SetTimestamp]
//   - [IDTTapStatusMemo.InitWithStatusNotice]
//   - [IDTTapStatusMemo.InitWithStatusNoticeInfo]
//   - [IDTTapStatusMemo.InitWithStatusNoticeInfoTimestamp]
type IDTTapStatusMemo interface {
	IDTTapMemo

	// Topic: Methods

	Info() foundation.INSDictionary
	SetInfo(value foundation.INSDictionary)
	Notice() string
	SetNotice(value string)
	Status() uint32
	SetStatus(value uint32)
	Timestamp() uint64
	SetTimestamp(value uint64)
	InitWithStatusNotice(status uint32, notice objectivec.IObject) DTTapStatusMemo
	InitWithStatusNoticeInfo(status uint32, notice objectivec.IObject, info objectivec.IObject) DTTapStatusMemo
	InitWithStatusNoticeInfoTimestamp(status uint32, notice objectivec.IObject, info objectivec.IObject, timestamp uint64) DTTapStatusMemo
}

// Init initializes the instance.
func (d DTTapStatusMemo) Init() DTTapStatusMemo {
	rv := objc.SendIfResponds[DTTapStatusMemo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTTapStatusMemo) Autorelease() DTTapStatusMemo {
	rv := objc.SendIfResponds[DTTapStatusMemo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTTapStatusMemo creates a new DTTapStatusMemo instance.
func NewDTTapStatusMemo() DTTapStatusMemo {
	class := getDTTapStatusMemoClass()
	rv := objc.SendIfResponds[DTTapStatusMemo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTTapStatusMemoWithStatusNotice(status uint32, notice objectivec.IObject) DTTapStatusMemo {
	instance := getDTTapStatusMemoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStatus:notice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTTapStatusMemo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStatus:notice:"), status, notice)
	return DTTapStatusMemoFromID(rv)
}

func NewDTTapStatusMemoWithStatusNoticeInfo(status uint32, notice objectivec.IObject, info objectivec.IObject) DTTapStatusMemo {
	instance := getDTTapStatusMemoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStatus:notice:info:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTTapStatusMemo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStatus:notice:info:"), status, notice, info)
	return DTTapStatusMemoFromID(rv)
}

func NewDTTapStatusMemoWithStatusNoticeInfoTimestamp(status uint32, notice objectivec.IObject, info objectivec.IObject, timestamp uint64) DTTapStatusMemo {
	instance := getDTTapStatusMemoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStatus:notice:info:timestamp:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTTapStatusMemo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStatus:notice:info:timestamp:"), status, notice, info, timestamp)
	return DTTapStatusMemoFromID(rv)
}

func (d DTTapStatusMemo) InitWithStatusNotice(status uint32, notice objectivec.IObject) DTTapStatusMemo {
	rv := objc.SendIfResponds[DTTapStatusMemo](d.ID, objc.Sel("initWithStatus:notice:"), status, notice)
	return rv
}
func (d DTTapStatusMemo) InitWithStatusNoticeInfo(status uint32, notice objectivec.IObject, info objectivec.IObject) DTTapStatusMemo {
	rv := objc.SendIfResponds[DTTapStatusMemo](d.ID, objc.Sel("initWithStatus:notice:info:"), status, notice, info)
	return rv
}
func (d DTTapStatusMemo) InitWithStatusNoticeInfoTimestamp(status uint32, notice objectivec.IObject, info objectivec.IObject, timestamp uint64) DTTapStatusMemo {
	rv := objc.SendIfResponds[DTTapStatusMemo](d.ID, objc.Sel("initWithStatus:notice:info:timestamp:"), status, notice, info, timestamp)
	return rv
}

func (d DTTapStatusMemo) Info() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("info"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DTTapStatusMemo) SetInfo(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setInfo:"), value)
}
func (d DTTapStatusMemo) Notice() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("notice"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTTapStatusMemo) SetNotice(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setNotice:"), objc.String(value))
}
func (d DTTapStatusMemo) Status() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("status"))
	return rv
}
func (d DTTapStatusMemo) SetStatus(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setStatus:"), value)
}
func (d DTTapStatusMemo) Timestamp() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("timestamp"))
	return rv
}
func (d DTTapStatusMemo) SetTimestamp(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTimestamp:"), value)
}
