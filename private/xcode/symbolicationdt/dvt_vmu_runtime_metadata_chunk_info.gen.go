// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMURuntimeMetadataChunkInfo] class.
var (
	_DvtVMURuntimeMetadataChunkInfoClass     DvtVMURuntimeMetadataChunkInfoClass
	_DvtVMURuntimeMetadataChunkInfoClassOnce sync.Once
)

func getDvtVMURuntimeMetadataChunkInfoClass() DvtVMURuntimeMetadataChunkInfoClass {
	_DvtVMURuntimeMetadataChunkInfoClassOnce.Do(func() {
		_DvtVMURuntimeMetadataChunkInfoClass = DvtVMURuntimeMetadataChunkInfoClass{class: objc.GetClass("DVT_VMURuntimeMetadataChunkInfo")}
	})
	return _DvtVMURuntimeMetadataChunkInfoClass
}

// GetDvtVMURuntimeMetadataChunkInfoClass returns the class object for DVT_VMURuntimeMetadataChunkInfo.
func GetDvtVMURuntimeMetadataChunkInfoClass() DvtVMURuntimeMetadataChunkInfoClass {
	return getDvtVMURuntimeMetadataChunkInfoClass()
}

type DvtVMURuntimeMetadataChunkInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMURuntimeMetadataChunkInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMURuntimeMetadataChunkInfoClass) Alloc() DvtVMURuntimeMetadataChunkInfo {
	rv := objc.SendIfResponds[DvtVMURuntimeMetadataChunkInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DvtVMURuntimeMetadataChunkInfo struct {
	objectivec.Object
}

// DvtVMURuntimeMetadataChunkInfoFromID constructs a [DvtVMURuntimeMetadataChunkInfo] from an objc.ID.
func DvtVMURuntimeMetadataChunkInfoFromID(id objc.ID) DvtVMURuntimeMetadataChunkInfo {
	return DvtVMURuntimeMetadataChunkInfo{objectivec.Object{ID: id}}
}

// DVT_VMURuntimeMetadataChunkInfoFromID is an alias for [DvtVMURuntimeMetadataChunkInfoFromID] for cross-framework compatibility.
func DVT_VMURuntimeMetadataChunkInfoFromID(id objc.ID) DvtVMURuntimeMetadataChunkInfo {
	return DvtVMURuntimeMetadataChunkInfoFromID(id)
}

// Ensure DvtVMURuntimeMetadataChunkInfo implements IDvtVMURuntimeMetadataChunkInfo.
var _ IDvtVMURuntimeMetadataChunkInfo = DvtVMURuntimeMetadataChunkInfo{}

// An interface definition for the [DvtVMURuntimeMetadataChunkInfo] class.
type IDvtVMURuntimeMetadataChunkInfo interface {
	objectivec.IObject
}

// Init initializes the instance.
func (d DvtVMURuntimeMetadataChunkInfo) Init() DvtVMURuntimeMetadataChunkInfo {
	rv := objc.SendIfResponds[DvtVMURuntimeMetadataChunkInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMURuntimeMetadataChunkInfo) Autorelease() DvtVMURuntimeMetadataChunkInfo {
	rv := objc.SendIfResponds[DvtVMURuntimeMetadataChunkInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMURuntimeMetadataChunkInfo creates a new DvtVMURuntimeMetadataChunkInfo instance.
func NewDvtVMURuntimeMetadataChunkInfo() DvtVMURuntimeMetadataChunkInfo {
	class := getDvtVMURuntimeMetadataChunkInfoClass()
	rv := objc.SendIfResponds[DvtVMURuntimeMetadataChunkInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}
