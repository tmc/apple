// Code generated from Apple documentation for ganachebufferviewer. DO NOT EDIT.

package ganachebufferviewer

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [ValueElement] class.
var (
	_ValueElementClass     ValueElementClass
	_ValueElementClassOnce sync.Once
)

func getValueElementClass() ValueElementClass {
	_ValueElementClassOnce.Do(func() {
		_ValueElementClass = ValueElementClass{class: objc.GetClass("_TtCC19GanacheBufferViewer40GanacheBufferViewerTableItemElementValue12ValueElement")}
	})
	return _ValueElementClass
}

// GetValueElementClass returns the class object for _TtCC19GanacheBufferViewer40GanacheBufferViewerTableItemElementValue12ValueElement.
func GetValueElementClass() ValueElementClass {
	return getValueElementClass()
}

type ValueElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc ValueElementClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc ValueElementClass) Alloc() ValueElement {
	rv := objc.SendIfResponds[ValueElement](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

type ValueElement struct {
	objectivec.Object
}

// ValueElementFromID constructs a [ValueElement] from an objc.ID.
func ValueElementFromID(id objc.ID) ValueElement {
	return ValueElement{objectivec.Object{ID: id}}
}

// Ensure ValueElement implements IValueElement.
var _ IValueElement = ValueElement{}

// An interface definition for the [ValueElement] class.
type IValueElement interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (v ValueElement) Autorelease() ValueElement {
	rv := objc.SendIfResponds[ValueElement](v.ID, objc.Sel("autorelease"))
	return rv
}
