// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"context"
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUTaskMemoryCache] class.
var (
	_DvtVMUTaskMemoryCacheClass     DvtVMUTaskMemoryCacheClass
	_DvtVMUTaskMemoryCacheClassOnce sync.Once
)

func getDvtVMUTaskMemoryCacheClass() DvtVMUTaskMemoryCacheClass {
	_DvtVMUTaskMemoryCacheClassOnce.Do(func() {
		_DvtVMUTaskMemoryCacheClass = DvtVMUTaskMemoryCacheClass{class: objc.GetClass("DVT_VMUTaskMemoryCache")}
	})
	return _DvtVMUTaskMemoryCacheClass
}

// GetDvtVMUTaskMemoryCacheClass returns the class object for DVT_VMUTaskMemoryCache.
func GetDvtVMUTaskMemoryCacheClass() DvtVMUTaskMemoryCacheClass {
	return getDvtVMUTaskMemoryCacheClass()
}

type DvtVMUTaskMemoryCacheClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUTaskMemoryCacheClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUTaskMemoryCacheClass) Alloc() DvtVMUTaskMemoryCache {
	rv := objc.SendIfResponds[DvtVMUTaskMemoryCache](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUTaskMemoryCache._createOriginalSymbolOwnersWithPaths]
//   - [DvtVMUTaskMemoryCache._kernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount]
//   - [DvtVMUTaskMemoryCache.CopyBytesFromAddressSizeToError]
//   - [DvtVMUTaskMemoryCache.CopyRangeTo]
//   - [DvtVMUTaskMemoryCache.EnumerateMemoryCache]
//   - [DvtVMUTaskMemoryCache.ExistingMappingForAddressSize]
//   - [DvtVMUTaskMemoryCache.FlushMemoryCache]
//   - [DvtVMUTaskMemoryCache.GetCoreFileCPUType]
//   - [DvtVMUTaskMemoryCache.GetPlatform]
//   - [DvtVMUTaskMemoryCache.IsDriverKit]
//   - [DvtVMUTaskMemoryCache.IsKernel]
//   - [DvtVMUTaskMemoryCache.IsSimulator]
//   - [DvtVMUTaskMemoryCache.MachVMPageRangeQueryWithAddressSizeDispositionsDispositionsCountError]
//   - [DvtVMUTaskMemoryCache.MachVMPurgableControlWithAddressControlState]
//   - [DvtVMUTaskMemoryCache.MachVMRegionRecurseSubmapInfo64onAddressSizeNestingDepthInfoError]
//   - [DvtVMUTaskMemoryCache.MachVMRegionRecurseSubmapShortInfo64onAddressSizeNestingDepthInfo]
//   - [DvtVMUTaskMemoryCache.MappingForAddressSizeError]
//   - [DvtVMUTaskMemoryCache.MappingSliceForAddressSizeError]
//   - [DvtVMUTaskMemoryCache.MappingSliceForStringAtAddress]
//   - [DvtVMUTaskMemoryCache.MemoryRegions]
//   - [DvtVMUTaskMemoryCache.NsStringForUTF8StringAtAddress]
//   - [DvtVMUTaskMemoryCache.PageSize]
//   - [DvtVMUTaskMemoryCache.PrintMemoryCache]
//   - [DvtVMUTaskMemoryCache.ProcRegionFileNameForAddress]
//   - [DvtVMUTaskMemoryCache.ReadPointerAtValue]
//   - [DvtVMUTaskMemoryCache.SetMappingRangeOverridesOverrideCount]
//   - [DvtVMUTaskMemoryCache.SetRegionInfoBlock]
//   - [DvtVMUTaskMemoryCache.StartPeekingWithError]
//   - [DvtVMUTaskMemoryCache.StopPeekingWithError]
//   - [DvtVMUTaskMemoryCache.TaskIsTranslated]
//   - [DvtVMUTaskMemoryCache.TaskPort]
//   - [DvtVMUTaskMemoryCache.TaskThreadsWithListListCntError]
//   - [DvtVMUTaskMemoryCache.ThreadGetStateWithFlavorOldStateOldStateCntError]
//   - [DvtVMUTaskMemoryCache.TryMappingAddress]
//   - [DvtVMUTaskMemoryCache.TryPeekAtAddressOutPtr]
//   - [DvtVMUTaskMemoryCache.WithBytesFromAddressSizeBlock]
//   - [DvtVMUTaskMemoryCache.InitWithCorePathOriginalBinaryPathsError]
//   - [DvtVMUTaskMemoryCache.InitWithTask]
type DvtVMUTaskMemoryCache struct {
	objectivec.Object
}

// DvtVMUTaskMemoryCacheFromID constructs a [DvtVMUTaskMemoryCache] from an objc.ID.
func DvtVMUTaskMemoryCacheFromID(id objc.ID) DvtVMUTaskMemoryCache {
	return DvtVMUTaskMemoryCache{objectivec.Object{ID: id}}
}

// DVT_VMUTaskMemoryCacheFromID is an alias for [DvtVMUTaskMemoryCacheFromID] for cross-framework compatibility.
func DVT_VMUTaskMemoryCacheFromID(id objc.ID) DvtVMUTaskMemoryCache {
	return DvtVMUTaskMemoryCacheFromID(id)
}

// Ensure DvtVMUTaskMemoryCache implements IDvtVMUTaskMemoryCache.
var _ IDvtVMUTaskMemoryCache = DvtVMUTaskMemoryCache{}

// An interface definition for the [DvtVMUTaskMemoryCache] class.
//
// # Methods
//
//   - [IDvtVMUTaskMemoryCache._createOriginalSymbolOwnersWithPaths]
//   - [IDvtVMUTaskMemoryCache._kernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount]
//   - [IDvtVMUTaskMemoryCache.CopyBytesFromAddressSizeToError]
//   - [IDvtVMUTaskMemoryCache.CopyRangeTo]
//   - [IDvtVMUTaskMemoryCache.EnumerateMemoryCache]
//   - [IDvtVMUTaskMemoryCache.ExistingMappingForAddressSize]
//   - [IDvtVMUTaskMemoryCache.FlushMemoryCache]
//   - [IDvtVMUTaskMemoryCache.GetCoreFileCPUType]
//   - [IDvtVMUTaskMemoryCache.GetPlatform]
//   - [IDvtVMUTaskMemoryCache.IsDriverKit]
//   - [IDvtVMUTaskMemoryCache.IsKernel]
//   - [IDvtVMUTaskMemoryCache.IsSimulator]
//   - [IDvtVMUTaskMemoryCache.MachVMPageRangeQueryWithAddressSizeDispositionsDispositionsCountError]
//   - [IDvtVMUTaskMemoryCache.MachVMPurgableControlWithAddressControlState]
//   - [IDvtVMUTaskMemoryCache.MachVMRegionRecurseSubmapInfo64onAddressSizeNestingDepthInfoError]
//   - [IDvtVMUTaskMemoryCache.MachVMRegionRecurseSubmapShortInfo64onAddressSizeNestingDepthInfo]
//   - [IDvtVMUTaskMemoryCache.MappingForAddressSizeError]
//   - [IDvtVMUTaskMemoryCache.MappingSliceForAddressSizeError]
//   - [IDvtVMUTaskMemoryCache.MappingSliceForStringAtAddress]
//   - [IDvtVMUTaskMemoryCache.MemoryRegions]
//   - [IDvtVMUTaskMemoryCache.NsStringForUTF8StringAtAddress]
//   - [IDvtVMUTaskMemoryCache.PageSize]
//   - [IDvtVMUTaskMemoryCache.PrintMemoryCache]
//   - [IDvtVMUTaskMemoryCache.ProcRegionFileNameForAddress]
//   - [IDvtVMUTaskMemoryCache.ReadPointerAtValue]
//   - [IDvtVMUTaskMemoryCache.SetMappingRangeOverridesOverrideCount]
//   - [IDvtVMUTaskMemoryCache.SetRegionInfoBlock]
//   - [IDvtVMUTaskMemoryCache.StartPeekingWithError]
//   - [IDvtVMUTaskMemoryCache.StopPeekingWithError]
//   - [IDvtVMUTaskMemoryCache.TaskIsTranslated]
//   - [IDvtVMUTaskMemoryCache.TaskPort]
//   - [IDvtVMUTaskMemoryCache.TaskThreadsWithListListCntError]
//   - [IDvtVMUTaskMemoryCache.ThreadGetStateWithFlavorOldStateOldStateCntError]
//   - [IDvtVMUTaskMemoryCache.TryMappingAddress]
//   - [IDvtVMUTaskMemoryCache.TryPeekAtAddressOutPtr]
//   - [IDvtVMUTaskMemoryCache.WithBytesFromAddressSizeBlock]
//   - [IDvtVMUTaskMemoryCache.InitWithCorePathOriginalBinaryPathsError]
//   - [IDvtVMUTaskMemoryCache.InitWithTask]
type IDvtVMUTaskMemoryCache interface {
	objectivec.IObject

	// Topic: Methods

	_createOriginalSymbolOwnersWithPaths(paths objectivec.IObject)
	_kernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount(address uint64, size uint64, dispositions uint64, count *uint64) int32
	CopyBytesFromAddressSizeToError(address uint64, size uint64, to unsafe.Pointer) (bool, error)
	CopyRangeTo(range_ VMURange, to unsafe.Pointer) bool
	EnumerateMemoryCache(cache VoidHandler)
	ExistingMappingForAddressSize(address uint64, size uint64) objectivec.IObject
	FlushMemoryCache()
	GetCoreFileCPUType() (int, bool)
	GetPlatform(platform *uint32) bool
	IsDriverKit() bool
	IsKernel() bool
	IsSimulator() bool
	MachVMPageRangeQueryWithAddressSizeDispositionsDispositionsCountError(address uint64, size uint64, dispositions uint64) (uint64, error)
	MachVMPurgableControlWithAddressControlState(address uint64, control int) (int, bool)
	MachVMRegionRecurseSubmapInfo64onAddressSizeNestingDepthInfoError(depth *uint32, info *VmRegionSubmapInfo64) (uint64, uint64, error)
	MachVMRegionRecurseSubmapShortInfo64onAddressSizeNestingDepthInfo(depth *uint32, info *VmRegionSubmapShortInfo64) (uint64, uint64, bool)
	MappingForAddressSizeError(address uint64, size uint64) (objectivec.IObject, error)
	MappingSliceForAddressSizeError(address uint64, size uint64) (objectivec.IObject, error)
	MappingSliceForStringAtAddress(address uint64) objectivec.IObject
	MemoryRegions() unsafe.Pointer
	NsStringForUTF8StringAtAddress(address uint64) objectivec.IObject
	PageSize() uint64
	PrintMemoryCache()
	ProcRegionFileNameForAddress(address uint64) objectivec.IObject
	ReadPointerAtValue(at uint64) (uint64, bool)
	SetMappingRangeOverridesOverrideCount(overrides unsafe.Pointer, count uint64)
	SetRegionInfoBlock(block VoidHandler)
	StartPeekingWithError() (bool, error)
	StopPeekingWithError() (bool, error)
	TaskIsTranslated() bool
	TaskPort() uint32
	TaskThreadsWithListListCntError(list **uint32, cnt *uint32) (bool, error)
	ThreadGetStateWithFlavorOldStateOldStateCntError(state uint32, flavor int32, state2 *uint32, cnt *uint32) (bool, error)
	TryMappingAddress(address uint64) objectivec.IObject
	TryPeekAtAddressOutPtr(address uint64, ptr unsafe.Pointer) uint64
	WithBytesFromAddressSizeBlock(address uint64, size uint64, block VoidHandler)
	InitWithCorePathOriginalBinaryPathsError(path objectivec.IObject, paths objectivec.IObject) (DvtVMUTaskMemoryCache, error)
	InitWithTask(task uint32) DvtVMUTaskMemoryCache
}

// Init initializes the instance.
func (d DvtVMUTaskMemoryCache) Init() DvtVMUTaskMemoryCache {
	rv := objc.SendIfResponds[DvtVMUTaskMemoryCache](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUTaskMemoryCache) Autorelease() DvtVMUTaskMemoryCache {
	rv := objc.SendIfResponds[DvtVMUTaskMemoryCache](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUTaskMemoryCache creates a new DvtVMUTaskMemoryCache instance.
func NewDvtVMUTaskMemoryCache() DvtVMUTaskMemoryCache {
	class := getDvtVMUTaskMemoryCacheClass()
	rv := objc.SendIfResponds[DvtVMUTaskMemoryCache](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUTaskMemoryCacheWithCorePathOriginalBinaryPathsError(path objectivec.IObject, paths objectivec.IObject) (DvtVMUTaskMemoryCache, error) {
	var errorPtr objc.ID
	instance := getDvtVMUTaskMemoryCacheClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCorePath:originalBinaryPaths:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUTaskMemoryCache{}, &objc.UnrecognizedSelectorError{Selector: "initWithCorePath:originalBinaryPaths:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCorePath:originalBinaryPaths:error:"), path, paths, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return DvtVMUTaskMemoryCache{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUTaskMemoryCache{}, objc.ErrInitFailed
	}
	return DvtVMUTaskMemoryCacheFromID(rv), nil
}

func NewDvtVMUTaskMemoryCacheWithTask(task uint32) DvtVMUTaskMemoryCache {
	instance := getDvtVMUTaskMemoryCacheClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUTaskMemoryCache{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:"), task)
	return DvtVMUTaskMemoryCacheFromID(rv)
}

func (d DvtVMUTaskMemoryCache) _createOriginalSymbolOwnersWithPaths(paths objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_createOriginalSymbolOwnersWithPaths:"), paths)
}

// CreateOriginalSymbolOwnersWithPaths is an exported wrapper for the private method _createOriginalSymbolOwnersWithPaths.
func (d DvtVMUTaskMemoryCache) CreateOriginalSymbolOwnersWithPaths(paths objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_createOriginalSymbolOwnersWithPaths:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_createOriginalSymbolOwnersWithPaths:"}
		return err
	}
	d._createOriginalSymbolOwnersWithPaths(paths)
	return nil
}

// CanCreateOriginalSymbolOwnersWithPaths reports whether the receiver responds to the private selector _createOriginalSymbolOwnersWithPaths:.
func (d DvtVMUTaskMemoryCache) CanCreateOriginalSymbolOwnersWithPaths() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_createOriginalSymbolOwnersWithPaths:"))
}
func (d DvtVMUTaskMemoryCache) _kernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount(address uint64, size uint64, dispositions uint64, count *uint64) int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("_kernelCorePageRangeQueryWithAddress:size:dispositions:dispositionsCount:"), address, size, dispositions, unsafe.Pointer(count))
	return rv
}

// KernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount is an exported wrapper for the private method _kernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount.
func (d DvtVMUTaskMemoryCache) KernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount(address uint64, size uint64, dispositions uint64, count *uint64) (int32, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_kernelCorePageRangeQueryWithAddress:size:dispositions:dispositionsCount:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_kernelCorePageRangeQueryWithAddress:size:dispositions:dispositionsCount:"}
		return 0, err
	}
	return d._kernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount(address, size, dispositions, count), nil
}

// CanKernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount reports whether the receiver responds to the private selector _kernelCorePageRangeQueryWithAddress:size:dispositions:dispositionsCount:.
func (d DvtVMUTaskMemoryCache) CanKernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_kernelCorePageRangeQueryWithAddress:size:dispositions:dispositionsCount:"))
}
func (d DvtVMUTaskMemoryCache) CopyBytesFromAddressSizeToError(address uint64, size uint64, to unsafe.Pointer) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("copyBytesFromAddress:size:to:error:"), address, size, to, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("copyBytesFromAddress:size:to:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DvtVMUTaskMemoryCache) CopyRangeTo(range_ VMURange, to unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("copyRange:to:"), range_, to)
	return rv
}
func (d DvtVMUTaskMemoryCache) EnumerateMemoryCache(cache VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(cache)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enumerateMemoryCache:"), _block0)
}
func (d DvtVMUTaskMemoryCache) ExistingMappingForAddressSize(address uint64, size uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("existingMappingForAddress:size:"), address, size)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTaskMemoryCache) FlushMemoryCache() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("flushMemoryCache"))
}
func (d DvtVMUTaskMemoryCache) GetCoreFileCPUType() (int, bool) {
	var cPUType int
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("getCoreFileCPUType:"), unsafe.Pointer(&cPUType))
	return cPUType, rv
}
func (d DvtVMUTaskMemoryCache) GetPlatform(platform *uint32) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("getPlatform:"), unsafe.Pointer(platform))
	return rv
}
func (d DvtVMUTaskMemoryCache) IsDriverKit() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isDriverKit"))
	return rv
}
func (d DvtVMUTaskMemoryCache) IsKernel() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isKernel"))
	return rv
}
func (d DvtVMUTaskMemoryCache) IsSimulator() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isSimulator"))
	return rv
}
func (d DvtVMUTaskMemoryCache) MachVMPageRangeQueryWithAddressSizeDispositionsDispositionsCountError(address uint64, size uint64, dispositions uint64) (uint64, error) {
	var count uint64
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("machVMPageRangeQueryWithAddress:size:dispositions:dispositionsCount:error:"), address, size, dispositions, unsafe.Pointer(&count), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return 0, errors.New("machVMPageRangeQueryWithAddress:size:dispositions:dispositionsCount:error: returned NO with nil NSError")
	}
	return count, nil
}
func (d DvtVMUTaskMemoryCache) MachVMPurgableControlWithAddressControlState(address uint64, control int) (int, bool) {
	var state int
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("machVMPurgableControlWithAddress:control:state:"), address, control, unsafe.Pointer(&state))
	return state, rv
}
func (d DvtVMUTaskMemoryCache) MachVMRegionRecurseSubmapInfo64onAddressSizeNestingDepthInfoError(depth *uint32, info *VmRegionSubmapInfo64) (uint64, uint64, error) {
	var address uint64
	var size uint64
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("machVMRegionRecurseSubmapInfo64onAddress:size:nestingDepth:info:error:"), unsafe.Pointer(&address), unsafe.Pointer(&size), depth, info, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return 0, 0, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return 0, 0, errors.New("machVMRegionRecurseSubmapInfo64onAddress:size:nestingDepth:info:error: returned NO with nil NSError")
	}
	return address, size, nil
}
func (d DvtVMUTaskMemoryCache) MachVMRegionRecurseSubmapShortInfo64onAddressSizeNestingDepthInfo(depth *uint32, info *VmRegionSubmapShortInfo64) (uint64, uint64, bool) {
	var address uint64
	var size uint64
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("machVMRegionRecurseSubmapShortInfo64onAddress:size:nestingDepth:info:"), unsafe.Pointer(&address), unsafe.Pointer(&size), depth, info)
	return address, size, rv
}
func (d DvtVMUTaskMemoryCache) MappingForAddressSizeError(address uint64, size uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("mappingForAddress:size:error:"), address, size, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (d DvtVMUTaskMemoryCache) MappingSliceForAddressSizeError(address uint64, size uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("mappingSliceForAddress:size:error:"), address, size, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (d DvtVMUTaskMemoryCache) MappingSliceForStringAtAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("mappingSliceForStringAtAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTaskMemoryCache) NsStringForUTF8StringAtAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("nsStringForUTF8StringAtAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTaskMemoryCache) PrintMemoryCache() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("printMemoryCache"))
}
func (d DvtVMUTaskMemoryCache) ProcRegionFileNameForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("procRegionFileNameForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTaskMemoryCache) ReadPointerAtValue(at uint64) (uint64, bool) {
	var value uint64
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("readPointerAt:value:"), at, unsafe.Pointer(&value))
	return value, rv
}
func (d DvtVMUTaskMemoryCache) SetMappingRangeOverridesOverrideCount(overrides unsafe.Pointer, count uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setMappingRangeOverrides:overrideCount:"), overrides, count)
}

