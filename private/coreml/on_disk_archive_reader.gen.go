// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [OnDiskArchiveReader] class.
var (
	_OnDiskArchiveReaderClass     OnDiskArchiveReaderClass
	_OnDiskArchiveReaderClassOnce sync.Once
)

func getOnDiskArchiveReaderClass() OnDiskArchiveReaderClass {
	_OnDiskArchiveReaderClassOnce.Do(func() {
		_OnDiskArchiveReaderClass = OnDiskArchiveReaderClass{class: objc.GetClass("_OnDiskArchiveReader")}
	})
	return _OnDiskArchiveReaderClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetOnDiskArchiveReaderClass returns the class object for _OnDiskArchiveReader.
func GetOnDiskArchiveReaderClass() OnDiskArchiveReaderClass {
	return getOnDiskArchiveReaderClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type OnDiskArchiveReaderClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (oc OnDiskArchiveReaderClass) Class() objc.Class {
	return oc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (oc OnDiskArchiveReaderClass) Alloc() OnDiskArchiveReader {
	rv := objc.SendIfResponds[OnDiskArchiveReader](objc.ID(oc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [OnDiskArchiveReader.CopyLayerShapesToContainer]
//   - [OnDiskArchiveReader.LayerInfos]
//   - [OnDiskArchiveReader.LoadUpdatableParams]
//   - [OnDiskArchiveReader.ModelPath]
//   - [OnDiskArchiveReader.NetJson]
//   - [OnDiskArchiveReader.ShapeJson]
//   - [OnDiskArchiveReader.TransformParams]
//   - [OnDiskArchiveReader.InitWithNetJsonShapeJsonModelPath]
//   - [OnDiskArchiveReader.DebugDescription]
//   - [OnDiskArchiveReader.Description]
//   - [OnDiskArchiveReader.Hash]
//   - [OnDiskArchiveReader.Superclass]
type OnDiskArchiveReader struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// OnDiskArchiveReaderFromID constructs a [OnDiskArchiveReader] from an objc.ID.
func OnDiskArchiveReaderFromID(id objc.ID) OnDiskArchiveReader {
	return OnDiskArchiveReader{objectivec.Object{ID: id}}
}

// Ensure OnDiskArchiveReader implements IOnDiskArchiveReader.
var _ IOnDiskArchiveReader = OnDiskArchiveReader{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [OnDiskArchiveReader] class.
//
// # Methods
//
//   - [IOnDiskArchiveReader.CopyLayerShapesToContainer]
//   - [IOnDiskArchiveReader.LayerInfos]
//   - [IOnDiskArchiveReader.LoadUpdatableParams]
//   - [IOnDiskArchiveReader.ModelPath]
//   - [IOnDiskArchiveReader.NetJson]
//   - [IOnDiskArchiveReader.ShapeJson]
//   - [IOnDiskArchiveReader.TransformParams]
//   - [IOnDiskArchiveReader.InitWithNetJsonShapeJsonModelPath]
//   - [IOnDiskArchiveReader.DebugDescription]
//   - [IOnDiskArchiveReader.Description]
//   - [IOnDiskArchiveReader.Hash]
//   - [IOnDiskArchiveReader.Superclass]
type IOnDiskArchiveReader interface {
	objectivec.IObject

	// Topic: Methods

	CopyLayerShapesToContainer(container objectivec.IObject)
	LayerInfos() foundation.INSArray
	LoadUpdatableParams(params *objc.ID) objectivec.IObject
	ModelPath() string
	NetJson() foundation.INSDictionary
	ShapeJson() foundation.INSDictionary
	TransformParams() objectivec.IObject
	InitWithNetJsonShapeJsonModelPath(json objectivec.IObject, json2 objectivec.IObject, path objectivec.IObject) OnDiskArchiveReader
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (o OnDiskArchiveReader) Init() OnDiskArchiveReader {
	rv := objc.SendIfResponds[OnDiskArchiveReader](o.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (o OnDiskArchiveReader) Autorelease() OnDiskArchiveReader {
	rv := objc.SendIfResponds[OnDiskArchiveReader](o.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewOnDiskArchiveReader creates a new OnDiskArchiveReader instance.
func NewOnDiskArchiveReader() OnDiskArchiveReader {
	class := getOnDiskArchiveReaderClass()
	rv := objc.SendIfResponds[OnDiskArchiveReader](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewOnDiskArchiveReaderWithNetJsonShapeJsonModelPath(json objectivec.IObject, json2 objectivec.IObject, path objectivec.IObject) OnDiskArchiveReader {
	instance := getOnDiskArchiveReaderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithNetJson:shapeJson:modelPath:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return OnDiskArchiveReader{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNetJson:shapeJson:modelPath:"), json, json2, path)
	return OnDiskArchiveReaderFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o OnDiskArchiveReader) CopyLayerShapesToContainer(container objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("copyLayerShapesToContainer:"), container)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o OnDiskArchiveReader) LoadUpdatableParams(params *objc.ID) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("loadUpdatableParams:"), unsafe.Pointer(params))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o OnDiskArchiveReader) TransformParams() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("transformParams"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o OnDiskArchiveReader) InitWithNetJsonShapeJsonModelPath(json objectivec.IObject, json2 objectivec.IObject, path objectivec.IObject) OnDiskArchiveReader {
	rv := objc.SendIfResponds[OnDiskArchiveReader](o.ID, objc.Sel("initWithNetJson:shapeJson:modelPath:"), json, json2, path)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_OnDiskArchiveReaderClass OnDiskArchiveReaderClass) ModelName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_OnDiskArchiveReaderClass.class), objc.Sel("modelName"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_OnDiskArchiveReaderClass OnDiskArchiveReaderClass) ModelNetFileName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_OnDiskArchiveReaderClass.class), objc.Sel("modelNetFileName"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_OnDiskArchiveReaderClass OnDiskArchiveReaderClass) ModelShapeFileName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_OnDiskArchiveReaderClass.class), objc.Sel("modelShapeFileName"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_OnDiskArchiveReaderClass OnDiskArchiveReaderClass) ParseCompiledNetworkBlobWithNameArchiveError(name objectivec.IObject, archive unsafe.Pointer) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_OnDiskArchiveReaderClass.class), objc.Sel("parseCompiledNetworkBlobWithName:archive:error:"), name, archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_OnDiskArchiveReaderClass OnDiskArchiveReaderClass) ReaderFromArchiverError(archiver unsafe.Pointer) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_OnDiskArchiveReaderClass.class), objc.Sel("readerFromArchiver:error:"), archiver, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (o OnDiskArchiveReader) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (o OnDiskArchiveReader) Description() string {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (o OnDiskArchiveReader) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (o OnDiskArchiveReader) LayerInfos() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("layerInfos"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (o OnDiskArchiveReader) ModelPath() string {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("modelPath"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (o OnDiskArchiveReader) NetJson() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("netJson"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (o OnDiskArchiveReader) ShapeJson() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("shapeJson"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (o OnDiskArchiveReader) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](o.ID, objc.Sel("superclass"))
	return rv
}
