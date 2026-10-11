// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/javascriptcore"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYJSScriptingContext] class.
var (
	_DYJSScriptingContextClass     DYJSScriptingContextClass
	_DYJSScriptingContextClassOnce sync.Once
)

func getDYJSScriptingContextClass() DYJSScriptingContextClass {
	_DYJSScriptingContextClassOnce.Do(func() {
		_DYJSScriptingContextClass = DYJSScriptingContextClass{class: objc.GetClass("DYJSScriptingContext")}
	})
	return _DYJSScriptingContextClass
}

// GetDYJSScriptingContextClass returns the class object for DYJSScriptingContext.
func GetDYJSScriptingContextClass() DYJSScriptingContextClass {
	return getDYJSScriptingContextClass()
}

type DYJSScriptingContextClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYJSScriptingContextClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYJSScriptingContextClass) Alloc() DYJSScriptingContext {
	rv := objc.SendIfResponds[DYJSScriptingContext](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DYJSScriptingContext.GetValue]
//   - [DYJSScriptingContext.SetValues]
//   - [DYJSScriptingContext.Dealloc]
//   - [DYJSScriptingContext._clearCache]
//   - [DYJSScriptingContext.CreateArrayRef]
//   - [DYJSScriptingContext.SetValueValue]
//   - [DYJSScriptingContext.AllocNewContext]
//   - [DYJSScriptingContext._cachedStringFromString]
//   - [DYJSScriptingContext.CallFunctionWithArguments]
//   - [DYJSScriptingContext.CallGlobalFunction]
//   - [DYJSScriptingContext.EvaluteScriptScriptURL]
//   - [DYJSScriptingContext.GetGlobalDouble]
//   - [DYJSScriptingContext.GetGlobalJSONObject]
//   - [DYJSScriptingContext.SetGlobalDoubleValue]
//   - [DYJSScriptingContext.SetGlobalJSONObjectValue]
//   - [DYJSScriptingContext.SetRawArrayValuesWithUint32ValuesAndNumCounters]
//   - [DYJSScriptingContext.SetRawArrayValuesWithUint64ValuesAndNumCounters]
//   - [DYJSScriptingContext.VirtualMachine]
//   - [DYJSScriptingContext.Context]
//   - [DYJSScriptingContext.ExceptionHandler]
//   - [DYJSScriptingContext.SetExceptionHandler]
type DYJSScriptingContext struct {
	objectivec.Object
}

// DYJSScriptingContextFromID constructs a [DYJSScriptingContext] from an objc.ID.
func DYJSScriptingContextFromID(id objc.ID) DYJSScriptingContext {
	return DYJSScriptingContext{objectivec.Object{ID: id}}
}

// Ensure DYJSScriptingContext implements IDYJSScriptingContext.
var _ IDYJSScriptingContext = DYJSScriptingContext{}

// An interface definition for the [DYJSScriptingContext] class.
//
// # Methods
//
//   - [IDYJSScriptingContext.GetValue]
//   - [IDYJSScriptingContext.SetValues]
//   - [IDYJSScriptingContext.Dealloc]
//   - [IDYJSScriptingContext._clearCache]
//   - [IDYJSScriptingContext.CreateArrayRef]
//   - [IDYJSScriptingContext.SetValueValue]
//   - [IDYJSScriptingContext.AllocNewContext]
//   - [IDYJSScriptingContext._cachedStringFromString]
//   - [IDYJSScriptingContext.CallFunctionWithArguments]
//   - [IDYJSScriptingContext.CallGlobalFunction]
//   - [IDYJSScriptingContext.EvaluteScriptScriptURL]
//   - [IDYJSScriptingContext.GetGlobalDouble]
//   - [IDYJSScriptingContext.GetGlobalJSONObject]
//   - [IDYJSScriptingContext.SetGlobalDoubleValue]
//   - [IDYJSScriptingContext.SetGlobalJSONObjectValue]
//   - [IDYJSScriptingContext.SetRawArrayValuesWithUint32ValuesAndNumCounters]
//   - [IDYJSScriptingContext.SetRawArrayValuesWithUint64ValuesAndNumCounters]
//   - [IDYJSScriptingContext.VirtualMachine]
//   - [IDYJSScriptingContext.Context]
//   - [IDYJSScriptingContext.ExceptionHandler]
//   - [IDYJSScriptingContext.SetExceptionHandler]
type IDYJSScriptingContext interface {
	objectivec.IObject

	// Topic: Methods

	GetValue(value objectivec.IObject) objectivec.IObject
	SetValues(values objectivec.IObject)
	Dealloc()
	_clearCache()
	CreateArrayRef(ref objectivec.IObject) unsafe.Pointer
	SetValueValue(value objectivec.IObject, value2 objectivec.IObject) objectivec.IObject
	AllocNewContext()
	_cachedStringFromString(string_ string) unsafe.Pointer
	CallFunctionWithArguments(function objectivec.IObject, arguments objectivec.IObject) float64
	CallGlobalFunction(function string) float64
	EvaluteScriptScriptURL(script objectivec.IObject, url foundation.NSURL) bool
	GetGlobalDouble(_double string) float64
	GetGlobalJSONObject(jsonobject string) objectivec.IObject
	SetGlobalDoubleValue(_double string, value float64)
	SetGlobalJSONObjectValue(jsonobject string, value objectivec.IObject) bool
	SetRawArrayValuesWithUint32ValuesAndNumCounters(values objectivec.IObject, values2 *uint32, counters uint64)
	SetRawArrayValuesWithUint64ValuesAndNumCounters(values objectivec.IObject, values2 *uint64, counters uint64)
	VirtualMachine() javascriptcore.JSVirtualMachine
	Context() javascriptcore.JSContext
	ExceptionHandler() unsafe.Pointer
	SetExceptionHandler(value unsafe.Pointer)
}

// Init initializes the instance.
func (d DYJSScriptingContext) Init() DYJSScriptingContext {
	rv := objc.SendIfResponds[DYJSScriptingContext](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYJSScriptingContext) Autorelease() DYJSScriptingContext {
	rv := objc.SendIfResponds[DYJSScriptingContext](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYJSScriptingContext creates a new DYJSScriptingContext instance.
func NewDYJSScriptingContext() DYJSScriptingContext {
	class := getDYJSScriptingContextClass()
	rv := objc.SendIfResponds[DYJSScriptingContext](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DYJSScriptingContext) GetValue(value objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("getValue:"), value)
	return objectivec.Object{ID: rv}
}
func (d DYJSScriptingContext) SetValues(values objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setValues:"), values)
}
func (d DYJSScriptingContext) Dealloc() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dealloc"))
}
func (d DYJSScriptingContext) _clearCache() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_clearCache"))
}

// ClearCache is an exported wrapper for the private method _clearCache.
func (d DYJSScriptingContext) ClearCache() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_clearCache")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_clearCache"}
		return err
	}
	d._clearCache()
	return nil
}

