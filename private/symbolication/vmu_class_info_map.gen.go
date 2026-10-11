// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUClassInfoMap] class.
var (
	_VMUClassInfoMapClass     VMUClassInfoMapClass
	_VMUClassInfoMapClassOnce sync.Once
)

func getVMUClassInfoMapClass() VMUClassInfoMapClass {
	_VMUClassInfoMapClassOnce.Do(func() {
		_VMUClassInfoMapClass = VMUClassInfoMapClass{class: objc.GetClass("VMUClassInfoMap")}
	})
	return _VMUClassInfoMapClass
}

// GetVMUClassInfoMapClass returns the class object for VMUClassInfoMap.
func GetVMUClassInfoMapClass() VMUClassInfoMapClass {
	return getVMUClassInfoMapClass()
}

type VMUClassInfoMapClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUClassInfoMapClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUClassInfoMapClass) Alloc() VMUClassInfoMap {
	rv := objc.SendIfResponds[VMUClassInfoMap](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUClassInfoMap.ClassInfoForAddress]
//   - [VMUClassInfoMap.MemoizeSwiftFieldWithNameOffsetKindTyperef]
//   - [VMUClassInfoMap.IndexForFieldInfo]
//   - [VMUClassInfoMap.AddFieldInfo]
//   - [VMUClassInfoMap._retainedLinearArrayWithReturnedCount]
//   - [VMUClassInfoMap.EncodeWithCoder]
//   - [VMUClassInfoMap.AddClassInfosFromMap]
//   - [VMUClassInfoMap.EnumerateInfosWithBlock]
//   - [VMUClassInfoMap.FieldInfoForIndex]
//   - [VMUClassInfoMap.ClassInfoForIndex]
//   - [VMUClassInfoMap.AddClassInfoForAddress]
//   - [VMUClassInfoMap.SwiftFieldWithNameOffsetKindTyperef]
//   - [VMUClassInfoMap.IndexForClassInfo]
//   - [VMUClassInfoMap._applyTypeOverlay]
//   - [VMUClassInfoMap.InitWithCoder]
//   - [VMUClassInfoMap.Count]
//   - [VMUClassInfoMap.FieldInfoCount]
//   - [VMUClassInfoMap.HasClassInfosDerivedFromStackBacktraces]
type VMUClassInfoMap struct {
	objectivec.Object
}

// VMUClassInfoMapFromID constructs a [VMUClassInfoMap] from an objc.ID.
func VMUClassInfoMapFromID(id objc.ID) VMUClassInfoMap {
	return VMUClassInfoMap{objectivec.Object{ID: id}}
}

// Ensure VMUClassInfoMap implements IVMUClassInfoMap.
var _ IVMUClassInfoMap = VMUClassInfoMap{}

// An interface definition for the [VMUClassInfoMap] class.
//
// # Methods
//
//   - [IVMUClassInfoMap.ClassInfoForAddress]
//   - [IVMUClassInfoMap.MemoizeSwiftFieldWithNameOffsetKindTyperef]
//   - [IVMUClassInfoMap.IndexForFieldInfo]
//   - [IVMUClassInfoMap.AddFieldInfo]
//   - [IVMUClassInfoMap._retainedLinearArrayWithReturnedCount]
//   - [IVMUClassInfoMap.EncodeWithCoder]
//   - [IVMUClassInfoMap.AddClassInfosFromMap]
//   - [IVMUClassInfoMap.EnumerateInfosWithBlock]
//   - [IVMUClassInfoMap.FieldInfoForIndex]
//   - [IVMUClassInfoMap.ClassInfoForIndex]
//   - [IVMUClassInfoMap.AddClassInfoForAddress]
//   - [IVMUClassInfoMap.SwiftFieldWithNameOffsetKindTyperef]
//   - [IVMUClassInfoMap.IndexForClassInfo]
//   - [IVMUClassInfoMap._applyTypeOverlay]
//   - [IVMUClassInfoMap.InitWithCoder]
//   - [IVMUClassInfoMap.Count]
//   - [IVMUClassInfoMap.FieldInfoCount]
//   - [IVMUClassInfoMap.HasClassInfosDerivedFromStackBacktraces]
type IVMUClassInfoMap interface {
	objectivec.IObject

	// Topic: Methods

	ClassInfoForAddress(address uint64) objectivec.IObject
	MemoizeSwiftFieldWithNameOffsetKindTyperef(field objectivec.IObject, name string, offset uint32, kind uint32, typeref uint64)
	IndexForFieldInfo(info objectivec.IObject) uint32
	AddFieldInfo(info objectivec.IObject) uint32
	_retainedLinearArrayWithReturnedCount(count *uint32) []objectivec.IObject
	EncodeWithCoder(coder foundation.INSCoder)
	AddClassInfosFromMap(map_ objectivec.IObject)
	EnumerateInfosWithBlock(block unsafe.Pointer)
	FieldInfoForIndex(index uint32) objectivec.IObject
	ClassInfoForIndex(index uint32) objectivec.IObject
	AddClassInfoForAddress(info objectivec.IObject, address uint64) uint32
	SwiftFieldWithNameOffsetKindTyperef(name string, offset uint32, kind uint32, typeref uint64) objectivec.IObject
	IndexForClassInfo(info objectivec.IObject) uint32
	_applyTypeOverlay(overlay objectivec.IObject)
	InitWithCoder(coder foundation.INSCoder) VMUClassInfoMap
	Count() uint32
	FieldInfoCount() uint32
	HasClassInfosDerivedFromStackBacktraces() bool
}

// Init initializes the instance.
func (v VMUClassInfoMap) Init() VMUClassInfoMap {
	rv := objc.SendIfResponds[VMUClassInfoMap](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUClassInfoMap) Autorelease() VMUClassInfoMap {
	rv := objc.SendIfResponds[VMUClassInfoMap](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUClassInfoMap creates a new VMUClassInfoMap instance.
func NewVMUClassInfoMap() VMUClassInfoMap {
	class := getVMUClassInfoMapClass()
	rv := objc.SendIfResponds[VMUClassInfoMap](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUClassInfoMapWithCoder(coder objectivec.IObject) VMUClassInfoMap {
	instance := getVMUClassInfoMapClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return VMUClassInfoMapFromID(rv)
}

func (v VMUClassInfoMap) ClassInfoForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classInfoForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUClassInfoMap) MemoizeSwiftFieldWithNameOffsetKindTyperef(field objectivec.IObject, name string, offset uint32, kind uint32, typeref uint64) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("memoizeSwiftField:withName:offset:kind:typeref:"), field, unsafe.Pointer(unsafe.StringData(name+"\x00")), offset, kind, typeref)
}
func (v VMUClassInfoMap) IndexForFieldInfo(info objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("indexForFieldInfo:"), info)
	return rv
}
func (v VMUClassInfoMap) AddFieldInfo(info objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("addFieldInfo:"), info)
	return rv
}
func (v VMUClassInfoMap) _retainedLinearArrayWithReturnedCount(count *uint32) []objectivec.IObject {
	rv := objc.SendIfResponds[[]objc.ID](v.ID, objc.Sel("_retainedLinearArrayWithReturnedCount:"), unsafe.Pointer(count))
	return objc.ConvertSlice(rv, func(id objc.ID) objectivec.IObject {
		return objectivec.Object{ID: id}
	})
}

// RetainedLinearArrayWithReturnedCount is an exported wrapper for the private method _retainedLinearArrayWithReturnedCount.
func (v VMUClassInfoMap) RetainedLinearArrayWithReturnedCount(count *uint32) ([]objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_retainedLinearArrayWithReturnedCount:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_retainedLinearArrayWithReturnedCount:"}
		return nil, err
	}
	return v._retainedLinearArrayWithReturnedCount(count), nil
}

