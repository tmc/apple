// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUTaskMemoryCache] class.
var (
	_VMUTaskMemoryCacheClass     VMUTaskMemoryCacheClass
	_VMUTaskMemoryCacheClassOnce sync.Once
)

func getVMUTaskMemoryCacheClass() VMUTaskMemoryCacheClass {
	_VMUTaskMemoryCacheClassOnce.Do(func() {
		_VMUTaskMemoryCacheClass = VMUTaskMemoryCacheClass{class: objc.GetClass("VMUTaskMemoryCache")}
	})
	return _VMUTaskMemoryCacheClass
}

// GetVMUTaskMemoryCacheClass returns the class object for VMUTaskMemoryCache.
func GetVMUTaskMemoryCacheClass() VMUTaskMemoryCacheClass {
	return getVMUTaskMemoryCacheClass()
}

type VMUTaskMemoryCacheClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUTaskMemoryCacheClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUTaskMemoryCacheClass) Alloc() VMUTaskMemoryCache {
	rv := objc.SendIfResponds[VMUTaskMemoryCache](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUTaskMemoryCache.TryPeekAtAddressOutPtr]
//   - [VMUTaskMemoryCache.MachVMRegionRecurseSubmapShortInfo64onAddressSizeNestingDepthInfo]
//   - [VMUTaskMemoryCache.NsStringForUTF8StringAtAddress]
//   - [VMUTaskMemoryCache.TaskIsTranslated]
//   - [VMUTaskMemoryCache.CopyBytesFromAddressSizeToError]
//   - [VMUTaskMemoryCache.MappingForAddressSizeError]
//   - [VMUTaskMemoryCache.StopPeekingWithError]
//   - [VMUTaskMemoryCache.PrintMemoryCache]
//   - [VMUTaskMemoryCache.StartPeekingWithError]
//   - [VMUTaskMemoryCache.ReadPointerAtValue]
//   - [VMUTaskMemoryCache.ProcRegionFileNameForAddress]
//   - [VMUTaskMemoryCache.ExistingMappingForAddressSize]
//   - [VMUTaskMemoryCache._createOriginalSymbolOwnersWithPaths]
//   - [VMUTaskMemoryCache.IsKernel]
//   - [VMUTaskMemoryCache.TryMappingAddress]
//   - [VMUTaskMemoryCache.GetPlatform]
//   - [VMUTaskMemoryCache.MachVMRegionRecurseSubmapInfo64onAddressSizeNestingDepthInfoError]
//   - [VMUTaskMemoryCache.IsDriverKit]
//   - [VMUTaskMemoryCache.MappingSliceForStringAtAddress]
//   - [VMUTaskMemoryCache.MappingSliceForAddressSizeError]
//   - [VMUTaskMemoryCache.CopyRangeTo]
//   - [VMUTaskMemoryCache.IsSimulator]
//   - [VMUTaskMemoryCache._kernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount]
//   - [VMUTaskMemoryCache.WithBytesFromAddressSizeBlock]
//   - [VMUTaskMemoryCache.EnumerateMemoryCache]
//   - [VMUTaskMemoryCache.TaskThreadsWithListListCntError]
//   - [VMUTaskMemoryCache.ThreadGetStateWithFlavorOldStateOldStateCntError]
//   - [VMUTaskMemoryCache.FlushMemoryCache]
//   - [VMUTaskMemoryCache.TaskPort]
//   - [VMUTaskMemoryCache.Dealloc]
//   - [VMUTaskMemoryCache.GetCoreFileCPUType]
//   - [VMUTaskMemoryCache.MachVMPageRangeQueryWithAddressSizeDispositionsDispositionsCountError]
//   - [VMUTaskMemoryCache.MachVMPurgableControlWithAddressControlState]
//   - [VMUTaskMemoryCache.InitWithTask]
//   - [VMUTaskMemoryCache.InitWithCorePathOriginalBinaryPathsError]
//   - [VMUTaskMemoryCache.MemoryRegions]
//   - [VMUTaskMemoryCache.RegionInfoBlock]
//   - [VMUTaskMemoryCache.SetRegionInfoBlock]
//   - [VMUTaskMemoryCache.PageSize]
type VMUTaskMemoryCache struct {
	objectivec.Object
}

// VMUTaskMemoryCacheFromID constructs a [VMUTaskMemoryCache] from an objc.ID.
func VMUTaskMemoryCacheFromID(id objc.ID) VMUTaskMemoryCache {
	return VMUTaskMemoryCache{objectivec.Object{ID: id}}
}

// Ensure VMUTaskMemoryCache implements IVMUTaskMemoryCache.
var _ IVMUTaskMemoryCache = VMUTaskMemoryCache{}

// An interface definition for the [VMUTaskMemoryCache] class.
//
// # Methods
//
//   - [IVMUTaskMemoryCache.TryPeekAtAddressOutPtr]
//   - [IVMUTaskMemoryCache.MachVMRegionRecurseSubmapShortInfo64onAddressSizeNestingDepthInfo]
//   - [IVMUTaskMemoryCache.NsStringForUTF8StringAtAddress]
//   - [IVMUTaskMemoryCache.TaskIsTranslated]
//   - [IVMUTaskMemoryCache.CopyBytesFromAddressSizeToError]
//   - [IVMUTaskMemoryCache.MappingForAddressSizeError]
//   - [IVMUTaskMemoryCache.StopPeekingWithError]
//   - [IVMUTaskMemoryCache.PrintMemoryCache]
//   - [IVMUTaskMemoryCache.StartPeekingWithError]
//   - [IVMUTaskMemoryCache.ReadPointerAtValue]
//   - [IVMUTaskMemoryCache.ProcRegionFileNameForAddress]
//   - [IVMUTaskMemoryCache.ExistingMappingForAddressSize]
//   - [IVMUTaskMemoryCache._createOriginalSymbolOwnersWithPaths]
//   - [IVMUTaskMemoryCache.IsKernel]
//   - [IVMUTaskMemoryCache.TryMappingAddress]
//   - [IVMUTaskMemoryCache.GetPlatform]
//   - [IVMUTaskMemoryCache.MachVMRegionRecurseSubmapInfo64onAddressSizeNestingDepthInfoError]
//   - [IVMUTaskMemoryCache.IsDriverKit]
//   - [IVMUTaskMemoryCache.MappingSliceForStringAtAddress]
//   - [IVMUTaskMemoryCache.MappingSliceForAddressSizeError]
//   - [IVMUTaskMemoryCache.CopyRangeTo]
//   - [IVMUTaskMemoryCache.IsSimulator]
//   - [IVMUTaskMemoryCache._kernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount]
//   - [IVMUTaskMemoryCache.WithBytesFromAddressSizeBlock]
//   - [IVMUTaskMemoryCache.EnumerateMemoryCache]
//   - [IVMUTaskMemoryCache.TaskThreadsWithListListCntError]
//   - [IVMUTaskMemoryCache.ThreadGetStateWithFlavorOldStateOldStateCntError]
//   - [IVMUTaskMemoryCache.FlushMemoryCache]
//   - [IVMUTaskMemoryCache.TaskPort]
//   - [IVMUTaskMemoryCache.Dealloc]
//   - [IVMUTaskMemoryCache.GetCoreFileCPUType]
//   - [IVMUTaskMemoryCache.MachVMPageRangeQueryWithAddressSizeDispositionsDispositionsCountError]
//   - [IVMUTaskMemoryCache.MachVMPurgableControlWithAddressControlState]
//   - [IVMUTaskMemoryCache.InitWithTask]
//   - [IVMUTaskMemoryCache.InitWithCorePathOriginalBinaryPathsError]
//   - [IVMUTaskMemoryCache.MemoryRegions]
//   - [IVMUTaskMemoryCache.RegionInfoBlock]
//   - [IVMUTaskMemoryCache.SetRegionInfoBlock]
//   - [IVMUTaskMemoryCache.PageSize]
type IVMUTaskMemoryCache interface {
	objectivec.IObject

	// Topic: Methods

	TryPeekAtAddressOutPtr(address uint64, ptr unsafe.Pointer) uint64
	MachVMRegionRecurseSubmapShortInfo64onAddressSizeNestingDepthInfo(address *uint64, size *uint64, depth *uint32, info unsafe.Pointer) bool
	NsStringForUTF8StringAtAddress(address uint64) objectivec.IObject
	TaskIsTranslated() bool
	CopyBytesFromAddressSizeToError(address uint64, size uint64, to unsafe.Pointer) (bool, error)
	MappingForAddressSizeError(address uint64, size uint64) (objectivec.IObject, error)
	StopPeekingWithError() (bool, error)
	PrintMemoryCache()
	StartPeekingWithError() (bool, error)
	ReadPointerAtValue(at uint64, value *uint64) bool
	ProcRegionFileNameForAddress(address uint64) objectivec.IObject
	ExistingMappingForAddressSize(address uint64, size uint64) objectivec.IObject
	_createOriginalSymbolOwnersWithPaths(paths objectivec.IObject)
	IsKernel() bool
	TryMappingAddress(address uint64) objectivec.IObject
	GetPlatform(platform *uint32) bool
	MachVMRegionRecurseSubmapInfo64onAddressSizeNestingDepthInfoError(address *uint64, size *uint64, depth *uint32, info unsafe.Pointer) (bool, error)
	IsDriverKit() bool
	MappingSliceForStringAtAddress(address uint64) objectivec.IObject
	MappingSliceForAddressSizeError(address uint64, size uint64) (objectivec.IObject, error)
	CopyRangeTo(range_ unsafe.Pointer, to unsafe.Pointer) bool
	IsSimulator() bool
	_kernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount(address uint64, size uint64, dispositions uint64, count *uint64) int
	WithBytesFromAddressSizeBlock(address uint64, size uint64, block unsafe.Pointer)
	EnumerateMemoryCache(cache unsafe.Pointer)
	TaskThreadsWithListListCntError(list *uint32, cnt *uint32) (bool, error)
	ThreadGetStateWithFlavorOldStateOldStateCntError(state uint32, flavor int, state2 *uint32, cnt *uint32) (bool, error)
	FlushMemoryCache()
	TaskPort() uint32
	Dealloc()
	GetCoreFileCPUType(cputype *int32) bool
	MachVMPageRangeQueryWithAddressSizeDispositionsDispositionsCountError(address uint64, size uint64, dispositions uint64, count *uint64) (bool, error)
	MachVMPurgableControlWithAddressControlState(address uint64, control int, state *int32) bool
	InitWithTask(task uint32) VMUTaskMemoryCache
	InitWithCorePathOriginalBinaryPathsError(path objectivec.IObject, paths objectivec.IObject) (VMUTaskMemoryCache, error)
	MemoryRegions() unsafe.Pointer
	RegionInfoBlock() unsafe.Pointer
	SetRegionInfoBlock(value unsafe.Pointer)
	PageSize() uint64
}

// Init initializes the instance.
func (v VMUTaskMemoryCache) Init() VMUTaskMemoryCache {
	rv := objc.SendIfResponds[VMUTaskMemoryCache](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUTaskMemoryCache) Autorelease() VMUTaskMemoryCache {
	rv := objc.SendIfResponds[VMUTaskMemoryCache](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUTaskMemoryCache creates a new VMUTaskMemoryCache instance.
func NewVMUTaskMemoryCache() VMUTaskMemoryCache {
	class := getVMUTaskMemoryCacheClass()
	rv := objc.SendIfResponds[VMUTaskMemoryCache](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUTaskMemoryCacheWithCorePathOriginalBinaryPathsError(path objectivec.IObject, paths objectivec.IObject) (VMUTaskMemoryCache, error) {
	var errorPtr objc.ID
	instance := getVMUTaskMemoryCacheClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCorePath:originalBinaryPaths:error:"), path, paths, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return VMUTaskMemoryCache{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VMUTaskMemoryCache{}, objc.ErrInitFailed
	}
	return VMUTaskMemoryCacheFromID(rv), nil
}

func NewVMUTaskMemoryCacheWithTask(task uint32) VMUTaskMemoryCache {
	instance := getVMUTaskMemoryCacheClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:"), task)
	return VMUTaskMemoryCacheFromID(rv)
}

func (v VMUTaskMemoryCache) TryPeekAtAddressOutPtr(address uint64, ptr unsafe.Pointer) uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("tryPeekAtAddress:outPtr:"), address, ptr)
	return rv
}
func (v VMUTaskMemoryCache) MachVMRegionRecurseSubmapShortInfo64onAddressSizeNestingDepthInfo(address *uint64, size *uint64, depth *uint32, info unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("machVMRegionRecurseSubmapShortInfo64onAddress:size:nestingDepth:info:"), unsafe.Pointer(address), unsafe.Pointer(size), unsafe.Pointer(depth), info)
	return rv
}
func (v VMUTaskMemoryCache) NsStringForUTF8StringAtAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("nsStringForUTF8StringAtAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUTaskMemoryCache) TaskIsTranslated() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("taskIsTranslated"))
	return rv
}
func (v VMUTaskMemoryCache) CopyBytesFromAddressSizeToError(address uint64, size uint64, to unsafe.Pointer) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](v.ID, objc.Sel("copyBytesFromAddress:size:to:error:"), address, size, to, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("copyBytesFromAddress:size:to:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (v VMUTaskMemoryCache) MappingForAddressSizeError(address uint64, size uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](v.ID, objc.Sel("mappingForAddress:size:error:"), address, size, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (v VMUTaskMemoryCache) StopPeekingWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](v.ID, objc.Sel("stopPeekingWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("stopPeekingWithError: returned NO with nil NSError")
	}
	return rv, nil

}
func (v VMUTaskMemoryCache) PrintMemoryCache() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("printMemoryCache"))
}
func (v VMUTaskMemoryCache) StartPeekingWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](v.ID, objc.Sel("startPeekingWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("startPeekingWithError: returned NO with nil NSError")
	}
	return rv, nil

}
func (v VMUTaskMemoryCache) ReadPointerAtValue(at uint64, value *uint64) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("readPointerAt:value:"), at, unsafe.Pointer(value))
	return rv
}
func (v VMUTaskMemoryCache) ProcRegionFileNameForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("procRegionFileNameForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUTaskMemoryCache) ExistingMappingForAddressSize(address uint64, size uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("existingMappingForAddress:size:"), address, size)
	return objectivec.Object{ID: rv}
}
func (v VMUTaskMemoryCache) _createOriginalSymbolOwnersWithPaths(paths objectivec.IObject) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_createOriginalSymbolOwnersWithPaths:"), paths)
}

