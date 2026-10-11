// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUKernelRuntimeMetadataChunkInfo] class.
var (
	_VMUKernelRuntimeMetadataChunkInfoClass     VMUKernelRuntimeMetadataChunkInfoClass
	_VMUKernelRuntimeMetadataChunkInfoClassOnce sync.Once
)

func getVMUKernelRuntimeMetadataChunkInfoClass() VMUKernelRuntimeMetadataChunkInfoClass {
	_VMUKernelRuntimeMetadataChunkInfoClassOnce.Do(func() {
		_VMUKernelRuntimeMetadataChunkInfoClass = VMUKernelRuntimeMetadataChunkInfoClass{class: objc.GetClass("VMUKernelRuntimeMetadataChunkInfo")}
	})
	return _VMUKernelRuntimeMetadataChunkInfoClass
}

// GetVMUKernelRuntimeMetadataChunkInfoClass returns the class object for VMUKernelRuntimeMetadataChunkInfo.
func GetVMUKernelRuntimeMetadataChunkInfoClass() VMUKernelRuntimeMetadataChunkInfoClass {
	return getVMUKernelRuntimeMetadataChunkInfoClass()
}

type VMUKernelRuntimeMetadataChunkInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUKernelRuntimeMetadataChunkInfoClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUKernelRuntimeMetadataChunkInfoClass) Alloc() VMUKernelRuntimeMetadataChunkInfo {
	rv := objc.SendIfResponds[VMUKernelRuntimeMetadataChunkInfo](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

type VMUKernelRuntimeMetadataChunkInfo struct {
	objectivec.Object
}

// VMUKernelRuntimeMetadataChunkInfoFromID constructs a [VMUKernelRuntimeMetadataChunkInfo] from an objc.ID.
func VMUKernelRuntimeMetadataChunkInfoFromID(id objc.ID) VMUKernelRuntimeMetadataChunkInfo {
	return VMUKernelRuntimeMetadataChunkInfo{objectivec.Object{ID: id}}
}

// Ensure VMUKernelRuntimeMetadataChunkInfo implements IVMUKernelRuntimeMetadataChunkInfo.
var _ IVMUKernelRuntimeMetadataChunkInfo = VMUKernelRuntimeMetadataChunkInfo{}

// An interface definition for the [VMUKernelRuntimeMetadataChunkInfo] class.
type IVMUKernelRuntimeMetadataChunkInfo interface {
	objectivec.IObject
}

// Init initializes the instance.
func (v VMUKernelRuntimeMetadataChunkInfo) Init() VMUKernelRuntimeMetadataChunkInfo {
	rv := objc.SendIfResponds[VMUKernelRuntimeMetadataChunkInfo](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUKernelRuntimeMetadataChunkInfo) Autorelease() VMUKernelRuntimeMetadataChunkInfo {
	rv := objc.SendIfResponds[VMUKernelRuntimeMetadataChunkInfo](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUKernelRuntimeMetadataChunkInfo creates a new VMUKernelRuntimeMetadataChunkInfo instance.
func NewVMUKernelRuntimeMetadataChunkInfo() VMUKernelRuntimeMetadataChunkInfo {
	class := getVMUKernelRuntimeMetadataChunkInfoClass()
	rv := objc.SendIfResponds[VMUKernelRuntimeMetadataChunkInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}
