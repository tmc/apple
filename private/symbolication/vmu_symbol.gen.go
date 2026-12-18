// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUSymbol] class.
var (
	_VMUSymbolClass     VMUSymbolClass
	_VMUSymbolClassOnce sync.Once
)

func getVMUSymbolClass() VMUSymbolClass {
	_VMUSymbolClassOnce.Do(func() {
		_VMUSymbolClass = VMUSymbolClass{class: objc.GetClass("VMUSymbol")}
	})
	return _VMUSymbolClass
}

// GetVMUSymbolClass returns the class object for VMUSymbol.
func GetVMUSymbolClass() VMUSymbolClass {
	return getVMUSymbolClass()
}

type VMUSymbolClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUSymbolClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUSymbolClass) Alloc() VMUSymbol {
	rv := objc.SendIfResponds[VMUSymbol](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUSymbol.Name]
//   - [VMUSymbol.SourceInfoForAddress]
//   - [VMUSymbol.InitWithSymbolicatorAddress]
type VMUSymbol struct {
	objectivec.Object
}

// VMUSymbolFromID constructs a [VMUSymbol] from an objc.ID.
func VMUSymbolFromID(id objc.ID) VMUSymbol {
	return VMUSymbol{objectivec.Object{ID: id}}
}

// Ensure VMUSymbol implements IVMUSymbol.
var _ IVMUSymbol = VMUSymbol{}

// An interface definition for the [VMUSymbol] class.
//
// # Methods
//
//   - [IVMUSymbol.Name]
//   - [IVMUSymbol.SourceInfoForAddress]
//   - [IVMUSymbol.InitWithSymbolicatorAddress]
type IVMUSymbol interface {
	objectivec.IObject

	// Topic: Methods

	Name() objectivec.IObject
	SourceInfoForAddress(address uint64) objectivec.IObject
	InitWithSymbolicatorAddress(symbolicator CSTypeRef, address uint64) VMUSymbol
}

// Init initializes the instance.
func (v VMUSymbol) Init() VMUSymbol {
	rv := objc.SendIfResponds[VMUSymbol](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUSymbol) Autorelease() VMUSymbol {
	rv := objc.SendIfResponds[VMUSymbol](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUSymbol creates a new VMUSymbol instance.
func NewVMUSymbol() VMUSymbol {
	class := getVMUSymbolClass()
	rv := objc.SendIfResponds[VMUSymbol](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUSymbolWithSymbolicatorAddress(symbolicator CSTypeRef, address uint64) VMUSymbol {
	instance := getVMUSymbolClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSymbolicator:address:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUSymbol{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSymbolicator:address:"), symbolicator, address)
	return VMUSymbolFromID(rv)
}

func (v VMUSymbol) Name() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("name"))
	return objectivec.Object{ID: rv}
}
func (v VMUSymbol) SourceInfoForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("sourceInfoForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUSymbol) InitWithSymbolicatorAddress(symbolicator CSTypeRef, address uint64) VMUSymbol {
	rv := objc.SendIfResponds[VMUSymbol](v.ID, objc.Sel("initWithSymbolicator:address:"), symbolicator, address)
	return rv
}