// CreateOriginalSymbolOwnersWithPaths is an exported wrapper for the private method _createOriginalSymbolOwnersWithPaths.
func (v VMUTaskMemoryCache) CreateOriginalSymbolOwnersWithPaths(paths objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_createOriginalSymbolOwnersWithPaths:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_createOriginalSymbolOwnersWithPaths:"}
		return err
	}
	v._createOriginalSymbolOwnersWithPaths(paths)
	return nil
}

// CanCreateOriginalSymbolOwnersWithPaths reports whether the receiver responds to the private selector _createOriginalSymbolOwnersWithPaths:.
func (v VMUTaskMemoryCache) CanCreateOriginalSymbolOwnersWithPaths() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_createOriginalSymbolOwnersWithPaths:"))
}
func (v VMUTaskMemoryCache) IsKernel() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isKernel"))
	return rv
}
func (v VMUTaskMemoryCache) TryMappingAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("tryMappingAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUTaskMemoryCache) GetPlatform(platform *uint32) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("getPlatform:"), unsafe.Pointer(platform))
	return rv
}
func (v VMUTaskMemoryCache) MachVMRegionRecurseSubmapInfo64onAddressSizeNestingDepthInfoError(address *uint64, size *uint64, depth *uint32, info unsafe.Pointer) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](v.ID, objc.Sel("machVMRegionRecurseSubmapInfo64onAddress:size:nestingDepth:info:error:"), unsafe.Pointer(address), unsafe.Pointer(size), unsafe.Pointer(depth), info, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("machVMRegionRecurseSubmapInfo64onAddress:size:nestingDepth:info:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (v VMUTaskMemoryCache) IsDriverKit() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isDriverKit"))
	return rv
}
func (v VMUTaskMemoryCache) MappingSliceForStringAtAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("mappingSliceForStringAtAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUTaskMemoryCache) MappingSliceForAddressSizeError(address uint64, size uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](v.ID, objc.Sel("mappingSliceForAddress:size:error:"), address, size, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (v VMUTaskMemoryCache) CopyRangeTo(range_ unsafe.Pointer, to unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("copyRange:to:"), range_, to)
	return rv
}
func (v VMUTaskMemoryCache) IsSimulator() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isSimulator"))
	return rv
}
func (v VMUTaskMemoryCache) _kernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount(address uint64, size uint64, dispositions uint64, count *uint64) int {
	rv := objc.SendIfResponds[int](v.ID, objc.Sel("_kernelCorePageRangeQueryWithAddress:size:dispositions:dispositionsCount:"), address, size, dispositions, unsafe.Pointer(count))
	return rv
}

// KernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount is an exported wrapper for the private method _kernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount.
func (v VMUTaskMemoryCache) KernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount(address uint64, size uint64, dispositions uint64, count *uint64) (int, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_kernelCorePageRangeQueryWithAddress:size:dispositions:dispositionsCount:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_kernelCorePageRangeQueryWithAddress:size:dispositions:dispositionsCount:"}
		return 0, err
	}
	return v._kernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount(address, size, dispositions, count), nil
}

// CanKernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount reports whether the receiver responds to the private selector _kernelCorePageRangeQueryWithAddress:size:dispositions:dispositionsCount:.
func (v VMUTaskMemoryCache) CanKernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_kernelCorePageRangeQueryWithAddress:size:dispositions:dispositionsCount:"))
}
func (v VMUTaskMemoryCache) WithBytesFromAddressSizeBlock(address uint64, size uint64, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("withBytesFromAddress:size:block:"), address, size, block)
}
func (v VMUTaskMemoryCache) EnumerateMemoryCache(cache unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("enumerateMemoryCache:"), cache)
}
func (v VMUTaskMemoryCache) TaskThreadsWithListListCntError(list *uint32, cnt *uint32) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](v.ID, objc.Sel("taskThreadsWithList:listCnt:error:"), unsafe.Pointer(list), unsafe.Pointer(cnt), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("taskThreadsWithList:listCnt:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (v VMUTaskMemoryCache) ThreadGetStateWithFlavorOldStateOldStateCntError(state uint32, flavor int, state2 *uint32, cnt *uint32) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](v.ID, objc.Sel("threadGetState:withFlavor:oldState:oldStateCnt:error:"), state, flavor, unsafe.Pointer(state2), unsafe.Pointer(cnt), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("threadGetState:withFlavor:oldState:oldStateCnt:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (v VMUTaskMemoryCache) FlushMemoryCache() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("flushMemoryCache"))
}
func (v VMUTaskMemoryCache) TaskPort() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("taskPort"))
	return rv
}
func (v VMUTaskMemoryCache) Dealloc() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("dealloc"))
}
func (v VMUTaskMemoryCache) GetCoreFileCPUType(cputype *int32) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("getCoreFileCPUType:"), cputype)
	return rv
}
func (v VMUTaskMemoryCache) MachVMPageRangeQueryWithAddressSizeDispositionsDispositionsCountError(address uint64, size uint64, dispositions uint64, count *uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](v.ID, objc.Sel("machVMPageRangeQueryWithAddress:size:dispositions:dispositionsCount:error:"), address, size, dispositions, unsafe.Pointer(count), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("machVMPageRangeQueryWithAddress:size:dispositions:dispositionsCount:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (v VMUTaskMemoryCache) MachVMPurgableControlWithAddressControlState(address uint64, control int, state *int32) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("machVMPurgableControlWithAddress:control:state:"), address, control, state)
	return rv
}
func (v VMUTaskMemoryCache) InitWithTask(task uint32) VMUTaskMemoryCache {
	rv := objc.SendIfResponds[VMUTaskMemoryCache](v.ID, objc.Sel("initWithTask:"), task)
	return rv
}
func (v VMUTaskMemoryCache) InitWithCorePathOriginalBinaryPathsError(path objectivec.IObject, paths objectivec.IObject) (VMUTaskMemoryCache, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](v.ID, objc.Sel("initWithCorePath:originalBinaryPaths:error:"), path, paths, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return VMUTaskMemoryCache{}, foundation.NSErrorFrom(errorPtr)
	}
	return VMUTaskMemoryCacheFromID(rv), nil

}

func (_VMUTaskMemoryCacheClass VMUTaskMemoryCacheClass) TaskIs64Bit(bit uint32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_VMUTaskMemoryCacheClass.class), objc.Sel("taskIs64Bit:"), bit)
	return rv
}
func (_VMUTaskMemoryCacheClass VMUTaskMemoryCacheClass) TaskMemoryCacheForTask(task uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUTaskMemoryCacheClass.class), objc.Sel("taskMemoryCacheForTask:"), task)
	return objectivec.Object{ID: rv}
}

func (v VMUTaskMemoryCache) MemoryRegions() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("memoryRegions"))
	return rv
}
func (v VMUTaskMemoryCache) RegionInfoBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("regionInfoBlock"))
	return rv
}
func (v VMUTaskMemoryCache) SetRegionInfoBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setRegionInfoBlock:"), value)
}
func (v VMUTaskMemoryCache) PageSize() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("pageSize"))
	return rv
}
