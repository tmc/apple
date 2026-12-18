// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTFutureReplayer] class.
var (
	_GTFutureReplayerClass     GTFutureReplayerClass
	_GTFutureReplayerClassOnce sync.Once
)

func getGTFutureReplayerClass() GTFutureReplayerClass {
	_GTFutureReplayerClassOnce.Do(func() {
		_GTFutureReplayerClass = GTFutureReplayerClass{class: objc.GetClass("GTFuture_replayer")}
	})
	return _GTFutureReplayerClass
}

// GetGTFutureReplayerClass returns the class object for GTFuture_replayer.
func GetGTFutureReplayerClass() GTFutureReplayerClass {
	return getGTFutureReplayerClass()
}

type GTFutureReplayerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTFutureReplayerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTFutureReplayerClass) Alloc() GTFutureReplayer {
	rv := objc.SendIfResponds[GTFutureReplayer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTFutureReplayer._addDependency_REQUIRESLOCK]
//   - [GTFutureReplayer._dependencies_NOLOCK]
//   - [GTFutureReplayer._setResultErrorNotify_NOLOCK]
//   - [GTFutureReplayer._start_NOLOCK]
//   - [GTFutureReplayer._waitForDependencies_REQUIRESLOCK]
//   - [GTFutureReplayer.AddResultHandler]
//   - [GTFutureReplayer.BoolResult]
//   - [GTFutureReplayer.Error]
//   - [GTFutureReplayer.IntResult]
//   - [GTFutureReplayer.NotifyGroup]
//   - [GTFutureReplayer.NotifyOnQueueHandler]
//   - [GTFutureReplayer.RequestResult]
//   - [GTFutureReplayer.ResolveWithFuture]
//   - [GTFutureReplayer.Result]
//   - [GTFutureReplayer.SetError]
//   - [GTFutureReplayer.SetResult]
//   - [GTFutureReplayer.TimeoutAfterLabel]
//   - [GTFutureReplayer.Uint32Result]
//   - [GTFutureReplayer.WaitUntilResolved]
type GTFutureReplayer struct {
	foundation.Operation
}

// GTFutureReplayerFromID constructs a [GTFutureReplayer] from an objc.ID.
func GTFutureReplayerFromID(id objc.ID) GTFutureReplayer {
	return GTFutureReplayer{Operation: foundation.OperationFromID(id)}
}

// GTFuture_replayerFromID is an alias for [GTFutureReplayerFromID] for cross-framework compatibility.
func GTFuture_replayerFromID(id objc.ID) GTFutureReplayer { return GTFutureReplayerFromID(id) }

// Ensure GTFutureReplayer implements IGTFutureReplayer.
var _ IGTFutureReplayer = GTFutureReplayer{}

// An interface definition for the [GTFutureReplayer] class.
//
// # Methods
//
//   - [IGTFutureReplayer._addDependency_REQUIRESLOCK]
//   - [IGTFutureReplayer._dependencies_NOLOCK]
//   - [IGTFutureReplayer._setResultErrorNotify_NOLOCK]
//   - [IGTFutureReplayer._start_NOLOCK]
//   - [IGTFutureReplayer._waitForDependencies_REQUIRESLOCK]
//   - [IGTFutureReplayer.AddResultHandler]
//   - [IGTFutureReplayer.BoolResult]
//   - [IGTFutureReplayer.Error]
//   - [IGTFutureReplayer.IntResult]
//   - [IGTFutureReplayer.NotifyGroup]
//   - [IGTFutureReplayer.NotifyOnQueueHandler]
//   - [IGTFutureReplayer.RequestResult]
//   - [IGTFutureReplayer.ResolveWithFuture]
//   - [IGTFutureReplayer.Result]
//   - [IGTFutureReplayer.SetError]
//   - [IGTFutureReplayer.SetResult]
//   - [IGTFutureReplayer.TimeoutAfterLabel]
//   - [IGTFutureReplayer.Uint32Result]
//   - [IGTFutureReplayer.WaitUntilResolved]
type IGTFutureReplayer interface {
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
func (g GTFutureReplayer) Init() GTFutureReplayer {
	rv := objc.SendIfResponds[GTFutureReplayer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTFutureReplayer) Autorelease() GTFutureReplayer {
	rv := objc.SendIfResponds[GTFutureReplayer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTFutureReplayer creates a new GTFutureReplayer instance.
func NewGTFutureReplayer() GTFutureReplayer {
	class := getGTFutureReplayerClass()
	rv := objc.SendIfResponds[GTFutureReplayer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTFutureReplayer) _addDependency_REQUIRESLOCK(dependency_REQUIRESLOCK objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_addDependency_REQUIRESLOCK:"), dependency_REQUIRESLOCK)
}

// AddDependency_REQUIRESLOCK is an exported wrapper for the private method _addDependency_REQUIRESLOCK.
func (g GTFutureReplayer) AddDependency_REQUIRESLOCK(dependency_REQUIRESLOCK objectivec.IObject) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_addDependency_REQUIRESLOCK:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addDependency_REQUIRESLOCK:"}
		return err
	}
	g._addDependency_REQUIRESLOCK(dependency_REQUIRESLOCK)
	return nil
}

// CanAddDependency_REQUIRESLOCK reports whether the receiver responds to the private selector _addDependency_REQUIRESLOCK:.
func (g GTFutureReplayer) CanAddDependency_REQUIRESLOCK() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_addDependency_REQUIRESLOCK:"))
}
func (g GTFutureReplayer) _dependencies_NOLOCK() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_dependencies_NOLOCK"))
	return objectivec.Object{ID: rv}
}

// Dependencies_NOLOCK is an exported wrapper for the private method _dependencies_NOLOCK.
func (g GTFutureReplayer) Dependencies_NOLOCK() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_dependencies_NOLOCK")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_dependencies_NOLOCK"}
		return nil, err
	}
	return g._dependencies_NOLOCK(), nil
}