var _dvtvmutaskmemorycache_setregioninfoblock_p0_key byte

func (d DvtVMUTaskMemoryCache) SetRegionInfoBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRegionInfoBlock:"), _block0)
}
func (d DvtVMUTaskMemoryCache) StartPeekingWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("startPeekingWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("startPeekingWithError: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DvtVMUTaskMemoryCache) StopPeekingWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("stopPeekingWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("stopPeekingWithError: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DvtVMUTaskMemoryCache) TaskIsTranslated() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("taskIsTranslated"))
	return rv
}
func (d DvtVMUTaskMemoryCache) TaskPort() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("taskPort"))
	return rv
}
func (d DvtVMUTaskMemoryCache) TaskThreadsWithListListCntError(list **uint32, cnt *uint32) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("taskThreadsWithList:listCnt:error:"), unsafe.Pointer(list), unsafe.Pointer(cnt), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("taskThreadsWithList:listCnt:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DvtVMUTaskMemoryCache) ThreadGetStateWithFlavorOldStateOldStateCntError(state uint32, flavor int32, state2 *uint32, cnt *uint32) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("threadGetState:withFlavor:oldState:oldStateCnt:error:"), state, flavor, unsafe.Pointer(state2), unsafe.Pointer(cnt), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("threadGetState:withFlavor:oldState:oldStateCnt:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DvtVMUTaskMemoryCache) TryMappingAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("tryMappingAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTaskMemoryCache) TryPeekAtAddressOutPtr(address uint64, ptr unsafe.Pointer) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("tryPeekAtAddress:outPtr:"), address, ptr)
	return rv
}
func (d DvtVMUTaskMemoryCache) WithBytesFromAddressSizeBlock(address uint64, size uint64, block VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("withBytesFromAddress:size:block:"), address, size, _block2)
}
func (d DvtVMUTaskMemoryCache) InitWithCorePathOriginalBinaryPathsError(path objectivec.IObject, paths objectivec.IObject) (DvtVMUTaskMemoryCache, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("initWithCorePath:originalBinaryPaths:error:"), path, paths, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return *new(DvtVMUTaskMemoryCache), foundation.NSErrorFrom(errorPtr)
	}
	return DvtVMUTaskMemoryCacheFromID(rv), nil

}
func (d DvtVMUTaskMemoryCache) InitWithTask(task uint32) DvtVMUTaskMemoryCache {
	rv := objc.SendIfResponds[DvtVMUTaskMemoryCache](d.ID, objc.Sel("initWithTask:"), task)
	return rv
}

