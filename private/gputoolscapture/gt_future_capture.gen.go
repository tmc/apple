// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTFutureCapture] class.
var (
	_GTFutureCaptureClass     GTFutureCaptureClass
	_GTFutureCaptureClassOnce sync.Once
)

func getGTFutureCaptureClass() GTFutureCaptureClass {
	_GTFutureCaptureClassOnce.Do(func() {
		_GTFutureCaptureClass = GTFutureCaptureClass{class: objc.GetClass("GTFuture_capture")}
	})
	return _GTFutureCaptureClass
}

// GetGTFutureCaptureClass returns the class object for GTFuture_capture.
func GetGTFutureCaptureClass() GTFutureCaptureClass {
	return getGTFutureCaptureClass()
}

type GTFutureCaptureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTFutureCaptureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTFutureCaptureClass) Alloc() GTFutureCapture {
	rv := objc.SendIfResponds[GTFutureCapture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTFutureCapture._addDependency_REQUIRESLOCK]
//   - [GTFutureCapture._dependencies_NOLOCK]
//   - [GTFutureCapture._setResultErrorNotify_NOLOCK]
//   - [GTFutureCapture._start_NOLOCK]
//   - [GTFutureCapture._waitForDependencies_REQUIRESLOCK]
//   - [GTFutureCapture.AddResultHandler]
//   - [GTFutureCapture.BoolResult]
//   - [GTFutureCapture.Error]
//   - [GTFutureCapture.IntResult]
//   - [GTFutureCapture.NotifyGroup]
//   - [GTFutureCapture.NotifyOnQueueHandler]
//   - [GTFutureCapture.RequestResult]
//   - [GTFutureCapture.ResolveWithFuture]
//   - [GTFutureCapture.Result]
//   - [GTFutureCapture.SetError]
//   - [GTFutureCapture.SetResult]
//   - [GTFutureCapture.TimeoutAfterLabel]
//   - [GTFutureCapture.Uint32Result]
//   - [GTFutureCapture.WaitUntilResolved]
type GTFutureCapture struct {
	foundation.Operation
}

// GTFutureCaptureFromID constructs a [GTFutureCapture] from an objc.ID.
func GTFutureCaptureFromID(id objc.ID) GTFutureCapture {
	return GTFutureCapture{Operation: foundation.OperationFromID(id)}
}

// GTFuture_captureFromID is an alias for [GTFutureCaptureFromID] for cross-framework compatibility.
func GTFuture_captureFromID(id objc.ID) GTFutureCapture { return GTFutureCaptureFromID(id) }

// Ensure GTFutureCapture implements IGTFutureCapture.
var _ IGTFutureCapture = GTFutureCapture{}

// An interface definition for the [GTFutureCapture] class.
//
// # Methods
//
//   - [IGTFutureCapture._addDependency_REQUIRESLOCK]
//   - [IGTFutureCapture._dependencies_NOLOCK]
//   - [IGTFutureCapture._setResultErrorNotify_NOLOCK]
//   - [IGTFutureCapture._start_NOLOCK]
//   - [IGTFutureCapture._waitForDependencies_REQUIRESLOCK]
//   - [IGTFutureCapture.AddResultHandler]
//   - [IGTFutureCapture.BoolResult]
//   - [IGTFutureCapture.Error]
//   - [IGTFutureCapture.IntResult]
//   - [IGTFutureCapture.NotifyGroup]
//   - [IGTFutureCapture.NotifyOnQueueHandler]
//   - [IGTFutureCapture.RequestResult]
//   - [IGTFutureCapture.ResolveWithFuture]
//   - [IGTFutureCapture.Result]
//   - [IGTFutureCapture.SetError]
//   - [IGTFutureCapture.SetResult]
//   - [IGTFutureCapture.TimeoutAfterLabel]
//   - [IGTFutureCapture.Uint32Result]
//   - [IGTFutureCapture.WaitUntilResolved]
type IGTFutureCapture interface {
	foundation.IOperation

	// Topic: Methods

	_addDependency_REQUIRESLOCK(dependency_REQUIRESLOCK objectivec.IObject)
	_dependencies_NOLOCK() objectivec.IObject
	_setResultErrorNotify_NOLOCK(result objectivec.IObject, error_ objectivec.IObject, nolock bool)
	_start_NOLOCK()
	_waitForDependencies_REQUIRESLOCK() bool
	AddResultHandler(handler VoidHandler)
	BoolResult() bool
	Error() objectivec.IObject
	IntResult() int32
	NotifyGroup(group objectivec.IObject)
	NotifyOnQueueHandler(queue objectivec.IObject, handler VoidHandler)
	RequestResult(result VoidHandler)
	ResolveWithFuture(future objectivec.IObject)
	Result() objectivec.IObject
	SetError(error_ objectivec.IObject)
	SetResult(result objectivec.IObject)
	TimeoutAfterLabel(after float64, label objectivec.IObject)
	Uint32Result() uint32
	WaitUntilResolved()
}

// Init initializes the instance.
func (g GTFutureCapture) Init() GTFutureCapture {
	rv := objc.SendIfResponds[GTFutureCapture](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTFutureCapture) Autorelease() GTFutureCapture {
	rv := objc.SendIfResponds[GTFutureCapture](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTFutureCapture creates a new GTFutureCapture instance.
func NewGTFutureCapture() GTFutureCapture {
	class := getGTFutureCaptureClass()
	rv := objc.SendIfResponds[GTFutureCapture](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTFutureCapture) _addDependency_REQUIRESLOCK(dependency_REQUIRESLOCK objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_addDependency_REQUIRESLOCK:"), dependency_REQUIRESLOCK)
}

// AddDependency_REQUIRESLOCK is an exported wrapper for the private method _addDependency_REQUIRESLOCK.
func (g GTFutureCapture) AddDependency_REQUIRESLOCK(dependency_REQUIRESLOCK objectivec.IObject) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_addDependency_REQUIRESLOCK:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addDependency_REQUIRESLOCK:"}
		return err
	}
	g._addDependency_REQUIRESLOCK(dependency_REQUIRESLOCK)
	return nil
}

// CanAddDependency_REQUIRESLOCK reports whether the receiver responds to the private selector _addDependency_REQUIRESLOCK:.
func (g GTFutureCapture) CanAddDependency_REQUIRESLOCK() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_addDependency_REQUIRESLOCK:"))
}
func (g GTFutureCapture) _dependencies_NOLOCK() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_dependencies_NOLOCK"))
	return objectivec.Object{ID: rv}
}

// Dependencies_NOLOCK is an exported wrapper for the private method _dependencies_NOLOCK.
func (g GTFutureCapture) Dependencies_NOLOCK() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_dependencies_NOLOCK")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_dependencies_NOLOCK"}
		return nil, err
	}
	return g._dependencies_NOLOCK(), nil
}

