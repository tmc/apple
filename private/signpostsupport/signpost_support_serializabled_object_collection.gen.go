// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostSupportSerializabledObjectCollection] class.
var (
	_SignpostSupportSerializabledObjectCollectionClass     SignpostSupportSerializabledObjectCollectionClass
	_SignpostSupportSerializabledObjectCollectionClassOnce sync.Once
)

func getSignpostSupportSerializabledObjectCollectionClass() SignpostSupportSerializabledObjectCollectionClass {
	_SignpostSupportSerializabledObjectCollectionClassOnce.Do(func() {
		_SignpostSupportSerializabledObjectCollectionClass = SignpostSupportSerializabledObjectCollectionClass{class: objc.GetClass("SignpostSupportSerializabledObjectCollection")}
	})
	return _SignpostSupportSerializabledObjectCollectionClass
}

// GetSignpostSupportSerializabledObjectCollectionClass returns the class object for SignpostSupportSerializabledObjectCollection.
func GetSignpostSupportSerializabledObjectCollectionClass() SignpostSupportSerializabledObjectCollectionClass {
	return getSignpostSupportSerializabledObjectCollectionClass()
}

type SignpostSupportSerializabledObjectCollectionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportSerializabledObjectCollectionClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportSerializabledObjectCollectionClass) Alloc() SignpostSupportSerializabledObjectCollection {
	rv := objc.SendIfResponds[SignpostSupportSerializabledObjectCollection](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostSupportSerializabledObjectCollection.FormatVersion]
//   - [SignpostSupportSerializabledObjectCollection.MachContinuousTimeFirst]
//   - [SignpostSupportSerializabledObjectCollection.MachContinuousTimeLast]
//   - [SignpostSupportSerializabledObjectCollection.NewSerializedCollection]
//   - [SignpostSupportSerializabledObjectCollection.ObjectArray]
//   - [SignpostSupportSerializabledObjectCollection.InitWithDataErrorOut]
//   - [SignpostSupportSerializabledObjectCollection.InitWithSerializeableObjectArray]
type SignpostSupportSerializabledObjectCollection struct {
	objectivec.Object
}

// SignpostSupportSerializabledObjectCollectionFromID constructs a [SignpostSupportSerializabledObjectCollection] from an objc.ID.
func SignpostSupportSerializabledObjectCollectionFromID(id objc.ID) SignpostSupportSerializabledObjectCollection {
	return SignpostSupportSerializabledObjectCollection{objectivec.Object{ID: id}}
}

// Ensure SignpostSupportSerializabledObjectCollection implements ISignpostSupportSerializabledObjectCollection.
var _ ISignpostSupportSerializabledObjectCollection = SignpostSupportSerializabledObjectCollection{}

// An interface definition for the [SignpostSupportSerializabledObjectCollection] class.
//
// # Methods
//
//   - [ISignpostSupportSerializabledObjectCollection.FormatVersion]
//   - [ISignpostSupportSerializabledObjectCollection.MachContinuousTimeFirst]
//   - [ISignpostSupportSerializabledObjectCollection.MachContinuousTimeLast]
//   - [ISignpostSupportSerializabledObjectCollection.NewSerializedCollection]
//   - [ISignpostSupportSerializabledObjectCollection.ObjectArray]
//   - [ISignpostSupportSerializabledObjectCollection.InitWithDataErrorOut]
//   - [ISignpostSupportSerializabledObjectCollection.InitWithSerializeableObjectArray]
type ISignpostSupportSerializabledObjectCollection interface {
	objectivec.IObject

	// Topic: Methods

	FormatVersion() foundation.NSNumber
	MachContinuousTimeFirst() uint64
	MachContinuousTimeLast() uint64
	NewSerializedCollection(collection bool) objectivec.IObject
	ObjectArray() foundation.INSArray
	InitWithDataErrorOut(data objectivec.IObject, out *objc.ID) SignpostSupportSerializabledObjectCollection
	InitWithSerializeableObjectArray(array objectivec.IObject) SignpostSupportSerializabledObjectCollection
}

// Init initializes the instance.
func (s SignpostSupportSerializabledObjectCollection) Init() SignpostSupportSerializabledObjectCollection {
	rv := objc.SendIfResponds[SignpostSupportSerializabledObjectCollection](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportSerializabledObjectCollection) Autorelease() SignpostSupportSerializabledObjectCollection {
	rv := objc.SendIfResponds[SignpostSupportSerializabledObjectCollection](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportSerializabledObjectCollection creates a new SignpostSupportSerializabledObjectCollection instance.
func NewSignpostSupportSerializabledObjectCollection() SignpostSupportSerializabledObjectCollection {
	class := getSignpostSupportSerializabledObjectCollectionClass()
	rv := objc.SendIfResponds[SignpostSupportSerializabledObjectCollection](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostSupportSerializabledObjectCollectionWithDataErrorOut(data objectivec.IObject, out *objc.ID) SignpostSupportSerializabledObjectCollection {
	instance := getSignpostSupportSerializabledObjectCollectionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithData:errorOut:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostSupportSerializabledObjectCollection{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithData:errorOut:"), data, unsafe.Pointer(out))
	return SignpostSupportSerializabledObjectCollectionFromID(rv)
}

func NewSignpostSupportSerializabledObjectCollectionWithSerializeableObjectArray(array objectivec.IObject) SignpostSupportSerializabledObjectCollection {
	instance := getSignpostSupportSerializabledObjectCollectionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSerializeableObjectArray:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostSupportSerializabledObjectCollection{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSerializeableObjectArray:"), array)
	return SignpostSupportSerializabledObjectCollectionFromID(rv)
}

func (s SignpostSupportSerializabledObjectCollection) NewSerializedCollection(collection bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("newSerializedCollection:"), collection)
	return objectivec.Object{ID: rv}
}
func (s SignpostSupportSerializabledObjectCollection) InitWithDataErrorOut(data objectivec.IObject, out *objc.ID) SignpostSupportSerializabledObjectCollection {
	rv := objc.SendIfResponds[SignpostSupportSerializabledObjectCollection](s.ID, objc.Sel("initWithData:errorOut:"), data, unsafe.Pointer(out))
	return rv
}
func (s SignpostSupportSerializabledObjectCollection) InitWithSerializeableObjectArray(array objectivec.IObject) SignpostSupportSerializabledObjectCollection {
	rv := objc.SendIfResponds[SignpostSupportSerializabledObjectCollection](s.ID, objc.Sel("initWithSerializeableObjectArray:"), array)
	return rv
}

func (_SignpostSupportSerializabledObjectCollectionClass SignpostSupportSerializabledObjectCollectionClass) _deserializedDictionaryForDataErrorOut(data objectivec.IObject, out *objc.ID) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostSupportSerializabledObjectCollectionClass.class), objc.Sel("_deserializedDictionaryForData:errorOut:"), data, unsafe.Pointer(out))
	return objectivec.Object{ID: rv}
}

// DeserializedDictionaryForDataErrorOut is an exported wrapper for the private method _deserializedDictionaryForDataErrorOut.
func (_SignpostSupportSerializabledObjectCollectionClass SignpostSupportSerializabledObjectCollectionClass) DeserializedDictionaryForDataErrorOut(data objectivec.IObject, out *objc.ID) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_SignpostSupportSerializabledObjectCollectionClass.class), objc.Sel("_deserializedDictionaryForData:errorOut:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_deserializedDictionaryForData:errorOut:"}
		return nil, err
	}
	return _SignpostSupportSerializabledObjectCollectionClass._deserializedDictionaryForDataErrorOut(data, out), nil
}

// CanDeserializedDictionaryForDataErrorOut reports whether the receiver responds to the private selector _deserializedDictionaryForData:errorOut:.
func (_SignpostSupportSerializabledObjectCollectionClass SignpostSupportSerializabledObjectCollectionClass) CanDeserializedDictionaryForDataErrorOut() bool {
	return objc.RespondsToSelector(objc.ID(_SignpostSupportSerializabledObjectCollectionClass.class), objc.Sel("_deserializedDictionaryForData:errorOut:"))
}
func (_SignpostSupportSerializabledObjectCollectionClass SignpostSupportSerializabledObjectCollectionClass) _enumerateSignpostObjectsInDeserializedCollectionDictionaryProcessingBlockErrorOut(dictionary objectivec.IObject, block VoidHandler, out *objc.ID) bool {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[bool](objc.ID(_SignpostSupportSerializabledObjectCollectionClass.class), objc.Sel("_enumerateSignpostObjectsInDeserializedCollectionDictionary:processingBlock:errorOut:"), dictionary, _block1, out)
	return rv
}

// EnumerateSignpostObjectsInDeserializedCollectionDictionaryProcessingBlockErrorOut is an exported wrapper for the private method _enumerateSignpostObjectsInDeserializedCollectionDictionaryProcessingBlockErrorOut.
func (_SignpostSupportSerializabledObjectCollectionClass SignpostSupportSerializabledObjectCollectionClass) EnumerateSignpostObjectsInDeserializedCollectionDictionaryProcessingBlockErrorOut(dictionary objectivec.IObject, block VoidHandler, out *objc.ID) (bool, error) {
	if !objc.RespondsToSelector(objc.ID(_SignpostSupportSerializabledObjectCollectionClass.class), objc.Sel("_enumerateSignpostObjectsInDeserializedCollectionDictionary:processingBlock:errorOut:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_enumerateSignpostObjectsInDeserializedCollectionDictionary:processingBlock:errorOut:"}
		return false, err
	}
	return _SignpostSupportSerializabledObjectCollectionClass._enumerateSignpostObjectsInDeserializedCollectionDictionaryProcessingBlockErrorOut(dictionary, block, out), nil
}

// CanEnumerateSignpostObjectsInDeserializedCollectionDictionaryProcessingBlockErrorOut reports whether the receiver responds to the private selector _enumerateSignpostObjectsInDeserializedCollectionDictionary:processingBlock:errorOut:.
func (_SignpostSupportSerializabledObjectCollectionClass SignpostSupportSerializabledObjectCollectionClass) CanEnumerateSignpostObjectsInDeserializedCollectionDictionaryProcessingBlockErrorOut() bool {
	return objc.RespondsToSelector(objc.ID(_SignpostSupportSerializabledObjectCollectionClass.class), objc.Sel("_enumerateSignpostObjectsInDeserializedCollectionDictionary:processingBlock:errorOut:"))
}
func (_SignpostSupportSerializabledObjectCollectionClass SignpostSupportSerializabledObjectCollectionClass) _versionIsSupported(supported objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_SignpostSupportSerializabledObjectCollectionClass.class), objc.Sel("_versionIsSupported:"), supported)
	return rv
}

