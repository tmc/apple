// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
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
//   - [DvtVMUTaskMemoryCache.MappingForAddressSizeError]
//   - [DvtVMUTaskMemoryCache.MappingSliceForAddressSizeError]
//   - [DvtVMUTaskMemoryCache.ExistingMappingForAddressSize]
//   - [DvtVMUTaskMemoryCache.WithBytesFromAddressSizeBlock]
//   - [DvtVMUTaskMemoryCache.CopyBytesFromAddressSizeToError]
//   - [DvtVMUTaskMemoryCache.FlushMemoryCache]
//   - [DvtVMUTaskMemoryCache.PrintMemoryCache]
//   - [DvtVMUTaskMemoryCache.Dealloc]
//   - [DvtVMUTaskMemoryCache.EnumerateMemoryCache]
//   - [DvtVMUTaskMemoryCache.StartPeekingWithError]
//   - [DvtVMUTaskMemoryCache.StopPeekingWithError]
//   - [DvtVMUTaskMemoryCache.TaskIsTranslated]
//   - [DvtVMUTaskMemoryCache.NsStringForUTF8StringAtAddress]
//   - [DvtVMUTaskMemoryCache.MappingSliceForStringAtAddress]
//   - [DvtVMUTaskMemoryCache.ReadPointerAtValue]
//   - [DvtVMUTaskMemoryCache.CopyRangeTo]
//   - [DvtVMUTaskMemoryCache.GetCoreFileCPUType]
//   - [DvtVMUTaskMemoryCache._kernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount]
//   - [DvtVMUTaskMemoryCache.MachVMPageRangeQueryWithAddressSizeDispositionsDispositionsCountError]
//   - [DvtVMUTaskMemoryCache.MachVMRegionRecurseSubmapShortInfo64onAddressSizeNestingDepthInfo]
//   - [DvtVMUTaskMemoryCache.MachVMRegionRecurseSubmapInfo64onAddressSizeNestingDepthInfoError]
//   - [DvtVMUTaskMemoryCache.MachVMPurgableControlWithAddressControlState]
//   - [DvtVMUTaskMemoryCache.TaskThreadsWithListListCntError]
//   - [DvtVMUTaskMemoryCache.ThreadGetStateWithFlavorOldStateOldStateCntError]
//   - [DvtVMUTaskMemoryCache.GetPlatform]
//   - [DvtVMUTaskMemoryCache.IsSimulator]
//   - [DvtVMUTaskMemoryCache.IsDriverKit]
//   - [DvtVMUTaskMemoryCache.IsKernel]
//   - [DvtVMUTaskMemoryCache.ProcRegionFileNameForAddress]
//   - [DvtVMUTaskMemoryCache.TryPeekAtAddressOutPtr]
//   - [DvtVMUTaskMemoryCache.TryMappingAddress]
//   - [DvtVMUTaskMemoryCache.TaskPort]
//   - [DvtVMUTaskMemoryCache._createOriginalSymbolOwnersWithPaths]
//   - [DvtVMUTaskMemoryCache.InitWithCorePathOriginalBinaryPathsError]
//   - [DvtVMUTaskMemoryCache.InitWithTask]
//   - [DvtVMUTaskMemoryCache.MemoryRegions]
//   - [DvtVMUTaskMemoryCache.RegionInfoBlock]
//   - [DvtVMUTaskMemoryCache.SetRegionInfoBlock]
//   - [DvtVMUTaskMemoryCache.PageSize]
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
//   - [IDvtVMUTaskMemoryCache.MappingForAddressSizeError]
//   - [IDvtVMUTaskMemoryCache.MappingSliceForAddressSizeError]
//   - [IDvtVMUTaskMemoryCache.ExistingMappingForAddressSize]
//   - [IDvtVMUTaskMemoryCache.WithBytesFromAddressSizeBlock]
//   - [IDvtVMUTaskMemoryCache.CopyBytesFromAddressSizeToError]
//   - [IDvtVMUTaskMemoryCache.FlushMemoryCache]
//   - [IDvtVMUTaskMemoryCache.PrintMemoryCache]
//   - [IDvtVMUTaskMemoryCache.Dealloc]
//   - [IDvtVMUTaskMemoryCache.EnumerateMemoryCache]
//   - [IDvtVMUTaskMemoryCache.StartPeekingWithError]
//   - [IDvtVMUTaskMemoryCache.StopPeekingWithError]
//   - [IDvtVMUTaskMemoryCache.TaskIsTranslated]
//   - [IDvtVMUTaskMemoryCache.NsStringForUTF8StringAtAddress]
//   - [IDvtVMUTaskMemoryCache.MappingSliceForStringAtAddress]
//   - [IDvtVMUTaskMemoryCache.ReadPointerAtValue]
//   - [IDvtVMUTaskMemoryCache.CopyRangeTo]
//   - [IDvtVMUTaskMemoryCache.GetCoreFileCPUType]
//   - [IDvtVMUTaskMemoryCache._kernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount]
//   - [IDvtVMUTaskMemoryCache.MachVMPageRangeQueryWithAddressSizeDispositionsDispositionsCountError]
//   - [IDvtVMUTaskMemoryCache.MachVMRegionRecurseSubmapShortInfo64onAddressSizeNestingDepthInfo]
//   - [IDvtVMUTaskMemoryCache.MachVMRegionRecurseSubmapInfo64onAddressSizeNestingDepthInfoError]
//   - [IDvtVMUTaskMemoryCache.MachVMPurgableControlWithAddressControlState]
//   - [IDvtVMUTaskMemoryCache.TaskThreadsWithListListCntError]
//   - [IDvtVMUTaskMemoryCache.ThreadGetStateWithFlavorOldStateOldStateCntError]
//   - [IDvtVMUTaskMemoryCache.GetPlatform]
//   - [IDvtVMUTaskMemoryCache.IsSimulator]
//   - [IDvtVMUTaskMemoryCache.IsDriverKit]
//   - [IDvtVMUTaskMemoryCache.IsKernel]
//   - [IDvtVMUTaskMemoryCache.ProcRegionFileNameForAddress]
//   - [IDvtVMUTaskMemoryCache.TryPeekAtAddressOutPtr]
//   - [IDvtVMUTaskMemoryCache.TryMappingAddress]
//   - [IDvtVMUTaskMemoryCache.TaskPort]
//   - [IDvtVMUTaskMemoryCache._createOriginalSymbolOwnersWithPaths]
//   - [IDvtVMUTaskMemoryCache.InitWithCorePathOriginalBinaryPathsError]
//   - [IDvtVMUTaskMemoryCache.InitWithTask]
//   - [IDvtVMUTaskMemoryCache.MemoryRegions]
//   - [IDvtVMUTaskMemoryCache.RegionInfoBlock]
//   - [IDvtVMUTaskMemoryCache.SetRegionInfoBlock]
//   - [IDvtVMUTaskMemoryCache.PageSize]
type IDvtVMUTaskMemoryCache interface {
	objectivec.IObject

	// Topic: Methods

	MappingForAddressSizeError(address uint64, size uint64) (objectivec.IObject, error)
	MappingSliceForAddressSizeError(address uint64, size uint64) (objectivec.IObject, error)
	ExistingMappingForAddressSize(address uint64, size uint64) objectivec.IObject
	WithBytesFromAddressSizeBlock(address uint64, size uint64, block unsafe.Pointer)
	CopyBytesFromAddressSizeToError(address uint64, size uint64, to unsafe.Pointer) (bool, error)
	FlushMemoryCache()
	PrintMemoryCache()
	Dealloc()
	EnumerateMemoryCache(cache unsafe.Pointer)
	StartPeekingWithError() (bool, error)
	StopPeekingWithError() (bool, error)
	TaskIsTranslated() bool
	NsStringForUTF8StringAtAddress(address uint64) objectivec.IObject
	MappingSliceForStringAtAddress(address uint64) objectivec.IObject
	ReadPointerAtValue(at uint64, value *uint64) bool
	CopyRangeTo(range_ unsafe.Pointer, to unsafe.Pointer) bool
	GetCoreFileCPUType(cputype *int32) bool
	_kernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount(address uint64, size uint64, dispositions uint64, count *uint64) int
	MachVMPageRangeQueryWithAddressSizeDispositionsDispositionsCountError(address uint64, size uint64, dispositions uint64, count *uint64) (bool, error)
	MachVMRegionRecurseSubmapShortInfo64onAddressSizeNestingDepthInfo(address *uint64, size *uint64, depth *uint32, info unsafe.Pointer) bool
	MachVMRegionRecurseSubmapInfo64onAddressSizeNestingDepthInfoError(address *uint64, size *uint64, depth *uint32, info unsafe.Pointer) (bool, error)
	MachVMPurgableControlWithAddressControlState(address uint64, control int, state *int32) bool
	TaskThreadsWithListListCntError(list *uint32, cnt *uint32) (bool, error)
	ThreadGetStateWithFlavorOldStateOldStateCntError(state uint32, flavor int, state2 *uint32, cnt *uint32) (bool, error)
	GetPlatform(platform *uint32) bool
	IsSimulator() bool
	IsDriverKit() bool
	IsKernel() bool
	ProcRegionFileNameForAddress(address uint64) objectivec.IObject
	TryPeekAtAddressOutPtr(address uint64, ptr unsafe.Pointer) uint64
	TryMappingAddress(address uint64) objectivec.IObject
	TaskPort() uint32
	_createOriginalSymbolOwnersWithPaths(paths objectivec.IObject)
	InitWithCorePathOriginalBinaryPathsError(path objectivec.IObject, paths objectivec.IObject) (DvtVMUTaskMemoryCache, error)
	InitWithTask(task uint32) DvtVMUTaskMemoryCache
	MemoryRegions() unsafe.Pointer
	RegionInfoBlock() unsafe.Pointer
	SetRegionInfoBlock(value unsafe.Pointer)
	PageSize() uint64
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

func NewDVT_VMUTaskMemoryCacheWithCorePathOriginalBinaryPathsError(path objectivec.IObject, paths objectivec.IObject) (DvtVMUTaskMemoryCache, error) {
	var errorPtr objc.ID
	instance := getDvtVMUTaskMemoryCacheClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCorePath:originalBinaryPaths:error:"), path, paths, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DvtVMUTaskMemoryCache{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUTaskMemoryCache{}, objc.ErrInitFailed
	}
	return DvtVMUTaskMemoryCacheFromID(rv), nil
}

