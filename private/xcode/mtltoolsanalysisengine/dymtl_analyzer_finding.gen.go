// Code generated from Apple documentation for mtltoolsanalysisengine. DO NOT EDIT.

package mtltoolsanalysisengine

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYMTLAnalyzerFinding] class.
var (
	_DYMTLAnalyzerFindingClass     DYMTLAnalyzerFindingClass
	_DYMTLAnalyzerFindingClassOnce sync.Once
)

func getDYMTLAnalyzerFindingClass() DYMTLAnalyzerFindingClass {
	_DYMTLAnalyzerFindingClassOnce.Do(func() {
		_DYMTLAnalyzerFindingClass = DYMTLAnalyzerFindingClass{class: objc.GetClass("DYMTLAnalyzerFinding")}
	})
	return _DYMTLAnalyzerFindingClass
}

// GetDYMTLAnalyzerFindingClass returns the class object for DYMTLAnalyzerFinding.
func GetDYMTLAnalyzerFindingClass() DYMTLAnalyzerFindingClass {
	return getDYMTLAnalyzerFindingClass()
}

type DYMTLAnalyzerFindingClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYMTLAnalyzerFindingClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYMTLAnalyzerFindingClass) Alloc() DYMTLAnalyzerFinding {
	rv := objc.SendIfResponds[DYMTLAnalyzerFinding](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DYMTLAnalyzerFinding._getLocalizedStringFromBundleWithKeyTable]
//   - [DYMTLAnalyzerFinding.IsBufferDataCompletelyUpdated]
//   - [DYMTLAnalyzerFinding.IsDataRestoreUnnecessaryForFuncTargetArgIndexObjectTypeAnalyzerEngine]
//   - [DYMTLAnalyzerFinding.IsEncoderStatistics]
//   - [DYMTLAnalyzerFinding.IsFrameStatistics]
//   - [DYMTLAnalyzerFinding.IsInefficientStateUpdate]
//   - [DYMTLAnalyzerFinding.IsRedundantCall]
//   - [DYMTLAnalyzerFinding.IsRedundantCallOrQuery]
//   - [DYMTLAnalyzerFinding.IsTextureImageCompletelyUpdated]
//   - [DYMTLAnalyzerFinding.LocalizedKind]
//   - [DYMTLAnalyzerFinding.Synopsis]
//   - [DYMTLAnalyzerFinding.InitWithPlatform]
//   - [DYMTLAnalyzerFinding.InitWithPlatformUnsorted]
type DYMTLAnalyzerFinding struct {
	objectivec.Object
}

// DYMTLAnalyzerFindingFromID constructs a [DYMTLAnalyzerFinding] from an objc.ID.
func DYMTLAnalyzerFindingFromID(id objc.ID) DYMTLAnalyzerFinding {
	return DYMTLAnalyzerFinding{objectivec.Object{ID: id}}
}

// NOTE: DYMTLAnalyzerFinding embeds objectivec.Object because the parent type is
// unavailable, but IDYMTLAnalyzerFinding embeds IDYAnalyzerFinding, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [DYMTLAnalyzerFinding] class.
//
// # Methods
//
//   - [IDYMTLAnalyzerFinding._getLocalizedStringFromBundleWithKeyTable]
//   - [IDYMTLAnalyzerFinding.IsBufferDataCompletelyUpdated]
//   - [IDYMTLAnalyzerFinding.IsDataRestoreUnnecessaryForFuncTargetArgIndexObjectTypeAnalyzerEngine]
//   - [IDYMTLAnalyzerFinding.IsEncoderStatistics]
//   - [IDYMTLAnalyzerFinding.IsFrameStatistics]
//   - [IDYMTLAnalyzerFinding.IsInefficientStateUpdate]
//   - [IDYMTLAnalyzerFinding.IsRedundantCall]
//   - [IDYMTLAnalyzerFinding.IsRedundantCallOrQuery]
//   - [IDYMTLAnalyzerFinding.IsTextureImageCompletelyUpdated]
//   - [IDYMTLAnalyzerFinding.LocalizedKind]
//   - [IDYMTLAnalyzerFinding.Synopsis]
//   - [IDYMTLAnalyzerFinding.InitWithPlatform]
//   - [IDYMTLAnalyzerFinding.InitWithPlatformUnsorted]
type IDYMTLAnalyzerFinding interface {
	IDYAnalyzerFinding

	// Topic: Methods

	_getLocalizedStringFromBundleWithKeyTable(bundle objectivec.IObject, key objectivec.IObject, table objectivec.IObject) objectivec.IObject
	IsBufferDataCompletelyUpdated() bool
	IsDataRestoreUnnecessaryForFuncTargetArgIndexObjectTypeAnalyzerEngine(func_ *Function, index int32, type_ uint32, engine objectivec.IObject) bool
	IsEncoderStatistics() bool
	IsFrameStatistics() bool
	IsInefficientStateUpdate() bool
	IsRedundantCall() bool
	IsRedundantCallOrQuery() bool
	IsTextureImageCompletelyUpdated() bool
	LocalizedKind() objectivec.IObject
	Synopsis() objectivec.IObject
	InitWithPlatform(platform int32) DYMTLAnalyzerFinding
	InitWithPlatformUnsorted(platform int32, unsorted bool) DYMTLAnalyzerFinding
}

// Init initializes the instance.
func (d DYMTLAnalyzerFinding) Init() DYMTLAnalyzerFinding {
	rv := objc.SendIfResponds[DYMTLAnalyzerFinding](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYMTLAnalyzerFinding) Autorelease() DYMTLAnalyzerFinding {
	rv := objc.SendIfResponds[DYMTLAnalyzerFinding](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYMTLAnalyzerFinding creates a new DYMTLAnalyzerFinding instance.
func NewDYMTLAnalyzerFinding() DYMTLAnalyzerFinding {
	class := getDYMTLAnalyzerFindingClass()
	rv := objc.SendIfResponds[DYMTLAnalyzerFinding](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDYMTLAnalyzerFindingWithPlatform(platform int32) DYMTLAnalyzerFinding {
	instance := getDYMTLAnalyzerFindingClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlatform:"), platform)
	return DYMTLAnalyzerFindingFromID(rv)
}

func NewDYMTLAnalyzerFindingWithPlatformUnsorted(platform int32, unsorted bool) DYMTLAnalyzerFinding {
	instance := getDYMTLAnalyzerFindingClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlatform:unsorted:"), platform, unsorted)
	return DYMTLAnalyzerFindingFromID(rv)
}

func (d DYMTLAnalyzerFinding) _getLocalizedStringFromBundleWithKeyTable(bundle objectivec.IObject, key objectivec.IObject, table objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_getLocalizedStringFromBundle:withKey:table:"), bundle, key, table)
	return objectivec.Object{ID: rv}
}

// GetLocalizedStringFromBundleWithKeyTable is an exported wrapper for the private method _getLocalizedStringFromBundleWithKeyTable.
func (d DYMTLAnalyzerFinding) GetLocalizedStringFromBundleWithKeyTable(bundle objectivec.IObject, key objectivec.IObject, table objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_getLocalizedStringFromBundle:withKey:table:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_getLocalizedStringFromBundle:withKey:table:"}
		return nil, err
	}
	return d._getLocalizedStringFromBundleWithKeyTable(bundle, key, table), nil
}

// CanGetLocalizedStringFromBundleWithKeyTable reports whether the receiver responds to the private selector _getLocalizedStringFromBundle:withKey:table:.
func (d DYMTLAnalyzerFinding) CanGetLocalizedStringFromBundleWithKeyTable() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_getLocalizedStringFromBundle:withKey:table:"))
}
func (d DYMTLAnalyzerFinding) IsBufferDataCompletelyUpdated() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isBufferDataCompletelyUpdated"))
	return rv
}
func (d DYMTLAnalyzerFinding) IsDataRestoreUnnecessaryForFuncTargetArgIndexObjectTypeAnalyzerEngine(func_ *Function, index int32, type_ uint32, engine objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isDataRestoreUnnecessaryForFunc:targetArgIndex:objectType:analyzerEngine:"), unsafe.Pointer(func_), index, type_, engine)
	return rv
}
func (d DYMTLAnalyzerFinding) IsEncoderStatistics() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isEncoderStatistics"))
	return rv
}
func (d DYMTLAnalyzerFinding) IsFrameStatistics() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isFrameStatistics"))
	return rv
}
func (d DYMTLAnalyzerFinding) IsInefficientStateUpdate() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isInefficientStateUpdate"))
	return rv
}
func (d DYMTLAnalyzerFinding) IsRedundantCall() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isRedundantCall"))
	return rv
}
func (d DYMTLAnalyzerFinding) IsRedundantCallOrQuery() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isRedundantCallOrQuery"))
	return rv
}
func (d DYMTLAnalyzerFinding) IsTextureImageCompletelyUpdated() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isTextureImageCompletelyUpdated"))
	return rv
}
func (d DYMTLAnalyzerFinding) LocalizedKind() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("localizedKind"))
	return objectivec.Object{ID: rv}
}
func (d DYMTLAnalyzerFinding) Synopsis() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("synopsis"))
	return objectivec.Object{ID: rv}
}
func (d DYMTLAnalyzerFinding) InitWithPlatform(platform int32) DYMTLAnalyzerFinding {
	rv := objc.SendIfResponds[DYMTLAnalyzerFinding](d.ID, objc.Sel("initWithPlatform:"), platform)
	return rv
}
func (d DYMTLAnalyzerFinding) InitWithPlatformUnsorted(platform int32, unsorted bool) DYMTLAnalyzerFinding {
	rv := objc.SendIfResponds[DYMTLAnalyzerFinding](d.ID, objc.Sel("initWithPlatform:unsorted:"), platform, unsorted)
	return rv
}
