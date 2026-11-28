// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [WebScriptObject] class.
var (
	_WebScriptObjectClass     WebScriptObjectClass
	_WebScriptObjectClassOnce sync.Once
)

func getWebScriptObjectClass() WebScriptObjectClass {
	_WebScriptObjectClassOnce.Do(func() {
		_WebScriptObjectClass = WebScriptObjectClass{class: objc.GetClass("WebScriptObject")}
	})
	return _WebScriptObjectClass
}

// GetWebScriptObjectClass returns the class object for WebScriptObject.
func GetWebScriptObjectClass() WebScriptObjectClass {
	return getWebScriptObjectClass()
}

type WebScriptObjectClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (wc WebScriptObjectClass) Class() objc.Class {
	return wc.class
}

// Alloc allocates memory for a new instance of the class.
func (wc WebScriptObjectClass) Alloc() WebScriptObject {
	rv := objc.Send[WebScriptObject](objc.ID(wc.class), objc.Sel("alloc"))
	return rv
}

// A [WebScriptObject] object is an Objective-C wrapper for a scripting object
// passed to your application from the scripting environment.
//
// # Overview
//
// You can not create a [WebScriptObject] object directly. You get a window
// [WebScriptObject] object by sending [WebView.WindowScriptObject] to your
// [WebView] object.
//
// You can use key-value coding methods—for example, “ and “—to get and
// set properties of a [WebScriptObject] object. You can also access
// properties by index using the [setWebScriptValueAt(_:value:)] and
// [webScriptValue(at:)] methods. Use the [removeWebScriptKey(_:)] method to
// remove a scripting object property.
//
// Not all properties and methods of a class are exported. Use the
// [setValue(_:forUndefinedKey:)] and [value(forUndefinedKey:)] methods to
// intercept access to properties that are not exported. Similarly, use the
// [invokeUndefinedMethod(fromWebScript:withArguments:)] method to intercept
// method invocations that are not exported.
//
// If you want access to properties and methods defined in your own classes,
// use the methods in the WebScripting informal protocol to specify the
// properties and methods the class should export to WebKit’s JavaScript
// environment.
//
// Use the [callWebScriptMethod(_:withArguments:)] and [evaluateWebScript(_:)]
// methods to execute scripts in the scripting environment.
//
// See: https://developer.apple.com/documentation/WebKit/WebScriptObject
//
// [callWebScriptMethod(_:withArguments:)]: https://developer.apple.com/documentation/WebKit/WebScriptObject/callWebScriptMethod(_:withArguments:)
// [evaluateWebScript(_:)]: https://developer.apple.com/documentation/WebKit/WebScriptObject/evaluateWebScript(_:)
// [invokeUndefinedMethod(fromWebScript:withArguments:)]: https://developer.apple.com/documentation/ObjectiveC/NSObject-swift.class/invokeUndefinedMethod(fromWebScript:withArguments:)
// [removeWebScriptKey(_:)]: https://developer.apple.com/documentation/WebKit/WebScriptObject/removeWebScriptKey(_:)
// [setValue(_:forUndefinedKey:)]: https://developer.apple.com/documentation/ObjectiveC/NSObject-swift.class/setValue(_:forUndefinedKey:)
// [setWebScriptValueAt(_:value:)]: https://developer.apple.com/documentation/WebKit/WebScriptObject/setWebScriptValueAt(_:value:)
// [value(forUndefinedKey:)]: https://developer.apple.com/documentation/ObjectiveC/NSObject-swift.class/value(forUndefinedKey:)
// [webScriptValue(at:)]: https://developer.apple.com/documentation/WebKit/WebScriptObject/webScriptValue(at:)
type WebScriptObject struct {
	objectivec.Object
}

// WebScriptObjectFromID constructs a [WebScriptObject] from an objc.ID.
//
// A [WebScriptObject] object is an Objective-C wrapper for a scripting object
// passed to your application from the scripting environment.
func WebScriptObjectFromID(id objc.ID) WebScriptObject {
	return WebScriptObject{objectivec.Object{ID: id}}
}

// NOTE: WebScriptObject adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [WebScriptObject] class.
//
// See: https://developer.apple.com/documentation/WebKit/WebScriptObject
type IWebScriptObject interface {
	objectivec.IObject

	// Sets the value of the property identified by the given key.
	SetValueForKey(value objectivec.IObject, key string)
	// Returns the value of the property identified by the given key.
	ValueForKey(key string) objectivec.IObject
}

// Init initializes the instance.
func (w WebScriptObject) Init() WebScriptObject {
	rv := objc.Send[WebScriptObject](w.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (w WebScriptObject) Autorelease() WebScriptObject {
	rv := objc.Send[WebScriptObject](w.ID, objc.Sel("autorelease"))
	return rv
}

// NewWebScriptObject creates a new WebScriptObject instance.
func NewWebScriptObject() WebScriptObject {
	class := getWebScriptObjectClass()
	rv := objc.Send[WebScriptObject](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Sets the value of the property identified by the given key. [Full Topic]
func (w WebScriptObject) SetValueForKey(value objectivec.IObject, key string) {
	objc.Send[struct{}](w.ID, objc.Sel("setValue:forKey:"), value, objc.String(key))
}

// Returns the value of the property identified by the given key. [Full Topic]
func (w WebScriptObject) ValueForKey(key string) objectivec.IObject {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("valueForKey:"), objc.String(key))
	return objectivec.Object{ID: rv}
}
