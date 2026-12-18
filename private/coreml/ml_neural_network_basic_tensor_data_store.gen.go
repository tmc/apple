// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLNeuralNetworkBasicTensorDataStore] class.
var (
	_MLNeuralNetworkBasicTensorDataStoreClass     MLNeuralNetworkBasicTensorDataStoreClass
	_MLNeuralNetworkBasicTensorDataStoreClassOnce sync.Once
)

func getMLNeuralNetworkBasicTensorDataStoreClass() MLNeuralNetworkBasicTensorDataStoreClass {
	_MLNeuralNetworkBasicTensorDataStoreClassOnce.Do(func() {
		_MLNeuralNetworkBasicTensorDataStoreClass = MLNeuralNetworkBasicTensorDataStoreClass{class: objc.GetClass("_MLNeuralNetworkBasicTensorDataStore")}
	})
	return _MLNeuralNetworkBasicTensorDataStoreClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLNeuralNetworkBasicTensorDataStoreClass returns the class object for _MLNeuralNetworkBasicTensorDataStore.
func GetMLNeuralNetworkBasicTensorDataStoreClass() MLNeuralNetworkBasicTensorDataStoreClass {
	return getMLNeuralNetworkBasicTensorDataStoreClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLNeuralNetworkBasicTensorDataStoreClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLNeuralNetworkBasicTensorDataStoreClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLNeuralNetworkBasicTensorDataStoreClass) Alloc() MLNeuralNetworkBasicTensorDataStore {
	rv := objc.SendIfResponds[MLNeuralNetworkBasicTensorDataStore](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLNeuralNetworkBasicTensorDataStore.Data]
//   - [MLNeuralNetworkBasicTensorDataStore.TensorDataForOffsetExpectedLength]
//   - [MLNeuralNetworkBasicTensorDataStore.WriteToFileError]
//   - [MLNeuralNetworkBasicTensorDataStore.InitWithContentsOfFileError]
//   - [MLNeuralNetworkBasicTensorDataStore.InitWithData]
//   - [MLNeuralNetworkBasicTensorDataStore.DebugDescription]
//   - [MLNeuralNetworkBasicTensorDataStore.Description]
//   - [MLNeuralNetworkBasicTensorDataStore.Hash]
//   - [MLNeuralNetworkBasicTensorDataStore.Superclass]
type MLNeuralNetworkBasicTensorDataStore struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLNeuralNetworkBasicTensorDataStoreFromID constructs a [MLNeuralNetworkBasicTensorDataStore] from an objc.ID.
func MLNeuralNetworkBasicTensorDataStoreFromID(id objc.ID) MLNeuralNetworkBasicTensorDataStore {
	return MLNeuralNetworkBasicTensorDataStore{objectivec.Object{ID: id}}
}

// Ensure MLNeuralNetworkBasicTensorDataStore implements IMLNeuralNetworkBasicTensorDataStore.
var _ IMLNeuralNetworkBasicTensorDataStore = MLNeuralNetworkBasicTensorDataStore{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLNeuralNetworkBasicTensorDataStore] class.
//
// # Methods
//
//   - [IMLNeuralNetworkBasicTensorDataStore.Data]
//   - [IMLNeuralNetworkBasicTensorDataStore.TensorDataForOffsetExpectedLength]
//   - [IMLNeuralNetworkBasicTensorDataStore.WriteToFileError]
//   - [IMLNeuralNetworkBasicTensorDataStore.InitWithContentsOfFileError]
//   - [IMLNeuralNetworkBasicTensorDataStore.InitWithData]
//   - [IMLNeuralNetworkBasicTensorDataStore.DebugDescription]
//   - [IMLNeuralNetworkBasicTensorDataStore.Description]
//   - [IMLNeuralNetworkBasicTensorDataStore.Hash]
//   - [IMLNeuralNetworkBasicTensorDataStore.Superclass]
type IMLNeuralNetworkBasicTensorDataStore interface {
	objectivec.IObject

	// Topic: Methods

	Data() foundation.NSMutableData
	TensorDataForOffsetExpectedLength(offset uint64, length uint64) objectivec.IObject
	WriteToFileError(file objectivec.IObject) (bool, error)
	InitWithContentsOfFileError(file objectivec.IObject) (MLNeuralNetworkBasicTensorDataStore, error)
	InitWithData(data objectivec.IObject) MLNeuralNetworkBasicTensorDataStore
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLNeuralNetworkBasicTensorDataStore) Init() MLNeuralNetworkBasicTensorDataStore {
	rv := objc.SendIfResponds[MLNeuralNetworkBasicTensorDataStore](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLNeuralNetworkBasicTensorDataStore) Autorelease() MLNeuralNetworkBasicTensorDataStore {
	rv := objc.SendIfResponds[MLNeuralNetworkBasicTensorDataStore](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLNeuralNetworkBasicTensorDataStore creates a new MLNeuralNetworkBasicTensorDataStore instance.
func NewMLNeuralNetworkBasicTensorDataStore() MLNeuralNetworkBasicTensorDataStore {
	class := getMLNeuralNetworkBasicTensorDataStoreClass()
	rv := objc.SendIfResponds[MLNeuralNetworkBasicTensorDataStore](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLNeuralNetworkBasicTensorDataStoreWithContentsOfFileError(file objectivec.IObject) (MLNeuralNetworkBasicTensorDataStore, error) {
	var errorPtr objc.ID
	instance := getMLNeuralNetworkBasicTensorDataStoreClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithContentsOfFile:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLNeuralNetworkBasicTensorDataStore{}, &objc.UnrecognizedSelectorError{Selector: "initWithContentsOfFile:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithContentsOfFile:error:"), file, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLNeuralNetworkBasicTensorDataStore{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLNeuralNetworkBasicTensorDataStore{}, objc.ErrInitFailed
	}
	return MLNeuralNetworkBasicTensorDataStoreFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLNeuralNetworkBasicTensorDataStoreWithData(data objectivec.IObject) MLNeuralNetworkBasicTensorDataStore {
	instance := getMLNeuralNetworkBasicTensorDataStoreClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithData:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLNeuralNetworkBasicTensorDataStore{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithData:"), data)
	return MLNeuralNetworkBasicTensorDataStoreFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkBasicTensorDataStore) TensorDataForOffsetExpectedLength(offset uint64, length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("tensorDataForOffset:expectedLength:"), offset, length)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkBasicTensorDataStore) WriteToFileError(file objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("writeToFile:error:"), file, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("writeToFile:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkBasicTensorDataStore) InitWithContentsOfFileError(file objectivec.IObject) (MLNeuralNetworkBasicTensorDataStore, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithContentsOfFile:error:"), file, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return *new(MLNeuralNetworkBasicTensorDataStore), foundation.NSErrorFrom(errorPtr)
	}
	return MLNeuralNetworkBasicTensorDataStoreFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkBasicTensorDataStore) InitWithData(data objectivec.IObject) MLNeuralNetworkBasicTensorDataStore {
	rv := objc.SendIfResponds[MLNeuralNetworkBasicTensorDataStore](m.ID, objc.Sel("initWithData:"), data)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkBasicTensorDataStore) Data() foundation.NSMutableData {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("data"))
	return foundation.NSMutableDataFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkBasicTensorDataStore) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkBasicTensorDataStore) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkBasicTensorDataStore) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkBasicTensorDataStore) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
