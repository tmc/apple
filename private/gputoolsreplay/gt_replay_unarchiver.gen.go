// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/private/gputoolstransport"
)

// The class instance for the [GTReplayUnarchiver] class.
var (
	_GTReplayUnarchiverClass     GTReplayUnarchiverClass
	_GTReplayUnarchiverClassOnce sync.Once
)

func getGTReplayUnarchiverClass() GTReplayUnarchiverClass {
	_GTReplayUnarchiverClassOnce.Do(func() {
		_GTReplayUnarchiverClass = GTReplayUnarchiverClass{class: objc.GetClass("GTReplayUnarchiver")}
	})
	return _GTReplayUnarchiverClass
}

// GetGTReplayUnarchiverClass returns the class object for GTReplayUnarchiver.
func GetGTReplayUnarchiverClass() GTReplayUnarchiverClass {
	return getGTReplayUnarchiverClass()
}

type GTReplayUnarchiverClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayUnarchiverClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayUnarchiverClass) Alloc() GTReplayUnarchiver {
	rv := objc.SendIfResponds[GTReplayUnarchiver](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTReplayUnarchiver struct {
	gputoolstransport.GTUnarchiver
}

// GTReplayUnarchiverFromID constructs a [GTReplayUnarchiver] from an objc.ID.
func GTReplayUnarchiverFromID(id objc.ID) GTReplayUnarchiver {
	return GTReplayUnarchiver{GTUnarchiver: gputoolstransport.GTUnarchiverFromID(id)}
}

// Ensure GTReplayUnarchiver implements IGTReplayUnarchiver.
var _ IGTReplayUnarchiver = GTReplayUnarchiver{}

// An interface definition for the [GTReplayUnarchiver] class.
type IGTReplayUnarchiver interface {
	gputoolstransport.IGTUnarchiver
}

// Init initializes the instance.
func (g GTReplayUnarchiver) Init() GTReplayUnarchiver {
	rv := objc.SendIfResponds[GTReplayUnarchiver](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayUnarchiver) Autorelease() GTReplayUnarchiver {
	rv := objc.SendIfResponds[GTReplayUnarchiver](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayUnarchiver creates a new GTReplayUnarchiver instance.
func NewGTReplayUnarchiver() GTReplayUnarchiver {
	class := getGTReplayUnarchiverClass()
	rv := objc.SendIfResponds[GTReplayUnarchiver](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_GTReplayUnarchiverClass GTReplayUnarchiverClass) ASVClassSet() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTReplayUnarchiverClass.class), objc.Sel("ASVClassSet"))
	return objectivec.Object{ID: rv}
}
func (_GTReplayUnarchiverClass GTReplayUnarchiverClass) BatchDecodeClassSet() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTReplayUnarchiverClass.class), objc.Sel("batchDecodeClassSet"))
	return objectivec.Object{ID: rv}
}
func (_GTReplayUnarchiverClass GTReplayUnarchiverClass) BatchFetchClassSet() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTReplayUnarchiverClass.class), objc.Sel("batchFetchClassSet"))
	return objectivec.Object{ID: rv}
}
func (_GTReplayUnarchiverClass GTReplayUnarchiverClass) BatchQueryClassSet() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTReplayUnarchiverClass.class), objc.Sel("batchQueryClassSet"))
	return objectivec.Object{ID: rv}
}
func (_GTReplayUnarchiverClass GTReplayUnarchiverClass) FirstTopLevelResponseError(response objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTReplayUnarchiverClass.class), objc.Sel("firstTopLevelResponse:error:"), response, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (_GTReplayUnarchiverClass GTReplayUnarchiverClass) ProfileClassSet() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTReplayUnarchiverClass.class), objc.Sel("profileClassSet"))
	return objectivec.Object{ID: rv}
}
func (_GTReplayUnarchiverClass GTReplayUnarchiverClass) RootResponseClassSet() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTReplayUnarchiverClass.class), objc.Sel("rootResponseClassSet"))
	return objectivec.Object{ID: rv}
}
func (_GTReplayUnarchiverClass GTReplayUnarchiverClass) SessionClassSet() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTReplayUnarchiverClass.class), objc.Sel("sessionClassSet"))
	return objectivec.Object{ID: rv}
}
func (_GTReplayUnarchiverClass GTReplayUnarchiverClass) ShaderDebugClassSet() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTReplayUnarchiverClass.class), objc.Sel("shaderDebugClassSet"))
	return objectivec.Object{ID: rv}
}
func (_GTReplayUnarchiverClass GTReplayUnarchiverClass) StreamResponseClassSet() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTReplayUnarchiverClass.class), objc.Sel("streamResponseClassSet"))
	return objectivec.Object{ID: rv}
}
func (_GTReplayUnarchiverClass GTReplayUnarchiverClass) TopLevelResponsesError(responses objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTReplayUnarchiverClass.class), objc.Sel("topLevelResponses:error:"), responses, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