// VersionIsSupported is an exported wrapper for the private method _versionIsSupported.
func (_SignpostSupportSerializabledObjectCollectionClass SignpostSupportSerializabledObjectCollectionClass) VersionIsSupported(supported objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(objc.ID(_SignpostSupportSerializabledObjectCollectionClass.class), objc.Sel("_versionIsSupported:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_versionIsSupported:"}
		return false, err
	}
	return _SignpostSupportSerializabledObjectCollectionClass._versionIsSupported(supported), nil
}

// CanVersionIsSupported reports whether the receiver responds to the private selector _versionIsSupported:.
func (_SignpostSupportSerializabledObjectCollectionClass SignpostSupportSerializabledObjectCollectionClass) CanVersionIsSupported() bool {
	return objc.RespondsToSelector(objc.ID(_SignpostSupportSerializabledObjectCollectionClass.class), objc.Sel("_versionIsSupported:"))
}
func (_SignpostSupportSerializabledObjectCollectionClass SignpostSupportSerializabledObjectCollectionClass) EnumerateSignpostSupportObjectsInSerializedCollectionProcessingBlockErrorOut(collection objectivec.IObject, block VoidHandler, out *objc.ID) bool {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[bool](objc.ID(_SignpostSupportSerializabledObjectCollectionClass.class), objc.Sel("enumerateSignpostSupportObjectsInSerializedCollection:processingBlock:errorOut:"), collection, _block1, out)
	return rv
}
func (_SignpostSupportSerializabledObjectCollectionClass SignpostSupportSerializabledObjectCollectionClass) TimeRangeForSerializedCollectionContinuousTimeFirstOutContinuousTimeLastOutErrorOut(collection objectivec.IObject, out3 *objc.ID) (uint64, uint64, bool) {
	var out uint64
	var out2 uint64
	rv := objc.SendIfResponds[bool](objc.ID(_SignpostSupportSerializabledObjectCollectionClass.class), objc.Sel("timeRangeForSerializedCollection:continuousTimeFirstOut:continuousTimeLastOut:errorOut:"), collection, unsafe.Pointer(&out), unsafe.Pointer(&out2), unsafe.Pointer(out3))
	return out, out2, rv
}

func (s SignpostSupportSerializabledObjectCollection) FormatVersion() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("formatVersion"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostSupportSerializabledObjectCollection) MachContinuousTimeFirst() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("machContinuousTimeFirst"))
	return rv
}
func (s SignpostSupportSerializabledObjectCollection) MachContinuousTimeLast() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("machContinuousTimeLast"))
	return rv
}
func (s SignpostSupportSerializabledObjectCollection) ObjectArray() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("objectArray"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
