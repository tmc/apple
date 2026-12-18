// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"context"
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
//   - [VMUTaskMemoryCache._createOriginalSymbolOwnersWithPaths]
//   - [VMUTaskMemoryCache._kernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount]
//   - [VMUTaskMemoryCache.CopyBytesFromAddressSizeToError]
//   - [VMUTaskMemoryCache.CopyRangeTo]
//   - [VMUTaskMemoryCache.EnumerateMemoryCache]
//   - [VMUTaskMemoryCache.ExistingMappingForAddressSize]
//   - [VMUTaskMemoryCache.FlushMemoryCache]
//   - [VMUTaskMemoryCache.GetCoreFileCPUType]
//   - [VMUTaskMemoryCache.GetPlatform]
//   - [VMUTaskMemoryCache.IsDriverKit]
//   - [VMUTaskMemoryCache.IsKernel]
//   - [VMUTaskMemoryCache.IsSimulator]
//   - [VMUTaskMemoryCache.MachVMPageRangeQueryWithAddressSizeDispositionsDispositionsCountError]
//   - [VMUTaskMemoryCache.MachVMPurgableControlWithAddressControlState]
//   - [VMUTaskMemoryCache.MachVMRegionRecurseSubmapInfo64onAddressSizeNestingDepthInfoError]
//   - [VMUTaskMemoryCache.MachVMRegionRecurseSubmapShortInfo64onAddressSizeNestingDepthInfo]
//   - [VMUTaskMemoryCache.MappingForAddressSizeError]
//   - [VMUTaskMemoryCache.MappingSliceForAddressSizeError]
//   - [VMUTaskMemoryCache.MappingSliceForStringAtAddress]
//   - [VMUTaskMemoryCache.MemoryRegions]
//   - [VMUTaskMemoryCache.NsStringForUTF8StringAtAddress]
//   - [VMUTaskMemoryCache.PageSize]
//   - [VMUTaskMemoryCache.PrintMemoryCache]
//   - [VMUTaskMemoryCache.ProcRegionFileNameForAddress]
//   - [VMUTaskMemoryCache.ReadPointerAtValue]
//   - [VMUTaskMemoryCache.SetRegionInfoBlock]
//   - [VMUTaskMemoryCache.StartPeekingWithError]
//   - [VMUTaskMemoryCache.StopPeekingWithError]
//   - [VMUTaskMemoryCache.TaskIsTranslated]
//   - [VMUTaskMemoryCache.TaskPort]
//   - [VMUTaskMemoryCache.TaskThreadsWithListListCntError]
//   - [VMUTaskMemoryCache.ThreadGetStateWithFlavorOldStateOldStateCntError]
//   - [VMUTaskMemoryCache.TryMappingAddress]
//   - [VMUTaskMemoryCache.TryPeekAtAddressOutPtr]
//   - [VMUTaskMemoryCache.WithBytesFromAddressSizeBlock]
//   - [VMUTaskMemoryCache.InitWithCorePathOriginalBinaryPathsError]
//   - [VMUTaskMemoryCache.InitWithTask]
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
//   - [IVMUTaskMemoryCache._createOriginalSymbolOwnersWithPaths]
//   - [IVMUTaskMemoryCache._kernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount]
//   - [IVMUTaskMemoryCache.CopyBytesFromAddressSizeToError]
//   - [IVMUTaskMemoryCache.CopyRangeTo]
//   - [IVMUTaskMemoryCache.EnumerateMemoryCache]
//   - [IVMUTaskMemoryCache.ExistingMappingForAddressSize]
//   - [IVMUTaskMemoryCache.FlushMemoryCache]
//   - [IVMUTaskMemoryCache.GetCoreFileCPUType]
//   - [IVMUTaskMemoryCache.GetPlatform]
//   - [IVMUTaskMemoryCache.IsDriverKit]
//   - [IVMUTaskMemoryCache.IsKernel]
//   - [IVMUTaskMemoryCache.IsSimulator]
//   - [IVMUTaskMemoryCache.MachVMPageRangeQueryWithAddressSizeDispositionsDispositionsCountError]
//   - [IVMUTaskMemoryCache.MachVMPurgableControlWithAddressControlState]
//   - [IVMUTaskMemoryCache.MachVMRegionRecurseSubmapInfo64onAddressSizeNestingDepthInfoError]
//   - [IVMUTaskMemoryCache.MachVMRegionRecurseSubmapShortInfo64onAddressSizeNestingDepthInfo]
//   - [IVMUTaskMemoryCache.MappingForAddressSizeError]
//   - [IVMUTaskMemoryCache.MappingSliceForAddressSizeError]
//   - [IVMUTaskMemoryCache.MappingSliceForStringAtAddress]
//   - [IVMUTaskMemoryCache.MemoryRegions]
//   - [IVMUTaskMemoryCache.NsStringForUTF8StringAtAddress]
//   - [IVMUTaskMemoryCache.PageSize]
//   - [IVMUTaskMemoryCache.PrintMemoryCache]
//   - [IVMUTaskMemoryCache.ProcRegionFileNameForAddress]
//   - [IVMUTaskMemoryCache.ReadPointerAtValue]
//   - [IVMUTaskMemoryCache.SetRegionInfoBlock]
//   - [IVMUTaskMemoryCache.StartPeekingWithError]
//   - [IVMUTaskMemoryCache.StopPeekingWithError]
//   - [IVMUTaskMemoryCache.TaskIsTranslated]
//   - [IVMUTaskMemoryCache.TaskPort]
//   - [IVMUTaskMemoryCache.TaskThreadsWithListListCntError]
//   - [IVMUTaskMemoryCache.ThreadGetStateWithFlavorOldStateOldStateCntError]
//   - [IVMUTaskMemoryCache.TryMappingAddress]
//   - [IVMUTaskMemoryCache.TryPeekAtAddressOutPtr]
//   - [IVMUTaskMemoryCache.WithBytesFromAddressSizeBlock]
//   - [IVMUTaskMemoryCache.InitWithCorePathOriginalBinaryPathsError]
//   - [IVMUTaskMemoryCache.InitWithTask]
type IVMUTaskMemoryCache interface {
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
	InitWithCorePathOriginalBinaryPathsError(path objectivec.IObject, paths objectivec.IObject) (VMUTaskMemoryCache, error)
	InitWithTask(task uint32) VMUTaskMemoryCache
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
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCorePath:originalBinaryPaths:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUTaskMemoryCache{}, &objc.UnrecognizedSelectorError{Selector: "initWithCorePath:originalBinaryPaths:error:"}
	}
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
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUTaskMemoryCache{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:"), task)
	return VMUTaskMemoryCacheFromID(rv)
}

