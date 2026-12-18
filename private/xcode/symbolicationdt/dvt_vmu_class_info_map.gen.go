// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUClassInfoMap] class.
var (
	_DvtVMUClassInfoMapClass     DvtVMUClassInfoMapClass
	_DvtVMUClassInfoMapClassOnce sync.Once
)

func getDvtVMUClassInfoMapClass() DvtVMUClassInfoMapClass {
	_DvtVMUClassInfoMapClassOnce.Do(func() {
		_DvtVMUClassInfoMapClass = DvtVMUClassInfoMapClass{class: objc.GetClass("DVT_VMUClassInfoMap")}
	})
	return _DvtVMUClassInfoMapClass
}

// GetDvtVMUClassInfoMapClass returns the class object for DVT_VMUClassInfoMap.
func GetDvtVMUClassInfoMapClass() DvtVMUClassInfoMapClass {
	return getDvtVMUClassInfoMapClass()
}

type DvtVMUClassInfoMapClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUClassInfoMapClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUClassInfoMapClass) Alloc() DvtVMUClassInfoMap {
	rv := objc.SendIfResponds[DvtVMUClassInfoMap](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUClassInfoMap._applyTypeOverlay]
//   - [DvtVMUClassInfoMap._retainedLinearArrayWithReturnedCount]
//   - [DvtVMUClassInfoMap.AddClassInfoForAddress]
//   - [DvtVMUClassInfoMap.AddClassInfosFromMap]
//   - [DvtVMUClassInfoMap.AddFieldInfo]
//   - [DvtVMUClassInfoMap.ClassInfoForAddress]
//   - [DvtVMUClassInfoMap.ClassInfoForIndex]
//   - [DvtVMUClassInfoMap.Count]
//   - [DvtVMUClassInfoMap.EncodeWithCoder]
//   - [DvtVMUClassInfoMap.EnumerateInfosWithBlock]
//   - [DvtVMUClassInfoMap.FieldInfoCount]
//   - [DvtVMUClassInfoMap.FieldInfoForIndex]
//   - [DvtVMUClassInfoMap.HasClassInfosDerivedFromStackBacktraces]
//   - [DvtVMUClassInfoMap.IndexForClassInfo]
//   - [DvtVMUClassInfoMap.IndexForFieldInfo]
//   - [DvtVMUClassInfoMap.MemoizeSwiftFieldWithNameOffsetKindTyperef]
//   - [DvtVMUClassInfoMap.SwiftFieldWithNameOffsetKindTyperef]
//   - [DvtVMUClassInfoMap.InitWithCoder]
type DvtVMUClassInfoMap struct {
	objectivec.Object
}

// DvtVMUClassInfoMapFromID constructs a [DvtVMUClassInfoMap] from an objc.ID.
func DvtVMUClassInfoMapFromID(id objc.ID) DvtVMUClassInfoMap {
	return DvtVMUClassInfoMap{objectivec.Object{ID: id}}
}

// DVT_VMUClassInfoMapFromID is an alias for [DvtVMUClassInfoMapFromID] for cross-framework compatibility.
func DVT_VMUClassInfoMapFromID(id objc.ID) DvtVMUClassInfoMap { return DvtVMUClassInfoMapFromID(id) }

// Ensure DvtVMUClassInfoMap implements IDvtVMUClassInfoMap.
var _ IDvtVMUClassInfoMap = DvtVMUClassInfoMap{}

// An interface definition for the [DvtVMUClassInfoMap] class.
//
// # Methods
//
//   - [IDvtVMUClassInfoMap._applyTypeOverlay]
//   - [IDvtVMUClassInfoMap._retainedLinearArrayWithReturnedCount]
//   - [IDvtVMUClassInfoMap.AddClassInfoForAddress]
//   - [IDvtVMUClassInfoMap.AddClassInfosFromMap]
//   - [IDvtVMUClassInfoMap.AddFieldInfo]
//   - [IDvtVMUClassInfoMap.ClassInfoForAddress]
//   - [IDvtVMUClassInfoMap.ClassInfoForIndex]
//   - [IDvtVMUClassInfoMap.Count]
//   - [IDvtVMUClassInfoMap.EncodeWithCoder]
//   - [IDvtVMUClassInfoMap.EnumerateInfosWithBlock]
//   - [IDvtVMUClassInfoMap.FieldInfoCount]
//   - [IDvtVMUClassInfoMap.FieldInfoForIndex]
//   - [IDvtVMUClassInfoMap.HasClassInfosDerivedFromStackBacktraces]
//   - [IDvtVMUClassInfoMap.IndexForClassInfo]
//   - [IDvtVMUClassInfoMap.IndexForFieldInfo]
//   - [IDvtVMUClassInfoMap.MemoizeSwiftFieldWithNameOffsetKindTyperef]
//   - [IDvtVMUClassInfoMap.SwiftFieldWithNameOffsetKindTyperef]
//   - [IDvtVMUClassInfoMap.InitWithCoder]
type IDvtVMUClassInfoMap interface {
	objectivec.IObject

	// Topic: Methods

	_applyTypeOverlay(overlay objectivec.IObject)
	_retainedLinearArrayWithReturnedCount(count *uint32) []objectivec.IObject
	AddClassInfoForAddress(info objectivec.IObject, address uint64) uint32
	AddClassInfosFromMap(map_ objectivec.IObject)
	AddFieldInfo(info objectivec.IObject) uint32
	ClassInfoForAddress(address uint64) objectivec.IObject
	ClassInfoForIndex(index uint32) objectivec.IObject
	Count() uint32
	EncodeWithCoder(coder foundation.INSCoder)
	EnumerateInfosWithBlock(block VoidHandler)
	FieldInfoCount() uint32
	FieldInfoForIndex(index uint32) objectivec.IObject
	HasClassInfosDerivedFromStackBacktraces() bool
	IndexForClassInfo(info objectivec.IObject) uint32
	IndexForFieldInfo(info objectivec.IObject) uint32
	MemoizeSwiftFieldWithNameOffsetKindTyperef(field objectivec.IObject, name string, offset uint32, kind uint32, typeref uint64)
	SwiftFieldWithNameOffsetKindTyperef(name string, offset uint32, kind uint32, typeref uint64) objectivec.IObject
	InitWithCoder(coder foundation.INSCoder) DvtVMUClassInfoMap
}

// Init initializes the instance.
func (d DvtVMUClassInfoMap) Init() DvtVMUClassInfoMap {
	rv := objc.SendIfResponds[DvtVMUClassInfoMap](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUClassInfoMap) Autorelease() DvtVMUClassInfoMap {
	rv := objc.SendIfResponds[DvtVMUClassInfoMap](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUClassInfoMap creates a new DvtVMUClassInfoMap instance.
func NewDvtVMUClassInfoMap() DvtVMUClassInfoMap {
	class := getDvtVMUClassInfoMapClass()
	rv := objc.SendIfResponds[DvtVMUClassInfoMap](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUClassInfoMapWithCoder(coder objectivec.IObject) DvtVMUClassInfoMap {
	instance := getDvtVMUClassInfoMapClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUClassInfoMap{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DvtVMUClassInfoMapFromID(rv)
}

func (d DvtVMUClassInfoMap) _applyTypeOverlay(overlay objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_applyTypeOverlay:"), overlay)
}

// ApplyTypeOverlay is an exported wrapper for the private method _applyTypeOverlay.
func (d DvtVMUClassInfoMap) ApplyTypeOverlay(overlay objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_applyTypeOverlay:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_applyTypeOverlay:"}
		return err
	}
	d._applyTypeOverlay(overlay)
	return nil
}

// CanApplyTypeOverlay reports whether the receiver responds to the private selector _applyTypeOverlay:.
func (d DvtVMUClassInfoMap) CanApplyTypeOverlay() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_applyTypeOverlay:"))
}
func (d DvtVMUClassInfoMap) _retainedLinearArrayWithReturnedCount(count *uint32) []objectivec.IObject {
	rv := objc.SendIfResponds[[]objc.ID](d.ID, objc.Sel("_retainedLinearArrayWithReturnedCount:"), unsafe.Pointer(count))
	return objc.ConvertSlice(rv, func(id objc.ID) objectivec.IObject {
		return objectivec.Object{ID: id}
	})
}

// RetainedLinearArrayWithReturnedCount is an exported wrapper for the private method _retainedLinearArrayWithReturnedCount.
func (d DvtVMUClassInfoMap) RetainedLinearArrayWithReturnedCount(count *uint32) ([]objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_retainedLinearArrayWithReturnedCount:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_retainedLinearArrayWithReturnedCount:"}
		return nil, err
	}
	return d._retainedLinearArrayWithReturnedCount(count), nil
}

// CanRetainedLinearArrayWithReturnedCount reports whether the receiver responds to the private selector _retainedLinearArrayWithReturnedCount:.
func (d DvtVMUClassInfoMap) CanRetainedLinearArrayWithReturnedCount() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_retainedLinearArrayWithReturnedCount:"))
}
func (d DvtVMUClassInfoMap) AddClassInfoForAddress(info objectivec.IObject, address uint64) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("addClassInfo:forAddress:"), info, address)
	return rv
}
func (d DvtVMUClassInfoMap) AddClassInfosFromMap(map_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addClassInfosFromMap:"), map_)
}
func (d DvtVMUClassInfoMap) AddFieldInfo(info objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("addFieldInfo:"), info)
	return rv
}
func (d DvtVMUClassInfoMap) ClassInfoForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classInfoForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUClassInfoMap) ClassInfoForIndex(index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classInfoForIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUClassInfoMap) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DvtVMUClassInfoMap) EnumerateInfosWithBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enumerateInfosWithBlock:"), _block0)
}
func (d DvtVMUClassInfoMap) FieldInfoForIndex(index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("fieldInfoForIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUClassInfoMap) IndexForClassInfo(info objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("indexForClassInfo:"), info)
	return rv
}
func (d DvtVMUClassInfoMap) IndexForFieldInfo(info objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("indexForFieldInfo:"), info)
	return rv
}
func (d DvtVMUClassInfoMap) MemoizeSwiftFieldWithNameOffsetKindTyperef(field objectivec.IObject, name string, offset uint32, kind uint32, typeref uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("memoizeSwiftField:withName:offset:kind:typeref:"), field, unsafe.Pointer(unsafe.StringData(name+"\x00")), offset, kind, typeref)
}
func (d DvtVMUClassInfoMap) SwiftFieldWithNameOffsetKindTyperef(name string, offset uint32, kind uint32, typeref uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("swiftFieldWithName:offset:kind:typeref:"), unsafe.Pointer(unsafe.StringData(name+"\x00")), offset, kind, typeref)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUClassInfoMap) InitWithCoder(coder foundation.INSCoder) DvtVMUClassInfoMap {
	rv := objc.SendIfResponds[DvtVMUClassInfoMap](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_DvtVMUClassInfoMapClass DvtVMUClassInfoMapClass) _destroyRetainedLinearArrayWithCount(array *objc.ID, count uint32) {
	objc.SendIfResponds[struct{}](objc.ID(_DvtVMUClassInfoMapClass.class), objc.Sel("_destroyRetainedLinearArray:withCount:"), unsafe.Pointer(array), count)
}

// DestroyRetainedLinearArrayWithCount is an exported wrapper for the private method _destroyRetainedLinearArrayWithCount.
func (_DvtVMUClassInfoMapClass DvtVMUClassInfoMapClass) DestroyRetainedLinearArrayWithCount(array *objc.ID, count uint32) error {
	if !objc.RespondsToSelector(objc.ID(_DvtVMUClassInfoMapClass.class), objc.Sel("_destroyRetainedLinearArray:withCount:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_destroyRetainedLinearArray:withCount:"}
		return err
	}
	_DvtVMUClassInfoMapClass._destroyRetainedLinearArrayWithCount(array, count)
	return nil
}

// CanDestroyRetainedLinearArrayWithCount reports whether the receiver responds to the private selector _destroyRetainedLinearArray:withCount:.
func (_DvtVMUClassInfoMapClass DvtVMUClassInfoMapClass) CanDestroyRetainedLinearArrayWithCount() bool {
	return objc.RespondsToSelector(objc.ID(_DvtVMUClassInfoMapClass.class), objc.Sel("_destroyRetainedLinearArray:withCount:"))
}
func (_DvtVMUClassInfoMapClass DvtVMUClassInfoMapClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DvtVMUClassInfoMapClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DvtVMUClassInfoMap) Count() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("count"))
	return rv
}
func (d DvtVMUClassInfoMap) FieldInfoCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("fieldInfoCount"))
	return rv
}
func (d DvtVMUClassInfoMap) HasClassInfosDerivedFromStackBacktraces() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasClassInfosDerivedFromStackBacktraces"))
	return rv
}

// EnumerateInfosWithBlockSync is a synchronous wrapper around [DvtVMUClassInfoMap.EnumerateInfosWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUClassInfoMap) EnumerateInfosWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateInfosWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
