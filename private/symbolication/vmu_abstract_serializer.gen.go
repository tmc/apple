// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUAbstractSerializer] class.
var (
	_VMUAbstractSerializerClass     VMUAbstractSerializerClass
	_VMUAbstractSerializerClassOnce sync.Once
)

func getVMUAbstractSerializerClass() VMUAbstractSerializerClass {
	_VMUAbstractSerializerClassOnce.Do(func() {
		_VMUAbstractSerializerClass = VMUAbstractSerializerClass{class: objc.GetClass("VMUAbstractSerializer")}
	})
	return _VMUAbstractSerializerClass
}

// GetVMUAbstractSerializerClass returns the class object for VMUAbstractSerializer.
func GetVMUAbstractSerializerClass() VMUAbstractSerializerClass {
	return getVMUAbstractSerializerClass()
}

type VMUAbstractSerializerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUAbstractSerializerClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUAbstractSerializerClass) Alloc() VMUAbstractSerializer {
	rv := objc.SendIfResponds[VMUAbstractSerializer](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

type VMUAbstractSerializer struct {
	objectivec.Object
}

// VMUAbstractSerializerFromID constructs a [VMUAbstractSerializer] from an objc.ID.
func VMUAbstractSerializerFromID(id objc.ID) VMUAbstractSerializer {
	return VMUAbstractSerializer{objectivec.Object{ID: id}}
}

// Ensure VMUAbstractSerializer implements IVMUAbstractSerializer.
var _ IVMUAbstractSerializer = VMUAbstractSerializer{}

// An interface definition for the [VMUAbstractSerializer] class.
type IVMUAbstractSerializer interface {
	objectivec.IObject
}

// Init initializes the instance.
func (v VMUAbstractSerializer) Init() VMUAbstractSerializer {
	rv := objc.SendIfResponds[VMUAbstractSerializer](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUAbstractSerializer) Autorelease() VMUAbstractSerializer {
	rv := objc.SendIfResponds[VMUAbstractSerializer](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUAbstractSerializer creates a new VMUAbstractSerializer instance.
func NewVMUAbstractSerializer() VMUAbstractSerializer {
	class := getVMUAbstractSerializerClass()
	rv := objc.SendIfResponds[VMUAbstractSerializer](objc.ID(class.class), objc.Sel("new"))
	return rv
}
