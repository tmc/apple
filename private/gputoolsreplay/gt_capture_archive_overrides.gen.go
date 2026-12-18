// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTCaptureArchiveOverrides] class.
var (
	_GTCaptureArchiveOverridesClass     GTCaptureArchiveOverridesClass
	_GTCaptureArchiveOverridesClassOnce sync.Once
)

func getGTCaptureArchiveOverridesClass() GTCaptureArchiveOverridesClass {
	_GTCaptureArchiveOverridesClassOnce.Do(func() {
		_GTCaptureArchiveOverridesClass = GTCaptureArchiveOverridesClass{class: objc.GetClass("GTCaptureArchiveOverrides")}
	})
	return _GTCaptureArchiveOverridesClass
}

// GetGTCaptureArchiveOverridesClass returns the class object for GTCaptureArchiveOverrides.
func GetGTCaptureArchiveOverridesClass() GTCaptureArchiveOverridesClass {
	return getGTCaptureArchiveOverridesClass()
}

type GTCaptureArchiveOverridesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTCaptureArchiveOverridesClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTCaptureArchiveOverridesClass) Alloc() GTCaptureArchiveOverrides {
	rv := objc.SendIfResponds[GTCaptureArchiveOverrides](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTCaptureArchiveOverrides.EncodeWithCoder]
//   - [GTCaptureArchiveOverrides.FilenameOverrides]
//   - [GTCaptureArchiveOverrides.SetFilenameOverrides]
//   - [GTCaptureArchiveOverrides.HeapAccelerationStructures]
//   - [GTCaptureArchiveOverrides.SetHeapAccelerationStructures]
//   - [GTCaptureArchiveOverrides.HeapExtractedTextures]
//   - [GTCaptureArchiveOverrides.SetHeapExtractedTextures]
//   - [GTCaptureArchiveOverrides.HeapTextureRestoreOverrides]
//   - [GTCaptureArchiveOverrides.SetHeapTextureRestoreOverrides]
//   - [GTCaptureArchiveOverrides.IsEmpty]
//   - [GTCaptureArchiveOverrides.JsonDictionary]
//   - [GTCaptureArchiveOverrides.ReverseAliasMap]
//   - [GTCaptureArchiveOverrides.SetReverseAliasMap]
//   - [GTCaptureArchiveOverrides.InitWithCoder]
type GTCaptureArchiveOverrides struct {
	objectivec.Object
}

// GTCaptureArchiveOverridesFromID constructs a [GTCaptureArchiveOverrides] from an objc.ID.
func GTCaptureArchiveOverridesFromID(id objc.ID) GTCaptureArchiveOverrides {
	return GTCaptureArchiveOverrides{objectivec.Object{ID: id}}
}

// Ensure GTCaptureArchiveOverrides implements IGTCaptureArchiveOverrides.
var _ IGTCaptureArchiveOverrides = GTCaptureArchiveOverrides{}

// An interface definition for the [GTCaptureArchiveOverrides] class.
//
// # Methods
//
//   - [IGTCaptureArchiveOverrides.EncodeWithCoder]
//   - [IGTCaptureArchiveOverrides.FilenameOverrides]
//   - [IGTCaptureArchiveOverrides.SetFilenameOverrides]
//   - [IGTCaptureArchiveOverrides.HeapAccelerationStructures]
//   - [IGTCaptureArchiveOverrides.SetHeapAccelerationStructures]
//   - [IGTCaptureArchiveOverrides.HeapExtractedTextures]
//   - [IGTCaptureArchiveOverrides.SetHeapExtractedTextures]
//   - [IGTCaptureArchiveOverrides.HeapTextureRestoreOverrides]
//   - [IGTCaptureArchiveOverrides.SetHeapTextureRestoreOverrides]
//   - [IGTCaptureArchiveOverrides.IsEmpty]
//   - [IGTCaptureArchiveOverrides.JsonDictionary]
//   - [IGTCaptureArchiveOverrides.ReverseAliasMap]
//   - [IGTCaptureArchiveOverrides.SetReverseAliasMap]
//   - [IGTCaptureArchiveOverrides.InitWithCoder]
type IGTCaptureArchiveOverrides interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	FilenameOverrides() foundation.INSDictionary
	SetFilenameOverrides(value foundation.INSDictionary)
	HeapAccelerationStructures() foundation.INSDictionary
	SetHeapAccelerationStructures(value foundation.INSDictionary)
	HeapExtractedTextures() foundation.INSArray
	SetHeapExtractedTextures(value foundation.INSArray)
	HeapTextureRestoreOverrides() foundation.INSDictionary
	SetHeapTextureRestoreOverrides(value foundation.INSDictionary)
	IsEmpty() bool
	JsonDictionary() objectivec.IObject
	ReverseAliasMap() foundation.INSDictionary
	SetReverseAliasMap(value foundation.INSDictionary)
	InitWithCoder(coder foundation.INSCoder) GTCaptureArchiveOverrides
}

