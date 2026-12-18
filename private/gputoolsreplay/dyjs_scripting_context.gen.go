// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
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
//   - [DYJSScriptingContext._cachedStringFromString]
//   - [DYJSScriptingContext._clearCache]
//   - [DYJSScriptingContext.AllocNewContext]
//   - [DYJSScriptingContext.CallFunctionWithArguments]
//   - [DYJSScriptingContext.CallGlobalFunction]
//   - [DYJSScriptingContext.Context]
//   - [DYJSScriptingContext.CreateArrayRef]
//   - [DYJSScriptingContext.EvaluteScriptScriptURL]
//   - [DYJSScriptingContext.GetGlobalDouble]
//   - [DYJSScriptingContext.GetGlobalJSONObject]
//   - [DYJSScriptingContext.GetValue]
//   - [DYJSScriptingContext.SetExceptionHandler]
//   - [DYJSScriptingContext.SetGlobalDoubleValue]
//   - [DYJSScriptingContext.SetGlobalJSONObjectValue]
//   - [DYJSScriptingContext.SetRawArrayValuesWithUint32ValuesAndNumCounters]
//   - [DYJSScriptingContext.SetRawArrayValuesWithUint64ValuesAndNumCounters]
//   - [DYJSScriptingContext.SetValueValue]
//   - [DYJSScriptingContext.SetValues]
//   - [DYJSScriptingContext.VirtualMachine]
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
//   - [IDYJSScriptingContext._cachedStringFromString]
//   - [IDYJSScriptingContext._clearCache]
//   - [IDYJSScriptingContext.AllocNewContext]
//   - [IDYJSScriptingContext.CallFunctionWithArguments]
//   - [IDYJSScriptingContext.CallGlobalFunction]
//   - [IDYJSScriptingContext.Context]
//   - [IDYJSScriptingContext.CreateArrayRef]
//   - [IDYJSScriptingContext.EvaluteScriptScriptURL]
//   - [IDYJSScriptingContext.GetGlobalDouble]
//   - [IDYJSScriptingContext.GetGlobalJSONObject]
//   - [IDYJSScriptingContext.GetValue]
//   - [IDYJSScriptingContext.SetExceptionHandler]
//   - [IDYJSScriptingContext.SetGlobalDoubleValue]
//   - [IDYJSScriptingContext.SetGlobalJSONObjectValue]
//   - [IDYJSScriptingContext.SetRawArrayValuesWithUint32ValuesAndNumCounters]
//   - [IDYJSScriptingContext.SetRawArrayValuesWithUint64ValuesAndNumCounters]
//   - [IDYJSScriptingContext.SetValueValue]
//   - [IDYJSScriptingContext.SetValues]
//   - [IDYJSScriptingContext.VirtualMachine]
type IDYJSScriptingContext interface {
	objectivec.IObject

	// Topic: Methods

	_cachedStringFromString(string_ string) OpaqueJSStringRef
	_clearCache()
	AllocNewContext()
	CallFunctionWithArguments(function objectivec.IObject, arguments objectivec.IObject) float64
	CallGlobalFunction(function string) float64
	Context() javascriptcore.JSContext
	CreateArrayRef(ref objectivec.IObject) OpaqueJSValueRef
	EvaluteScriptScriptURL(script objectivec.IObject, url foundation.NSURL) bool
	GetGlobalDouble(double string) float64
	GetGlobalJSONObject(jSONObject string) objectivec.IObject
	GetValue(value objectivec.IObject) objectivec.IObject
	SetExceptionHandler(handler VoidHandler)
	SetGlobalDoubleValue(double string, value float64)
	SetGlobalJSONObjectValue(jSONObject string, value objectivec.IObject) bool
	SetRawArrayValuesWithUint32ValuesAndNumCounters(values objectivec.IObject, uint32Values *uint32, counters uint64)
	SetRawArrayValuesWithUint64ValuesAndNumCounters(values objectivec.IObject, uint64Values *uint64, counters uint64)
	SetValueValue(value objectivec.IObject, value2 objectivec.IObject) objectivec.IObject
	SetValues(values objectivec.IObject)
	VirtualMachine() javascriptcore.JSVirtualMachine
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

func (d DYJSScriptingContext) _cachedStringFromString(string_ string) OpaqueJSStringRef {
	rv := objc.SendIfResponds[OpaqueJSStringRef](d.ID, objc.Sel("_cachedStringFromString:"), unsafe.Pointer(unsafe.StringData(string_+"\x00")))
	return OpaqueJSStringRef(rv)
}

// CachedStringFromString is an exported wrapper for the private method _cachedStringFromString.
func (d DYJSScriptingContext) CachedStringFromString(string_ string) (OpaqueJSStringRef, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_cachedStringFromString:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_cachedStringFromString:"}
		return *new(OpaqueJSStringRef), err
	}
	return d._cachedStringFromString(string_), nil
}

