// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [ResponseState] class.
var (
	_ResponseStateClass     ResponseStateClass
	_ResponseStateClassOnce sync.Once
)

func getResponseStateClass() ResponseStateClass {
	_ResponseStateClassOnce.Do(func() {
		_ResponseStateClass = ResponseStateClass{class: objc.GetClass("_TtC24DVTInstrumentsFoundationP33_890B9C425ABA79E977C3CB755E94D44913ResponseState")}
	})
	return _ResponseStateClass
}

// GetResponseStateClass returns the class object for _TtC24DVTInstrumentsFoundationP33_890B9C425ABA79E977C3CB755E94D44913ResponseState.
func GetResponseStateClass() ResponseStateClass {
	return getResponseStateClass()
}

type ResponseStateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (rc ResponseStateClass) Class() objc.Class {
	return rc.class
}

// Alloc allocates memory for a new instance of the class.
func (rc ResponseStateClass) Alloc() ResponseState {
	rv := objc.SendIfResponds[ResponseState](objc.ID(rc.class), objc.Sel("alloc"))
	return rv
}

type ResponseState struct {
	objectivec.Object
}

// ResponseStateFromID constructs a [ResponseState] from an objc.ID.
func ResponseStateFromID(id objc.ID) ResponseState {
	return ResponseState{objectivec.Object{ID: id}}
}

// Ensure ResponseState implements IResponseState.
var _ IResponseState = ResponseState{}

// An interface definition for the [ResponseState] class.
type IResponseState interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (r ResponseState) Autorelease() ResponseState {
	rv := objc.SendIfResponds[ResponseState](r.ID, objc.Sel("autorelease"))
	return rv
}
