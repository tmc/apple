// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUSwiftRemoteMirrorCallbackCache] class.
var (
	_VMUSwiftRemoteMirrorCallbackCacheClass     VMUSwiftRemoteMirrorCallbackCacheClass
	_VMUSwiftRemoteMirrorCallbackCacheClassOnce sync.Once
)

func getVMUSwiftRemoteMirrorCallbackCacheClass() VMUSwiftRemoteMirrorCallbackCacheClass {
	_VMUSwiftRemoteMirrorCallbackCacheClassOnce.Do(func() {
		_VMUSwiftRemoteMirrorCallbackCacheClass = VMUSwiftRemoteMirrorCallbackCacheClass{class: objc.GetClass("VMUSwiftRemoteMirrorCallbackCache")}
	})
	return _VMUSwiftRemoteMirrorCallbackCacheClass
}

// GetVMUSwiftRemoteMirrorCallbackCacheClass returns the class object for VMUSwiftRemoteMirrorCallbackCache.
func GetVMUSwiftRemoteMirrorCallbackCacheClass() VMUSwiftRemoteMirrorCallbackCacheClass {
	return getVMUSwiftRemoteMirrorCallbackCacheClass()
}

type VMUSwiftRemoteMirrorCallbackCacheClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUSwiftRemoteMirrorCallbackCacheClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUSwiftRemoteMirrorCallbackCacheClass) Alloc() VMUSwiftRemoteMirrorCallbackCache {
	rv := objc.SendIfResponds[VMUSwiftRemoteMirrorCallbackCache](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

type VMUSwiftRemoteMirrorCallbackCache struct {
	objectivec.Object
}

// VMUSwiftRemoteMirrorCallbackCacheFromID constructs a [VMUSwiftRemoteMirrorCallbackCache] from an objc.ID.
func VMUSwiftRemoteMirrorCallbackCacheFromID(id objc.ID) VMUSwiftRemoteMirrorCallbackCache {
	return VMUSwiftRemoteMirrorCallbackCache{objectivec.Object{ID: id}}
}

// Ensure VMUSwiftRemoteMirrorCallbackCache implements IVMUSwiftRemoteMirrorCallbackCache.
var _ IVMUSwiftRemoteMirrorCallbackCache = VMUSwiftRemoteMirrorCallbackCache{}

// An interface definition for the [VMUSwiftRemoteMirrorCallbackCache] class.
type IVMUSwiftRemoteMirrorCallbackCache interface {
	objectivec.IObject
}

// Init initializes the instance.
func (v VMUSwiftRemoteMirrorCallbackCache) Init() VMUSwiftRemoteMirrorCallbackCache {
	rv := objc.SendIfResponds[VMUSwiftRemoteMirrorCallbackCache](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUSwiftRemoteMirrorCallbackCache) Autorelease() VMUSwiftRemoteMirrorCallbackCache {
	rv := objc.SendIfResponds[VMUSwiftRemoteMirrorCallbackCache](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUSwiftRemoteMirrorCallbackCache creates a new VMUSwiftRemoteMirrorCallbackCache instance.
func NewVMUSwiftRemoteMirrorCallbackCache() VMUSwiftRemoteMirrorCallbackCache {
	class := getVMUSwiftRemoteMirrorCallbackCacheClass()
	rv := objc.SendIfResponds[VMUSwiftRemoteMirrorCallbackCache](objc.ID(class.class), objc.Sel("new"))
	return rv
}
