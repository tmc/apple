// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUSymbolOwnerCache] class.
var (
	_VMUSymbolOwnerCacheClass     VMUSymbolOwnerCacheClass
	_VMUSymbolOwnerCacheClassOnce sync.Once
)

func getVMUSymbolOwnerCacheClass() VMUSymbolOwnerCacheClass {
	_VMUSymbolOwnerCacheClassOnce.Do(func() {
		_VMUSymbolOwnerCacheClass = VMUSymbolOwnerCacheClass{class: objc.GetClass("VMUSymbolOwnerCache")}
	})
	return _VMUSymbolOwnerCacheClass
}

// GetVMUSymbolOwnerCacheClass returns the class object for VMUSymbolOwnerCache.
func GetVMUSymbolOwnerCacheClass() VMUSymbolOwnerCacheClass {
	return getVMUSymbolOwnerCacheClass()
}

type VMUSymbolOwnerCacheClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUSymbolOwnerCacheClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUSymbolOwnerCacheClass) Alloc() VMUSymbolOwnerCache {
	rv := objc.SendIfResponds[VMUSymbolOwnerCache](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

type VMUSymbolOwnerCache struct {
	objectivec.Object
}

// VMUSymbolOwnerCacheFromID constructs a [VMUSymbolOwnerCache] from an objc.ID.
func VMUSymbolOwnerCacheFromID(id objc.ID) VMUSymbolOwnerCache {
	return VMUSymbolOwnerCache{objectivec.Object{ID: id}}
}

// Ensure VMUSymbolOwnerCache implements IVMUSymbolOwnerCache.
var _ IVMUSymbolOwnerCache = VMUSymbolOwnerCache{}

// An interface definition for the [VMUSymbolOwnerCache] class.
type IVMUSymbolOwnerCache interface {
	objectivec.IObject
}

// Init initializes the instance.
func (v VMUSymbolOwnerCache) Init() VMUSymbolOwnerCache {
	rv := objc.SendIfResponds[VMUSymbolOwnerCache](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUSymbolOwnerCache) Autorelease() VMUSymbolOwnerCache {
	rv := objc.SendIfResponds[VMUSymbolOwnerCache](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUSymbolOwnerCache creates a new VMUSymbolOwnerCache instance.
func NewVMUSymbolOwnerCache() VMUSymbolOwnerCache {
	class := getVMUSymbolOwnerCacheClass()
	rv := objc.SendIfResponds[VMUSymbolOwnerCache](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_VMUSymbolOwnerCacheClass VMUSymbolOwnerCacheClass) SetMemoryLimit(limit uint64) {
	objc.SendIfResponds[struct{}](objc.ID(_VMUSymbolOwnerCacheClass.class), objc.Sel("setMemoryLimit:"), limit)
}
