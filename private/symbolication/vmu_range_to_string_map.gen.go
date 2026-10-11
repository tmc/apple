// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMURangeToStringMap] class.
var (
	_VMURangeToStringMapClass     VMURangeToStringMapClass
	_VMURangeToStringMapClassOnce sync.Once
)

func getVMURangeToStringMapClass() VMURangeToStringMapClass {
	_VMURangeToStringMapClassOnce.Do(func() {
		_VMURangeToStringMapClass = VMURangeToStringMapClass{class: objc.GetClass("VMURangeToStringMap")}
	})
	return _VMURangeToStringMapClass
}

// GetVMURangeToStringMapClass returns the class object for VMURangeToStringMap.
func GetVMURangeToStringMapClass() VMURangeToStringMapClass {
	return getVMURangeToStringMapClass()
}

type VMURangeToStringMapClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMURangeToStringMapClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMURangeToStringMapClass) Alloc() VMURangeToStringMap {
	rv := objc.SendIfResponds[VMURangeToStringMap](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMURangeToStringMap.StringForIndex]
//   - [VMURangeToStringMap.StringForAddress]
//   - [VMURangeToStringMap.EnumerateRanges]
//   - [VMURangeToStringMap.UniquedStringCount]
//   - [VMURangeToStringMap.EnumerateHexAddressesInStrings]
//   - [VMURangeToStringMap.ResymbolicateStringsWithSymbolicator]
//   - [VMURangeToStringMap.EncodeWithCoder]
//   - [VMURangeToStringMap.IndexForStringInsertIfMissing]
//   - [VMURangeToStringMap.RangeForStringStartingAtAddress]
//   - [VMURangeToStringMap.Sort]
//   - [VMURangeToStringMap.RangeContainingAddress]
//   - [VMURangeToStringMap.Count]
//   - [VMURangeToStringMap.SetStringForRange]
//   - [VMURangeToStringMap.InitWithCoder]
type VMURangeToStringMap struct {
	objectivec.Object
}

// VMURangeToStringMapFromID constructs a [VMURangeToStringMap] from an objc.ID.
func VMURangeToStringMapFromID(id objc.ID) VMURangeToStringMap {
	return VMURangeToStringMap{objectivec.Object{ID: id}}
}

// Ensure VMURangeToStringMap implements IVMURangeToStringMap.
var _ IVMURangeToStringMap = VMURangeToStringMap{}

// An interface definition for the [VMURangeToStringMap] class.
//
// # Methods
//
//   - [IVMURangeToStringMap.StringForIndex]
//   - [IVMURangeToStringMap.StringForAddress]
//   - [IVMURangeToStringMap.EnumerateRanges]
//   - [IVMURangeToStringMap.UniquedStringCount]
//   - [IVMURangeToStringMap.EnumerateHexAddressesInStrings]
//   - [IVMURangeToStringMap.ResymbolicateStringsWithSymbolicator]
//   - [IVMURangeToStringMap.EncodeWithCoder]
//   - [IVMURangeToStringMap.IndexForStringInsertIfMissing]
//   - [IVMURangeToStringMap.RangeForStringStartingAtAddress]
//   - [IVMURangeToStringMap.Sort]
//   - [IVMURangeToStringMap.RangeContainingAddress]
//   - [IVMURangeToStringMap.Count]
//   - [IVMURangeToStringMap.SetStringForRange]
//   - [IVMURangeToStringMap.InitWithCoder]
type IVMURangeToStringMap interface {
	objectivec.IObject

	// Topic: Methods

	StringForIndex(index uint32) objectivec.IObject
	StringForAddress(address uint64) objectivec.IObject
	EnumerateRanges(ranges unsafe.Pointer)
	UniquedStringCount() uint32
	EnumerateHexAddressesInStrings(strings unsafe.Pointer)
	ResymbolicateStringsWithSymbolicator(symbolicator unsafe.Pointer)
	EncodeWithCoder(coder foundation.INSCoder)
	IndexForStringInsertIfMissing(string_ objectivec.IObject, missing bool) uint32
	RangeForStringStartingAtAddress(string_ objectivec.IObject, address uint64) unsafe.Pointer
	Sort()
	RangeContainingAddress(address uint64) unsafe.Pointer
	Count() uint32
	SetStringForRange(string_ objectivec.IObject, range_ unsafe.Pointer)
	InitWithCoder(coder foundation.INSCoder) VMURangeToStringMap
}

// Init initializes the instance.
func (v VMURangeToStringMap) Init() VMURangeToStringMap {
	rv := objc.SendIfResponds[VMURangeToStringMap](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMURangeToStringMap) Autorelease() VMURangeToStringMap {
	rv := objc.SendIfResponds[VMURangeToStringMap](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMURangeToStringMap creates a new VMURangeToStringMap instance.
func NewVMURangeToStringMap() VMURangeToStringMap {
	class := getVMURangeToStringMapClass()
	rv := objc.SendIfResponds[VMURangeToStringMap](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMURangeToStringMapWithCoder(coder objectivec.IObject) VMURangeToStringMap {
	instance := getVMURangeToStringMapClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return VMURangeToStringMapFromID(rv)
}

func (v VMURangeToStringMap) StringForIndex(index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("stringForIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (v VMURangeToStringMap) StringForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("stringForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMURangeToStringMap) EnumerateRanges(ranges unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("enumerateRanges:"), ranges)
}
func (v VMURangeToStringMap) UniquedStringCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("uniquedStringCount"))
	return rv
}
func (v VMURangeToStringMap) EnumerateHexAddressesInStrings(strings unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("enumerateHexAddressesInStrings:"), strings)
}
func (v VMURangeToStringMap) ResymbolicateStringsWithSymbolicator(symbolicator unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("resymbolicateStringsWithSymbolicator:"), symbolicator)
}
func (v VMURangeToStringMap) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (v VMURangeToStringMap) IndexForStringInsertIfMissing(string_ objectivec.IObject, missing bool) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("indexForString:insertIfMissing:"), string_, missing)
	return rv
}
func (v VMURangeToStringMap) RangeForStringStartingAtAddress(string_ objectivec.IObject, address uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("rangeForString:startingAtAddress:"), string_, address)
	return rv
}
func (v VMURangeToStringMap) Sort() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("sort"))
}
func (v VMURangeToStringMap) RangeContainingAddress(address uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("rangeContainingAddress:"), address)
	return rv
}
func (v VMURangeToStringMap) Count() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("count"))
	return rv
}
func (v VMURangeToStringMap) SetStringForRange(string_ objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("setString:forRange:"), string_, range_)
}
func (v VMURangeToStringMap) InitWithCoder(coder foundation.INSCoder) VMURangeToStringMap {
	rv := objc.SendIfResponds[VMURangeToStringMap](v.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_VMURangeToStringMapClass VMURangeToStringMapClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_VMURangeToStringMapClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
