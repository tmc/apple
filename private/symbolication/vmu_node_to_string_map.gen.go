// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUNodeToStringMap] class.
var (
	_VMUNodeToStringMapClass     VMUNodeToStringMapClass
	_VMUNodeToStringMapClassOnce sync.Once
)

func getVMUNodeToStringMapClass() VMUNodeToStringMapClass {
	_VMUNodeToStringMapClassOnce.Do(func() {
		_VMUNodeToStringMapClass = VMUNodeToStringMapClass{class: objc.GetClass("VMUNodeToStringMap")}
	})
	return _VMUNodeToStringMapClass
}

// GetVMUNodeToStringMapClass returns the class object for VMUNodeToStringMap.
func GetVMUNodeToStringMapClass() VMUNodeToStringMapClass {
	return getVMUNodeToStringMapClass()
}

type VMUNodeToStringMapClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUNodeToStringMapClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUNodeToStringMapClass) Alloc() VMUNodeToStringMap {
	rv := objc.SendIfResponds[VMUNodeToStringMap](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUNodeToStringMap.UniquedStringCount]
//   - [VMUNodeToStringMap.EnumerateHexAddressesInStrings]
//   - [VMUNodeToStringMap.EncodeWithCoder]
//   - [VMUNodeToStringMap.ResymbolicateObjectDescriptionStringsWithGraph]
//   - [VMUNodeToStringMap._indexForString]
//   - [VMUNodeToStringMap.SetStringForNode]
//   - [VMUNodeToStringMap.StringForNode]
//   - [VMUNodeToStringMap.Count]
//   - [VMUNodeToStringMap.InitWithCoder]
type VMUNodeToStringMap struct {
	objectivec.Object
}

// VMUNodeToStringMapFromID constructs a [VMUNodeToStringMap] from an objc.ID.
func VMUNodeToStringMapFromID(id objc.ID) VMUNodeToStringMap {
	return VMUNodeToStringMap{objectivec.Object{ID: id}}
}

// Ensure VMUNodeToStringMap implements IVMUNodeToStringMap.
var _ IVMUNodeToStringMap = VMUNodeToStringMap{}

// An interface definition for the [VMUNodeToStringMap] class.
//
// # Methods
//
//   - [IVMUNodeToStringMap.UniquedStringCount]
//   - [IVMUNodeToStringMap.EnumerateHexAddressesInStrings]
//   - [IVMUNodeToStringMap.EncodeWithCoder]
//   - [IVMUNodeToStringMap.ResymbolicateObjectDescriptionStringsWithGraph]
//   - [IVMUNodeToStringMap._indexForString]
//   - [IVMUNodeToStringMap.SetStringForNode]
//   - [IVMUNodeToStringMap.StringForNode]
//   - [IVMUNodeToStringMap.Count]
//   - [IVMUNodeToStringMap.InitWithCoder]
type IVMUNodeToStringMap interface {
	objectivec.IObject

	// Topic: Methods

	UniquedStringCount() uint32
	EnumerateHexAddressesInStrings(strings unsafe.Pointer)
	EncodeWithCoder(coder foundation.INSCoder)
	ResymbolicateObjectDescriptionStringsWithGraph(graph objectivec.IObject)
	_indexForString(string_ objectivec.IObject) uint32
	SetStringForNode(string_ objectivec.IObject, node uint32)
	StringForNode(node uint32) objectivec.IObject
	Count() uint32
	InitWithCoder(coder foundation.INSCoder) VMUNodeToStringMap
}

// Init initializes the instance.
func (v VMUNodeToStringMap) Init() VMUNodeToStringMap {
	rv := objc.SendIfResponds[VMUNodeToStringMap](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUNodeToStringMap) Autorelease() VMUNodeToStringMap {
	rv := objc.SendIfResponds[VMUNodeToStringMap](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUNodeToStringMap creates a new VMUNodeToStringMap instance.
func NewVMUNodeToStringMap() VMUNodeToStringMap {
	class := getVMUNodeToStringMapClass()
	rv := objc.SendIfResponds[VMUNodeToStringMap](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUNodeToStringMapWithCoder(coder objectivec.IObject) VMUNodeToStringMap {
	instance := getVMUNodeToStringMapClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return VMUNodeToStringMapFromID(rv)
}

func (v VMUNodeToStringMap) UniquedStringCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("uniquedStringCount"))
	return rv
}
func (v VMUNodeToStringMap) EnumerateHexAddressesInStrings(strings unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("enumerateHexAddressesInStrings:"), strings)
}
func (v VMUNodeToStringMap) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (v VMUNodeToStringMap) ResymbolicateObjectDescriptionStringsWithGraph(graph objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("resymbolicateObjectDescriptionStringsWithGraph:"), graph)
}
func (v VMUNodeToStringMap) _indexForString(string_ objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("_indexForString:"), string_)
	return rv
}

// IndexForString is an exported wrapper for the private method _indexForString.
func (v VMUNodeToStringMap) IndexForString(string_ objectivec.IObject) (uint32, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_indexForString:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_indexForString:"}
		return 0, err
	}
	return v._indexForString(string_), nil
}

// CanIndexForString reports whether the receiver responds to the private selector _indexForString:.
func (v VMUNodeToStringMap) CanIndexForString() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_indexForString:"))
}
func (v VMUNodeToStringMap) SetStringForNode(string_ objectivec.IObject, node uint32) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("setString:forNode:"), string_, node)
}
func (v VMUNodeToStringMap) StringForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("stringForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (v VMUNodeToStringMap) Count() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("count"))
	return rv
}
func (v VMUNodeToStringMap) InitWithCoder(coder foundation.INSCoder) VMUNodeToStringMap {
	rv := objc.SendIfResponds[VMUNodeToStringMap](v.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_VMUNodeToStringMapClass VMUNodeToStringMapClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_VMUNodeToStringMapClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
