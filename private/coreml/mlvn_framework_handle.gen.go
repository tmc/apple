// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/corevideo"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLVNFrameworkHandle] class.
var (
	_MLVNFrameworkHandleClass     MLVNFrameworkHandleClass
	_MLVNFrameworkHandleClassOnce sync.Once
)

func getMLVNFrameworkHandleClass() MLVNFrameworkHandleClass {
	_MLVNFrameworkHandleClassOnce.Do(func() {
		_MLVNFrameworkHandleClass = MLVNFrameworkHandleClass{class: objc.GetClass("_MLVNFrameworkHandle")}
	})
	return _MLVNFrameworkHandleClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLVNFrameworkHandleClass returns the class object for _MLVNFrameworkHandle.
func GetMLVNFrameworkHandleClass() MLVNFrameworkHandleClass {
	return getMLVNFrameworkHandleClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLVNFrameworkHandleClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLVNFrameworkHandleClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLVNFrameworkHandleClass) Alloc() MLVNFrameworkHandle {
	rv := objc.SendIfResponds[MLVNFrameworkHandle](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLVNFrameworkHandle.VNImageBufferClass]
//   - [MLVNFrameworkHandle.CreatePixelBufferFromCGImageConstraintCropRectCropAndScaleOptionOptionsError]
//   - [MLVNFrameworkHandle.CreatePixelBufferFromImageAtURLConstraintCropRectCropAndScaleOptionOptionsError]
//   - [MLVNFrameworkHandle.CreatePixelBufferFromVNImageBufferConstraintCropRectCropAndScaleOptionOptionsError]
//   - [MLVNFrameworkHandle.DetectionPrintShapes]
//   - [MLVNFrameworkHandle.DetectionPrintSupportedRevisions]
//   - [MLVNFrameworkHandle.DetectionPrintsFromPixelBuffersVersionAugmentationOptionsUseCPUOnlyError]
//   - [MLVNFrameworkHandle.ElementCountForScenePrintRequestRevision]
//   - [MLVNFrameworkHandle.LengthInBytesForScenePrintRequestRevision]
//   - [MLVNFrameworkHandle.ScenePrintsFromPixelBuffersVersionAugmentationOptionsUseCPUOnlyError]
//   - [MLVNFrameworkHandle.IsValid]
type MLVNFrameworkHandle struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLVNFrameworkHandleFromID constructs a [MLVNFrameworkHandle] from an objc.ID.
func MLVNFrameworkHandleFromID(id objc.ID) MLVNFrameworkHandle {
	return MLVNFrameworkHandle{objectivec.Object{ID: id}}
}

// Ensure MLVNFrameworkHandle implements IMLVNFrameworkHandle.
var _ IMLVNFrameworkHandle = MLVNFrameworkHandle{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLVNFrameworkHandle] class.
//
// # Methods
//
//   - [IMLVNFrameworkHandle.VNImageBufferClass]
//   - [IMLVNFrameworkHandle.CreatePixelBufferFromCGImageConstraintCropRectCropAndScaleOptionOptionsError]
//   - [IMLVNFrameworkHandle.CreatePixelBufferFromImageAtURLConstraintCropRectCropAndScaleOptionOptionsError]
//   - [IMLVNFrameworkHandle.CreatePixelBufferFromVNImageBufferConstraintCropRectCropAndScaleOptionOptionsError]
//   - [IMLVNFrameworkHandle.DetectionPrintShapes]
//   - [IMLVNFrameworkHandle.DetectionPrintSupportedRevisions]
//   - [IMLVNFrameworkHandle.DetectionPrintsFromPixelBuffersVersionAugmentationOptionsUseCPUOnlyError]
//   - [IMLVNFrameworkHandle.ElementCountForScenePrintRequestRevision]
//   - [IMLVNFrameworkHandle.LengthInBytesForScenePrintRequestRevision]
//   - [IMLVNFrameworkHandle.ScenePrintsFromPixelBuffersVersionAugmentationOptionsUseCPUOnlyError]
//   - [IMLVNFrameworkHandle.IsValid]
type IMLVNFrameworkHandle interface {
	objectivec.IObject

	// Topic: Methods

	VNImageBufferClass() objc.Class
	CreatePixelBufferFromCGImageConstraintCropRectCropAndScaleOptionOptionsError(cGImage coregraphics.CGImageRef, constraint objectivec.IObject, rect corefoundation.CGRect, option uint64, options objectivec.IObject) (corevideo.CVImageBufferRef, error)
	CreatePixelBufferFromImageAtURLConstraintCropRectCropAndScaleOptionOptionsError(url foundation.NSURL, constraint objectivec.IObject, rect corefoundation.CGRect, option uint64, options objectivec.IObject) (corevideo.CVImageBufferRef, error)
	CreatePixelBufferFromVNImageBufferConstraintCropRectCropAndScaleOptionOptionsError(buffer objectivec.IObject, constraint objectivec.IObject, rect corefoundation.CGRect, option uint64, options objectivec.IObject) (corevideo.CVImageBufferRef, error)
	DetectionPrintShapes(shapes uint64) objectivec.IObject
	DetectionPrintSupportedRevisions() objectivec.IObject
	DetectionPrintsFromPixelBuffersVersionAugmentationOptionsUseCPUOnlyError(buffers corevideo.CVImageBufferRef, version uint64, options objectivec.IObject, cPUOnly bool) (objectivec.IObject, error)
	ElementCountForScenePrintRequestRevision(revision uint64) uint64
	LengthInBytesForScenePrintRequestRevision(revision uint64) uint64
	ScenePrintsFromPixelBuffersVersionAugmentationOptionsUseCPUOnlyError(buffers corevideo.CVImageBufferRef, version uint64, options objectivec.IObject, cPUOnly bool) (objectivec.IObject, error)
	IsValid() bool
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLVNFrameworkHandle) Init() MLVNFrameworkHandle {
	rv := objc.SendIfResponds[MLVNFrameworkHandle](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLVNFrameworkHandle) Autorelease() MLVNFrameworkHandle {
	rv := objc.SendIfResponds[MLVNFrameworkHandle](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLVNFrameworkHandle creates a new MLVNFrameworkHandle instance.
func NewMLVNFrameworkHandle() MLVNFrameworkHandle {
	class := getMLVNFrameworkHandleClass()
	rv := objc.SendIfResponds[MLVNFrameworkHandle](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLVNFrameworkHandle) CreatePixelBufferFromCGImageConstraintCropRectCropAndScaleOptionOptionsError(cGImage coregraphics.CGImageRef, constraint objectivec.IObject, rect corefoundation.CGRect, option uint64, options objectivec.IObject) (corevideo.CVImageBufferRef, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[corevideo.CVImageBufferRef](m.ID, objc.Sel("createPixelBufferFromCGImage:constraint:cropRect:cropAndScaleOption:options:error:"), cGImage, constraint, rect, option, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return *new(corevideo.CVImageBufferRef), foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLVNFrameworkHandle) CreatePixelBufferFromImageAtURLConstraintCropRectCropAndScaleOptionOptionsError(url foundation.NSURL, constraint objectivec.IObject, rect corefoundation.CGRect, option uint64, options objectivec.IObject) (corevideo.CVImageBufferRef, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[corevideo.CVImageBufferRef](m.ID, objc.Sel("createPixelBufferFromImageAtURL:constraint:cropRect:cropAndScaleOption:options:error:"), url, constraint, rect, option, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return *new(corevideo.CVImageBufferRef), foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLVNFrameworkHandle) CreatePixelBufferFromVNImageBufferConstraintCropRectCropAndScaleOptionOptionsError(buffer objectivec.IObject, constraint objectivec.IObject, rect corefoundation.CGRect, option uint64, options objectivec.IObject) (corevideo.CVImageBufferRef, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[corevideo.CVImageBufferRef](m.ID, objc.Sel("createPixelBufferFromVNImageBuffer:constraint:cropRect:cropAndScaleOption:options:error:"), buffer, constraint, rect, option, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return *new(corevideo.CVImageBufferRef), foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLVNFrameworkHandle) DetectionPrintShapes(shapes uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("detectionPrintShapes:"), shapes)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLVNFrameworkHandle) DetectionPrintSupportedRevisions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("detectionPrintSupportedRevisions"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLVNFrameworkHandle) DetectionPrintsFromPixelBuffersVersionAugmentationOptionsUseCPUOnlyError(buffers corevideo.CVImageBufferRef, version uint64, options objectivec.IObject, cPUOnly bool) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("detectionPrintsFromPixelBuffers:version:augmentationOptions:useCPUOnly:error:"), buffers, version, options, cPUOnly, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLVNFrameworkHandle) ElementCountForScenePrintRequestRevision(revision uint64) uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("elementCountForScenePrintRequestRevision:"), revision)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLVNFrameworkHandle) LengthInBytesForScenePrintRequestRevision(revision uint64) uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("lengthInBytesForScenePrintRequestRevision:"), revision)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLVNFrameworkHandle) ScenePrintsFromPixelBuffersVersionAugmentationOptionsUseCPUOnlyError(buffers corevideo.CVImageBufferRef, version uint64, options objectivec.IObject, cPUOnly bool) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("scenePrintsFromPixelBuffers:version:augmentationOptions:useCPUOnly:error:"), buffers, version, options, cPUOnly, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLVNFrameworkHandleClass MLVNFrameworkHandleClass) AddOrientationToOptions(orientation uint32, options objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLVNFrameworkHandleClass.class), objc.Sel("addOrientation:toOptions:"), orientation, options)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLVNFrameworkHandleClass MLVNFrameworkHandleClass) SharedHandle() MLVNFrameworkHandle {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLVNFrameworkHandleClass.class), objc.Sel("sharedHandle"))
	return MLVNFrameworkHandleFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLVNFrameworkHandle) VNImageBufferClass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("VNImageBufferClass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLVNFrameworkHandle) IsValid() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("isValid"))
	return rv
}
