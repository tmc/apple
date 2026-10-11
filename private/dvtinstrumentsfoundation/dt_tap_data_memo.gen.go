// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DTTapDataMemo] class.
var (
	_DTTapDataMemoClass     DTTapDataMemoClass
	_DTTapDataMemoClassOnce sync.Once
)

func getDTTapDataMemoClass() DTTapDataMemoClass {
	_DTTapDataMemoClassOnce.Do(func() {
		_DTTapDataMemoClass = DTTapDataMemoClass{class: objc.GetClass("DTTapDataMemo")}
	})
	return _DTTapDataMemoClass
}

// GetDTTapDataMemoClass returns the class object for DTTapDataMemo.
func GetDTTapDataMemoClass() DTTapDataMemoClass {
	return getDTTapDataMemoClass()
}

type DTTapDataMemoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTTapDataMemoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTTapDataMemoClass) Alloc() DTTapDataMemo {
	rv := objc.SendIfResponds[DTTapDataMemo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTTapDataMemo.FinalMemo]
//   - [DTTapDataMemo.SetFinalMemo]
//   - [DTTapDataMemo.SupportsPeek]
//   - [DTTapDataMemo.SetSupportsPeek]
type DTTapDataMemo struct {
	DTTapMemo
}

// DTTapDataMemoFromID constructs a [DTTapDataMemo] from an objc.ID.
func DTTapDataMemoFromID(id objc.ID) DTTapDataMemo {
	return DTTapDataMemo{DTTapMemo: DTTapMemoFromID(id)}
}

// Ensure DTTapDataMemo implements IDTTapDataMemo.
var _ IDTTapDataMemo = DTTapDataMemo{}

// An interface definition for the [DTTapDataMemo] class.
//
// # Methods
//
//   - [IDTTapDataMemo.FinalMemo]
//   - [IDTTapDataMemo.SetFinalMemo]
//   - [IDTTapDataMemo.SupportsPeek]
//   - [IDTTapDataMemo.SetSupportsPeek]
type IDTTapDataMemo interface {
	IDTTapMemo

	// Topic: Methods

	FinalMemo() bool
	SetFinalMemo(value bool)
	SupportsPeek() bool
	SetSupportsPeek(value bool)
}

// Init initializes the instance.
func (d DTTapDataMemo) Init() DTTapDataMemo {
	rv := objc.SendIfResponds[DTTapDataMemo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTTapDataMemo) Autorelease() DTTapDataMemo {
	rv := objc.SendIfResponds[DTTapDataMemo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTTapDataMemo creates a new DTTapDataMemo instance.
func NewDTTapDataMemo() DTTapDataMemo {
	class := getDTTapDataMemoClass()
	rv := objc.SendIfResponds[DTTapDataMemo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTTapDataMemo) FinalMemo() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("finalMemo"))
	return rv
}
func (d DTTapDataMemo) SetFinalMemo(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFinalMemo:"), value)
}
func (d DTTapDataMemo) SupportsPeek() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("supportsPeek"))
	return rv
}
func (d DTTapDataMemo) SetSupportsPeek(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSupportsPeek:"), value)
}