// CanCachedStringFromString reports whether the receiver responds to the private selector _cachedStringFromString:.
func (d DYJSScriptingContext) CanCachedStringFromString() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_cachedStringFromString:"))
}
func (d DYJSScriptingContext) _clearCache() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_clearCache"))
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
func (d DYJSScriptingContext) AllocNewContext() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("allocNewContext"))
}
func (d DYJSScriptingContext) CallFunctionWithArguments(function objectivec.IObject, arguments objectivec.IObject) float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("callFunction:withArguments:"), function, arguments)
	return rv
}
func (d DYJSScriptingContext) CallGlobalFunction(function string) float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("callGlobalFunction:"), unsafe.Pointer(unsafe.StringData(function+"\x00")))
	return rv
}
func (d DYJSScriptingContext) CreateArrayRef(ref objectivec.IObject) OpaqueJSValueRef {
	rv := objc.SendIfResponds[OpaqueJSValueRef](d.ID, objc.Sel("createArrayRef:"), ref)
	return OpaqueJSValueRef(rv)
}
func (d DYJSScriptingContext) EvaluteScriptScriptURL(script objectivec.IObject, url foundation.NSURL) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("evaluteScript:scriptURL:"), script, url)
	return rv
}
func (d DYJSScriptingContext) GetGlobalDouble(double string) float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("getGlobalDouble:"), unsafe.Pointer(unsafe.StringData(double+"\x00")))
	return rv
}
func (d DYJSScriptingContext) GetGlobalJSONObject(jSONObject string) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("getGlobalJSONObject:"), unsafe.Pointer(unsafe.StringData(jSONObject+"\x00")))
	return objectivec.Object{ID: rv}
}
func (d DYJSScriptingContext) GetValue(value objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("getValue:"), value)
	return objectivec.Object{ID: rv}
}
func (d DYJSScriptingContext) SetExceptionHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setExceptionHandler:"), _block0)
}
func (d DYJSScriptingContext) SetGlobalDoubleValue(double string, value float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setGlobalDouble:value:"), unsafe.Pointer(unsafe.StringData(double+"\x00")), value)
}
func (d DYJSScriptingContext) SetGlobalJSONObjectValue(jSONObject string, value objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("setGlobalJSONObject:value:"), unsafe.Pointer(unsafe.StringData(jSONObject+"\x00")), value)
	return rv
}
func (d DYJSScriptingContext) SetRawArrayValuesWithUint32ValuesAndNumCounters(values objectivec.IObject, uint32Values *uint32, counters uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRawArrayValues:withUint32Values:andNumCounters:"), values, unsafe.Pointer(uint32Values), counters)
}
func (d DYJSScriptingContext) SetRawArrayValuesWithUint64ValuesAndNumCounters(values objectivec.IObject, uint64Values *uint64, counters uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRawArrayValues:withUint64Values:andNumCounters:"), values, unsafe.Pointer(uint64Values), counters)
}
func (d DYJSScriptingContext) SetValueValue(value objectivec.IObject, value2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setValue:value:"), value, value2)
	return objectivec.Object{ID: rv}
}
func (d DYJSScriptingContext) SetValues(values objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setValues:"), values)
}

func (_DYJSScriptingContextClass DYJSScriptingContextClass) SharedContext() DYJSScriptingContext {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DYJSScriptingContextClass.class), objc.Sel("sharedContext"))
	return DYJSScriptingContextFromID(rv)
}

func (d DYJSScriptingContext) Context() javascriptcore.JSContext {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("context"))
	return javascriptcore.JSContextFromID(objc.ID(rv))
}
func (d DYJSScriptingContext) VirtualMachine() javascriptcore.JSVirtualMachine {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("virtualMachine"))
	return javascriptcore.JSVirtualMachineFromID(objc.ID(rv))
}

// SetExceptionHandlerSync is a synchronous wrapper around [DYJSScriptingContext.SetExceptionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (d DYJSScriptingContext) SetExceptionHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.SetExceptionHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