func (v VMUTaskMemoryCache) _createOriginalSymbolOwnersWithPaths(paths objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_createOriginalSymbolOwnersWithPaths:"), paths)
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
func (v VMUTaskMemoryCache) _kernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount(address uint64, size uint64, dispositions uint64, count *uint64) int32 {
	rv := objc.SendIfResponds[int32](v.ID, objc.Sel("_kernelCorePageRangeQueryWithAddress:size:dispositions:dispositionsCount:"), address, size, dispositions, unsafe.Pointer(count))
	return rv
}

// KernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount is an exported wrapper for the private method _kernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount.
func (v VMUTaskMemoryCache) KernelCorePageRangeQueryWithAddressSizeDispositionsDispositionsCount(address uint64, size uint64, dispositions uint64, count *uint64) (int32, error) {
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
func (v VMUTaskMemoryCache) CopyBytesFromAddressSizeToError(address uint64, size uint64, to unsafe.Pointer) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("copyBytesFromAddress:size:to:error:"), address, size, to, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("copyBytesFromAddress:size:to:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (v VMUTaskMemoryCache) CopyRangeTo(range_ VMURange, to unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("copyRange:to:"), range_, to)
	return rv
}
func (v VMUTaskMemoryCache) EnumerateMemoryCache(cache VoidHandler) {
	_block0, _ := NewVoidBlock(cache)
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("enumerateMemoryCache:"), _block0)
}
func (v VMUTaskMemoryCache) ExistingMappingForAddressSize(address uint64, size uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("existingMappingForAddress:size:"), address, size)
	return objectivec.Object{ID: rv}
}
func (v VMUTaskMemoryCache) FlushMemoryCache() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("flushMemoryCache"))
}
func (v VMUTaskMemoryCache) GetCoreFileCPUType() (int, bool) {
	var cPUType int
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("getCoreFileCPUType:"), unsafe.Pointer(&cPUType))
	return cPUType, rv
}
func (v VMUTaskMemoryCache) GetPlatform(platform *uint32) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("getPlatform:"), unsafe.Pointer(platform))
	return rv
}
func (v VMUTaskMemoryCache) IsDriverKit() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isDriverKit"))
	return rv
}
func (v VMUTaskMemoryCache) IsKernel() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isKernel"))
	return rv
}
func (v VMUTaskMemoryCache) IsSimulator() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isSimulator"))
	return rv
}
func (v VMUTaskMemoryCache) MachVMPageRangeQueryWithAddressSizeDispositionsDispositionsCountError(address uint64, size uint64, dispositions uint64) (uint64, error) {
	var count uint64
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("machVMPageRangeQueryWithAddress:size:dispositions:dispositionsCount:error:"), address, size, dispositions, unsafe.Pointer(&count), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return 0, errors.New("machVMPageRangeQueryWithAddress:size:dispositions:dispositionsCount:error: returned NO with nil NSError")
	}
	return count, nil
}
func (v VMUTaskMemoryCache) MachVMPurgableControlWithAddressControlState(address uint64, control int) (int, bool) {
	var state int
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("machVMPurgableControlWithAddress:control:state:"), address, control, unsafe.Pointer(&state))
	return state, rv
}
func (v VMUTaskMemoryCache) MachVMRegionRecurseSubmapInfo64onAddressSizeNestingDepthInfoError(depth *uint32, info *VmRegionSubmapInfo64) (uint64, uint64, error) {
	var address uint64
	var size uint64
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("machVMRegionRecurseSubmapInfo64onAddress:size:nestingDepth:info:error:"), unsafe.Pointer(&address), unsafe.Pointer(&size), depth, info, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, 0, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return 0, 0, errors.New("machVMRegionRecurseSubmapInfo64onAddress:size:nestingDepth:info:error: returned NO with nil NSError")
	}
	return address, size, nil
}
func (v VMUTaskMemoryCache) MachVMRegionRecurseSubmapShortInfo64onAddressSizeNestingDepthInfo(depth *uint32, info *VmRegionSubmapShortInfo64) (uint64, uint64, bool) {
	var address uint64
	var size uint64
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("machVMRegionRecurseSubmapShortInfo64onAddress:size:nestingDepth:info:"), unsafe.Pointer(&address), unsafe.Pointer(&size), depth, info)
	return address, size, rv
}
func (v VMUTaskMemoryCache) MappingForAddressSizeError(address uint64, size uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("mappingForAddress:size:error:"), address, size, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (v VMUTaskMemoryCache) MappingSliceForAddressSizeError(address uint64, size uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("mappingSliceForAddress:size:error:"), address, size, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (v VMUTaskMemoryCache) MappingSliceForStringAtAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("mappingSliceForStringAtAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUTaskMemoryCache) NsStringForUTF8StringAtAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("nsStringForUTF8StringAtAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUTaskMemoryCache) PrintMemoryCache() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("printMemoryCache"))
}
func (v VMUTaskMemoryCache) ProcRegionFileNameForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("procRegionFileNameForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUTaskMemoryCache) ReadPointerAtValue(at uint64) (uint64, bool) {
	var value uint64
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("readPointerAt:value:"), at, unsafe.Pointer(&value))
	return value, rv
}

