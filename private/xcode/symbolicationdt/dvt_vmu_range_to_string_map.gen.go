// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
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
//   - [DvtVMURangeToStringMap.Count]
//   - [DvtVMURangeToStringMap.EncodeWithCoder]
//   - [DvtVMURangeToStringMap.EnumerateHexAddressesInStrings]
//   - [DvtVMURangeToStringMap.EnumerateRanges]
//   - [DvtVMURangeToStringMap.IndexForStringInsertIfMissing]
//   - [DvtVMURangeToStringMap.RangeContainingAddress]
//   - [DvtVMURangeToStringMap.RangeForStringStartingAtAddress]
//   - [DvtVMURangeToStringMap.ResymbolicateStringsWithSymbolicator]
//   - [DvtVMURangeToStringMap.SetStringForRange]
//   - [DvtVMURangeToStringMap.Sort]
//   - [DvtVMURangeToStringMap.StringForAddress]
//   - [DvtVMURangeToStringMap.StringForIndex]
//   - [DvtVMURangeToStringMap.UniquedStringCount]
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
//   - [IDvtVMURangeToStringMap.Count]
//   - [IDvtVMURangeToStringMap.EncodeWithCoder]
//   - [IDvtVMURangeToStringMap.EnumerateHexAddressesInStrings]
//   - [IDvtVMURangeToStringMap.EnumerateRanges]
//   - [IDvtVMURangeToStringMap.IndexForStringInsertIfMissing]
//   - [IDvtVMURangeToStringMap.RangeContainingAddress]
//   - [IDvtVMURangeToStringMap.RangeForStringStartingAtAddress]
//   - [IDvtVMURangeToStringMap.ResymbolicateStringsWithSymbolicator]
//   - [IDvtVMURangeToStringMap.SetStringForRange]
//   - [IDvtVMURangeToStringMap.Sort]
//   - [IDvtVMURangeToStringMap.StringForAddress]
//   - [IDvtVMURangeToStringMap.StringForIndex]
//   - [IDvtVMURangeToStringMap.UniquedStringCount]
//   - [IDvtVMURangeToStringMap.InitWithCoder]
type IDvtVMURangeToStringMap interface {
	objectivec.IObject

	// Topic: Methods

	Count() uint32
	EncodeWithCoder(coder foundation.INSCoder)
	EnumerateHexAddressesInStrings(strings VoidHandler)
	EnumerateRanges(ranges VoidHandler)
	IndexForStringInsertIfMissing(string_ objectivec.IObject, missing bool) uint32
	RangeContainingAddress(address uint64) VMURange
	RangeForStringStartingAtAddress(string_ objectivec.IObject, address uint64) VMURange
	ResymbolicateStringsWithSymbolicator(symbolicator CSTypeRef)
	SetStringForRange(string_ objectivec.IObject, range_ VMURange)
	Sort()
	StringForAddress(address uint64) objectivec.IObject
	StringForIndex(index uint32) objectivec.IObject
	UniquedStringCount() uint32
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

func NewDvtVMURangeToStringMapWithCoder(coder objectivec.IObject) DvtVMURangeToStringMap {
	instance := getDvtVMURangeToStringMapClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMURangeToStringMap{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DvtVMURangeToStringMapFromID(rv)
}

func (d DvtVMURangeToStringMap) Count() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("count"))
	return rv
}
func (d DvtVMURangeToStringMap) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DvtVMURangeToStringMap) EnumerateHexAddressesInStrings(strings VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(strings)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enumerateHexAddressesInStrings:"), _block0)
}
func (d DvtVMURangeToStringMap) EnumerateRanges(ranges VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(ranges)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enumerateRanges:"), _block0)
}
func (d DvtVMURangeToStringMap) IndexForStringInsertIfMissing(string_ objectivec.IObject, missing bool) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("indexForString:insertIfMissing:"), string_, missing)
	return rv
}
func (d DvtVMURangeToStringMap) RangeContainingAddress(address uint64) VMURange {
	rv := objc.SendIfResponds[VMURange](d.ID, objc.Sel("rangeContainingAddress:"), address)
	return VMURange(rv)
}
func (d DvtVMURangeToStringMap) RangeForStringStartingAtAddress(string_ objectivec.IObject, address uint64) VMURange {
	rv := objc.SendIfResponds[VMURange](d.ID, objc.Sel("rangeForString:startingAtAddress:"), string_, address)
	return VMURange(rv)
}
func (d DvtVMURangeToStringMap) ResymbolicateStringsWithSymbolicator(symbolicator CSTypeRef) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("resymbolicateStringsWithSymbolicator:"), symbolicator)
}
func (d DvtVMURangeToStringMap) SetStringForRange(string_ objectivec.IObject, range_ VMURange) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setString:forRange:"), string_, range_)
}
func (d DvtVMURangeToStringMap) Sort() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("sort"))
}
func (d DvtVMURangeToStringMap) StringForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("stringForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMURangeToStringMap) StringForIndex(index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("stringForIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (d DvtVMURangeToStringMap) UniquedStringCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("uniquedStringCount"))
	return rv
}
func (d DvtVMURangeToStringMap) InitWithCoder(coder foundation.INSCoder) DvtVMURangeToStringMap {
	rv := objc.SendIfResponds[DvtVMURangeToStringMap](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_DvtVMURangeToStringMapClass DvtVMURangeToStringMapClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DvtVMURangeToStringMapClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

// EnumerateHexAddressesInStringsSync is a synchronous wrapper around [DvtVMURangeToStringMap.EnumerateHexAddressesInStrings].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMURangeToStringMap) EnumerateHexAddressesInStringsSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateHexAddressesInStrings(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateRangesSync is a synchronous wrapper around [DvtVMURangeToStringMap.EnumerateRanges].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMURangeToStringMap) EnumerateRangesSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateRanges(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
