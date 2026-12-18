// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [XRExpiredPidCacheServiceProtected] class.
var (
	_XRExpiredPidCacheServiceProtectedClass     XRExpiredPidCacheServiceProtectedClass
	_XRExpiredPidCacheServiceProtectedClassOnce sync.Once
)

func getXRExpiredPidCacheServiceProtectedClass() XRExpiredPidCacheServiceProtectedClass {
	_XRExpiredPidCacheServiceProtectedClassOnce.Do(func() {
		_XRExpiredPidCacheServiceProtectedClass = XRExpiredPidCacheServiceProtectedClass{class: objc.GetClass("XRExpiredPidCacheServiceProtected")}
	})
	return _XRExpiredPidCacheServiceProtectedClass
}

// GetXRExpiredPidCacheServiceProtectedClass returns the class object for XRExpiredPidCacheServiceProtected.
func GetXRExpiredPidCacheServiceProtectedClass() XRExpiredPidCacheServiceProtectedClass {
	return getXRExpiredPidCacheServiceProtectedClass()
}

type XRExpiredPidCacheServiceProtectedClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (xc XRExpiredPidCacheServiceProtectedClass) Class() objc.Class {
	return xc.class
}

// Alloc allocates memory for a new instance of the class.
func (xc XRExpiredPidCacheServiceProtectedClass) Alloc() XRExpiredPidCacheServiceProtected {
	rv := objc.SendIfResponds[XRExpiredPidCacheServiceProtected](objc.ID(xc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [XRExpiredPidCacheServiceProtected._performOnCache]
type XRExpiredPidCacheServiceProtected struct {
	objectivec.Object
}

// XRExpiredPidCacheServiceProtectedFromID constructs a [XRExpiredPidCacheServiceProtected] from an objc.ID.
func XRExpiredPidCacheServiceProtectedFromID(id objc.ID) XRExpiredPidCacheServiceProtected {
	return XRExpiredPidCacheServiceProtected{objectivec.Object{ID: id}}
}

// Ensure XRExpiredPidCacheServiceProtected implements IXRExpiredPidCacheServiceProtected.
var _ IXRExpiredPidCacheServiceProtected = XRExpiredPidCacheServiceProtected{}

// An interface definition for the [XRExpiredPidCacheServiceProtected] class.
//
// # Methods
//
//   - [IXRExpiredPidCacheServiceProtected._performOnCache]
type IXRExpiredPidCacheServiceProtected interface {
	objectivec.IObject

	// Topic: Methods

	_performOnCache(cache VoidHandler)
}

// Init initializes the instance.
func (x XRExpiredPidCacheServiceProtected) Init() XRExpiredPidCacheServiceProtected {
	rv := objc.SendIfResponds[XRExpiredPidCacheServiceProtected](x.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (x XRExpiredPidCacheServiceProtected) Autorelease() XRExpiredPidCacheServiceProtected {
	rv := objc.SendIfResponds[XRExpiredPidCacheServiceProtected](x.ID, objc.Sel("autorelease"))
	return rv
}

// NewXRExpiredPidCacheServiceProtected creates a new XRExpiredPidCacheServiceProtected instance.
func NewXRExpiredPidCacheServiceProtected() XRExpiredPidCacheServiceProtected {
	class := getXRExpiredPidCacheServiceProtectedClass()
	rv := objc.SendIfResponds[XRExpiredPidCacheServiceProtected](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (x XRExpiredPidCacheServiceProtected) _performOnCache(cache VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(cache)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("_performOnCache:"), _block0)
}

// PerformOnCache is an exported wrapper for the private method _performOnCache.
func (x XRExpiredPidCacheServiceProtected) PerformOnCache(cache VoidHandler) error {
	if !objc.RespondsToSelector(x.ID, objc.Sel("_performOnCache:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_performOnCache:"}
		return err
	}
	x._performOnCache(cache)
	return nil
}

// CanPerformOnCache reports whether the receiver responds to the private selector _performOnCache:.
func (x XRExpiredPidCacheServiceProtected) CanPerformOnCache() bool {
	return objc.RespondsToSelector(x.ID, objc.Sel("_performOnCache:"))
}

// _performOnCacheSync is a synchronous wrapper around [XRExpiredPidCacheServiceProtected._performOnCache].
// It blocks until the completion handler fires or the context is cancelled.
func (x XRExpiredPidCacheServiceProtected) _performOnCacheSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	x._performOnCache(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
