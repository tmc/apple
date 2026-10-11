// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUAbstractSerializer] class.
var (
	_DvtVMUAbstractSerializerClass     DvtVMUAbstractSerializerClass
	_DvtVMUAbstractSerializerClassOnce sync.Once
)

func getDvtVMUAbstractSerializerClass() DvtVMUAbstractSerializerClass {
	_DvtVMUAbstractSerializerClassOnce.Do(func() {
		_DvtVMUAbstractSerializerClass = DvtVMUAbstractSerializerClass{class: objc.GetClass("DVT_VMUAbstractSerializer")}
	})
	return _DvtVMUAbstractSerializerClass
}

// GetDvtVMUAbstractSerializerClass returns the class object for DVT_VMUAbstractSerializer.
func GetDvtVMUAbstractSerializerClass() DvtVMUAbstractSerializerClass {
	return getDvtVMUAbstractSerializerClass()
}

type DvtVMUAbstractSerializerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUAbstractSerializerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUAbstractSerializerClass) Alloc() DvtVMUAbstractSerializer {
	rv := objc.SendIfResponds[DvtVMUAbstractSerializer](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DvtVMUAbstractSerializer struct {
	objectivec.Object
}

// DvtVMUAbstractSerializerFromID constructs a [DvtVMUAbstractSerializer] from an objc.ID.
func DvtVMUAbstractSerializerFromID(id objc.ID) DvtVMUAbstractSerializer {
	return DvtVMUAbstractSerializer{objectivec.Object{ID: id}}
}

// DVT_VMUAbstractSerializerFromID is an alias for [DvtVMUAbstractSerializerFromID] for cross-framework compatibility.
func DVT_VMUAbstractSerializerFromID(id objc.ID) DvtVMUAbstractSerializer {
	return DvtVMUAbstractSerializerFromID(id)
}

// Ensure DvtVMUAbstractSerializer implements IDvtVMUAbstractSerializer.
var _ IDvtVMUAbstractSerializer = DvtVMUAbstractSerializer{}

// An interface definition for the [DvtVMUAbstractSerializer] class.
type IDvtVMUAbstractSerializer interface {
	objectivec.IObject
}

// Init initializes the instance.
func (d DvtVMUAbstractSerializer) Init() DvtVMUAbstractSerializer {
	rv := objc.SendIfResponds[DvtVMUAbstractSerializer](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUAbstractSerializer) Autorelease() DvtVMUAbstractSerializer {
	rv := objc.SendIfResponds[DvtVMUAbstractSerializer](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUAbstractSerializer creates a new DvtVMUAbstractSerializer instance.
func NewDvtVMUAbstractSerializer() DvtVMUAbstractSerializer {
	class := getDvtVMUAbstractSerializerClass()
	rv := objc.SendIfResponds[DvtVMUAbstractSerializer](objc.ID(class.class), objc.Sel("new"))
	return rv
}