func NewDVT_VMUTaskMemoryCacheWithTask(task uint32) DvtVMUTaskMemoryCache {
	instance := getDvtVMUTaskMemoryCacheClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:"), task)
	return DvtVMUTaskMemoryCacheFromID(rv)
}

func (d DvtVMUTaskMemoryCache) MappingForAddressSizeError(address uint64, size uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](d.ID, objc.Sel("mappingForAddress:size:error:"), address, size, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (d DvtVMUTaskMemoryCache) MappingSliceForAddressSizeError(address uint64, size uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](d.ID, objc.Sel("mappingSliceForAddress:size:error:"), address, size, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (d DvtVMUTaskMemoryCache) ExistingMappingForAddressSize(address uint64, size uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("existingMappingForAddress:size:"), address, size)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTaskMemoryCache) WithBytesFromAddressSizeBlock(address uint64, size uint64, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("withBytesFromAddress:size:block:"), address, size, block)
}
func (d DvtVMUTaskMemoryCache) CopyBytesFromAddressSizeToError(address uint64, size uint64, to unsafe.Pointer) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](d.ID, objc.Sel("copyBytesFromAddress:size:to:error:"), address, size, to, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("copyBytesFromAddress:size:to:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DvtVMUTaskMemoryCache) FlushMemoryCache() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("flushMemoryCache"))
}
func (d DvtVMUTaskMemoryCache) PrintMemoryCache() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("printMemoryCache"))
}
func (d DvtVMUTaskMemoryCache) Dealloc() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dealloc"))
}
func (d DvtVMUTaskMemoryCache) EnumerateMemoryCache(cache unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("enumerateMemoryCache:"), cache)
}
func (d DvtVMUTaskMemoryCache) StartPeekingWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](d.ID, objc.Sel("startPeekingWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("startPeekingWithError: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DvtVMUTaskMemoryCache) StopPeekingWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](d.ID, objc.Sel("stopPeekingWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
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
func (d DvtVMUTaskMemoryCache) NsStringForUTF8StringAtAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("nsStringForUTF8StringAtAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTaskMemoryCache) MappingSliceForStringAtAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("mappingSliceForStringAtAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTaskMemoryCache) ReadPointerAtValue(at uint64, value *uint64) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("readPointerAt:value:"), at, unsafe.Pointer(value))
	return rv
}
func (d DvtVMUTaskMemoryCache) CopyRangeTo(range_ unsafe.Pointer, to unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("copyRange:to:"), range_, to)
	return rv
}
func (d DvtVMUTaskMemoryCache) GetCoreFileCPUType(cputype *int32) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("getCoreFileCPUType:"), cputype)
	return rv
}
func (d DvtVMUTaskMemoryCache) _kernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount(address uint64, size uint64, dispositions uint64, count *uint64) int {
	rv := objc.SendIfResponds[int](d.ID, objc.Sel("_kernelCorePageRangeQueryWithAddress:size:dispositions:dispositionsCount:"), address, size, dispositions, unsafe.Pointer(count))
	return rv
}

// KernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount is an exported wrapper for the private method _kernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount.
func (d DvtVMUTaskMemoryCache) KernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount(address uint64, size uint64, dispositions uint64, count *uint64) (int, error) {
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
func (d DvtVMUTaskMemoryCache) MachVMPageRangeQueryWithAddressSizeDispositionsDispositionsCountError(address uint64, size uint64, dispositions uint64, count *uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](d.ID, objc.Sel("machVMPageRangeQueryWithAddress:size:dispositions:dispositionsCount:error:"), address, size, dispositions, unsafe.Pointer(count), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("machVMPageRangeQueryWithAddress:size:dispositions:dispositionsCount:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DvtVMUTaskMemoryCache) MachVMRegionRecurseSubmapShortInfo64onAddressSizeNestingDepthInfo(address *uint64, size *uint64, depth *uint32, info unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("machVMRegionRecurseSubmapShortInfo64onAddress:size:nestingDepth:info:"), unsafe.Pointer(address), unsafe.Pointer(size), unsafe.Pointer(depth), info)
	return rv
}
func (d DvtVMUTaskMemoryCache) MachVMRegionRecurseSubmapInfo64onAddressSizeNestingDepthInfoError(address *uint64, size *uint64, depth *uint32, info unsafe.Pointer) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](d.ID, objc.Sel("machVMRegionRecurseSubmapInfo64onAddress:size:nestingDepth:info:error:"), unsafe.Pointer(address), unsafe.Pointer(size), unsafe.Pointer(depth), info, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("machVMRegionRecurseSubmapInfo64onAddress:size:nestingDepth:info:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DvtVMUTaskMemoryCache) MachVMPurgableControlWithAddressControlState(address uint64, control int, state *int32) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("machVMPurgableControlWithAddress:control:state:"), address, control, state)
	return rv
}
func (d DvtVMUTaskMemoryCache) TaskThreadsWithListListCntError(list *uint32, cnt *uint32) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](d.ID, objc.Sel("taskThreadsWithList:listCnt:error:"), unsafe.Pointer(list), unsafe.Pointer(cnt), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("taskThreadsWithList:listCnt:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DvtVMUTaskMemoryCache) ThreadGetStateWithFlavorOldStateOldStateCntError(state uint32, flavor int, state2 *uint32, cnt *uint32) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](d.ID, objc.Sel("threadGetState:withFlavor:oldState:oldStateCnt:error:"), state, flavor, unsafe.Pointer(state2), unsafe.Pointer(cnt), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("threadGetState:withFlavor:oldState:oldStateCnt:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DvtVMUTaskMemoryCache) GetPlatform(platform *uint32) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("getPlatform:"), unsafe.Pointer(platform))
	return rv
}
func (d DvtVMUTaskMemoryCache) IsSimulator() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isSimulator"))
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
func (d DvtVMUTaskMemoryCache) ProcRegionFileNameForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("procRegionFileNameForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTaskMemoryCache) TryPeekAtAddressOutPtr(address uint64, ptr unsafe.Pointer) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("tryPeekAtAddress:outPtr:"), address, ptr)
	return rv
}
func (d DvtVMUTaskMemoryCache) TryMappingAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("tryMappingAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUTaskMemoryCache) TaskPort() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("taskPort"))
	return rv
}
func (d DvtVMUTaskMemoryCache) _createOriginalSymbolOwnersWithPaths(paths objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_createOriginalSymbolOwnersWithPaths:"), paths)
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
func (d DvtVMUTaskMemoryCache) InitWithCorePathOriginalBinaryPathsError(path objectivec.IObject, paths objectivec.IObject) (DvtVMUTaskMemoryCache, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](d.ID, objc.Sel("initWithCorePath:originalBinaryPaths:error:"), path, paths, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return *new(DvtVMUTaskMemoryCache), foundation.NSErrorFrom(errorPtr)
	}
	return DvtVMUTaskMemoryCacheFromID(rv), nil

}
func (d DvtVMUTaskMemoryCache) InitWithTask(task uint32) DvtVMUTaskMemoryCache {
	rv := objc.SendIfResponds[DvtVMUTaskMemoryCache](d.ID, objc.Sel("initWithTask:"), task)
	return rv
}

func (_DvtVMUTaskMemoryCacheClass DvtVMUTaskMemoryCacheClass) TaskIs64Bit(bit uint32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DvtVMUTaskMemoryCacheClass.class), objc.Sel("taskIs64Bit:"), bit)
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
func (d DvtVMUTaskMemoryCache) RegionInfoBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("regionInfoBlock"))
	return rv
}
func (d DvtVMUTaskMemoryCache) SetRegionInfoBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRegionInfoBlock:"), value)
}
func (d DvtVMUTaskMemoryCache) PageSize() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("pageSize"))
	return rv
}
