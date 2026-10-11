// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUNodeToStringMap] class.
var (
	_DvtVMUNodeToStringMapClass     DvtVMUNodeToStringMapClass
	_DvtVMUNodeToStringMapClassOnce sync.Once
)

func getDvtVMUNodeToStringMapClass() DvtVMUNodeToStringMapClass {
	_DvtVMUNodeToStringMapClassOnce.Do(func() {
		_DvtVMUNodeToStringMapClass = DvtVMUNodeToStringMapClass{class: objc.GetClass("DVT_VMUNodeToStringMap")}
	})
	return _DvtVMUNodeToStringMapClass
}

// GetDvtVMUNodeToStringMapClass returns the class object for DVT_VMUNodeToStringMap.
func GetDvtVMUNodeToStringMapClass() DvtVMUNodeToStringMapClass {
	return getDvtVMUNodeToStringMapClass()
}

type DvtVMUNodeToStringMapClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUNodeToStringMapClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUNodeToStringMapClass) Alloc() DvtVMUNodeToStringMap {
	rv := objc.SendIfResponds[DvtVMUNodeToStringMap](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUNodeToStringMap.EncodeWithCoder]
//   - [DvtVMUNodeToStringMap.Count]
//   - [DvtVMUNodeToStringMap.UniquedStringCount]
//   - [DvtVMUNodeToStringMap._indexForString]
//   - [DvtVMUNodeToStringMap.SetStringForNode]
//   - [DvtVMUNodeToStringMap.StringForNode]
//   - [DvtVMUNodeToStringMap.ResymbolicateObjectDescriptionStringsWithGraph]
//   - [DvtVMUNodeToStringMap.EnumerateHexAddressesInStrings]
//   - [DvtVMUNodeToStringMap.InitWithCoder]
type DvtVMUNodeToStringMap struct {
	objectivec.Object
}

// DvtVMUNodeToStringMapFromID constructs a [DvtVMUNodeToStringMap] from an objc.ID.
func DvtVMUNodeToStringMapFromID(id objc.ID) DvtVMUNodeToStringMap {
	return DvtVMUNodeToStringMap{objectivec.Object{ID: id}}
}

// DVT_VMUNodeToStringMapFromID is an alias for [DvtVMUNodeToStringMapFromID] for cross-framework compatibility.
func DVT_VMUNodeToStringMapFromID(id objc.ID) DvtVMUNodeToStringMap {
	return DvtVMUNodeToStringMapFromID(id)
}

// Ensure DvtVMUNodeToStringMap implements IDvtVMUNodeToStringMap.
var _ IDvtVMUNodeToStringMap = DvtVMUNodeToStringMap{}

// An interface definition for the [DvtVMUNodeToStringMap] class.
//
// # Methods
//
//   - [IDvtVMUNodeToStringMap.EncodeWithCoder]
//   - [IDvtVMUNodeToStringMap.Count]
//   - [IDvtVMUNodeToStringMap.UniquedStringCount]
//   - [IDvtVMUNodeToStringMap._indexForString]
//   - [IDvtVMUNodeToStringMap.SetStringForNode]
//   - [IDvtVMUNodeToStringMap.StringForNode]
//   - [IDvtVMUNodeToStringMap.ResymbolicateObjectDescriptionStringsWithGraph]
//   - [IDvtVMUNodeToStringMap.EnumerateHexAddressesInStrings]
//   - [IDvtVMUNodeToStringMap.InitWithCoder]
type IDvtVMUNodeToStringMap interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	Count() uint32
	UniquedStringCount() uint32
	_indexForString(string_ objectivec.IObject) uint32
	SetStringForNode(string_ objectivec.IObject, node uint32)
	StringForNode(node uint32) objectivec.IObject
	ResymbolicateObjectDescriptionStringsWithGraph(graph objectivec.IObject)
	EnumerateHexAddressesInStrings(strings unsafe.Pointer)
	InitWithCoder(coder foundation.INSCoder) DvtVMUNodeToStringMap
}

// Init initializes the instance.
func (d DvtVMUNodeToStringMap) Init() DvtVMUNodeToStringMap {
	rv := objc.SendIfResponds[DvtVMUNodeToStringMap](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUNodeToStringMap) Autorelease() DvtVMUNodeToStringMap {
	rv := objc.SendIfResponds[DvtVMUNodeToStringMap](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUNodeToStringMap creates a new DvtVMUNodeToStringMap instance.
func NewDvtVMUNodeToStringMap() DvtVMUNodeToStringMap {
	class := getDvtVMUNodeToStringMapClass()
	rv := objc.SendIfResponds[DvtVMUNodeToStringMap](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVT_VMUNodeToStringMapWithCoder(coder objectivec.IObject) DvtVMUNodeToStringMap {
	instance := getDvtVMUNodeToStringMapClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DvtVMUNodeToStringMapFromID(rv)
}

func (d DvtVMUNodeToStringMap) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DvtVMUNodeToStringMap) Count() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("count"))
	return rv
}
func (d DvtVMUNodeToStringMap) UniquedStringCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("uniquedStringCount"))
	return rv
}
func (d DvtVMUNodeToStringMap) _indexForString(string_ objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("_indexForString:"), string_)
	return rv
}

// IndexForString is an exported wrapper for the private method _indexForString.
func (d DvtVMUNodeToStringMap) IndexForString(string_ objectivec.IObject) (uint32, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_indexForString:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_indexForString:"}
		return 0, err
	}
	return d._indexForString(string_), nil
}

// CanIndexForString reports whether the receiver responds to the private selector _indexForString:.
func (d DvtVMUNodeToStringMap) CanIndexForString() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_indexForString:"))
}
func (d DvtVMUNodeToStringMap) SetStringForNode(string_ objectivec.IObject, node uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setString:forNode:"), string_, node)
}
func (d DvtVMUNodeToStringMap) StringForNode(node uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("stringForNode:"), node)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUNodeToStringMap) ResymbolicateObjectDescriptionStringsWithGraph(graph objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("resymbolicateObjectDescriptionStringsWithGraph:"), graph)
}
func (d DvtVMUNodeToStringMap) EnumerateHexAddressesInStrings(strings unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("enumerateHexAddressesInStrings:"), strings)
}
func (d DvtVMUNodeToStringMap) InitWithCoder(coder foundation.INSCoder) DvtVMUNodeToStringMap {
	rv := objc.SendIfResponds[DvtVMUNodeToStringMap](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_DvtVMUNodeToStringMapClass DvtVMUNodeToStringMapClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DvtVMUNodeToStringMapClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
