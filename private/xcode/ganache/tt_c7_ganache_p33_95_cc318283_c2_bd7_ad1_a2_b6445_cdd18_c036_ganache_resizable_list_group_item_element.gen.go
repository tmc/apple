// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [CDD18C036GanacheResizableListGroupItemElement] class.
var (
	_CDD18C036GanacheResizableListGroupItemElementClass     CDD18C036GanacheResizableListGroupItemElementClass
	_CDD18C036GanacheResizableListGroupItemElementClassOnce sync.Once
)

func getCDD18C036GanacheResizableListGroupItemElementClass() CDD18C036GanacheResizableListGroupItemElementClass {
	_CDD18C036GanacheResizableListGroupItemElementClassOnce.Do(func() {
		_CDD18C036GanacheResizableListGroupItemElementClass = CDD18C036GanacheResizableListGroupItemElementClass{class: objc.GetClass("_TtC7GanacheP33_95CC318283C2BD7AD1A2B6445CDD18C036GanacheResizableListGroupItemElement")}
	})
	return _CDD18C036GanacheResizableListGroupItemElementClass
}

// GetCDD18C036GanacheResizableListGroupItemElementClass returns the class object for _TtC7GanacheP33_95CC318283C2BD7AD1A2B6445CDD18C036GanacheResizableListGroupItemElement.
func GetCDD18C036GanacheResizableListGroupItemElementClass() CDD18C036GanacheResizableListGroupItemElementClass {
	return getCDD18C036GanacheResizableListGroupItemElementClass()
}

type CDD18C036GanacheResizableListGroupItemElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CDD18C036GanacheResizableListGroupItemElementClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CDD18C036GanacheResizableListGroupItemElementClass) Alloc() CDD18C036GanacheResizableListGroupItemElement {
	rv := objc.SendIfResponds[CDD18C036GanacheResizableListGroupItemElement](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

type CDD18C036GanacheResizableListGroupItemElement struct {
	GanacheGanacheElement
}

// CDD18C036GanacheResizableListGroupItemElementFromID constructs a [CDD18C036GanacheResizableListGroupItemElement] from an objc.ID.
func CDD18C036GanacheResizableListGroupItemElementFromID(id objc.ID) CDD18C036GanacheResizableListGroupItemElement {
	return CDD18C036GanacheResizableListGroupItemElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure CDD18C036GanacheResizableListGroupItemElement implements ICDD18C036GanacheResizableListGroupItemElement.
var _ ICDD18C036GanacheResizableListGroupItemElement = CDD18C036GanacheResizableListGroupItemElement{}

// An interface definition for the [CDD18C036GanacheResizableListGroupItemElement] class.
type ICDD18C036GanacheResizableListGroupItemElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CDD18C036GanacheResizableListGroupItemElement) Autorelease() CDD18C036GanacheResizableListGroupItemElement {
	rv := objc.SendIfResponds[CDD18C036GanacheResizableListGroupItemElement](c.ID, objc.Sel("autorelease"))
	return rv
}
