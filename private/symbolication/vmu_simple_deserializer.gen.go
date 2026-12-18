// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUSimpleDeserializer] class.
var (
	_VMUSimpleDeserializerClass     VMUSimpleDeserializerClass
	_VMUSimpleDeserializerClassOnce sync.Once
)

func getVMUSimpleDeserializerClass() VMUSimpleDeserializerClass {
	_VMUSimpleDeserializerClassOnce.Do(func() {
		_VMUSimpleDeserializerClass = VMUSimpleDeserializerClass{class: objc.GetClass("VMUSimpleDeserializer")}
	})
	return _VMUSimpleDeserializerClass
}

// GetVMUSimpleDeserializerClass returns the class object for VMUSimpleDeserializer.
func GetVMUSimpleDeserializerClass() VMUSimpleDeserializerClass {
	return getVMUSimpleDeserializerClass()
}

type VMUSimpleDeserializerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUSimpleDeserializerClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUSimpleDeserializerClass) Alloc() VMUSimpleDeserializer {
	rv := objc.SendIfResponds[VMUSimpleDeserializer](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUSimpleDeserializer._deserializeValuesError]
//   - [VMUSimpleDeserializer.CopyDeserializedNullTerminatedBytesWithError]
//   - [VMUSimpleDeserializer.CopyDeserializedStringWithError]
//   - [VMUSimpleDeserializer.CopyDeserializedStringWithIDError]
//   - [VMUSimpleDeserializer.Deserialize32WithError]
//   - [VMUSimpleDeserializer.Deserialize64WithError]
//   - [VMUSimpleDeserializer.SkipFields]
//   - [VMUSimpleDeserializer.InitWithData]
type VMUSimpleDeserializer struct {
	VMUAbstractSerializer
}

// VMUSimpleDeserializerFromID constructs a [VMUSimpleDeserializer] from an objc.ID.
func VMUSimpleDeserializerFromID(id objc.ID) VMUSimpleDeserializer {
	return VMUSimpleDeserializer{VMUAbstractSerializer: VMUAbstractSerializerFromID(id)}
}

// Ensure VMUSimpleDeserializer implements IVMUSimpleDeserializer.
var _ IVMUSimpleDeserializer = VMUSimpleDeserializer{}

// An interface definition for the [VMUSimpleDeserializer] class.
//
// # Methods
//
//   - [IVMUSimpleDeserializer._deserializeValuesError]
//   - [IVMUSimpleDeserializer.CopyDeserializedNullTerminatedBytesWithError]
//   - [IVMUSimpleDeserializer.CopyDeserializedStringWithError]
//   - [IVMUSimpleDeserializer.CopyDeserializedStringWithIDError]
//   - [IVMUSimpleDeserializer.Deserialize32WithError]
//   - [IVMUSimpleDeserializer.Deserialize64WithError]
//   - [IVMUSimpleDeserializer.SkipFields]
//   - [IVMUSimpleDeserializer.InitWithData]
type IVMUSimpleDeserializer interface {
	IVMUAbstractSerializer

	// Topic: Methods

	_deserializeValuesError(values uint32) (unsafe.Pointer, error)
	CopyDeserializedNullTerminatedBytesWithError() (string, error)
	CopyDeserializedStringWithError() (objectivec.IObject, error)
	CopyDeserializedStringWithIDError(id uint32) (objectivec.IObject, error)
	Deserialize32WithError() (uint32, error)
	Deserialize64WithError() (uint64, error)
	SkipFields(fields uint32)
	InitWithData(data objectivec.IObject) VMUSimpleDeserializer
}

// Init initializes the instance.
func (v VMUSimpleDeserializer) Init() VMUSimpleDeserializer {
	rv := objc.SendIfResponds[VMUSimpleDeserializer](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUSimpleDeserializer) Autorelease() VMUSimpleDeserializer {
	rv := objc.SendIfResponds[VMUSimpleDeserializer](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUSimpleDeserializer creates a new VMUSimpleDeserializer instance.
func NewVMUSimpleDeserializer() VMUSimpleDeserializer {
	class := getVMUSimpleDeserializerClass()
	rv := objc.SendIfResponds[VMUSimpleDeserializer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUSimpleDeserializerWithData(data objectivec.IObject) VMUSimpleDeserializer {
	instance := getVMUSimpleDeserializerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithData:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUSimpleDeserializer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithData:"), data)
	return VMUSimpleDeserializerFromID(rv)
}

func (v VMUSimpleDeserializer) _deserializeValuesError(values uint32) (unsafe.Pointer, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("_deserializeValues:error:"), values, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}

// DeserializeValuesError is an exported wrapper for the private method _deserializeValuesError.
func (v VMUSimpleDeserializer) DeserializeValuesError(values uint32) (unsafe.Pointer, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_deserializeValues:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_deserializeValues:error:"}
		return nil, err
	}
	return v._deserializeValuesError(values)
}

// CanDeserializeValuesError reports whether the receiver responds to the private selector _deserializeValues:error:.
func (v VMUSimpleDeserializer) CanDeserializeValuesError() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_deserializeValues:error:"))
}
func (v VMUSimpleDeserializer) CopyDeserializedNullTerminatedBytesWithError() (string, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("copyDeserializedNullTerminatedBytesWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return "", foundation.NSErrorFrom(errorPtr)
	}
	return objc.IDToString(rv), nil

}
func (v VMUSimpleDeserializer) CopyDeserializedStringWithError() (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("copyDeserializedStringWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (v VMUSimpleDeserializer) CopyDeserializedStringWithIDError(id uint32) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("copyDeserializedStringWithID:error:"), id, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (v VMUSimpleDeserializer) Deserialize32WithError() (uint32, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("deserialize32WithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}
func (v VMUSimpleDeserializer) Deserialize64WithError() (uint64, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("deserialize64WithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}
func (v VMUSimpleDeserializer) SkipFields(fields uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("skipFields:"), fields)
}
func (v VMUSimpleDeserializer) InitWithData(data objectivec.IObject) VMUSimpleDeserializer {
	rv := objc.SendIfResponds[VMUSimpleDeserializer](v.ID, objc.Sel("initWithData:"), data)
	return rv
}
