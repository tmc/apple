// Code generated from Apple documentation for espresso. DO NOT EDIT.

package espresso

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/private/appleneuralengine"
)

// The class instance for the [ETDataPointDictionary] class.
var (
	_ETDataPointDictionaryClass     ETDataPointDictionaryClass
	_ETDataPointDictionaryClassOnce sync.Once
)

func getETDataPointDictionaryClass() ETDataPointDictionaryClass {
	_ETDataPointDictionaryClassOnce.Do(func() {
		_ETDataPointDictionaryClass = ETDataPointDictionaryClass{class: objc.GetClass("ETDataPointDictionary")}
	})
	return _ETDataPointDictionaryClass
}

// GetETDataPointDictionaryClass returns the class object for ETDataPointDictionary.
func GetETDataPointDictionaryClass() ETDataPointDictionaryClass {
	return getETDataPointDictionaryClass()
}

type ETDataPointDictionaryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ec ETDataPointDictionaryClass) Class() objc.Class {
	return ec.class
}

// Alloc allocates memory for a new instance of the class.
func (ec ETDataPointDictionaryClass) Alloc() ETDataPointDictionary {
	rv := objc.SendIfResponds[ETDataPointDictionary](objc.ID(ec.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [ETDataPointDictionary.DataArrayForKeyError]
//   - [ETDataPointDictionary.DataForKeyError]
//   - [ETDataPointDictionary.SetDataSizeForKeyFreeWhenDone]
//   - [ETDataPointDictionary.SetImageForKey]
type ETDataPointDictionary struct {
	objectivec.Object
}

// ETDataPointDictionaryFromID constructs a [ETDataPointDictionary] from an objc.ID.
func ETDataPointDictionaryFromID(id objc.ID) ETDataPointDictionary {
	return ETDataPointDictionary{objectivec.Object{ID: id}}
}

// Ensure ETDataPointDictionary implements IETDataPointDictionary.
var _ IETDataPointDictionary = ETDataPointDictionary{}

// An interface definition for the [ETDataPointDictionary] class.
//
// # Methods
//
//   - [IETDataPointDictionary.DataArrayForKeyError]
//   - [IETDataPointDictionary.DataForKeyError]
//   - [IETDataPointDictionary.SetDataSizeForKeyFreeWhenDone]
//   - [IETDataPointDictionary.SetImageForKey]
type IETDataPointDictionary interface {
	objectivec.IObject

	// Topic: Methods

	DataArrayForKeyError(key objectivec.IObject) (objectivec.IObject, error)
	DataForKeyError(key objectivec.IObject) (unsafe.Pointer, error)
	SetDataSizeForKeyFreeWhenDone(size uint64, key objectivec.IObject, done bool) (float32, bool)
	SetImageForKey(image appleneuralengine.VImageBuffer, key objectivec.IObject) bool
}

// Init initializes the instance.
func (e ETDataPointDictionary) Init() ETDataPointDictionary {
	rv := objc.SendIfResponds[ETDataPointDictionary](e.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (e ETDataPointDictionary) Autorelease() ETDataPointDictionary {
	rv := objc.SendIfResponds[ETDataPointDictionary](e.ID, objc.Sel("autorelease"))
	return rv
}

// NewETDataPointDictionary creates a new ETDataPointDictionary instance.
func NewETDataPointDictionary() ETDataPointDictionary {
	class := getETDataPointDictionaryClass()
	rv := objc.SendIfResponds[ETDataPointDictionary](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (e ETDataPointDictionary) DataArrayForKeyError(key objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](e.ID, objc.Sel("dataArrayForKey:error:"), key, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (e ETDataPointDictionary) DataForKeyError(key objectivec.IObject) (unsafe.Pointer, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[unsafe.Pointer](e.ID, objc.Sel("dataForKey:error:"), key, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}
func (e ETDataPointDictionary) SetDataSizeForKeyFreeWhenDone(size uint64, key objectivec.IObject, done bool) (float32, bool) {
	var data float32
	rv := objc.SendIfResponds[bool](e.ID, objc.Sel("setData:size:forKey:freeWhenDone:"), unsafe.Pointer(&data), size, key, done)
	return data, rv
}
func (e ETDataPointDictionary) SetImageForKey(image appleneuralengine.VImageBuffer, key objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](e.ID, objc.Sel("setImage:forKey:"), image, key)
	return rv
}
