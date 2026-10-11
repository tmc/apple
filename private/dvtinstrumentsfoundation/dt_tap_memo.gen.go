// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTTapMemo] class.
var (
	_DTTapMemoClass     DTTapMemoClass
	_DTTapMemoClassOnce sync.Once
)

func getDTTapMemoClass() DTTapMemoClass {
	_DTTapMemoClassOnce.Do(func() {
		_DTTapMemoClass = DTTapMemoClass{class: objc.GetClass("DTTapMemo")}
	})
	return _DTTapMemoClass
}

// GetDTTapMemoClass returns the class object for DTTapMemo.
func GetDTTapMemoClass() DTTapMemoClass {
	return getDTTapMemoClass()
}

type DTTapMemoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTTapMemoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTTapMemoClass) Alloc() DTTapMemo {
	rv := objc.SendIfResponds[DTTapMemo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTTapMemo.TapVersion]
//   - [DTTapMemo.SetTapVersion]
type DTTapMemo struct {
	objectivec.Object
}

// DTTapMemoFromID constructs a [DTTapMemo] from an objc.ID.
func DTTapMemoFromID(id objc.ID) DTTapMemo {
	return DTTapMemo{objectivec.Object{ID: id}}
}

// Ensure DTTapMemo implements IDTTapMemo.
var _ IDTTapMemo = DTTapMemo{}

// An interface definition for the [DTTapMemo] class.
//
// # Methods
//
//   - [IDTTapMemo.TapVersion]
//   - [IDTTapMemo.SetTapVersion]
type IDTTapMemo interface {
	objectivec.IObject

	// Topic: Methods

	TapVersion() uint32
	SetTapVersion(value uint32)
}

// Init initializes the instance.
func (d DTTapMemo) Init() DTTapMemo {
	rv := objc.SendIfResponds[DTTapMemo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTTapMemo) Autorelease() DTTapMemo {
	rv := objc.SendIfResponds[DTTapMemo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTTapMemo creates a new DTTapMemo instance.
func NewDTTapMemo() DTTapMemo {
	class := getDTTapMemoClass()
	rv := objc.SendIfResponds[DTTapMemo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTTapMemo) TapVersion() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("tapVersion"))
	return rv
}
func (d DTTapMemo) SetTapVersion(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTapVersion:"), value)
}
