// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUSwiftRemoteMirrorCallbackCache] class.
var (
	_DvtVMUSwiftRemoteMirrorCallbackCacheClass     DvtVMUSwiftRemoteMirrorCallbackCacheClass
	_DvtVMUSwiftRemoteMirrorCallbackCacheClassOnce sync.Once
)

func getDvtVMUSwiftRemoteMirrorCallbackCacheClass() DvtVMUSwiftRemoteMirrorCallbackCacheClass {
	_DvtVMUSwiftRemoteMirrorCallbackCacheClassOnce.Do(func() {
		_DvtVMUSwiftRemoteMirrorCallbackCacheClass = DvtVMUSwiftRemoteMirrorCallbackCacheClass{class: objc.GetClass("DVT_VMUSwiftRemoteMirrorCallbackCache")}
	})
	return _DvtVMUSwiftRemoteMirrorCallbackCacheClass
}

// GetDvtVMUSwiftRemoteMirrorCallbackCacheClass returns the class object for DVT_VMUSwiftRemoteMirrorCallbackCache.
func GetDvtVMUSwiftRemoteMirrorCallbackCacheClass() DvtVMUSwiftRemoteMirrorCallbackCacheClass {
	return getDvtVMUSwiftRemoteMirrorCallbackCacheClass()
}

type DvtVMUSwiftRemoteMirrorCallbackCacheClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUSwiftRemoteMirrorCallbackCacheClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUSwiftRemoteMirrorCallbackCacheClass) Alloc() DvtVMUSwiftRemoteMirrorCallbackCache {
	rv := objc.SendIfResponds[DvtVMUSwiftRemoteMirrorCallbackCache](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DvtVMUSwiftRemoteMirrorCallbackCache struct {
	objectivec.Object
}

// DvtVMUSwiftRemoteMirrorCallbackCacheFromID constructs a [DvtVMUSwiftRemoteMirrorCallbackCache] from an objc.ID.
func DvtVMUSwiftRemoteMirrorCallbackCacheFromID(id objc.ID) DvtVMUSwiftRemoteMirrorCallbackCache {
	return DvtVMUSwiftRemoteMirrorCallbackCache{objectivec.Object{ID: id}}
}

// DVT_VMUSwiftRemoteMirrorCallbackCacheFromID is an alias for [DvtVMUSwiftRemoteMirrorCallbackCacheFromID] for cross-framework compatibility.
func DVT_VMUSwiftRemoteMirrorCallbackCacheFromID(id objc.ID) DvtVMUSwiftRemoteMirrorCallbackCache {
	return DvtVMUSwiftRemoteMirrorCallbackCacheFromID(id)
}

// Ensure DvtVMUSwiftRemoteMirrorCallbackCache implements IDvtVMUSwiftRemoteMirrorCallbackCache.
var _ IDvtVMUSwiftRemoteMirrorCallbackCache = DvtVMUSwiftRemoteMirrorCallbackCache{}

// An interface definition for the [DvtVMUSwiftRemoteMirrorCallbackCache] class.
type IDvtVMUSwiftRemoteMirrorCallbackCache interface {
	objectivec.IObject
}

// Init initializes the instance.
func (d DvtVMUSwiftRemoteMirrorCallbackCache) Init() DvtVMUSwiftRemoteMirrorCallbackCache {
	rv := objc.SendIfResponds[DvtVMUSwiftRemoteMirrorCallbackCache](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUSwiftRemoteMirrorCallbackCache) Autorelease() DvtVMUSwiftRemoteMirrorCallbackCache {
	rv := objc.SendIfResponds[DvtVMUSwiftRemoteMirrorCallbackCache](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUSwiftRemoteMirrorCallbackCache creates a new DvtVMUSwiftRemoteMirrorCallbackCache instance.
func NewDvtVMUSwiftRemoteMirrorCallbackCache() DvtVMUSwiftRemoteMirrorCallbackCache {
	class := getDvtVMUSwiftRemoteMirrorCallbackCacheClass()
	rv := objc.SendIfResponds[DvtVMUSwiftRemoteMirrorCallbackCache](objc.ID(class.class), objc.Sel("new"))
	return rv
}