// Init initializes the instance.
func (g GTCaptureArchiveOverrides) Init() GTCaptureArchiveOverrides {
	rv := objc.SendIfResponds[GTCaptureArchiveOverrides](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTCaptureArchiveOverrides) Autorelease() GTCaptureArchiveOverrides {
	rv := objc.SendIfResponds[GTCaptureArchiveOverrides](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTCaptureArchiveOverrides creates a new GTCaptureArchiveOverrides instance.
func NewGTCaptureArchiveOverrides() GTCaptureArchiveOverrides {
	class := getGTCaptureArchiveOverridesClass()
	rv := objc.SendIfResponds[GTCaptureArchiveOverrides](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTCaptureArchiveOverridesWithCoder(coder objectivec.IObject) GTCaptureArchiveOverrides {
	instance := getGTCaptureArchiveOverridesClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCaptureArchiveOverrides{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTCaptureArchiveOverridesFromID(rv)
}

func (g GTCaptureArchiveOverrides) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTCaptureArchiveOverrides) JsonDictionary() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("jsonDictionary"))
	return objectivec.Object{ID: rv}
}
func (g GTCaptureArchiveOverrides) InitWithCoder(coder foundation.INSCoder) GTCaptureArchiveOverrides {
	rv := objc.SendIfResponds[GTCaptureArchiveOverrides](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTCaptureArchiveOverridesClass GTCaptureArchiveOverridesClass) AllowedClasses() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTCaptureArchiveOverridesClass.class), objc.Sel("allowedClasses"))
	return objectivec.Object{ID: rv}
}
func (_GTCaptureArchiveOverridesClass GTCaptureArchiveOverridesClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTCaptureArchiveOverridesClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTCaptureArchiveOverrides) FilenameOverrides() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("filenameOverrides"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (g GTCaptureArchiveOverrides) SetFilenameOverrides(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFilenameOverrides:"), value)
}
func (g GTCaptureArchiveOverrides) HeapAccelerationStructures() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("heapAccelerationStructures"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (g GTCaptureArchiveOverrides) SetHeapAccelerationStructures(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setHeapAccelerationStructures:"), value)
}
func (g GTCaptureArchiveOverrides) HeapExtractedTextures() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("heapExtractedTextures"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTCaptureArchiveOverrides) SetHeapExtractedTextures(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setHeapExtractedTextures:"), value)
}
func (g GTCaptureArchiveOverrides) HeapTextureRestoreOverrides() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("heapTextureRestoreOverrides"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (g GTCaptureArchiveOverrides) SetHeapTextureRestoreOverrides(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setHeapTextureRestoreOverrides:"), value)
}
func (g GTCaptureArchiveOverrides) IsEmpty() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("isEmpty"))
	return rv
}
func (g GTCaptureArchiveOverrides) ReverseAliasMap() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("reverseAliasMap"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (g GTCaptureArchiveOverrides) SetReverseAliasMap(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setReverseAliasMap:"), value)
}
