// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DTSysmonTapMemo] class.
var (
	_DTSysmonTapMemoClass     DTSysmonTapMemoClass
	_DTSysmonTapMemoClassOnce sync.Once
)

func getDTSysmonTapMemoClass() DTSysmonTapMemoClass {
	_DTSysmonTapMemoClassOnce.Do(func() {
		_DTSysmonTapMemoClass = DTSysmonTapMemoClass{class: objc.GetClass("DTSysmonTapMemo")}
	})
	return _DTSysmonTapMemoClass
}

// GetDTSysmonTapMemoClass returns the class object for DTSysmonTapMemo.
func GetDTSysmonTapMemoClass() DTSysmonTapMemoClass {
	return getDTSysmonTapMemoClass()
}

type DTSysmonTapMemoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTSysmonTapMemoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTSysmonTapMemoClass) Alloc() DTSysmonTapMemo {
	rv := objc.SendIfResponds[DTSysmonTapMemo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTSysmonTapMemo.Samples]
//   - [DTSysmonTapMemo.SetSamples]
type DTSysmonTapMemo struct {
	DTTapDataMemo
}

// DTSysmonTapMemoFromID constructs a [DTSysmonTapMemo] from an objc.ID.
func DTSysmonTapMemoFromID(id objc.ID) DTSysmonTapMemo {
	return DTSysmonTapMemo{DTTapDataMemo: DTTapDataMemoFromID(id)}
}

// Ensure DTSysmonTapMemo implements IDTSysmonTapMemo.
var _ IDTSysmonTapMemo = DTSysmonTapMemo{}

// An interface definition for the [DTSysmonTapMemo] class.
//
// # Methods
//
//   - [IDTSysmonTapMemo.Samples]
//   - [IDTSysmonTapMemo.SetSamples]
type IDTSysmonTapMemo interface {
	IDTTapDataMemo

	// Topic: Methods

	Samples() foundation.INSArray
	SetSamples(value foundation.INSArray)
}

// Init initializes the instance.
func (d DTSysmonTapMemo) Init() DTSysmonTapMemo {
	rv := objc.SendIfResponds[DTSysmonTapMemo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTSysmonTapMemo) Autorelease() DTSysmonTapMemo {
	rv := objc.SendIfResponds[DTSysmonTapMemo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTSysmonTapMemo creates a new DTSysmonTapMemo instance.
func NewDTSysmonTapMemo() DTSysmonTapMemo {
	class := getDTSysmonTapMemoClass()
	rv := objc.SendIfResponds[DTSysmonTapMemo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTSysmonTapMemo) Samples() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("samples"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DTSysmonTapMemo) SetSamples(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSamples:"), value)
}
