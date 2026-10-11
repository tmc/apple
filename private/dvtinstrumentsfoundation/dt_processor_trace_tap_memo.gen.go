// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DTProcessorTraceTapMemo] class.
var (
	_DTProcessorTraceTapMemoClass     DTProcessorTraceTapMemoClass
	_DTProcessorTraceTapMemoClassOnce sync.Once
)

func getDTProcessorTraceTapMemoClass() DTProcessorTraceTapMemoClass {
	_DTProcessorTraceTapMemoClassOnce.Do(func() {
		_DTProcessorTraceTapMemoClass = DTProcessorTraceTapMemoClass{class: objc.GetClass("DTProcessorTraceTapMemo")}
	})
	return _DTProcessorTraceTapMemoClass
}

// GetDTProcessorTraceTapMemoClass returns the class object for DTProcessorTraceTapMemo.
func GetDTProcessorTraceTapMemoClass() DTProcessorTraceTapMemoClass {
	return getDTProcessorTraceTapMemoClass()
}

type DTProcessorTraceTapMemoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTProcessorTraceTapMemoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTProcessorTraceTapMemoClass) Alloc() DTProcessorTraceTapMemo {
	rv := objc.SendIfResponds[DTProcessorTraceTapMemo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DTProcessorTraceTapMemo struct {
	DTTapDataMemo
}

// DTProcessorTraceTapMemoFromID constructs a [DTProcessorTraceTapMemo] from an objc.ID.
func DTProcessorTraceTapMemoFromID(id objc.ID) DTProcessorTraceTapMemo {
	return DTProcessorTraceTapMemo{DTTapDataMemo: DTTapDataMemoFromID(id)}
}

// Ensure DTProcessorTraceTapMemo implements IDTProcessorTraceTapMemo.
var _ IDTProcessorTraceTapMemo = DTProcessorTraceTapMemo{}

// An interface definition for the [DTProcessorTraceTapMemo] class.
type IDTProcessorTraceTapMemo interface {
	IDTTapDataMemo
}

// Init initializes the instance.
func (d DTProcessorTraceTapMemo) Init() DTProcessorTraceTapMemo {
	rv := objc.SendIfResponds[DTProcessorTraceTapMemo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTProcessorTraceTapMemo) Autorelease() DTProcessorTraceTapMemo {
	rv := objc.SendIfResponds[DTProcessorTraceTapMemo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTProcessorTraceTapMemo creates a new DTProcessorTraceTapMemo instance.
func NewDTProcessorTraceTapMemo() DTProcessorTraceTapMemo {
	class := getDTProcessorTraceTapMemoClass()
	rv := objc.SendIfResponds[DTProcessorTraceTapMemo](objc.ID(class.class), objc.Sel("new"))
	return rv
}
