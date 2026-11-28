// Code generated from Apple documentation for mtltoolsanalysisengine. DO NOT EDIT.

package mtltoolsanalysisengine

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYMTLAnalyzerHeuristic] class.
var (
	_DYMTLAnalyzerHeuristicClass     DYMTLAnalyzerHeuristicClass
	_DYMTLAnalyzerHeuristicClassOnce sync.Once
)

func getDYMTLAnalyzerHeuristicClass() DYMTLAnalyzerHeuristicClass {
	_DYMTLAnalyzerHeuristicClassOnce.Do(func() {
		_DYMTLAnalyzerHeuristicClass = DYMTLAnalyzerHeuristicClass{class: objc.GetClass("DYMTLAnalyzerHeuristic")}
	})
	return _DYMTLAnalyzerHeuristicClass
}

// GetDYMTLAnalyzerHeuristicClass returns the class object for DYMTLAnalyzerHeuristic.
func GetDYMTLAnalyzerHeuristicClass() DYMTLAnalyzerHeuristicClass {
	return getDYMTLAnalyzerHeuristicClass()
}

type DYMTLAnalyzerHeuristicClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYMTLAnalyzerHeuristicClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYMTLAnalyzerHeuristicClass) Alloc() DYMTLAnalyzerHeuristic {
	rv := objc.SendIfResponds[DYMTLAnalyzerHeuristic](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DYMTLAnalyzerHeuristic._setGenerationEnvironmentForFinding]
//   - [DYMTLAnalyzerHeuristic.AddFunctionIndexOfMipFilterChangeTextureID]
//   - [DYMTLAnalyzerHeuristic.AddFunctionIndicesForTextureCreationAndMipLevelUpdateTextureID]
//   - [DYMTLAnalyzerHeuristic.AppendObjectDescriptionObjectTypeObjectIDAndShortDesc]
//   - [DYMTLAnalyzerHeuristic.Finding]
//   - [DYMTLAnalyzerHeuristic.FindingWithUnsorted]
//   - [DYMTLAnalyzerHeuristic.ObjectDescriptionObjectID]
//   - [DYMTLAnalyzerHeuristic.ProcessFunctionStateMirrorRetCode]
type DYMTLAnalyzerHeuristic struct {
	objectivec.Object
}

// DYMTLAnalyzerHeuristicFromID constructs a [DYMTLAnalyzerHeuristic] from an objc.ID.
func DYMTLAnalyzerHeuristicFromID(id objc.ID) DYMTLAnalyzerHeuristic {
	return DYMTLAnalyzerHeuristic{objectivec.Object{ID: id}}
}

// NOTE: DYMTLAnalyzerHeuristic embeds objectivec.Object because the parent type is
// unavailable, but IDYMTLAnalyzerHeuristic embeds IDYAnalyzerHeuristic, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [DYMTLAnalyzerHeuristic] class.
//
// # Methods
//
//   - [IDYMTLAnalyzerHeuristic._setGenerationEnvironmentForFinding]
//   - [IDYMTLAnalyzerHeuristic.AddFunctionIndexOfMipFilterChangeTextureID]
//   - [IDYMTLAnalyzerHeuristic.AddFunctionIndicesForTextureCreationAndMipLevelUpdateTextureID]
//   - [IDYMTLAnalyzerHeuristic.AppendObjectDescriptionObjectTypeObjectIDAndShortDesc]
//   - [IDYMTLAnalyzerHeuristic.Finding]
//   - [IDYMTLAnalyzerHeuristic.FindingWithUnsorted]
//   - [IDYMTLAnalyzerHeuristic.ObjectDescriptionObjectID]
//   - [IDYMTLAnalyzerHeuristic.ProcessFunctionStateMirrorRetCode]
type IDYMTLAnalyzerHeuristic interface {
	IDYAnalyzerHeuristic

	// Topic: Methods

	_setGenerationEnvironmentForFinding(finding objectivec.IObject)
	AddFunctionIndexOfMipFilterChangeTextureID(change objectivec.IObject, id uint64)
	AddFunctionIndicesForTextureCreationAndMipLevelUpdateTextureID(update objectivec.IObject, id uint64)
	AppendObjectDescriptionObjectTypeObjectIDAndShortDesc(description objectivec.IObject, type_ int64, id uint64, desc bool)
	Finding() objectivec.IObject
	FindingWithUnsorted(unsorted bool) objectivec.IObject
	ObjectDescriptionObjectID(description int64, id uint64) objectivec.IObject
	ProcessFunctionStateMirrorRetCode(function *Function, code uint32)
}

// Init initializes the instance.
func (d DYMTLAnalyzerHeuristic) Init() DYMTLAnalyzerHeuristic {
	rv := objc.SendIfResponds[DYMTLAnalyzerHeuristic](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYMTLAnalyzerHeuristic) Autorelease() DYMTLAnalyzerHeuristic {
	rv := objc.SendIfResponds[DYMTLAnalyzerHeuristic](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYMTLAnalyzerHeuristic creates a new DYMTLAnalyzerHeuristic instance.
func NewDYMTLAnalyzerHeuristic() DYMTLAnalyzerHeuristic {
	class := getDYMTLAnalyzerHeuristicClass()
	rv := objc.SendIfResponds[DYMTLAnalyzerHeuristic](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DYMTLAnalyzerHeuristic) _setGenerationEnvironmentForFinding(finding objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setGenerationEnvironmentForFinding:"), finding)
}

// SetGenerationEnvironmentForFinding is an exported wrapper for the private method _setGenerationEnvironmentForFinding.
func (d DYMTLAnalyzerHeuristic) SetGenerationEnvironmentForFinding(finding objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_setGenerationEnvironmentForFinding:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setGenerationEnvironmentForFinding:"}
		return err
	}
	d._setGenerationEnvironmentForFinding(finding)
	return nil
}

// CanSetGenerationEnvironmentForFinding reports whether the receiver responds to the private selector _setGenerationEnvironmentForFinding:.
func (d DYMTLAnalyzerHeuristic) CanSetGenerationEnvironmentForFinding() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_setGenerationEnvironmentForFinding:"))
}
func (d DYMTLAnalyzerHeuristic) AddFunctionIndexOfMipFilterChangeTextureID(change objectivec.IObject, id uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addFunctionIndexOfMipFilterChange:textureID:"), change, id)
}
func (d DYMTLAnalyzerHeuristic) AddFunctionIndicesForTextureCreationAndMipLevelUpdateTextureID(update objectivec.IObject, id uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addFunctionIndicesForTextureCreationAndMipLevelUpdate:textureID:"), update, id)
}
func (d DYMTLAnalyzerHeuristic) AppendObjectDescriptionObjectTypeObjectIDAndShortDesc(description objectivec.IObject, type_ int64, id uint64, desc bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("appendObjectDescription:objectType:objectID:andShortDesc:"), description, type_, id, desc)
}
func (d DYMTLAnalyzerHeuristic) Finding() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("finding"))
	return objectivec.Object{ID: rv}
}
func (d DYMTLAnalyzerHeuristic) FindingWithUnsorted(unsorted bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("findingWithUnsorted:"), unsorted)
	return objectivec.Object{ID: rv}
}
func (d DYMTLAnalyzerHeuristic) ObjectDescriptionObjectID(description int64, id uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("objectDescription:objectID:"), description, id)
	return objectivec.Object{ID: rv}
}
func (d DYMTLAnalyzerHeuristic) ProcessFunctionStateMirrorRetCode(function *Function, code uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("processFunction:stateMirrorRetCode:"), unsafe.Pointer(function), code)
}

func (_DYMTLAnalyzerHeuristicClass DYMTLAnalyzerHeuristicClass) SupportsAPI(api uint32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DYMTLAnalyzerHeuristicClass.class), objc.Sel("supportsAPI:"), api)
	return rv
}
