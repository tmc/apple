// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLNLPFrameworkHandle] class.
var (
	_MLNLPFrameworkHandleClass     MLNLPFrameworkHandleClass
	_MLNLPFrameworkHandleClassOnce sync.Once
)

func getMLNLPFrameworkHandleClass() MLNLPFrameworkHandleClass {
	_MLNLPFrameworkHandleClassOnce.Do(func() {
		_MLNLPFrameworkHandleClass = MLNLPFrameworkHandleClass{class: objc.GetClass("_MLNLPFrameworkHandle")}
	})
	return _MLNLPFrameworkHandleClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLNLPFrameworkHandleClass returns the class object for _MLNLPFrameworkHandle.
func GetMLNLPFrameworkHandleClass() MLNLPFrameworkHandleClass {
	return getMLNLPFrameworkHandleClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLNLPFrameworkHandleClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLNLPFrameworkHandleClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLNLPFrameworkHandleClass) Alloc() MLNLPFrameworkHandle {
	rv := objc.SendIfResponds[MLNLPFrameworkHandle](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLNLPFrameworkHandle.InitializeEmbeddingModelWithDataError]
//   - [MLNLPFrameworkHandle.InitializeGazetteerModelWithDataError]
//   - [MLNLPFrameworkHandle.InitializeSentenceClassifierModelWithDataError]
//   - [MLNLPFrameworkHandle.InitializeWordTaggingModelWithDataError]
//   - [MLNLPFrameworkHandle.PredictLabelForWordStringInputStringError]
//   - [MLNLPFrameworkHandle.PredictLabelsForSentenceStringInputStringError]
//   - [MLNLPFrameworkHandle.PredictTokensLabelsLocationsLengthsForStringInputStringError]
//   - [MLNLPFrameworkHandle.PredictVectorForStringInputStringError]
//   - [MLNLPFrameworkHandle.IsValid]
type MLNLPFrameworkHandle struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLNLPFrameworkHandleFromID constructs a [MLNLPFrameworkHandle] from an objc.ID.
func MLNLPFrameworkHandleFromID(id objc.ID) MLNLPFrameworkHandle {
	return MLNLPFrameworkHandle{objectivec.Object{ID: id}}
}

// Ensure MLNLPFrameworkHandle implements IMLNLPFrameworkHandle.
var _ IMLNLPFrameworkHandle = MLNLPFrameworkHandle{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLNLPFrameworkHandle] class.
//
// # Methods
//
//   - [IMLNLPFrameworkHandle.InitializeEmbeddingModelWithDataError]
//   - [IMLNLPFrameworkHandle.InitializeGazetteerModelWithDataError]
//   - [IMLNLPFrameworkHandle.InitializeSentenceClassifierModelWithDataError]
//   - [IMLNLPFrameworkHandle.InitializeWordTaggingModelWithDataError]
//   - [IMLNLPFrameworkHandle.PredictLabelForWordStringInputStringError]
//   - [IMLNLPFrameworkHandle.PredictLabelsForSentenceStringInputStringError]
//   - [IMLNLPFrameworkHandle.PredictTokensLabelsLocationsLengthsForStringInputStringError]
//   - [IMLNLPFrameworkHandle.PredictVectorForStringInputStringError]
//   - [IMLNLPFrameworkHandle.IsValid]
type IMLNLPFrameworkHandle interface {
	objectivec.IObject

	// Topic: Methods

	InitializeEmbeddingModelWithDataError(data objectivec.IObject) (unsafe.Pointer, error)
	InitializeGazetteerModelWithDataError(data objectivec.IObject) (unsafe.Pointer, error)
	InitializeSentenceClassifierModelWithDataError(data objectivec.IObject) (unsafe.Pointer, error)
	InitializeWordTaggingModelWithDataError(data objectivec.IObject) (unsafe.Pointer, error)
	PredictLabelForWordStringInputStringError(string_ unsafe.Pointer, string_2 objectivec.IObject) (objectivec.IObject, error)
	PredictLabelsForSentenceStringInputStringError(string_ unsafe.Pointer, string_2 objectivec.IObject) (objectivec.IObject, error)
	PredictTokensLabelsLocationsLengthsForStringInputStringError(string_ unsafe.Pointer, string_2 objectivec.IObject) (objectivec.IObject, error)
	PredictVectorForStringInputStringError(string_ unsafe.Pointer, string_2 objectivec.IObject) (objectivec.IObject, error)
	IsValid() bool
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLNLPFrameworkHandle) Init() MLNLPFrameworkHandle {
	rv := objc.SendIfResponds[MLNLPFrameworkHandle](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLNLPFrameworkHandle) Autorelease() MLNLPFrameworkHandle {
	rv := objc.SendIfResponds[MLNLPFrameworkHandle](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLNLPFrameworkHandle creates a new MLNLPFrameworkHandle instance.
func NewMLNLPFrameworkHandle() MLNLPFrameworkHandle {
	class := getMLNLPFrameworkHandleClass()
	rv := objc.SendIfResponds[MLNLPFrameworkHandle](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNLPFrameworkHandle) InitializeEmbeddingModelWithDataError(data objectivec.IObject) (unsafe.Pointer, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("initializeEmbeddingModelWithData:error:"), data, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNLPFrameworkHandle) InitializeGazetteerModelWithDataError(data objectivec.IObject) (unsafe.Pointer, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("initializeGazetteerModelWithData:error:"), data, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNLPFrameworkHandle) InitializeSentenceClassifierModelWithDataError(data objectivec.IObject) (unsafe.Pointer, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("initializeSentenceClassifierModelWithData:error:"), data, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNLPFrameworkHandle) InitializeWordTaggingModelWithDataError(data objectivec.IObject) (unsafe.Pointer, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("initializeWordTaggingModelWithData:error:"), data, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNLPFrameworkHandle) PredictLabelForWordStringInputStringError(string_ unsafe.Pointer, string_2 objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("predictLabelForWordString:inputString:error:"), string_, string_2, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNLPFrameworkHandle) PredictLabelsForSentenceStringInputStringError(string_ unsafe.Pointer, string_2 objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("predictLabelsForSentenceString:inputString:error:"), string_, string_2, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNLPFrameworkHandle) PredictTokensLabelsLocationsLengthsForStringInputStringError(string_ unsafe.Pointer, string_2 objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("predictTokensLabelsLocationsLengthsForString:inputString:error:"), string_, string_2, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNLPFrameworkHandle) PredictVectorForStringInputStringError(string_ unsafe.Pointer, string_2 objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("predictVectorForString:inputString:error:"), string_, string_2, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLNLPFrameworkHandleClass MLNLPFrameworkHandleClass) SharedHandle() MLNLPFrameworkHandle {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLNLPFrameworkHandleClass.class), objc.Sel("sharedHandle"))
	return MLNLPFrameworkHandleFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNLPFrameworkHandle) IsValid() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("isValid"))
	return rv
}
