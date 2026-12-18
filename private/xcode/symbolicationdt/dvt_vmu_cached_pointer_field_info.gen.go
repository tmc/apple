// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUCachedPointerFieldInfo] class.
var (
	_DvtVMUCachedPointerFieldInfoClass     DvtVMUCachedPointerFieldInfoClass
	_DvtVMUCachedPointerFieldInfoClassOnce sync.Once
)

func getDvtVMUCachedPointerFieldInfoClass() DvtVMUCachedPointerFieldInfoClass {
	_DvtVMUCachedPointerFieldInfoClassOnce.Do(func() {
		_DvtVMUCachedPointerFieldInfoClass = DvtVMUCachedPointerFieldInfoClass{class: objc.GetClass("DVT_VMUCachedPointerFieldInfo")}
	})
	return _DvtVMUCachedPointerFieldInfoClass
}

// GetDvtVMUCachedPointerFieldInfoClass returns the class object for DVT_VMUCachedPointerFieldInfo.
func GetDvtVMUCachedPointerFieldInfoClass() DvtVMUCachedPointerFieldInfoClass {
	return getDvtVMUCachedPointerFieldInfoClass()
}

type DvtVMUCachedPointerFieldInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUCachedPointerFieldInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUCachedPointerFieldInfoClass) Alloc() DvtVMUCachedPointerFieldInfo {
	rv := objc.SendIfResponds[DvtVMUCachedPointerFieldInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUCachedPointerFieldInfo.InitWithRootFieldLeafFieldLeafOffsetInRootField]
type DvtVMUCachedPointerFieldInfo struct {
	objectivec.Object
}

// DvtVMUCachedPointerFieldInfoFromID constructs a [DvtVMUCachedPointerFieldInfo] from an objc.ID.
func DvtVMUCachedPointerFieldInfoFromID(id objc.ID) DvtVMUCachedPointerFieldInfo {
	return DvtVMUCachedPointerFieldInfo{objectivec.Object{ID: id}}
}

// DVT_VMUCachedPointerFieldInfoFromID is an alias for [DvtVMUCachedPointerFieldInfoFromID] for cross-framework compatibility.
func DVT_VMUCachedPointerFieldInfoFromID(id objc.ID) DvtVMUCachedPointerFieldInfo {
	return DvtVMUCachedPointerFieldInfoFromID(id)
}

// Ensure DvtVMUCachedPointerFieldInfo implements IDvtVMUCachedPointerFieldInfo.
var _ IDvtVMUCachedPointerFieldInfo = DvtVMUCachedPointerFieldInfo{}

// An interface definition for the [DvtVMUCachedPointerFieldInfo] class.
//
// # Methods
//
//   - [IDvtVMUCachedPointerFieldInfo.InitWithRootFieldLeafFieldLeafOffsetInRootField]
type IDvtVMUCachedPointerFieldInfo interface {
	objectivec.IObject

	// Topic: Methods

	InitWithRootFieldLeafFieldLeafOffsetInRootField(field objectivec.IObject, field2 objectivec.IObject, field3 uint32) DvtVMUCachedPointerFieldInfo
}

// Init initializes the instance.
func (d DvtVMUCachedPointerFieldInfo) Init() DvtVMUCachedPointerFieldInfo {
	rv := objc.SendIfResponds[DvtVMUCachedPointerFieldInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUCachedPointerFieldInfo) Autorelease() DvtVMUCachedPointerFieldInfo {
	rv := objc.SendIfResponds[DvtVMUCachedPointerFieldInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUCachedPointerFieldInfo creates a new DvtVMUCachedPointerFieldInfo instance.
func NewDvtVMUCachedPointerFieldInfo() DvtVMUCachedPointerFieldInfo {
	class := getDvtVMUCachedPointerFieldInfoClass()
	rv := objc.SendIfResponds[DvtVMUCachedPointerFieldInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUCachedPointerFieldInfoWithRootFieldLeafFieldLeafOffsetInRootField(field objectivec.IObject, field2 objectivec.IObject, field3 uint32) DvtVMUCachedPointerFieldInfo {
	instance := getDvtVMUCachedPointerFieldInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithRootField:leafField:leafOffsetInRootField:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUCachedPointerFieldInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRootField:leafField:leafOffsetInRootField:"), field, field2, field3)
	return DvtVMUCachedPointerFieldInfoFromID(rv)
}

func (d DvtVMUCachedPointerFieldInfo) InitWithRootFieldLeafFieldLeafOffsetInRootField(field objectivec.IObject, field2 objectivec.IObject, field3 uint32) DvtVMUCachedPointerFieldInfo {
	rv := objc.SendIfResponds[DvtVMUCachedPointerFieldInfo](d.ID, objc.Sel("initWithRootField:leafField:leafOffsetInRootField:"), field, field2, field3)
	return rv
}