// CanRetainedLinearArrayWithReturnedCount reports whether the receiver responds to the private selector _retainedLinearArrayWithReturnedCount:.
func (v VMUClassInfoMap) CanRetainedLinearArrayWithReturnedCount() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_retainedLinearArrayWithReturnedCount:"))
}
func (v VMUClassInfoMap) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (v VMUClassInfoMap) AddClassInfosFromMap(map_ objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("addClassInfosFromMap:"), map_)
}
func (v VMUClassInfoMap) EnumerateInfosWithBlock(block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("enumerateInfosWithBlock:"), block)
}
func (v VMUClassInfoMap) FieldInfoForIndex(index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("fieldInfoForIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (v VMUClassInfoMap) ClassInfoForIndex(index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classInfoForIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (v VMUClassInfoMap) AddClassInfoForAddress(info objectivec.IObject, address uint64) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("addClassInfo:forAddress:"), info, address)
	return rv
}
func (v VMUClassInfoMap) SwiftFieldWithNameOffsetKindTyperef(name string, offset uint32, kind uint32, typeref uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("swiftFieldWithName:offset:kind:typeref:"), unsafe.Pointer(unsafe.StringData(name+"\x00")), offset, kind, typeref)
	return objectivec.Object{ID: rv}
}
func (v VMUClassInfoMap) IndexForClassInfo(info objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("indexForClassInfo:"), info)
	return rv
}
func (v VMUClassInfoMap) _applyTypeOverlay(overlay objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_applyTypeOverlay:"), overlay)
}

