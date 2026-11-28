// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUSimpleDeserializer] class.
var (
	_DvtVMUSimpleDeserializerClass     DvtVMUSimpleDeserializerClass
	_DvtVMUSimpleDeserializerClassOnce sync.Once
)

func getDvtVMUSimpleDeserializerClass() DvtVMUSimpleDeserializerClass {
	_DvtVMUSimpleDeserializerClassOnce.Do(func() {
		_DvtVMUSimpleDeserializerClass = DvtVMUSimpleDeserializerClass{class: objc.GetClass("DVT_VMUSimpleDeserializer")}
	})
	return _DvtVMUSimpleDeserializerClass
}

// GetDvtVMUSimpleDeserializerClass returns the class object for DVT_VMUSimpleDeserializer.
func GetDvtVMUSimpleDeserializerClass() DvtVMUSimpleDeserializerClass {
	return getDvtVMUSimpleDeserializerClass()
}

type DvtVMUSimpleDeserializerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUSimpleDeserializerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUSimpleDeserializerClass) Alloc() DvtVMUSimpleDeserializer {
	rv := objc.SendIfResponds[DvtVMUSimpleDeserializer](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUSimpleDeserializer._deserializeValuesError]
//   - [DvtVMUSimpleDeserializer.CopyDeserializedNullTerminatedBytesWithError]
//   - [DvtVMUSimpleDeserializer.CopyDeserializedStringWithError]
//   - [DvtVMUSimpleDeserializer.CopyDeserializedStringWithIDError]
//   - [DvtVMUSimpleDeserializer.Deserialize32WithError]
//   - [DvtVMUSimpleDeserializer.Deserialize64WithError]
//   - [DvtVMUSimpleDeserializer.SkipFields]
//   - [DvtVMUSimpleDeserializer.InitWithData]
type DvtVMUSimpleDeserializer struct {
	DvtVMUAbstractSerializer
}

// DvtVMUSimpleDeserializerFromID constructs a [DvtVMUSimpleDeserializer] from an objc.ID.
func DvtVMUSimpleDeserializerFromID(id objc.ID) DvtVMUSimpleDeserializer {
	return DvtVMUSimpleDeserializer{DvtVMUAbstractSerializer: DvtVMUAbstractSerializerFromID(id)}
}

// DVT_VMUSimpleDeserializerFromID is an alias for [DvtVMUSimpleDeserializerFromID] for cross-framework compatibility.
func DVT_VMUSimpleDeserializerFromID(id objc.ID) DvtVMUSimpleDeserializer {
	return DvtVMUSimpleDeserializerFromID(id)
}

// Ensure DvtVMUSimpleDeserializer implements IDvtVMUSimpleDeserializer.
var _ IDvtVMUSimpleDeserializer = DvtVMUSimpleDeserializer{}

// An interface definition for the [DvtVMUSimpleDeserializer] class.
//
// # Methods
//
//   - [IDvtVMUSimpleDeserializer._deserializeValuesError]
//   - [IDvtVMUSimpleDeserializer.CopyDeserializedNullTerminatedBytesWithError]
//   - [IDvtVMUSimpleDeserializer.CopyDeserializedStringWithError]
//   - [IDvtVMUSimpleDeserializer.CopyDeserializedStringWithIDError]
//   - [IDvtVMUSimpleDeserializer.Deserialize32WithError]
//   - [IDvtVMUSimpleDeserializer.Deserialize64WithError]
//   - [IDvtVMUSimpleDeserializer.SkipFields]
//   - [IDvtVMUSimpleDeserializer.InitWithData]
type IDvtVMUSimpleDeserializer interface {
	IDvtVMUAbstractSerializer

	// Topic: Methods

	_deserializeValuesError(values uint32) (unsafe.Pointer, error)
	CopyDeserializedNullTerminatedBytesWithError() (string, error)
	CopyDeserializedStringWithError() (objectivec.IObject, error)
	CopyDeserializedStringWithIDError(id uint32) (objectivec.IObject, error)
	Deserialize32WithError() (uint32, error)
	Deserialize64WithError() (uint64, error)
	SkipFields(fields uint32)
	InitWithData(data objectivec.IObject) DvtVMUSimpleDeserializer
}

// Init initializes the instance.
func (d DvtVMUSimpleDeserializer) Init() DvtVMUSimpleDeserializer {
	rv := objc.SendIfResponds[DvtVMUSimpleDeserializer](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUSimpleDeserializer) Autorelease() DvtVMUSimpleDeserializer {
	rv := objc.SendIfResponds[DvtVMUSimpleDeserializer](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUSimpleDeserializer creates a new DvtVMUSimpleDeserializer instance.
func NewDvtVMUSimpleDeserializer() DvtVMUSimpleDeserializer {
	class := getDvtVMUSimpleDeserializerClass()
	rv := objc.SendIfResponds[DvtVMUSimpleDeserializer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUSimpleDeserializerWithData(data objectivec.IObject) DvtVMUSimpleDeserializer {
	instance := getDvtVMUSimpleDeserializerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithData:"), data)
	return DvtVMUSimpleDeserializerFromID(rv)
}

func (d DvtVMUSimpleDeserializer) _deserializeValuesError(values uint32) (unsafe.Pointer, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("_deserializeValues:error:"), values, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}

// DeserializeValuesError is an exported wrapper for the private method _deserializeValuesError.
func (d DvtVMUSimpleDeserializer) DeserializeValuesError(values uint32) (unsafe.Pointer, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_deserializeValues:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_deserializeValues:error:"}
		return nil, err
	}
	return d._deserializeValuesError(values)
}

// CanDeserializeValuesError reports whether the receiver responds to the private selector _deserializeValues:error:.
func (d DvtVMUSimpleDeserializer) CanDeserializeValuesError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_deserializeValues:error:"))
}
func (d DvtVMUSimpleDeserializer) CopyDeserializedNullTerminatedBytesWithError() (string, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("copyDeserializedNullTerminatedBytesWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return "", foundation.NSErrorFrom(errorPtr)
	}
	return objc.IDToString(rv), nil

}
func (d DvtVMUSimpleDeserializer) CopyDeserializedStringWithError() (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("copyDeserializedStringWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (d DvtVMUSimpleDeserializer) CopyDeserializedStringWithIDError(id uint32) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("copyDeserializedStringWithID:error:"), id, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (d DvtVMUSimpleDeserializer) Deserialize32WithError() (uint32, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("deserialize32WithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}
func (d DvtVMUSimpleDeserializer) Deserialize64WithError() (uint64, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("deserialize64WithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}
func (d DvtVMUSimpleDeserializer) SkipFields(fields uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("skipFields:"), fields)
}
func (d DvtVMUSimpleDeserializer) InitWithData(data objectivec.IObject) DvtVMUSimpleDeserializer {
	rv := objc.SendIfResponds[DvtVMUSimpleDeserializer](d.ID, objc.Sel("initWithData:"), data)
	return rv
}
