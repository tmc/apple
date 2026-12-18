// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/internal/objcresult"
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
//   - [GTMTLCaptureSparsePageTables.CopyBufferMappingsSourceDestinationOperationsCount]
//   - [GTMTLCaptureSparsePageTables.CopyTextureMappingsSourceDestinationOperationsCount]
//   - [GTMTLCaptureSparsePageTables.DownloadCompressionMetadataForTextureGpuAddressLength]
//   - [GTMTLCaptureSparsePageTables.DumpBufferMappingsWithCallbackBuffer]
//   - [GTMTLCaptureSparsePageTables.DumpTextureMappingsWithCallbackTexture]
//   - [GTMTLCaptureSparsePageTables.EnumerateHeapsWithBlock]
//   - [GTMTLCaptureSparsePageTables.Purge]
//   - [GTMTLCaptureSparsePageTables.RegisterBufferLengthPlacementSparsePageSize]
//   - [GTMTLCaptureSparsePageTables.RegisterTextureDescriptorTexture]
//   - [GTMTLCaptureSparsePageTables.UnregisterBuffer]
//   - [GTMTLCaptureSparsePageTables.UnregisterTexture]
//   - [GTMTLCaptureSparsePageTables.UpdateBufferMappingsBufferHeapOperationsCount]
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
//   - [IGTMTLCaptureSparsePageTables.CopyBufferMappingsSourceDestinationOperationsCount]
//   - [IGTMTLCaptureSparsePageTables.CopyTextureMappingsSourceDestinationOperationsCount]
//   - [IGTMTLCaptureSparsePageTables.DownloadCompressionMetadataForTextureGpuAddressLength]
//   - [IGTMTLCaptureSparsePageTables.DumpBufferMappingsWithCallbackBuffer]
//   - [IGTMTLCaptureSparsePageTables.DumpTextureMappingsWithCallbackTexture]
//   - [IGTMTLCaptureSparsePageTables.EnumerateHeapsWithBlock]
//   - [IGTMTLCaptureSparsePageTables.Purge]
//   - [IGTMTLCaptureSparsePageTables.RegisterBufferLengthPlacementSparsePageSize]
//   - [IGTMTLCaptureSparsePageTables.RegisterTextureDescriptorTexture]
//   - [IGTMTLCaptureSparsePageTables.UnregisterBuffer]
//   - [IGTMTLCaptureSparsePageTables.UnregisterTexture]
//   - [IGTMTLCaptureSparsePageTables.UpdateBufferMappingsBufferHeapOperationsCount]
//   - [IGTMTLCaptureSparsePageTables.UpdateTextureMappingsTextureHeapOperationsCount]
//   - [IGTMTLCaptureSparsePageTables.InitWithDevice]
type IGTMTLCaptureSparsePageTables interface {
	objectivec.IObject

	// Topic: Methods

	CopyBufferMappingsSourceDestinationOperationsCount(mappings objectivec.IObject, source uint64, destination uint64, operations unsafe.Pointer, count uint64)
	CopyTextureMappingsSourceDestinationOperationsCount(mappings objectivec.IObject, source uint64, destination uint64, operations unsafe.Pointer, count uint64)
	DownloadCompressionMetadataForTextureGpuAddressLength(texture objectivec.IObject, address uint64, length uint64) objectivec.IObject
	DumpBufferMappingsWithCallbackBuffer(callback VoidHandler, buffer uint64) bool
	DumpTextureMappingsWithCallbackTexture(callback VoidHandler, texture uint64) bool
	EnumerateHeapsWithBlock(block VoidHandler)
	Purge()
	RegisterBufferLengthPlacementSparsePageSize(buffer uint64, length uint64, size int64)
	RegisterTextureDescriptorTexture(texture uint64, descriptor objectivec.IObject, texture2 objectivec.IObject)
	UnregisterBuffer(buffer uint64)
	UnregisterTexture(texture uint64)
	UpdateBufferMappingsBufferHeapOperationsCount(mappings objectivec.IObject, buffer uint64, heap uint64, operations unsafe.Pointer, count uint64)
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

func (g GTMTLCaptureSparsePageTables) CopyBufferMappingsSourceDestinationOperationsCount(mappings objectivec.IObject, source uint64, destination uint64, operations unsafe.Pointer, count uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("copyBufferMappings:source:destination:operations:count:"), mappings, source, destination, objc.CArray(operations), count)
}
func (g GTMTLCaptureSparsePageTables) CopyTextureMappingsSourceDestinationOperationsCount(mappings objectivec.IObject, source uint64, destination uint64, operations unsafe.Pointer, count uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("copyTextureMappings:source:destination:operations:count:"), mappings, source, destination, objc.CArray(operations), count)
}
func (g GTMTLCaptureSparsePageTables) DownloadCompressionMetadataForTextureGpuAddressLength(texture objectivec.IObject, address uint64, length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("downloadCompressionMetadataForTexture:gpuAddress:length:"), texture, address, length)
	return objectivec.Object{ID: rv}
}
func (g GTMTLCaptureSparsePageTables) DumpBufferMappingsWithCallbackBuffer(callback VoidHandler, buffer uint64) bool {
	_block0, _cleanup0 := NewVoidBlock(callback)
	defer _cleanup0()
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("dumpBufferMappingsWithCallback:buffer:"), _block0, buffer)
	return rv
}
func (g GTMTLCaptureSparsePageTables) DumpTextureMappingsWithCallbackTexture(callback VoidHandler, texture uint64) bool {
	_block0, _cleanup0 := NewVoidBlock(callback)
	defer _cleanup0()
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("dumpTextureMappingsWithCallback:texture:"), _block0, texture)
	return rv
}
func (g GTMTLCaptureSparsePageTables) EnumerateHeapsWithBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("enumerateHeapsWithBlock:"), _block0)
}
func (g GTMTLCaptureSparsePageTables) Purge() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("purge"))
}
func (g GTMTLCaptureSparsePageTables) RegisterBufferLengthPlacementSparsePageSize(buffer uint64, length uint64, size int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("registerBuffer:length:placementSparsePageSize:"), buffer, length, size)
}
func (g GTMTLCaptureSparsePageTables) RegisterTextureDescriptorTexture(texture uint64, descriptor objectivec.IObject, texture2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("registerTexture:descriptor:texture:"), texture, descriptor, texture2)
}
func (g GTMTLCaptureSparsePageTables) UnregisterBuffer(buffer uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("unregisterBuffer:"), buffer)
}
func (g GTMTLCaptureSparsePageTables) UnregisterTexture(texture uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("unregisterTexture:"), texture)
}
func (g GTMTLCaptureSparsePageTables) UpdateBufferMappingsBufferHeapOperationsCount(mappings objectivec.IObject, buffer uint64, heap uint64, operations unsafe.Pointer, count uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("updateBufferMappings:buffer:heap:operations:count:"), mappings, buffer, heap, objc.CArray(operations), count)
}
func (g GTMTLCaptureSparsePageTables) UpdateTextureMappingsTextureHeapOperationsCount(mappings objectivec.IObject, texture uint64, heap uint64, operations unsafe.Pointer, count uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("updateTextureMappings:texture:heap:operations:count:"), mappings, texture, heap, objc.CArray(operations), count)
}
func (g GTMTLCaptureSparsePageTables) InitWithDevice(device objectivec.IObject) GTMTLCaptureSparsePageTables {
	rv := objc.SendIfResponds[GTMTLCaptureSparsePageTables](g.ID, objc.Sel("initWithDevice:"), device)
	return rv
}

// EnumerateHeapsWithBlockSync is a synchronous wrapper around [GTMTLCaptureSparsePageTables.EnumerateHeapsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMTLCaptureSparsePageTables) EnumerateHeapsWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	g.EnumerateHeapsWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