// ApplyTypeOverlay is an exported wrapper for the private method _applyTypeOverlay.
func (v VMUClassInfoMap) ApplyTypeOverlay(overlay objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_applyTypeOverlay:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_applyTypeOverlay:"}
		return err
	}
	v._applyTypeOverlay(overlay)
	return nil
}

// CanApplyTypeOverlay reports whether the receiver responds to the private selector _applyTypeOverlay:.
func (v VMUClassInfoMap) CanApplyTypeOverlay() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_applyTypeOverlay:"))
}
func (v VMUClassInfoMap) InitWithCoder(coder foundation.INSCoder) VMUClassInfoMap {
	rv := objc.SendIfResponds[VMUClassInfoMap](v.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_VMUClassInfoMapClass VMUClassInfoMapClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_VMUClassInfoMapClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
func (_VMUClassInfoMapClass VMUClassInfoMapClass) _destroyRetainedLinearArrayWithCount(array []objectivec.IObject, count uint32) {
	objc.SendIfResponds[objc.ID](objc.ID(_VMUClassInfoMapClass.class), objc.Sel("_destroyRetainedLinearArray:withCount:"), objectivec.IObjectSliceToNSArray(array), count)
}

// DestroyRetainedLinearArrayWithCount is an exported wrapper for the private method _destroyRetainedLinearArrayWithCount.
func (_VMUClassInfoMapClass VMUClassInfoMapClass) DestroyRetainedLinearArrayWithCount(array []objectivec.IObject, count uint32) error {
	if !objc.RespondsToSelector(objc.ID(_VMUClassInfoMapClass.class), objc.Sel("_destroyRetainedLinearArray:withCount:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_destroyRetainedLinearArray:withCount:"}
		return err
	}
	_VMUClassInfoMapClass._destroyRetainedLinearArrayWithCount(array, count)
	return nil
}

// CanDestroyRetainedLinearArrayWithCount reports whether the receiver responds to the private selector _destroyRetainedLinearArray:withCount:.
func (_VMUClassInfoMapClass VMUClassInfoMapClass) CanDestroyRetainedLinearArrayWithCount() bool {
	return objc.RespondsToSelector(objc.ID(_VMUClassInfoMapClass.class), objc.Sel("_destroyRetainedLinearArray:withCount:"))
}

func (v VMUClassInfoMap) Count() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("count"))
	return rv
}
func (v VMUClassInfoMap) FieldInfoCount() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("fieldInfoCount"))
	return rv
}
func (v VMUClassInfoMap) HasClassInfosDerivedFromStackBacktraces() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("hasClassInfosDerivedFromStackBacktraces"))
	return rv
}
