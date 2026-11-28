// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [WebUndefined] class.
var (
	_WebUndefinedClass     WebUndefinedClass
	_WebUndefinedClassOnce sync.Once
)

func getWebUndefinedClass() WebUndefinedClass {
	_WebUndefinedClassOnce.Do(func() {
		_WebUndefinedClass = WebUndefinedClass{class: objc.GetClass("WebUndefined")}
	})
	return _WebUndefinedClass
}

// GetWebUndefinedClass returns the class object for WebUndefined.
func GetWebUndefinedClass() WebUndefinedClass {
	return getWebUndefinedClass()
}

type WebUndefinedClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (wc WebUndefinedClass) Class() objc.Class {
	return wc.class
}

// Alloc allocates memory for a new instance of the class.
func (wc WebUndefinedClass) Alloc() WebUndefined {
	rv := objc.Send[WebUndefined](objc.ID(wc.class), objc.Sel("alloc"))
	return rv
}

// [WebUndefined] objects are simply used to represent the JavaScript
// “undefined” value in methods when bridging between JavaScript and
// Objective-C. For example, if you invoke a JavaScript function that returns
// the JavaScript “undefined” value, then a [WebUndefined] object is
// returned to the Objective-C calling context.
//
// See: https://developer.apple.com/documentation/WebKit/WebUndefined
type WebUndefined struct {
	objectivec.Object
}

// WebUndefinedFromID constructs a [WebUndefined] from an objc.ID.
//
// [WebUndefined] objects are simply used to represent the JavaScript
// “undefined” value in methods when bridging between JavaScript and
// Objective-C. For example, if you invoke a JavaScript function that returns
// the JavaScript “undefined” value, then a [WebUndefined] object is
// returned to the Objective-C calling context.
func WebUndefinedFromID(id objc.ID) WebUndefined {
	return WebUndefined{objectivec.Object{ID: id}}
}

// NOTE: WebUndefined adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [WebUndefined] class.
//
// See: https://developer.apple.com/documentation/WebKit/WebUndefined
type IWebUndefined interface {
	objectivec.IObject

	EncodeWithCoder(coder foundation.INSCoder)
}

// Init initializes the instance.
func (w WebUndefined) Init() WebUndefined {
	rv := objc.Send[WebUndefined](w.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (w WebUndefined) Autorelease() WebUndefined {
	rv := objc.Send[WebUndefined](w.ID, objc.Sel("autorelease"))
	return rv
}

// NewWebUndefined creates a new WebUndefined instance.
func NewWebUndefined() WebUndefined {
	class := getWebUndefinedClass()
	rv := objc.Send[WebUndefined](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/WebUndefined/init(coder:)
func NewWebUndefinedWithCoder(coder foundation.INSCoder) WebUndefined {
	instance := getWebUndefinedClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return WebUndefinedFromID(rv)
}

func (w WebUndefined) EncodeWithCoder(coder foundation.INSCoder) {
	objc.Send[struct{}](w.ID, objc.Sel("encodeWithCoder:"), coder)
}
