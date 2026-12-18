// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTKPKDebugCodes] class.
var (
	_DTKPKDebugCodesClass     DTKPKDebugCodesClass
	_DTKPKDebugCodesClassOnce sync.Once
)

func getDTKPKDebugCodesClass() DTKPKDebugCodesClass {
	_DTKPKDebugCodesClassOnce.Do(func() {
		_DTKPKDebugCodesClass = DTKPKDebugCodesClass{class: objc.GetClass("DTKPKDebugCodes")}
	})
	return _DTKPKDebugCodesClass
}

// GetDTKPKDebugCodesClass returns the class object for DTKPKDebugCodes.
func GetDTKPKDebugCodesClass() DTKPKDebugCodesClass {
	return getDTKPKDebugCodesClass()
}

type DTKPKDebugCodesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTKPKDebugCodesClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTKPKDebugCodesClass) Alloc() DTKPKDebugCodes {
	rv := objc.SendIfResponds[DTKPKDebugCodes](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTKPKDebugCodes.AllKDebugCodes]
//   - [DTKPKDebugCodes.KdebugCodeWithNameForValue]
//   - [DTKPKDebugCodes.InitWithCodeMapping]
//   - [DTKPKDebugCodes.InitWithCodes]
type DTKPKDebugCodes struct {
	objectivec.Object
}

// DTKPKDebugCodesFromID constructs a [DTKPKDebugCodes] from an objc.ID.
func DTKPKDebugCodesFromID(id objc.ID) DTKPKDebugCodes {
	return DTKPKDebugCodes{objectivec.Object{ID: id}}
}

// Ensure DTKPKDebugCodes implements IDTKPKDebugCodes.
var _ IDTKPKDebugCodes = DTKPKDebugCodes{}

// An interface definition for the [DTKPKDebugCodes] class.
//
// # Methods
//
//   - [IDTKPKDebugCodes.AllKDebugCodes]
//   - [IDTKPKDebugCodes.KdebugCodeWithNameForValue]
//   - [IDTKPKDebugCodes.InitWithCodeMapping]
//   - [IDTKPKDebugCodes.InitWithCodes]
type IDTKPKDebugCodes interface {
	objectivec.IObject

	// Topic: Methods

	AllKDebugCodes() foundation.INSSet
	KdebugCodeWithNameForValue(value uint32) objectivec.IObject
	InitWithCodeMapping(mapping objectivec.IObject) DTKPKDebugCodes
	InitWithCodes(codes objectivec.IObject) DTKPKDebugCodes
}

// Init initializes the instance.
func (d DTKPKDebugCodes) Init() DTKPKDebugCodes {
	rv := objc.SendIfResponds[DTKPKDebugCodes](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTKPKDebugCodes) Autorelease() DTKPKDebugCodes {
	rv := objc.SendIfResponds[DTKPKDebugCodes](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTKPKDebugCodes creates a new DTKPKDebugCodes instance.
func NewDTKPKDebugCodes() DTKPKDebugCodes {
	class := getDTKPKDebugCodesClass()
	rv := objc.SendIfResponds[DTKPKDebugCodes](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTKPKDebugCodesWithCodeMapping(mapping objectivec.IObject) DTKPKDebugCodes {
	instance := getDTKPKDebugCodesClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCodeMapping:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTKPKDebugCodes{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCodeMapping:"), mapping)
	return DTKPKDebugCodesFromID(rv)
}

func NewDTKPKDebugCodesWithCodes(codes objectivec.IObject) DTKPKDebugCodes {
	instance := getDTKPKDebugCodesClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCodes:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTKPKDebugCodes{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCodes:"), codes)
	return DTKPKDebugCodesFromID(rv)
}

func (d DTKPKDebugCodes) KdebugCodeWithNameForValue(value uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("kdebugCodeWithNameForValue:"), value)
	return objectivec.Object{ID: rv}
}
func (d DTKPKDebugCodes) InitWithCodeMapping(mapping objectivec.IObject) DTKPKDebugCodes {
	rv := objc.SendIfResponds[DTKPKDebugCodes](d.ID, objc.Sel("initWithCodeMapping:"), mapping)
	return rv
}
func (d DTKPKDebugCodes) InitWithCodes(codes objectivec.IObject) DTKPKDebugCodes {
	rv := objc.SendIfResponds[DTKPKDebugCodes](d.ID, objc.Sel("initWithCodes:"), codes)
	return rv
}

func (_DTKPKDebugCodesClass DTKPKDebugCodesClass) CodesFromURLError(url foundation.NSURL) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTKPKDebugCodesClass.class), objc.Sel("codesFromURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (_DTKPKDebugCodesClass DTKPKDebugCodesClass) LocalKDebugCodes(codes *objc.ID) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTKPKDebugCodesClass.class), objc.Sel("localKDebugCodes:"), unsafe.Pointer(codes))
	return objectivec.Object{ID: rv}
}

func (d DTKPKDebugCodes) AllKDebugCodes() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("allKDebugCodes"))
	return foundation.NSSetFromID(objc.ID(rv))
}
