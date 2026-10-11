// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMURuntimeMetadataChunkInfo] class.
var (
	_VMURuntimeMetadataChunkInfoClass     VMURuntimeMetadataChunkInfoClass
	_VMURuntimeMetadataChunkInfoClassOnce sync.Once
)

func getVMURuntimeMetadataChunkInfoClass() VMURuntimeMetadataChunkInfoClass {
	_VMURuntimeMetadataChunkInfoClassOnce.Do(func() {
		_VMURuntimeMetadataChunkInfoClass = VMURuntimeMetadataChunkInfoClass{class: objc.GetClass("VMURuntimeMetadataChunkInfo")}
	})
	return _VMURuntimeMetadataChunkInfoClass
}

// GetVMURuntimeMetadataChunkInfoClass returns the class object for VMURuntimeMetadataChunkInfo.
func GetVMURuntimeMetadataChunkInfoClass() VMURuntimeMetadataChunkInfoClass {
	return getVMURuntimeMetadataChunkInfoClass()
}

type VMURuntimeMetadataChunkInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMURuntimeMetadataChunkInfoClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMURuntimeMetadataChunkInfoClass) Alloc() VMURuntimeMetadataChunkInfo {
	rv := objc.SendIfResponds[VMURuntimeMetadataChunkInfo](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

type VMURuntimeMetadataChunkInfo struct {
	objectivec.Object
}

// VMURuntimeMetadataChunkInfoFromID constructs a [VMURuntimeMetadataChunkInfo] from an objc.ID.
func VMURuntimeMetadataChunkInfoFromID(id objc.ID) VMURuntimeMetadataChunkInfo {
	return VMURuntimeMetadataChunkInfo{objectivec.Object{ID: id}}
}

// Ensure VMURuntimeMetadataChunkInfo implements IVMURuntimeMetadataChunkInfo.
var _ IVMURuntimeMetadataChunkInfo = VMURuntimeMetadataChunkInfo{}

// An interface definition for the [VMURuntimeMetadataChunkInfo] class.
type IVMURuntimeMetadataChunkInfo interface {
	objectivec.IObject
}

// Init initializes the instance.
func (v VMURuntimeMetadataChunkInfo) Init() VMURuntimeMetadataChunkInfo {
	rv := objc.SendIfResponds[VMURuntimeMetadataChunkInfo](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMURuntimeMetadataChunkInfo) Autorelease() VMURuntimeMetadataChunkInfo {
	rv := objc.SendIfResponds[VMURuntimeMetadataChunkInfo](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMURuntimeMetadataChunkInfo creates a new VMURuntimeMetadataChunkInfo instance.
func NewVMURuntimeMetadataChunkInfo() VMURuntimeMetadataChunkInfo {
	class := getVMURuntimeMetadataChunkInfoClass()
	rv := objc.SendIfResponds[VMURuntimeMetadataChunkInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}