var _vmutaskmemorycache_setregioninfoblock_p0_key byte

func (v VMUTaskMemoryCache) SetRegionInfoBlock(block VoidHandler) {
	_block0, _ := NewVoidBlock(block)
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setRegionInfoBlock:"), _block0)
}
func (v VMUTaskMemoryCache) StartPeekingWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("startPeekingWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("startPeekingWithError: returned NO with nil NSError")
	}
	return rv, nil

}
func (v VMUTaskMemoryCache) StopPeekingWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("stopPeekingWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("stopPeekingWithError: returned NO with nil NSError")
	}
	return rv, nil

}
func (v VMUTaskMemoryCache) TaskIsTranslated() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("taskIsTranslated"))
	return rv
}
func (v VMUTaskMemoryCache) TaskPort() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("taskPort"))
	return rv
}
func (v VMUTaskMemoryCache) TaskThreadsWithListListCntError(list **uint32, cnt *uint32) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("taskThreadsWithList:listCnt:error:"), unsafe.Pointer(list), unsafe.Pointer(cnt), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("taskThreadsWithList:listCnt:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (v VMUTaskMemoryCache) ThreadGetStateWithFlavorOldStateOldStateCntError(state uint32, flavor int32, state2 *uint32, cnt *uint32) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("threadGetState:withFlavor:oldState:oldStateCnt:error:"), state, flavor, unsafe.Pointer(state2), unsafe.Pointer(cnt), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("threadGetState:withFlavor:oldState:oldStateCnt:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (v VMUTaskMemoryCache) TryMappingAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("tryMappingAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUTaskMemoryCache) TryPeekAtAddressOutPtr(address uint64, ptr unsafe.Pointer) uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("tryPeekAtAddress:outPtr:"), address, ptr)
	return rv
}
func (v VMUTaskMemoryCache) WithBytesFromAddressSizeBlock(address uint64, size uint64, block VoidHandler) {
	_block2, _ := NewVoidBlock(block)
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("withBytesFromAddress:size:block:"), address, size, _block2)
}
func (v VMUTaskMemoryCache) InitWithCorePathOriginalBinaryPathsError(path objectivec.IObject, paths objectivec.IObject) (VMUTaskMemoryCache, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("initWithCorePath:originalBinaryPaths:error:"), path, paths, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return VMUTaskMemoryCache{}, foundation.NSErrorFrom(errorPtr)
	}
	return VMUTaskMemoryCacheFromID(rv), nil

}
func (v VMUTaskMemoryCache) InitWithTask(task uint32) VMUTaskMemoryCache {
	rv := objc.SendIfResponds[VMUTaskMemoryCache](v.ID, objc.Sel("initWithTask:"), task)
	return rv
}

func (_VMUTaskMemoryCacheClass VMUTaskMemoryCacheClass) TaskIs64Bit(is64Bit uint32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_VMUTaskMemoryCacheClass.class), objc.Sel("taskIs64Bit:"), is64Bit)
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
func (v VMUTaskMemoryCache) PageSize() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("pageSize"))
	return rv
}

// EnumerateMemoryCacheSync is a synchronous wrapper around [VMUTaskMemoryCache.EnumerateMemoryCache].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUTaskMemoryCache) EnumerateMemoryCacheSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	v.EnumerateMemoryCache(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SetRegionInfoBlockSync is a synchronous wrapper around [VMUTaskMemoryCache.SetRegionInfoBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUTaskMemoryCache) SetRegionInfoBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	v.SetRegionInfoBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// WithBytesFromAddressSizeBlockSync is a synchronous wrapper around [VMUTaskMemoryCache.WithBytesFromAddressSizeBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VMUTaskMemoryCache) WithBytesFromAddressSizeBlockSync(ctx context.Context, address uint64, size uint64) error {
	done := make(chan struct{}, 1)
	v.WithBytesFromAddressSizeBlock(address, size, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
