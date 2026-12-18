// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMLReplayToken] class.
var (
	_GTMLReplayTokenClass     GTMLReplayTokenClass
	_GTMLReplayTokenClassOnce sync.Once
)

func getGTMLReplayTokenClass() GTMLReplayTokenClass {
	_GTMLReplayTokenClassOnce.Do(func() {
		_GTMLReplayTokenClass = GTMLReplayTokenClass{class: objc.GetClass("GTMLReplayToken")}
	})
	return _GTMLReplayTokenClass
}

// GetGTMLReplayTokenClass returns the class object for GTMLReplayToken.
func GetGTMLReplayTokenClass() GTMLReplayTokenClass {
	return getGTMLReplayTokenClass()
}

type GTMLReplayTokenClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMLReplayTokenClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMLReplayTokenClass) Alloc() GTMLReplayToken {
	rv := objc.SendIfResponds[GTMLReplayToken](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMLReplayToken.Cancel]
//   - [GTMLReplayToken.Completed]
//   - [GTMLReplayToken.RequestId]
//   - [GTMLReplayToken.WaitUntilCompleted]
//   - [GTMLReplayToken.InitWithServiceRequestId]
type GTMLReplayToken struct {
	objectivec.Object
}

// GTMLReplayTokenFromID constructs a [GTMLReplayToken] from an objc.ID.
func GTMLReplayTokenFromID(id objc.ID) GTMLReplayToken {
	return GTMLReplayToken{objectivec.Object{ID: id}}
}

// Ensure GTMLReplayToken implements IGTMLReplayToken.
var _ IGTMLReplayToken = GTMLReplayToken{}

// An interface definition for the [GTMLReplayToken] class.
//
// # Methods
//
//   - [IGTMLReplayToken.Cancel]
//   - [IGTMLReplayToken.Completed]
//   - [IGTMLReplayToken.RequestId]
//   - [IGTMLReplayToken.WaitUntilCompleted]
//   - [IGTMLReplayToken.InitWithServiceRequestId]
type IGTMLReplayToken interface {
	objectivec.IObject

	// Topic: Methods

	Cancel() bool
	Completed()
	RequestId() uint64
	WaitUntilCompleted()
	InitWithServiceRequestId(service objectivec.IObject, id uint64) GTMLReplayToken
}

// Init initializes the instance.
func (g GTMLReplayToken) Init() GTMLReplayToken {
	rv := objc.SendIfResponds[GTMLReplayToken](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMLReplayToken) Autorelease() GTMLReplayToken {
	rv := objc.SendIfResponds[GTMLReplayToken](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMLReplayToken creates a new GTMLReplayToken instance.
func NewGTMLReplayToken() GTMLReplayToken {
	class := getGTMLReplayTokenClass()
	rv := objc.SendIfResponds[GTMLReplayToken](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMLReplayTokenWithServiceRequestId(service objectivec.IObject, id uint64) GTMLReplayToken {
	instance := getGTMLReplayTokenClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithService:requestId:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMLReplayToken{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithService:requestId:"), service, id)
	return GTMLReplayTokenFromID(rv)
}

func (g GTMLReplayToken) Cancel() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("cancel"))
	return rv
}
func (g GTMLReplayToken) Completed() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("completed"))
}
func (g GTMLReplayToken) WaitUntilCompleted() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("waitUntilCompleted"))
}
func (g GTMLReplayToken) InitWithServiceRequestId(service objectivec.IObject, id uint64) GTMLReplayToken {
	rv := objc.SendIfResponds[GTMLReplayToken](g.ID, objc.Sel("initWithService:requestId:"), service, id)
	return rv
}

func (g GTMLReplayToken) RequestId() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("requestId"))
	return rv
}
