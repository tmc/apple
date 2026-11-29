// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLTask extends [publicapi.MLTask] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLTask{MLTask: x}
//
// # Methods
//
//   - [MLTask._canCancel]
//   - [MLTask.CanCancel]
//   - [MLTask.CanCanCancel]
//   - [MLTask._canComplete]
//   - [MLTask.CanComplete]
//   - [MLTask.CanCanComplete]
//   - [MLTask._canFail]
//   - [MLTask.CanFail]
//   - [MLTask.CanCanFail]
//   - [MLTask._canResume]
//   - [MLTask.CanResume]
//   - [MLTask.CanCanResume]
//   - [MLTask._canSuspend]
//   - [MLTask.CanSuspend]
//   - [MLTask.CanCanSuspend]
//   - [MLTask._resumeWithTaskContext]
//   - [MLTask.CompleteWithTaskContext]
//   - [MLTask.FailWithErrorTaskContext]
//   - [MLTask.ResumeWithTaskContext]
//   - [MLTask.SuspendWithTaskContext]
//   - [MLTask.TaskStatesToString]
//   - [MLTask.InitWithState]
//   - [MLTask.SetError]
//   - [MLTask.SetState]
//   - [MLTask.SyncQueue]
type MLTask struct {
	publicapi.MLTask
}

var _ publicapi.IMLTask = MLTask{}

func (m MLTask) _canCancel() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("_canCancel"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanCancel is an exported wrapper for the private method _canCancel.
func (m MLTask) CanCancel() (bool, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_canCancel")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_canCancel"}
		return false, err
	}
	return m._canCancel(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanCanCancel reports whether the receiver responds to the private selector _canCancel.
func (m MLTask) CanCanCancel() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_canCancel"))
}
func (m MLTask) _canComplete() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("_canComplete"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanComplete is an exported wrapper for the private method _canComplete.
func (m MLTask) CanComplete() (bool, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_canComplete")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_canComplete"}
		return false, err
	}
	return m._canComplete(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanCanComplete reports whether the receiver responds to the private selector _canComplete.
func (m MLTask) CanCanComplete() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_canComplete"))
}
func (m MLTask) _canFail() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("_canFail"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanFail is an exported wrapper for the private method _canFail.
func (m MLTask) CanFail() (bool, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_canFail")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_canFail"}
		return false, err
	}
	return m._canFail(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanCanFail reports whether the receiver responds to the private selector _canFail.
func (m MLTask) CanCanFail() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_canFail"))
}
func (m MLTask) _canResume() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("_canResume"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanResume is an exported wrapper for the private method _canResume.
func (m MLTask) CanResume() (bool, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_canResume")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_canResume"}
		return false, err
	}
	return m._canResume(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanCanResume reports whether the receiver responds to the private selector _canResume.
func (m MLTask) CanCanResume() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_canResume"))
}
func (m MLTask) _canSuspend() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("_canSuspend"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSuspend is an exported wrapper for the private method _canSuspend.
func (m MLTask) CanSuspend() (bool, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_canSuspend")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_canSuspend"}
		return false, err
	}
	return m._canSuspend(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanCanSuspend reports whether the receiver responds to the private selector _canSuspend.
func (m MLTask) CanCanSuspend() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_canSuspend"))
}
func (m MLTask) _resumeWithTaskContext(context objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("_resumeWithTaskContext:"), context)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTask) CompleteWithTaskContext(context objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("completeWithTaskContext:"), context)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTask) FailWithErrorTaskContext(error_ objectivec.IObject, context objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("failWithError:taskContext:"), error_, context)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTask) ResumeWithTaskContext(context objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("resumeWithTaskContext:"), context)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTask) SuspendWithTaskContext(context objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("suspendWithTaskContext:"), context)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTask) TaskStatesToString(string_ int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("taskStatesToString:"), string_)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTask) InitWithState(state int64) publicapi.MLTask {
	rv := objc.SendIfResponds[publicapi.MLTask](m.ID, objc.Sel("initWithState:"), state)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTask) SetError(value foundation.NSError) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setError:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTask) SetState(value int64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setState:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTask) SyncQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("syncQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
