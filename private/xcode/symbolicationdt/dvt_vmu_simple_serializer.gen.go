// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUSimpleSerializer] class.
var (
	_DvtVMUSimpleSerializerClass     DvtVMUSimpleSerializerClass
	_DvtVMUSimpleSerializerClassOnce sync.Once
)

func getDvtVMUSimpleSerializerClass() DvtVMUSimpleSerializerClass {
	_DvtVMUSimpleSerializerClassOnce.Do(func() {
		_DvtVMUSimpleSerializerClass = DvtVMUSimpleSerializerClass{class: objc.GetClass("DVT_VMUSimpleSerializer")}
	})
	return _DvtVMUSimpleSerializerClass
}

// GetDvtVMUSimpleSerializerClass returns the class object for DVT_VMUSimpleSerializer.
func GetDvtVMUSimpleSerializerClass() DvtVMUSimpleSerializerClass {
	return getDvtVMUSimpleSerializerClass()
}

type DvtVMUSimpleSerializerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUSimpleSerializerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUSimpleSerializerClass) Alloc() DvtVMUSimpleSerializer {
	rv := objc.SendIfResponds[DvtVMUSimpleSerializer](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUSimpleSerializer.Dealloc]
//   - [DvtVMUSimpleSerializer.Serialize32]
//   - [DvtVMUSimpleSerializer.Serialize64]
//   - [DvtVMUSimpleSerializer.SerializeString]
//   - [DvtVMUSimpleSerializer.SerializeNullTerminatedBytes]
//   - [DvtVMUSimpleSerializer._serializeValuesCount]
//   - [DvtVMUSimpleSerializer.CopyContiguousData]
type DvtVMUSimpleSerializer struct {
	DvtVMUAbstractSerializer
}

// DvtVMUSimpleSerializerFromID constructs a [DvtVMUSimpleSerializer] from an objc.ID.
func DvtVMUSimpleSerializerFromID(id objc.ID) DvtVMUSimpleSerializer {
	return DvtVMUSimpleSerializer{DvtVMUAbstractSerializer: DvtVMUAbstractSerializerFromID(id)}
}

// DVT_VMUSimpleSerializerFromID is an alias for [DvtVMUSimpleSerializerFromID] for cross-framework compatibility.
func DVT_VMUSimpleSerializerFromID(id objc.ID) DvtVMUSimpleSerializer {
	return DvtVMUSimpleSerializerFromID(id)
}

// Ensure DvtVMUSimpleSerializer implements IDvtVMUSimpleSerializer.
var _ IDvtVMUSimpleSerializer = DvtVMUSimpleSerializer{}

// An interface definition for the [DvtVMUSimpleSerializer] class.
//
// # Methods
//
//   - [IDvtVMUSimpleSerializer.Dealloc]
//   - [IDvtVMUSimpleSerializer.Serialize32]
//   - [IDvtVMUSimpleSerializer.Serialize64]
//   - [IDvtVMUSimpleSerializer.SerializeString]
//   - [IDvtVMUSimpleSerializer.SerializeNullTerminatedBytes]
//   - [IDvtVMUSimpleSerializer._serializeValuesCount]
//   - [IDvtVMUSimpleSerializer.CopyContiguousData]
type IDvtVMUSimpleSerializer interface {
	IDvtVMUAbstractSerializer

	// Topic: Methods

	Dealloc()
	Serialize32(serialize32 uint32)
	Serialize64(serialize64 uint64)
	SerializeString(string_ objectivec.IObject) uint32
	SerializeNullTerminatedBytes(bytes string) uint32
	_serializeValuesCount(values []uint32, count uint32)
	CopyContiguousData() objectivec.IObject
}

// Init initializes the instance.
func (d DvtVMUSimpleSerializer) Init() DvtVMUSimpleSerializer {
	rv := objc.SendIfResponds[DvtVMUSimpleSerializer](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUSimpleSerializer) Autorelease() DvtVMUSimpleSerializer {
	rv := objc.SendIfResponds[DvtVMUSimpleSerializer](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUSimpleSerializer creates a new DvtVMUSimpleSerializer instance.
func NewDvtVMUSimpleSerializer() DvtVMUSimpleSerializer {
	class := getDvtVMUSimpleSerializerClass()
	rv := objc.SendIfResponds[DvtVMUSimpleSerializer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DvtVMUSimpleSerializer) Dealloc() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dealloc"))
}
func (d DvtVMUSimpleSerializer) Serialize32(serialize32 uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("serialize32:"), serialize32)
}
func (d DvtVMUSimpleSerializer) Serialize64(serialize64 uint64) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("serialize64:"), serialize64)
}
func (d DvtVMUSimpleSerializer) SerializeString(string_ objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("serializeString:"), string_)
	return rv
}
func (d DvtVMUSimpleSerializer) SerializeNullTerminatedBytes(bytes string) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("serializeNullTerminatedBytes:"), unsafe.Pointer(unsafe.StringData(bytes+"\x00")))
	return rv
}
func (d DvtVMUSimpleSerializer) _serializeValuesCount(values []uint32, count uint32) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_serializeValues:count:"), objc.CArray(values), count)
}

// SerializeValuesCount is an exported wrapper for the private method _serializeValuesCount.
func (d DvtVMUSimpleSerializer) SerializeValuesCount(values []uint32, count uint32) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_serializeValues:count:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_serializeValues:count:"}
		return err
	}
	d._serializeValuesCount(values, count)
	return nil
}

// CanSerializeValuesCount reports whether the receiver responds to the private selector _serializeValues:count:.
func (d DvtVMUSimpleSerializer) CanSerializeValuesCount() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_serializeValues:count:"))
}
func (d DvtVMUSimpleSerializer) CopyContiguousData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("copyContiguousData"))
	return objectivec.Object{ID: rv}
}
