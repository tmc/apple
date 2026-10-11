// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUSimpleSerializer] class.
var (
	_VMUSimpleSerializerClass     VMUSimpleSerializerClass
	_VMUSimpleSerializerClassOnce sync.Once
)

func getVMUSimpleSerializerClass() VMUSimpleSerializerClass {
	_VMUSimpleSerializerClassOnce.Do(func() {
		_VMUSimpleSerializerClass = VMUSimpleSerializerClass{class: objc.GetClass("VMUSimpleSerializer")}
	})
	return _VMUSimpleSerializerClass
}

// GetVMUSimpleSerializerClass returns the class object for VMUSimpleSerializer.
func GetVMUSimpleSerializerClass() VMUSimpleSerializerClass {
	return getVMUSimpleSerializerClass()
}

type VMUSimpleSerializerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUSimpleSerializerClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUSimpleSerializerClass) Alloc() VMUSimpleSerializer {
	rv := objc.SendIfResponds[VMUSimpleSerializer](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUSimpleSerializer.SerializeNullTerminatedBytes]
//   - [VMUSimpleSerializer.Serialize32]
//   - [VMUSimpleSerializer.Serialize64]
//   - [VMUSimpleSerializer.CopyContiguousData]
//   - [VMUSimpleSerializer.SerializeString]
//   - [VMUSimpleSerializer._serializeValuesCount]
//   - [VMUSimpleSerializer.Dealloc]
type VMUSimpleSerializer struct {
	VMUAbstractSerializer
}

// VMUSimpleSerializerFromID constructs a [VMUSimpleSerializer] from an objc.ID.
func VMUSimpleSerializerFromID(id objc.ID) VMUSimpleSerializer {
	return VMUSimpleSerializer{VMUAbstractSerializer: VMUAbstractSerializerFromID(id)}
}

// Ensure VMUSimpleSerializer implements IVMUSimpleSerializer.
var _ IVMUSimpleSerializer = VMUSimpleSerializer{}

// An interface definition for the [VMUSimpleSerializer] class.
//
// # Methods
//
//   - [IVMUSimpleSerializer.SerializeNullTerminatedBytes]
//   - [IVMUSimpleSerializer.Serialize32]
//   - [IVMUSimpleSerializer.Serialize64]
//   - [IVMUSimpleSerializer.CopyContiguousData]
//   - [IVMUSimpleSerializer.SerializeString]
//   - [IVMUSimpleSerializer._serializeValuesCount]
//   - [IVMUSimpleSerializer.Dealloc]
type IVMUSimpleSerializer interface {
	IVMUAbstractSerializer

	// Topic: Methods

	SerializeNullTerminatedBytes(bytes string) uint32
	Serialize32(serialize32 uint32)
	Serialize64(serialize64 uint64)
	CopyContiguousData() objectivec.IObject
	SerializeString(string_ objectivec.IObject) uint32
	_serializeValuesCount(values []uint32, count uint32)
	Dealloc()
}

// Init initializes the instance.
func (v VMUSimpleSerializer) Init() VMUSimpleSerializer {
	rv := objc.SendIfResponds[VMUSimpleSerializer](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUSimpleSerializer) Autorelease() VMUSimpleSerializer {
	rv := objc.SendIfResponds[VMUSimpleSerializer](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUSimpleSerializer creates a new VMUSimpleSerializer instance.
func NewVMUSimpleSerializer() VMUSimpleSerializer {
	class := getVMUSimpleSerializerClass()
	rv := objc.SendIfResponds[VMUSimpleSerializer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VMUSimpleSerializer) SerializeNullTerminatedBytes(bytes string) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("serializeNullTerminatedBytes:"), unsafe.Pointer(unsafe.StringData(bytes+"\x00")))
	return rv
}
func (v VMUSimpleSerializer) Serialize32(serialize32 uint32) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("serialize32:"), serialize32)
}
func (v VMUSimpleSerializer) Serialize64(serialize64 uint64) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("serialize64:"), serialize64)
}
func (v VMUSimpleSerializer) CopyContiguousData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("copyContiguousData"))
	return objectivec.Object{ID: rv}
}
func (v VMUSimpleSerializer) SerializeString(string_ objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("serializeString:"), string_)
	return rv
}
func (v VMUSimpleSerializer) _serializeValuesCount(values []uint32, count uint32) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_serializeValues:count:"), objc.CArray(values), count)
}

// SerializeValuesCount is an exported wrapper for the private method _serializeValuesCount.
func (v VMUSimpleSerializer) SerializeValuesCount(values []uint32, count uint32) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_serializeValues:count:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_serializeValues:count:"}
		return err
	}
	v._serializeValuesCount(values, count)
	return nil
}

// CanSerializeValuesCount reports whether the receiver responds to the private selector _serializeValues:count:.
func (v VMUSimpleSerializer) CanSerializeValuesCount() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_serializeValues:count:"))
}
func (v VMUSimpleSerializer) Dealloc() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("dealloc"))
}
