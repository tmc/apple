// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLCaptureSparsePageTables] class.
var (
	_GTMTLCaptureSparsePageTablesClass     GTMTLCaptureSparsePageTablesClass
	_GTMTLCaptureSparsePageTablesClassOnce sync.Once
)

func getGTMTLCaptureSparsePageTablesClass() GTMTLCaptureSparsePageTablesClass {
	_GTMTLCaptureSparsePageTablesClassOnce.Do(func() {
		_GTMTLCaptureSparsePageTablesClass = GTMTLCaptureSparsePageTablesClass{class: objc.GetClass("GTMTLCaptureSparsePageTables")}
	})
	return _GTMTLCaptureSparsePageTablesClass
}

// GetGTMTLCaptureSparsePageTablesClass returns the class object for GTMTLCaptureSparsePageTables.
func GetGTMTLCaptureSparsePageTablesClass() GTMTLCaptureSparsePageTablesClass {
	return getGTMTLCaptureSparsePageTablesClass()
}

type GTMTLCaptureSparsePageTablesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLCaptureSparsePageTablesClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLCaptureSparsePageTablesClass) Alloc() GTMTLCaptureSparsePageTables {
	rv := objc.SendIfResponds[GTMTLCaptureSparsePageTables](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLCaptureSparsePageTables.CopyTextureMappingsSourceDestinationOperationsCount]
//   - [GTMTLCaptureSparsePageTables.DumpTextureMappingsWithCallbackTextureUserdata]
//   - [GTMTLCaptureSparsePageTables.Heaps]
//   - [GTMTLCaptureSparsePageTables.Purge]
//   - [GTMTLCaptureSparsePageTables.RegisterTextureDescriptor]
//   - [GTMTLCaptureSparsePageTables.UnregisterTexture]
//   - [GTMTLCaptureSparsePageTables.UpdateTextureMappingsTextureHeapOperationsCount]
//   - [GTMTLCaptureSparsePageTables.InitWithDevice]
type GTMTLCaptureSparsePageTables struct {
	objectivec.Object
}

// GTMTLCaptureSparsePageTablesFromID constructs a [GTMTLCaptureSparsePageTables] from an objc.ID.
func GTMTLCaptureSparsePageTablesFromID(id objc.ID) GTMTLCaptureSparsePageTables {
	return GTMTLCaptureSparsePageTables{objectivec.Object{ID: id}}
}

// Ensure GTMTLCaptureSparsePageTables implements IGTMTLCaptureSparsePageTables.
var _ IGTMTLCaptureSparsePageTables = GTMTLCaptureSparsePageTables{}

// An interface definition for the [GTMTLCaptureSparsePageTables] class.
//
// # Methods
//
//   - [IGTMTLCaptureSparsePageTables.CopyTextureMappingsSourceDestinationOperationsCount]
//   - [IGTMTLCaptureSparsePageTables.DumpTextureMappingsWithCallbackTextureUserdata]
//   - [IGTMTLCaptureSparsePageTables.Heaps]
//   - [IGTMTLCaptureSparsePageTables.Purge]
//   - [IGTMTLCaptureSparsePageTables.RegisterTextureDescriptor]
//   - [IGTMTLCaptureSparsePageTables.UnregisterTexture]
//   - [IGTMTLCaptureSparsePageTables.UpdateTextureMappingsTextureHeapOperationsCount]
//   - [IGTMTLCaptureSparsePageTables.InitWithDevice]
type IGTMTLCaptureSparsePageTables interface {
	objectivec.IObject

	// Topic: Methods

	CopyTextureMappingsSourceDestinationOperationsCount(mappings objectivec.IObject, source uint64, destination uint64, operations unsafe.Pointer, count uint64)
	DumpTextureMappingsWithCallbackTextureUserdata(callback VoidHandler, texture uint64, userdata unsafe.Pointer) bool
	Heaps() objectivec.IObject
	Purge()
	RegisterTextureDescriptor(texture uint64, descriptor objectivec.IObject)
	UnregisterTexture(texture uint64)
	UpdateTextureMappingsTextureHeapOperationsCount(mappings objectivec.IObject, texture uint64, heap uint64, operations unsafe.Pointer, count uint64)
	InitWithDevice(device objectivec.IObject) GTMTLCaptureSparsePageTables
}

// Init initializes the instance.
func (g GTMTLCaptureSparsePageTables) Init() GTMTLCaptureSparsePageTables {
	rv := objc.SendIfResponds[GTMTLCaptureSparsePageTables](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLCaptureSparsePageTables) Autorelease() GTMTLCaptureSparsePageTables {
	rv := objc.SendIfResponds[GTMTLCaptureSparsePageTables](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLCaptureSparsePageTables creates a new GTMTLCaptureSparsePageTables instance.
func NewGTMTLCaptureSparsePageTables() GTMTLCaptureSparsePageTables {
	class := getGTMTLCaptureSparsePageTablesClass()
	rv := objc.SendIfResponds[GTMTLCaptureSparsePageTables](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMTLCaptureSparsePageTablesWithDevice(device objectivec.IObject) GTMTLCaptureSparsePageTables {
	instance := getGTMTLCaptureSparsePageTablesClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLCaptureSparsePageTables{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:"), device)
	return GTMTLCaptureSparsePageTablesFromID(rv)
}

func (g GTMTLCaptureSparsePageTables) CopyTextureMappingsSourceDestinationOperationsCount(mappings objectivec.IObject, source uint64, destination uint64, operations unsafe.Pointer, count uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("copyTextureMappings:source:destination:operations:count:"), mappings, source, destination, objc.CArray(operations), count)
}
func (g GTMTLCaptureSparsePageTables) DumpTextureMappingsWithCallbackTextureUserdata(callback VoidHandler, texture uint64, userdata unsafe.Pointer) bool {
	_block0, _ := NewVoidBlock(callback)
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("dumpTextureMappingsWithCallback:texture:userdata:"), _block0, texture, userdata)
	return rv
}
func (g GTMTLCaptureSparsePageTables) Heaps() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("heaps"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLCaptureSparsePageTables) Purge() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("purge"))
}
func (g GTMTLCaptureSparsePageTables) RegisterTextureDescriptor(texture uint64, descriptor objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("registerTexture:descriptor:"), texture, descriptor)
}
func (g GTMTLCaptureSparsePageTables) UnregisterTexture(texture uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("unregisterTexture:"), texture)
}
func (g GTMTLCaptureSparsePageTables) UpdateTextureMappingsTextureHeapOperationsCount(mappings objectivec.IObject, texture uint64, heap uint64, operations unsafe.Pointer, count uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("updateTextureMappings:texture:heap:operations:count:"), mappings, texture, heap, objc.CArray(operations), count)
}
func (g GTMTLCaptureSparsePageTables) InitWithDevice(device objectivec.IObject) GTMTLCaptureSparsePageTables {
	rv := objc.SendIfResponds[GTMTLCaptureSparsePageTables](g.ID, objc.Sel("initWithDevice:"), device)
	return rv
}