func (_DvtVMUTaskMemoryCacheClass DvtVMUTaskMemoryCacheClass) TaskIs64Bit(is64Bit uint32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DvtVMUTaskMemoryCacheClass.class), objc.Sel("taskIs64Bit:"), is64Bit)
	return rv
}
func (_DvtVMUTaskMemoryCacheClass DvtVMUTaskMemoryCacheClass) TaskMemoryCacheForTask(task uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUTaskMemoryCacheClass.class), objc.Sel("taskMemoryCacheForTask:"), task)
	return objectivec.Object{ID: rv}
}

func (d DvtVMUTaskMemoryCache) MemoryRegions() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("memoryRegions"))
	return rv
}
func (d DvtVMUTaskMemoryCache) PageSize() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("pageSize"))
	return rv
}

// EnumerateMemoryCacheSync is a synchronous wrapper around [DvtVMUTaskMemoryCache.EnumerateMemoryCache].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUTaskMemoryCache) EnumerateMemoryCacheSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateMemoryCache(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetRegionInfoBlockSync is a synchronous wrapper around [DvtVMUTaskMemoryCache.SetRegionInfoBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUTaskMemoryCache) SetRegionInfoBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.SetRegionInfoBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// WithBytesFromAddressSizeBlockSync is a synchronous wrapper around [DvtVMUTaskMemoryCache.WithBytesFromAddressSizeBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUTaskMemoryCache) WithBytesFromAddressSizeBlockSync(ctx context.Context, address uint64, size uint64) error {
	done := objcresult.New(func(*struct{}) {})
	d.WithBytesFromAddressSizeBlock(address, size, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
