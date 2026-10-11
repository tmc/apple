// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTSysmonTapSupportedAttributes] class.
var (
	_DTSysmonTapSupportedAttributesClass     DTSysmonTapSupportedAttributesClass
	_DTSysmonTapSupportedAttributesClassOnce sync.Once
)

func getDTSysmonTapSupportedAttributesClass() DTSysmonTapSupportedAttributesClass {
	_DTSysmonTapSupportedAttributesClassOnce.Do(func() {
		_DTSysmonTapSupportedAttributesClass = DTSysmonTapSupportedAttributesClass{class: objc.GetClass("DTSysmonTapSupportedAttributes")}
	})
	return _DTSysmonTapSupportedAttributesClass
}

// GetDTSysmonTapSupportedAttributesClass returns the class object for DTSysmonTapSupportedAttributes.
func GetDTSysmonTapSupportedAttributesClass() DTSysmonTapSupportedAttributesClass {
	return getDTSysmonTapSupportedAttributesClass()
}

type DTSysmonTapSupportedAttributesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTSysmonTapSupportedAttributesClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTSysmonTapSupportedAttributesClass) Alloc() DTSysmonTapSupportedAttributes {
	rv := objc.SendIfResponds[DTSysmonTapSupportedAttributes](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DTSysmonTapSupportedAttributes struct {
	objectivec.Object
}

// DTSysmonTapSupportedAttributesFromID constructs a [DTSysmonTapSupportedAttributes] from an objc.ID.
func DTSysmonTapSupportedAttributesFromID(id objc.ID) DTSysmonTapSupportedAttributes {
	return DTSysmonTapSupportedAttributes{objectivec.Object{ID: id}}
}

// Ensure DTSysmonTapSupportedAttributes implements IDTSysmonTapSupportedAttributes.
var _ IDTSysmonTapSupportedAttributes = DTSysmonTapSupportedAttributes{}

// An interface definition for the [DTSysmonTapSupportedAttributes] class.
type IDTSysmonTapSupportedAttributes interface {
	objectivec.IObject
}

// Init initializes the instance.
func (d DTSysmonTapSupportedAttributes) Init() DTSysmonTapSupportedAttributes {
	rv := objc.SendIfResponds[DTSysmonTapSupportedAttributes](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTSysmonTapSupportedAttributes) Autorelease() DTSysmonTapSupportedAttributes {
	rv := objc.SendIfResponds[DTSysmonTapSupportedAttributes](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTSysmonTapSupportedAttributes creates a new DTSysmonTapSupportedAttributes instance.
func NewDTSysmonTapSupportedAttributes() DTSysmonTapSupportedAttributes {
	class := getDTSysmonTapSupportedAttributesClass()
	rv := objc.SendIfResponds[DTSysmonTapSupportedAttributes](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_DTSysmonTapSupportedAttributesClass DTSysmonTapSupportedAttributesClass) LocalCoalitionAttributes() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTSysmonTapSupportedAttributesClass.class), objc.Sel("localCoalitionAttributes"))
	return objectivec.Object{ID: rv}
}
func (_DTSysmonTapSupportedAttributesClass DTSysmonTapSupportedAttributesClass) LocalCoalitionAttributesMap() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTSysmonTapSupportedAttributesClass.class), objc.Sel("localCoalitionAttributesMap"))
	return objectivec.Object{ID: rv}
}
func (_DTSysmonTapSupportedAttributesClass DTSysmonTapSupportedAttributesClass) LocalProcessAttributes() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTSysmonTapSupportedAttributesClass.class), objc.Sel("localProcessAttributes"))
	return objectivec.Object{ID: rv}
}
func (_DTSysmonTapSupportedAttributesClass DTSysmonTapSupportedAttributesClass) LocalProcessAttributesMap() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTSysmonTapSupportedAttributesClass.class), objc.Sel("localProcessAttributesMap"))
	return objectivec.Object{ID: rv}
}
func (_DTSysmonTapSupportedAttributesClass DTSysmonTapSupportedAttributesClass) LocalSystemAttributes() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTSysmonTapSupportedAttributesClass.class), objc.Sel("localSystemAttributes"))
	return objectivec.Object{ID: rv}
}
func (_DTSysmonTapSupportedAttributesClass DTSysmonTapSupportedAttributesClass) LocalSystemAttributesMap() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTSysmonTapSupportedAttributesClass.class), objc.Sel("localSystemAttributesMap"))
	return objectivec.Object{ID: rv}
}
