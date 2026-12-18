// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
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
//   - [VMURangeToStringMap.Count]
//   - [VMURangeToStringMap.EncodeWithCoder]
//   - [VMURangeToStringMap.EnumerateHexAddressesInStrings]
//   - [VMURangeToStringMap.EnumerateRanges]
//   - [VMURangeToStringMap.IndexForStringInsertIfMissing]
//   - [VMURangeToStringMap.RangeContainingAddress]
//   - [VMURangeToStringMap.RangeForStringStartingAtAddress]
//   - [VMURangeToStringMap.ResymbolicateStringsWithSymbolicator]
//   - [VMURangeToStringMap.SetStringForRange]
//   - [VMURangeToStringMap.Sort]
//   - [VMURangeToStringMap.StringForAddress]
//   - [VMURangeToStringMap.StringForIndex]
//   - [VMURangeToStringMap.UniquedStringCount]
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
//   - [IVMURangeToStringMap.Count]
//   - [IVMURangeToStringMap.EncodeWithCoder]
//   - [IVMURangeToStringMap.EnumerateHexAddressesInStrings]
//   - [IVMURangeToStringMap.EnumerateRanges]
//   - [IVMURangeToStringMap.IndexForStringInsertIfMissing]
//   - [IVMURangeToStringMap.RangeContainingAddress]
//   - [IVMURangeToStringMap.RangeForStringStartingAtAddress]
//   - [IVMURangeToStringMap.ResymbolicateStringsWithSymbolicator]
//   - [IVMURangeToStringMap.SetStringForRange]
//   - [IVMURangeToStringMap.Sort]
//   - [IVMURangeToStringMap.StringForAddress]
//   - [IVMURangeToStringMap.StringForIndex]
//   - [IVMURangeToStringMap.UniquedStringCount]
//   - [IVMURangeToStringMap.InitWithCoder]
type IVMURangeToStringMap interface {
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
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMURangeToStringMap{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return VMURangeToStringMapFromID(rv)
}

func (v VMURangeToStringMap) Count() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("count"))
	return rv
}
func (v VMURangeToStringMap) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (v VMURangeToStringMap) EnumerateHexAddressesInStrings(strings VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(strings)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("enumerateHexAddressesInStrings:"), _block0)
}
func (v VMURangeToStringMap) EnumerateRanges(ranges VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(ranges)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("enumerateRanges:"), _block0)
}
func (v VMURangeToStringMap) IndexForStringInsertIfMissing(string_ objectivec.IObject, missing bool) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("indexForString:insertIfMissing:"), string_, missing)
	return rv
}
func (v VMURangeToStringMap) RangeContainingAddress(address uint64) VMURange {
	rv := objc.SendIfResponds[VMURange](v.ID, objc.Sel("rangeContainingAddress:"), address)
	return VMURange(rv)
}
func (v VMURangeToStringMap) RangeForStringStartingAtAddress(string_ objectivec.IObject, address uint64) VMURange {
	rv := objc.SendIfResponds[VMURange](v.ID, objc.Sel("rangeForString:startingAtAddress:"), string_, address)
	return VMURange(rv)
}
func (v VMURangeToStringMap) ResymbolicateStringsWithSymbolicator(symbolicator CSTypeRef) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("resymbolicateStringsWithSymbolicator:"), symbolicator)
}
func (v VMURangeToStringMap) SetStringForRange(string_ objectivec.IObject, range_ VMURange) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setString:forRange:"), string_, range_)
}
func (v VMURangeToStringMap) Sort() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sort"))
}
func (v VMURangeToStringMap) StringForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("stringForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMURangeToStringMap) StringForIndex(index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("stringForIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (v VMURangeToStringMap) UniquedStringCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("uniquedStringCount"))
	return rv
}
func (v VMURangeToStringMap) InitWithCoder(coder foundation.INSCoder) VMURangeToStringMap {
	rv := objc.SendIfResponds[VMURangeToStringMap](v.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_VMURangeToStringMapClass VMURangeToStringMapClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_VMURangeToStringMapClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

// EnumerateHexAddressesInStringsSync is a synchronous wrapper around [VMURangeToStringMap.EnumerateHexAddressesInStrings].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMURangeToStringMap) EnumerateHexAddressesInStringsSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v.EnumerateHexAddressesInStrings(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateRangesSync is a synchronous wrapper around [VMURangeToStringMap.EnumerateRanges].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMURangeToStringMap) EnumerateRangesSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	v.EnumerateRanges(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
