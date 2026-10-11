// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUScanOverlay] class.
var (
	_VMUScanOverlayClass     VMUScanOverlayClass
	_VMUScanOverlayClassOnce sync.Once
)

func getVMUScanOverlayClass() VMUScanOverlayClass {
	_VMUScanOverlayClassOnce.Do(func() {
		_VMUScanOverlayClass = VMUScanOverlayClass{class: objc.GetClass("VMUScanOverlay")}
	})
	return _VMUScanOverlayClass
}

// GetVMUScanOverlayClass returns the class object for VMUScanOverlay.
func GetVMUScanOverlayClass() VMUScanOverlayClass {
	return getVMUScanOverlayClass()
}

type VMUScanOverlayClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUScanOverlayClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUScanOverlayClass) Alloc() VMUScanOverlay {
	rv := objc.SendIfResponds[VMUScanOverlay](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUScanOverlay.AddMetadataRefinementRule]
//   - [VMUScanOverlay.InitWithScanner]
//   - [VMUScanOverlay.RefinementRules]
type VMUScanOverlay struct {
	objectivec.Object
}

// VMUScanOverlayFromID constructs a [VMUScanOverlay] from an objc.ID.
func VMUScanOverlayFromID(id objc.ID) VMUScanOverlay {
	return VMUScanOverlay{objectivec.Object{ID: id}}
}

// Ensure VMUScanOverlay implements IVMUScanOverlay.
var _ IVMUScanOverlay = VMUScanOverlay{}

// An interface definition for the [VMUScanOverlay] class.
//
// # Methods
//
//   - [IVMUScanOverlay.AddMetadataRefinementRule]
//   - [IVMUScanOverlay.InitWithScanner]
//   - [IVMUScanOverlay.RefinementRules]
type IVMUScanOverlay interface {
	objectivec.IObject

	// Topic: Methods

	AddMetadataRefinementRule(rule unsafe.Pointer)
	InitWithScanner(scanner objectivec.IObject) VMUScanOverlay
	RefinementRules() foundation.INSArray
}

// Init initializes the instance.
func (v VMUScanOverlay) Init() VMUScanOverlay {
	rv := objc.SendIfResponds[VMUScanOverlay](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUScanOverlay) Autorelease() VMUScanOverlay {
	rv := objc.SendIfResponds[VMUScanOverlay](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUScanOverlay creates a new VMUScanOverlay instance.
func NewVMUScanOverlay() VMUScanOverlay {
	class := getVMUScanOverlayClass()
	rv := objc.SendIfResponds[VMUScanOverlay](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUScanOverlayWithScanner(scanner objectivec.IObject) VMUScanOverlay {
	instance := getVMUScanOverlayClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithScanner:"), scanner)
	return VMUScanOverlayFromID(rv)
}

func (v VMUScanOverlay) AddMetadataRefinementRule(rule unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("addMetadataRefinementRule:"), rule)
}
func (v VMUScanOverlay) InitWithScanner(scanner objectivec.IObject) VMUScanOverlay {
	rv := objc.SendIfResponds[VMUScanOverlay](v.ID, objc.Sel("initWithScanner:"), scanner)
	return rv
}

func (_VMUScanOverlayClass VMUScanOverlayClass) DefaultOverlayWithScanner(scanner objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUScanOverlayClass.class), objc.Sel("defaultOverlayWithScanner:"), scanner)
	return objectivec.Object{ID: rv}
}
func (_VMUScanOverlayClass VMUScanOverlayClass) DefaultOverlay() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUScanOverlayClass.class), objc.Sel("defaultOverlay"))
	return objectivec.Object{ID: rv}
}

func (v VMUScanOverlay) RefinementRules() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("refinementRules"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
