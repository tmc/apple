// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTKPSessionRecordBundle] class.
var (
	_DTKPSessionRecordBundleClass     DTKPSessionRecordBundleClass
	_DTKPSessionRecordBundleClassOnce sync.Once
)

func getDTKPSessionRecordBundleClass() DTKPSessionRecordBundleClass {
	_DTKPSessionRecordBundleClassOnce.Do(func() {
		_DTKPSessionRecordBundleClass = DTKPSessionRecordBundleClass{class: objc.GetClass("DTKPSessionRecordBundle")}
	})
	return _DTKPSessionRecordBundleClass
}

// GetDTKPSessionRecordBundleClass returns the class object for DTKPSessionRecordBundle.
func GetDTKPSessionRecordBundleClass() DTKPSessionRecordBundleClass {
	return getDTKPSessionRecordBundleClass()
}

type DTKPSessionRecordBundleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTKPSessionRecordBundleClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTKPSessionRecordBundleClass) Alloc() DTKPSessionRecordBundle {
	rv := objc.SendIfResponds[DTKPSessionRecordBundle](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTKPSessionRecordBundle.DataBlocks]
//   - [DTKPSessionRecordBundle.SetDataBlocks]
//   - [DTKPSessionRecordBundle.Memo]
//   - [DTKPSessionRecordBundle.SetMemo]
type DTKPSessionRecordBundle struct {
	objectivec.Object
}

// DTKPSessionRecordBundleFromID constructs a [DTKPSessionRecordBundle] from an objc.ID.
func DTKPSessionRecordBundleFromID(id objc.ID) DTKPSessionRecordBundle {
	return DTKPSessionRecordBundle{objectivec.Object{ID: id}}
}

// Ensure DTKPSessionRecordBundle implements IDTKPSessionRecordBundle.
var _ IDTKPSessionRecordBundle = DTKPSessionRecordBundle{}

// An interface definition for the [DTKPSessionRecordBundle] class.
//
// # Methods
//
//   - [IDTKPSessionRecordBundle.DataBlocks]
//   - [IDTKPSessionRecordBundle.SetDataBlocks]
//   - [IDTKPSessionRecordBundle.Memo]
//   - [IDTKPSessionRecordBundle.SetMemo]
type IDTKPSessionRecordBundle interface {
	objectivec.IObject

	// Topic: Methods

	DataBlocks() foundation.INSArray
	SetDataBlocks(value foundation.INSArray)
	Memo() IDTTapMemo
	SetMemo(value IDTTapMemo)
}

// Init initializes the instance.
func (d DTKPSessionRecordBundle) Init() DTKPSessionRecordBundle {
	rv := objc.SendIfResponds[DTKPSessionRecordBundle](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTKPSessionRecordBundle) Autorelease() DTKPSessionRecordBundle {
	rv := objc.SendIfResponds[DTKPSessionRecordBundle](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTKPSessionRecordBundle creates a new DTKPSessionRecordBundle instance.
func NewDTKPSessionRecordBundle() DTKPSessionRecordBundle {
	class := getDTKPSessionRecordBundleClass()
	rv := objc.SendIfResponds[DTKPSessionRecordBundle](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTKPSessionRecordBundle) DataBlocks() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dataBlocks"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DTKPSessionRecordBundle) SetDataBlocks(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDataBlocks:"), value)
}
func (d DTKPSessionRecordBundle) Memo() IDTTapMemo {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("memo"))
	return DTTapMemoFromID(objc.ID(rv))
}
func (d DTKPSessionRecordBundle) SetMemo(value IDTTapMemo) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setMemo:"), value)
}
