// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [WKProcessPool] class.
var (
	_WKProcessPoolClass     WKProcessPoolClass
	_WKProcessPoolClassOnce sync.Once
)

func getWKProcessPoolClass() WKProcessPoolClass {
	_WKProcessPoolClassOnce.Do(func() {
		_WKProcessPoolClass = WKProcessPoolClass{class: objc.GetClass("WKProcessPool")}
	})
	return _WKProcessPoolClass
}

// GetWKProcessPoolClass returns the class object for WKProcessPool.
func GetWKProcessPoolClass() WKProcessPoolClass {
	return getWKProcessPoolClass()
}

type WKProcessPoolClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (wc WKProcessPoolClass) Class() objc.Class {
	return wc.class
}

// Alloc allocates memory for a new instance of the class.
func (wc WKProcessPoolClass) Alloc() WKProcessPool {
	rv := objc.Send[WKProcessPool](objc.ID(wc.class), objc.Sel("alloc"))
	return rv
}

// An opaque token that you use to run multiple web views in a single process.
//
// # Overview
//
// A [WKProcessPool] object represents a single process that WebKit uses to
// manage web content. To provide a more secure and stable experience, WebKit
// renders the content of web views in separate processes, rather than in your
// app’s process space. By default, WebKit gives each web view its own
// process space until it reaches an implementation-defined process limit.
// After that, web views with the same [WKProcessPool] object share the same
// web content process.
//
// If your app creates multiple web views, assign the same [WKProcessPool]
// object to web views that may safely share a process space. Instantiate an
// instance of this class and assign it to the
// [WKWebViewConfiguration.ProcessPool] property of each web view’s
// [WKWebViewConfiguration] object.
//
// See: https://developer.apple.com/documentation/WebKit/WKProcessPool
type WKProcessPool struct {
	objectivec.Object
}

// WKProcessPoolFromID constructs a [WKProcessPool] from an objc.ID.
//
// An opaque token that you use to run multiple web views in a single process.
func WKProcessPoolFromID(id objc.ID) WKProcessPool {
	return WKProcessPool{objectivec.Object{ID: id}}
}

// NOTE: WKProcessPool adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [WKProcessPool] class.
//
// See: https://developer.apple.com/documentation/WebKit/WKProcessPool
type IWKProcessPool interface {
	objectivec.IObject

	EncodeWithCoder(coder foundation.INSCoder)
}

// Init initializes the instance.
func (p WKProcessPool) Init() WKProcessPool {
	rv := objc.Send[WKProcessPool](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p WKProcessPool) Autorelease() WKProcessPool {
	rv := objc.Send[WKProcessPool](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewWKProcessPool creates a new WKProcessPool instance.
func NewWKProcessPool() WKProcessPool {
	class := getWKProcessPoolClass()
	rv := objc.Send[WKProcessPool](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewWKProcessPool] instead.
//
//go:fix inline
func NewProcessPool() WKProcessPool {
	return NewWKProcessPool()
}

// See: https://developer.apple.com/documentation/WebKit/WKProcessPool/init(coder:)
func NewWKProcessPoolWithCoder(coder foundation.INSCoder) WKProcessPool {
	instance := getWKProcessPoolClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return WKProcessPoolFromID(rv)
}

// Deprecated: Use [NewWKProcessPoolWithCoder] instead.
//
//go:fix inline
func NewProcessPoolWithCoder(coder foundation.INSCoder) WKProcessPool {
	return NewWKProcessPoolWithCoder(coder)
}

func (p WKProcessPool) EncodeWithCoder(coder foundation.INSCoder) {
	objc.Send[struct{}](p.ID, objc.Sel("encodeWithCoder:"), coder)
}
