// Code generated from Apple documentation for mtltoolsshaderprofiler. DO NOT EDIT.

package mtltoolsshaderprofiler

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MTLGRCPerFrameDataClass] class.
var (
	_MTLGRCPerFrameDataClassClass     MTLGRCPerFrameDataClassClass
	_MTLGRCPerFrameDataClassClassOnce sync.Once
)

func getMTLGRCPerFrameDataClassClass() MTLGRCPerFrameDataClassClass {
	_MTLGRCPerFrameDataClassClassOnce.Do(func() {
		_MTLGRCPerFrameDataClassClass = MTLGRCPerFrameDataClassClass{class: objc.GetClass("MTLGRCPerFrameDataClass")}
	})
	return _MTLGRCPerFrameDataClassClass
}

// GetMTLGRCPerFrameDataClassClass returns the class object for MTLGRCPerFrameDataClass.
func GetMTLGRCPerFrameDataClassClass() MTLGRCPerFrameDataClassClass {
	return getMTLGRCPerFrameDataClassClass()
}

type MTLGRCPerFrameDataClassClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MTLGRCPerFrameDataClassClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MTLGRCPerFrameDataClassClass) Alloc() MTLGRCPerFrameDataClass {
	rv := objc.SendIfResponds[MTLGRCPerFrameDataClass](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MTLGRCPerFrameDataClass struct {
	objectivec.Object
}

// MTLGRCPerFrameDataClassFromID constructs a [MTLGRCPerFrameDataClass] from an objc.ID.
func MTLGRCPerFrameDataClassFromID(id objc.ID) MTLGRCPerFrameDataClass {
	return MTLGRCPerFrameDataClass{objectivec.Object{ID: id}}
}

// Ensure MTLGRCPerFrameDataClass implements IMTLGRCPerFrameDataClass.
var _ IMTLGRCPerFrameDataClass = MTLGRCPerFrameDataClass{}

// An interface definition for the [MTLGRCPerFrameDataClass] class.
type IMTLGRCPerFrameDataClass interface {
	objectivec.IObject
}

// Init initializes the instance.
func (m MTLGRCPerFrameDataClass) Init() MTLGRCPerFrameDataClass {
	rv := objc.SendIfResponds[MTLGRCPerFrameDataClass](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MTLGRCPerFrameDataClass) Autorelease() MTLGRCPerFrameDataClass {
	rv := objc.SendIfResponds[MTLGRCPerFrameDataClass](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMTLGRCPerFrameDataClass creates a new MTLGRCPerFrameDataClass instance.
func NewMTLGRCPerFrameDataClass() MTLGRCPerFrameDataClass {
	class := getMTLGRCPerFrameDataClassClass()
	rv := objc.SendIfResponds[MTLGRCPerFrameDataClass](objc.ID(class.class), objc.Sel("new"))
	return rv
}