// CanDependencies_NOLOCK reports whether the receiver responds to the private selector _dependencies_NOLOCK.
func (g GTFutureCapture) CanDependencies_NOLOCK() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_dependencies_NOLOCK"))
}
func (g GTFutureCapture) _setResultErrorNotify_NOLOCK(result objectivec.IObject, error_ objectivec.IObject, nolock bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_setResult:error:notify_NOLOCK:"), result, error_, nolock)
}

// SetResultErrorNotify_NOLOCK is an exported wrapper for the private method _setResultErrorNotify_NOLOCK.
func (g GTFutureCapture) SetResultErrorNotify_NOLOCK(result objectivec.IObject, error_ objectivec.IObject, nolock bool) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_setResult:error:notify_NOLOCK:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setResult:error:notify_NOLOCK:"}
		return err
	}
	g._setResultErrorNotify_NOLOCK(result, error_, nolock)
	return nil
}

// CanSetResultErrorNotify_NOLOCK reports whether the receiver responds to the private selector _setResult:error:notify_NOLOCK:.
func (g GTFutureCapture) CanSetResultErrorNotify_NOLOCK() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_setResult:error:notify_NOLOCK:"))
}
func (g GTFutureCapture) _start_NOLOCK() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_start_NOLOCK"))
}

// Start_NOLOCK is an exported wrapper for the private method _start_NOLOCK.
func (g GTFutureCapture) Start_NOLOCK() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_start_NOLOCK")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_start_NOLOCK"}
		return err
	}
	g._start_NOLOCK()
	return nil
}

