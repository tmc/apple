// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [InMemoryArchiveReader] class.
var (
	_InMemoryArchiveReaderClass     InMemoryArchiveReaderClass
	_InMemoryArchiveReaderClassOnce sync.Once
)

func getInMemoryArchiveReaderClass() InMemoryArchiveReaderClass {
	_InMemoryArchiveReaderClassOnce.Do(func() {
		_InMemoryArchiveReaderClass = InMemoryArchiveReaderClass{class: objc.GetClass("_InMemoryArchiveReader")}
	})
	return _InMemoryArchiveReaderClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetInMemoryArchiveReaderClass returns the class object for _InMemoryArchiveReader.
func GetInMemoryArchiveReaderClass() InMemoryArchiveReaderClass {
	return getInMemoryArchiveReaderClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type InMemoryArchiveReaderClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ic InMemoryArchiveReaderClass) Class() objc.Class {
	return ic.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (ic InMemoryArchiveReaderClass) Alloc() InMemoryArchiveReader {
	rv := objc.SendIfResponds[InMemoryArchiveReader](objc.ID(ic.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [InMemoryArchiveReader.CopyLayerShapesToContainer]
//   - [InMemoryArchiveReader.LayerInfos]
//   - [InMemoryArchiveReader.LoadUpdatableParams]
//   - [InMemoryArchiveReader.ModelPath]
//   - [InMemoryArchiveReader.TransformParams]
//   - [InMemoryArchiveReader.DebugDescription]
//   - [InMemoryArchiveReader.Description]
//   - [InMemoryArchiveReader.Hash]
//   - [InMemoryArchiveReader.Superclass]
type InMemoryArchiveReader struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// InMemoryArchiveReaderFromID constructs a [InMemoryArchiveReader] from an objc.ID.
func InMemoryArchiveReaderFromID(id objc.ID) InMemoryArchiveReader {
	return InMemoryArchiveReader{objectivec.Object{ID: id}}
}

// Ensure InMemoryArchiveReader implements IInMemoryArchiveReader.
var _ IInMemoryArchiveReader = InMemoryArchiveReader{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [InMemoryArchiveReader] class.
//
// # Methods
//
//   - [IInMemoryArchiveReader.CopyLayerShapesToContainer]
//   - [IInMemoryArchiveReader.LayerInfos]
//   - [IInMemoryArchiveReader.LoadUpdatableParams]
//   - [IInMemoryArchiveReader.ModelPath]
//   - [IInMemoryArchiveReader.TransformParams]
//   - [IInMemoryArchiveReader.DebugDescription]
//   - [IInMemoryArchiveReader.Description]
//   - [IInMemoryArchiveReader.Hash]
//   - [IInMemoryArchiveReader.Superclass]
type IInMemoryArchiveReader interface {
	objectivec.IObject

	// Topic: Methods

	CopyLayerShapesToContainer(container objectivec.IObject)
	LayerInfos() foundation.INSArray
	LoadUpdatableParams(params *objc.ID) objectivec.IObject
	ModelPath() string
	TransformParams() objectivec.IObject
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (i InMemoryArchiveReader) Init() InMemoryArchiveReader {
	rv := objc.SendIfResponds[InMemoryArchiveReader](i.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (i InMemoryArchiveReader) Autorelease() InMemoryArchiveReader {
	rv := objc.SendIfResponds[InMemoryArchiveReader](i.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewInMemoryArchiveReader creates a new InMemoryArchiveReader instance.
func NewInMemoryArchiveReader() InMemoryArchiveReader {
	class := getInMemoryArchiveReaderClass()
	rv := objc.SendIfResponds[InMemoryArchiveReader](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (i InMemoryArchiveReader) CopyLayerShapesToContainer(container objectivec.IObject) {
	objc.SendIfResponds[struct{}](i.ID, objc.Sel("copyLayerShapesToContainer:"), container)
}

// SPI: undocumented; may change or disappear between OS releases.
func (i InMemoryArchiveReader) LoadUpdatableParams(params *objc.ID) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](i.ID, objc.Sel("loadUpdatableParams:"), unsafe.Pointer(params))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (i InMemoryArchiveReader) TransformParams() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](i.ID, objc.Sel("transformParams"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_InMemoryArchiveReaderClass InMemoryArchiveReaderClass) ModelName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_InMemoryArchiveReaderClass.class), objc.Sel("modelName"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_InMemoryArchiveReaderClass InMemoryArchiveReaderClass) ReaderFromArchiverError(archiver unsafe.Pointer) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_InMemoryArchiveReaderClass.class), objc.Sel("readerFromArchiver:error:"), archiver, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (i InMemoryArchiveReader) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](i.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (i InMemoryArchiveReader) Description() string {
	rv := objc.SendIfResponds[objc.ID](i.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (i InMemoryArchiveReader) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](i.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (i InMemoryArchiveReader) LayerInfos() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](i.ID, objc.Sel("layerInfos"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (i InMemoryArchiveReader) ModelPath() string {
	rv := objc.SendIfResponds[objc.ID](i.ID, objc.Sel("modelPath"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (i InMemoryArchiveReader) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](i.ID, objc.Sel("superclass"))
	return rv
}
