// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMURangeToStringMap] class.
var (
	_DvtVMURangeToStringMapClass     DvtVMURangeToStringMapClass
	_DvtVMURangeToStringMapClassOnce sync.Once
)

func getDvtVMURangeToStringMapClass() DvtVMURangeToStringMapClass {
	_DvtVMURangeToStringMapClassOnce.Do(func() {
		_DvtVMURangeToStringMapClass = DvtVMURangeToStringMapClass{class: objc.GetClass("DVT_VMURangeToStringMap")}
	})
	return _DvtVMURangeToStringMapClass
}

// GetDvtVMURangeToStringMapClass returns the class object for DVT_VMURangeToStringMap.
func GetDvtVMURangeToStringMapClass() DvtVMURangeToStringMapClass {
	return getDvtVMURangeToStringMapClass()
}

type DvtVMURangeToStringMapClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMURangeToStringMapClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMURangeToStringMapClass) Alloc() DvtVMURangeToStringMap {
	rv := objc.SendIfResponds[DvtVMURangeToStringMap](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMURangeToStringMap.EncodeWithCoder]
//   - [DvtVMURangeToStringMap.Count]
//   - [DvtVMURangeToStringMap.UniquedStringCount]
//   - [DvtVMURangeToStringMap.Sort]
//   - [DvtVMURangeToStringMap.IndexForStringInsertIfMissing]
//   - [DvtVMURangeToStringMap.SetStringForRange]
//   - [DvtVMURangeToStringMap.StringForAddress]
//   - [DvtVMURangeToStringMap.RangeContainingAddress]
//   - [DvtVMURangeToStringMap.RangeForStringStartingAtAddress]
//   - [DvtVMURangeToStringMap.StringForIndex]
//   - [DvtVMURangeToStringMap.ResymbolicateStringsWithSymbolicator]
//   - [DvtVMURangeToStringMap.EnumerateRanges]
//   - [DvtVMURangeToStringMap.EnumerateHexAddressesInStrings]
//   - [DvtVMURangeToStringMap.InitWithCoder]
type DvtVMURangeToStringMap struct {
	objectivec.Object
}

// DvtVMURangeToStringMapFromID constructs a [DvtVMURangeToStringMap] from an objc.ID.
func DvtVMURangeToStringMapFromID(id objc.ID) DvtVMURangeToStringMap {
	return DvtVMURangeToStringMap{objectivec.Object{ID: id}}
}

// DVT_VMURangeToStringMapFromID is an alias for [DvtVMURangeToStringMapFromID] for cross-framework compatibility.
func DVT_VMURangeToStringMapFromID(id objc.ID) DvtVMURangeToStringMap {
	return DvtVMURangeToStringMapFromID(id)
}

// Ensure DvtVMURangeToStringMap implements IDvtVMURangeToStringMap.
var _ IDvtVMURangeToStringMap = DvtVMURangeToStringMap{}

// An interface definition for the [DvtVMURangeToStringMap] class.
//
// # Methods
//
//   - [IDvtVMURangeToStringMap.EncodeWithCoder]
//   - [IDvtVMURangeToStringMap.Count]
//   - [IDvtVMURangeToStringMap.UniquedStringCount]
//   - [IDvtVMURangeToStringMap.Sort]
//   - [IDvtVMURangeToStringMap.IndexForStringInsertIfMissing]
//   - [IDvtVMURangeToStringMap.SetStringForRange]
//   - [IDvtVMURangeToStringMap.StringForAddress]
//   - [IDvtVMURangeToStringMap.RangeContainingAddress]
//   - [IDvtVMURangeToStringMap.RangeForStringStartingAtAddress]
//   - [IDvtVMURangeToStringMap.StringForIndex]
//   - [IDvtVMURangeToStringMap.ResymbolicateStringsWithSymbolicator]
//   - [IDvtVMURangeToStringMap.EnumerateRanges]
//   - [IDvtVMURangeToStringMap.EnumerateHexAddressesInStrings]
//   - [IDvtVMURangeToStringMap.InitWithCoder]
type IDvtVMURangeToStringMap interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	Count() uint32
	UniquedStringCount() uint32
	Sort()
	IndexForStringInsertIfMissing(string_ objectivec.IObject, missing bool) uint32
	SetStringForRange(string_ objectivec.IObject, range_ unsafe.Pointer)
	StringForAddress(address uint64) objectivec.IObject
	RangeContainingAddress(address uint64) unsafe.Pointer
	RangeForStringStartingAtAddress(string_ objectivec.IObject, address uint64) unsafe.Pointer
	StringForIndex(index uint32) objectivec.IObject
	ResymbolicateStringsWithSymbolicator(symbolicator unsafe.Pointer)
	EnumerateRanges(ranges unsafe.Pointer)
	EnumerateHexAddressesInStrings(strings unsafe.Pointer)
	InitWithCoder(coder foundation.INSCoder) DvtVMURangeToStringMap
}

// Init initializes the instance.
func (d DvtVMURangeToStringMap) Init() DvtVMURangeToStringMap {
	rv := objc.SendIfResponds[DvtVMURangeToStringMap](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMURangeToStringMap) Autorelease() DvtVMURangeToStringMap {
	rv := objc.SendIfResponds[DvtVMURangeToStringMap](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMURangeToStringMap creates a new DvtVMURangeToStringMap instance.
func NewDvtVMURangeToStringMap() DvtVMURangeToStringMap {
	class := getDvtVMURangeToStringMapClass()
	rv := objc.SendIfResponds[DvtVMURangeToStringMap](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVT_VMURangeToStringMapWithCoder(coder objectivec.IObject) DvtVMURangeToStringMap {
	instance := getDvtVMURangeToStringMapClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DvtVMURangeToStringMapFromID(rv)
}

func (d DvtVMURangeToStringMap) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DvtVMURangeToStringMap) Count() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("count"))
	return rv
}
func (d DvtVMURangeToStringMap) UniquedStringCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("uniquedStringCount"))
	return rv
}
func (d DvtVMURangeToStringMap) Sort() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sort"))
}
func (d DvtVMURangeToStringMap) IndexForStringInsertIfMissing(string_ objectivec.IObject, missing bool) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("indexForString:insertIfMissing:"), string_, missing)
	return rv
}
func (d DvtVMURangeToStringMap) SetStringForRange(string_ objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setString:forRange:"), string_, range_)
}
func (d DvtVMURangeToStringMap) StringForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("stringForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMURangeToStringMap) RangeContainingAddress(address uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("rangeContainingAddress:"), address)
	return rv
}
func (d DvtVMURangeToStringMap) RangeForStringStartingAtAddress(string_ objectivec.IObject, address uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("rangeForString:startingAtAddress:"), string_, address)
	return rv
}
func (d DvtVMURangeToStringMap) StringForIndex(index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("stringForIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (d DvtVMURangeToStringMap) ResymbolicateStringsWithSymbolicator(symbolicator unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("resymbolicateStringsWithSymbolicator:"), symbolicator)
}
func (d DvtVMURangeToStringMap) EnumerateRanges(ranges unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("enumerateRanges:"), ranges)
}
func (d DvtVMURangeToStringMap) EnumerateHexAddressesInStrings(strings unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("enumerateHexAddressesInStrings:"), strings)
}
func (d DvtVMURangeToStringMap) InitWithCoder(coder foundation.INSCoder) DvtVMURangeToStringMap {
	rv := objc.SendIfResponds[DvtVMURangeToStringMap](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_DvtVMURangeToStringMapClass DvtVMURangeToStringMapClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DvtVMURangeToStringMapClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
