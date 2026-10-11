// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [XRExpiredPidCache] class.
var (
	_XRExpiredPidCacheClass     XRExpiredPidCacheClass
	_XRExpiredPidCacheClassOnce sync.Once
)

func getXRExpiredPidCacheClass() XRExpiredPidCacheClass {
	_XRExpiredPidCacheClassOnce.Do(func() {
		_XRExpiredPidCacheClass = XRExpiredPidCacheClass{class: objc.GetClass("_XRExpiredPidCache")}
	})
	return _XRExpiredPidCacheClass
}

// GetXRExpiredPidCacheClass returns the class object for _XRExpiredPidCache.
func GetXRExpiredPidCacheClass() XRExpiredPidCacheClass {
	return getXRExpiredPidCacheClass()
}

type XRExpiredPidCacheClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (xc XRExpiredPidCacheClass) Class() objc.Class {
	return xc.class
}

// Alloc allocates memory for a new instance of the class.
func (xc XRExpiredPidCacheClass) Alloc() XRExpiredPidCache {
	rv := objc.SendIfResponds[XRExpiredPidCache](objc.ID(xc.class), objc.Sel("alloc"))
	return rv
}

type XRExpiredPidCache struct {
	objectivec.Object
}

// XRExpiredPidCacheFromID constructs a [XRExpiredPidCache] from an objc.ID.
func XRExpiredPidCacheFromID(id objc.ID) XRExpiredPidCache {
	return XRExpiredPidCache{objectivec.Object{ID: id}}
}

// Ensure XRExpiredPidCache implements IXRExpiredPidCache.
var _ IXRExpiredPidCache = XRExpiredPidCache{}

// An interface definition for the [XRExpiredPidCache] class.
type IXRExpiredPidCache interface {
	objectivec.IObject
}

// Init initializes the instance.
func (x XRExpiredPidCache) Init() XRExpiredPidCache {
	rv := objc.SendIfResponds[XRExpiredPidCache](x.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (x XRExpiredPidCache) Autorelease() XRExpiredPidCache {
	rv := objc.SendIfResponds[XRExpiredPidCache](x.ID, objc.Sel("autorelease"))
	return rv
}

// NewXRExpiredPidCache creates a new XRExpiredPidCache instance.
func NewXRExpiredPidCache() XRExpiredPidCache {
	class := getXRExpiredPidCacheClass()
	rv := objc.SendIfResponds[XRExpiredPidCache](objc.ID(class.class), objc.Sel("new"))
	return rv
}