// CanDependencies_NOLOCK reports whether the receiver responds to the private selector _dependencies_NOLOCK.
func (g GTFutureReplayer) CanDependencies_NOLOCK() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_dependencies_NOLOCK"))
}
func (g GTFutureReplayer) _setResultErrorNotify_NOLOCK(result objectivec.IObject, error_ objectivec.IObject, nolock bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_setResult:error:notify_NOLOCK:"), result, error_, nolock)
}

// SetResultErrorNotify_NOLOCK is an exported wrapper for the private method _setResultErrorNotify_NOLOCK.
func (g GTFutureReplayer) SetResultErrorNotify_NOLOCK(result objectivec.IObject, error_ objectivec.IObject, nolock bool) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_setResult:error:notify_NOLOCK:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setResult:error:notify_NOLOCK:"}
		return err
	}
	g._setResultErrorNotify_NOLOCK(result, error_, nolock)
	return nil
}

// CanSetResultErrorNotify_NOLOCK reports whether the receiver responds to the private selector _setResult:error:notify_NOLOCK:.
func (g GTFutureReplayer) CanSetResultErrorNotify_NOLOCK() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_setResult:error:notify_NOLOCK:"))
}
func (g GTFutureReplayer) _start_NOLOCK() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_start_NOLOCK"))
}

// Start_NOLOCK is an exported wrapper for the private method _start_NOLOCK.
func (g GTFutureReplayer) Start_NOLOCK() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_start_NOLOCK")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_start_NOLOCK"}
		return err
	}
	g._start_NOLOCK()
	return nil
}

// CanStart_NOLOCK reports whether the receiver responds to the private selector _start_NOLOCK.
func (g GTFutureReplayer) CanStart_NOLOCK() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_start_NOLOCK"))
}
func (g GTFutureReplayer) _waitForDependencies_REQUIRESLOCK() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("_waitForDependencies_REQUIRESLOCK"))
	return rv
}

// WaitForDependencies_REQUIRESLOCK is an exported wrapper for the private method _waitForDependencies_REQUIRESLOCK.
func (g GTFutureReplayer) WaitForDependencies_REQUIRESLOCK() (bool, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_waitForDependencies_REQUIRESLOCK")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_waitForDependencies_REQUIRESLOCK"}
		return false, err
	}
	return g._waitForDependencies_REQUIRESLOCK(), nil
}

// CanWaitForDependencies_REQUIRESLOCK reports whether the receiver responds to the private selector _waitForDependencies_REQUIRESLOCK.
func (g GTFutureReplayer) CanWaitForDependencies_REQUIRESLOCK() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_waitForDependencies_REQUIRESLOCK"))
}
func (g GTFutureReplayer) AddResultHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("addResultHandler:"), _block0)
}
func (g GTFutureReplayer) BoolResult() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("boolResult"))
	return rv
}
func (g GTFutureReplayer) Error() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("error"))
	return objectivec.Object{ID: rv}
}
func (g GTFutureReplayer) IntResult() int32 {
	rv := objc.SendIfResponds[int32](g.ID, objc.Sel("intResult"))
	return rv
}
func (g GTFutureReplayer) NotifyGroup(group objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("notifyGroup:"), group)
}
func (g GTFutureReplayer) NotifyOnQueueHandler(queue objectivec.IObject, handler VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("notifyOnQueue:handler:"), queue, _block1)
}
func (g GTFutureReplayer) RequestResult(result VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(result)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("requestResult:"), _block0)
}
func (g GTFutureReplayer) ResolveWithFuture(future objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("resolveWithFuture:"), future)
}
func (g GTFutureReplayer) Result() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("result"))
	return objectivec.Object{ID: rv}
}
func (g GTFutureReplayer) SetError(error_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setError:"), error_)
}
func (g GTFutureReplayer) SetResult(result objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setResult:"), result)
}
func (g GTFutureReplayer) TimeoutAfterLabel(after float64, label objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("timeoutAfter:label:"), after, label)
}
func (g GTFutureReplayer) Uint32Result() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("uint32Result"))
	return rv
}
func (g GTFutureReplayer) WaitUntilResolved() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("waitUntilResolved"))
}

func (_GTFutureReplayerClass GTFutureReplayerClass) AutomaticallyNotifiesObserversForKey(key objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTFutureReplayerClass.class), objc.Sel("automaticallyNotifiesObserversForKey:"), key)
	return rv
}
func (_GTFutureReplayerClass GTFutureReplayerClass) Future() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTFutureReplayerClass.class), objc.Sel("future"))
	return objectivec.Object{ID: rv}
}
func (_GTFutureReplayerClass GTFutureReplayerClass) FutureWithResultError(result objectivec.IObject, error_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTFutureReplayerClass.class), objc.Sel("futureWithResult:error:"), result, error_)
	return objectivec.Object{ID: rv}
}
func (_GTFutureReplayerClass GTFutureReplayerClass) LogPerformance() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTFutureReplayerClass.class), objc.Sel("logPerformance"))
	return rv
}

// AddResultHandlerSync is a synchronous wrapper around [GTFutureReplayer.AddResultHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTFutureReplayer) AddResultHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	g.AddResultHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// NotifyOnQueueHandlerSync is a synchronous wrapper around [GTFutureReplayer.NotifyOnQueueHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTFutureReplayer) NotifyOnQueueHandlerSync(ctx context.Context, queue objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	g.NotifyOnQueueHandler(queue, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// RequestResultSync is a synchronous wrapper around [GTFutureReplayer.RequestResult].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTFutureReplayer) RequestResultSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	g.RequestResult(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
