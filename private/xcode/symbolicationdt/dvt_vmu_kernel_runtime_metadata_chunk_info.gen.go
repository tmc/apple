// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUKernelRuntimeMetadataChunkInfo] class.
var (
	_DvtVMUKernelRuntimeMetadataChunkInfoClass     DvtVMUKernelRuntimeMetadataChunkInfoClass
	_DvtVMUKernelRuntimeMetadataChunkInfoClassOnce sync.Once
)

func getDvtVMUKernelRuntimeMetadataChunkInfoClass() DvtVMUKernelRuntimeMetadataChunkInfoClass {
	_DvtVMUKernelRuntimeMetadataChunkInfoClassOnce.Do(func() {
		_DvtVMUKernelRuntimeMetadataChunkInfoClass = DvtVMUKernelRuntimeMetadataChunkInfoClass{class: objc.GetClass("DVT_VMUKernelRuntimeMetadataChunkInfo")}
	})
	return _DvtVMUKernelRuntimeMetadataChunkInfoClass
}

// GetDvtVMUKernelRuntimeMetadataChunkInfoClass returns the class object for DVT_VMUKernelRuntimeMetadataChunkInfo.
func GetDvtVMUKernelRuntimeMetadataChunkInfoClass() DvtVMUKernelRuntimeMetadataChunkInfoClass {
	return getDvtVMUKernelRuntimeMetadataChunkInfoClass()
}

type DvtVMUKernelRuntimeMetadataChunkInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUKernelRuntimeMetadataChunkInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUKernelRuntimeMetadataChunkInfoClass) Alloc() DvtVMUKernelRuntimeMetadataChunkInfo {
	rv := objc.SendIfResponds[DvtVMUKernelRuntimeMetadataChunkInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DvtVMUKernelRuntimeMetadataChunkInfo struct {
	objectivec.Object
}

// DvtVMUKernelRuntimeMetadataChunkInfoFromID constructs a [DvtVMUKernelRuntimeMetadataChunkInfo] from an objc.ID.
func DvtVMUKernelRuntimeMetadataChunkInfoFromID(id objc.ID) DvtVMUKernelRuntimeMetadataChunkInfo {
	return DvtVMUKernelRuntimeMetadataChunkInfo{objectivec.Object{ID: id}}
}

// DVT_VMUKernelRuntimeMetadataChunkInfoFromID is an alias for [DvtVMUKernelRuntimeMetadataChunkInfoFromID] for cross-framework compatibility.
func DVT_VMUKernelRuntimeMetadataChunkInfoFromID(id objc.ID) DvtVMUKernelRuntimeMetadataChunkInfo {
	return DvtVMUKernelRuntimeMetadataChunkInfoFromID(id)
}

// Ensure DvtVMUKernelRuntimeMetadataChunkInfo implements IDvtVMUKernelRuntimeMetadataChunkInfo.
var _ IDvtVMUKernelRuntimeMetadataChunkInfo = DvtVMUKernelRuntimeMetadataChunkInfo{}

// An interface definition for the [DvtVMUKernelRuntimeMetadataChunkInfo] class.
type IDvtVMUKernelRuntimeMetadataChunkInfo interface {
	objectivec.IObject
}

// Init initializes the instance.
func (d DvtVMUKernelRuntimeMetadataChunkInfo) Init() DvtVMUKernelRuntimeMetadataChunkInfo {
	rv := objc.SendIfResponds[DvtVMUKernelRuntimeMetadataChunkInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUKernelRuntimeMetadataChunkInfo) Autorelease() DvtVMUKernelRuntimeMetadataChunkInfo {
	rv := objc.SendIfResponds[DvtVMUKernelRuntimeMetadataChunkInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUKernelRuntimeMetadataChunkInfo creates a new DvtVMUKernelRuntimeMetadataChunkInfo instance.
func NewDvtVMUKernelRuntimeMetadataChunkInfo() DvtVMUKernelRuntimeMetadataChunkInfo {
	class := getDvtVMUKernelRuntimeMetadataChunkInfoClass()
	rv := objc.SendIfResponds[DvtVMUKernelRuntimeMetadataChunkInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}