// CanClearCache reports whether the receiver responds to the private selector _clearCache.
func (d DYJSScriptingContext) CanClearCache() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_clearCache"))
}
func (d DYJSScriptingContext) CreateArrayRef(ref objectivec.IObject) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("createArrayRef:"), ref)
	return rv
}
func (d DYJSScriptingContext) SetValueValue(value objectivec.IObject, value2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setValue:value:"), value, value2)
	return objectivec.Object{ID: rv}
}
func (d DYJSScriptingContext) AllocNewContext() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("allocNewContext"))
}
func (d DYJSScriptingContext) _cachedStringFromString(string_ string) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("_cachedStringFromString:"), unsafe.Pointer(unsafe.StringData(string_+"\x00")))
	return rv
}

// CachedStringFromString is an exported wrapper for the private method _cachedStringFromString.
func (d DYJSScriptingContext) CachedStringFromString(string_ string) (unsafe.Pointer, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_cachedStringFromString:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_cachedStringFromString:"}
		return nil, err
	}
	return d._cachedStringFromString(string_), nil
}

// CanCachedStringFromString reports whether the receiver responds to the private selector _cachedStringFromString:.
func (d DYJSScriptingContext) CanCachedStringFromString() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_cachedStringFromString:"))
}
func (d DYJSScriptingContext) CallFunctionWithArguments(function objectivec.IObject, arguments objectivec.IObject) float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("callFunction:withArguments:"), function, arguments)
	return rv
}
func (d DYJSScriptingContext) CallGlobalFunction(function string) float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("callGlobalFunction:"), unsafe.Pointer(unsafe.StringData(function+"\x00")))
	return rv
}
func (d DYJSScriptingContext) EvaluteScriptScriptURL(script objectivec.IObject, url foundation.NSURL) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("evaluteScript:scriptURL:"), script, url)
	return rv
}
func (d DYJSScriptingContext) GetGlobalDouble(_double string) float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("getGlobalDouble:"), unsafe.Pointer(unsafe.StringData(_double+"\x00")))
	return rv
}
func (d DYJSScriptingContext) GetGlobalJSONObject(jsonobject string) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("getGlobalJSONObject:"), unsafe.Pointer(unsafe.StringData(jsonobject+"\x00")))
	return objectivec.Object{ID: rv}
}
func (d DYJSScriptingContext) SetGlobalDoubleValue(_double string, value float64) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setGlobalDouble:value:"), unsafe.Pointer(unsafe.StringData(_double+"\x00")), value)
}
func (d DYJSScriptingContext) SetGlobalJSONObjectValue(jsonobject string, value objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("setGlobalJSONObject:value:"), unsafe.Pointer(unsafe.StringData(jsonobject+"\x00")), value)
	return rv
}
func (d DYJSScriptingContext) SetRawArrayValuesWithUint32ValuesAndNumCounters(values objectivec.IObject, values2 *uint32, counters uint64) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setRawArrayValues:withUint32Values:andNumCounters:"), values, unsafe.Pointer(values2), counters)
}
func (d DYJSScriptingContext) SetRawArrayValuesWithUint64ValuesAndNumCounters(values objectivec.IObject, values2 *uint64, counters uint64) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setRawArrayValues:withUint64Values:andNumCounters:"), values, unsafe.Pointer(values2), counters)
}

func (_DYJSScriptingContextClass DYJSScriptingContextClass) SharedContext() DYJSScriptingContext {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DYJSScriptingContextClass.class), objc.Sel("sharedContext"))
	return DYJSScriptingContextFromID(rv)
}

func (d DYJSScriptingContext) VirtualMachine() javascriptcore.JSVirtualMachine {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("virtualMachine"))
	return javascriptcore.JSVirtualMachineFromID(objc.ID(rv))
}
func (d DYJSScriptingContext) Context() javascriptcore.JSContext {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("context"))
	return javascriptcore.JSContextFromID(objc.ID(rv))
}
func (d DYJSScriptingContext) ExceptionHandler() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("exceptionHandler"))
	return rv
}
func (d DYJSScriptingContext) SetExceptionHandler(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setExceptionHandler:"), value)
}