// CanStart_NOLOCK reports whether the receiver responds to the private selector _start_NOLOCK.
func (g GTFutureCapture) CanStart_NOLOCK() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_start_NOLOCK"))
}
func (g GTFutureCapture) _waitForDependencies_REQUIRESLOCK() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("_waitForDependencies_REQUIRESLOCK"))
	return rv
}

// WaitForDependencies_REQUIRESLOCK is an exported wrapper for the private method _waitForDependencies_REQUIRESLOCK.
func (g GTFutureCapture) WaitForDependencies_REQUIRESLOCK() (bool, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_waitForDependencies_REQUIRESLOCK")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_waitForDependencies_REQUIRESLOCK"}
		return false, err
	}
	return g._waitForDependencies_REQUIRESLOCK(), nil
}

// CanWaitForDependencies_REQUIRESLOCK reports whether the receiver responds to the private selector _waitForDependencies_REQUIRESLOCK.
func (g GTFutureCapture) CanWaitForDependencies_REQUIRESLOCK() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_waitForDependencies_REQUIRESLOCK"))
}
func (g GTFutureCapture) AddResultHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("addResultHandler:"), _block0)
}
func (g GTFutureCapture) BoolResult() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("boolResult"))
	return rv
}
func (g GTFutureCapture) Error() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("error"))
	return objectivec.Object{ID: rv}
}
func (g GTFutureCapture) IntResult() int32 {
	rv := objc.SendIfResponds[int32](g.ID, objc.Sel("intResult"))
	return rv
}
func (g GTFutureCapture) NotifyGroup(group objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("notifyGroup:"), group)
}
func (g GTFutureCapture) NotifyOnQueueHandler(queue objectivec.IObject, handler VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("notifyOnQueue:handler:"), queue, _block1)
}
func (g GTFutureCapture) RequestResult(result VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(result)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("requestResult:"), _block0)
}
func (g GTFutureCapture) ResolveWithFuture(future objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("resolveWithFuture:"), future)
}
func (g GTFutureCapture) Result() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("result"))
	return objectivec.Object{ID: rv}
}
func (g GTFutureCapture) SetError(error_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setError:"), error_)
}
func (g GTFutureCapture) SetResult(result objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setResult:"), result)
}
func (g GTFutureCapture) TimeoutAfterLabel(after float64, label objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("timeoutAfter:label:"), after, label)
}
func (g GTFutureCapture) Uint32Result() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("uint32Result"))
	return rv
}
func (g GTFutureCapture) WaitUntilResolved() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("waitUntilResolved"))
}

func (_GTFutureCaptureClass GTFutureCaptureClass) AutomaticallyNotifiesObserversForKey(key objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTFutureCaptureClass.class), objc.Sel("automaticallyNotifiesObserversForKey:"), key)
	return rv
}
func (_GTFutureCaptureClass GTFutureCaptureClass) Future() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTFutureCaptureClass.class), objc.Sel("future"))
	return objectivec.Object{ID: rv}
}
func (_GTFutureCaptureClass GTFutureCaptureClass) FutureWithResultError(result objectivec.IObject, error_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTFutureCaptureClass.class), objc.Sel("futureWithResult:error:"), result, error_)
	return objectivec.Object{ID: rv}
}
func (_GTFutureCaptureClass GTFutureCaptureClass) LogPerformance() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTFutureCaptureClass.class), objc.Sel("logPerformance"))
	return rv
}

// AddResultHandlerSync is a synchronous wrapper around [GTFutureCapture.AddResultHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTFutureCapture) AddResultHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	g.AddResultHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// NotifyOnQueueHandlerSync is a synchronous wrapper around [GTFutureCapture.NotifyOnQueueHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTFutureCapture) NotifyOnQueueHandlerSync(ctx context.Context, queue objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	g.NotifyOnQueueHandler(queue, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// RequestResultSync is a synchronous wrapper around [GTFutureCapture.RequestResult].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTFutureCapture) RequestResultSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	g.RequestResult(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
