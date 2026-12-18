// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayLoadRequest] class.
var (
	_GTReplayLoadRequestClass     GTReplayLoadRequestClass
	_GTReplayLoadRequestClassOnce sync.Once
)

func getGTReplayLoadRequestClass() GTReplayLoadRequestClass {
	_GTReplayLoadRequestClassOnce.Do(func() {
		_GTReplayLoadRequestClass = GTReplayLoadRequestClass{class: objc.GetClass("GTReplayLoadRequest")}
	})
	return _GTReplayLoadRequestClass
}

// GetGTReplayLoadRequestClass returns the class object for GTReplayLoadRequest.
func GetGTReplayLoadRequestClass() GTReplayLoadRequestClass {
	return getGTReplayLoadRequestClass()
}

type GTReplayLoadRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayLoadRequestClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayLoadRequestClass) Alloc() GTReplayLoadRequest {
	rv := objc.SendIfResponds[GTReplayLoadRequest](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayLoadRequest.GputraceURL]
//   - [GTReplayLoadRequest.SetGputraceURL]
type GTReplayLoadRequest struct {
	GTReplayRequest
}

// GTReplayLoadRequestFromID constructs a [GTReplayLoadRequest] from an objc.ID.
func GTReplayLoadRequestFromID(id objc.ID) GTReplayLoadRequest {
	return GTReplayLoadRequest{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayLoadRequest implements IGTReplayLoadRequest.
var _ IGTReplayLoadRequest = GTReplayLoadRequest{}

// An interface definition for the [GTReplayLoadRequest] class.
//
// # Methods
//
//   - [IGTReplayLoadRequest.GputraceURL]
//   - [IGTReplayLoadRequest.SetGputraceURL]
type IGTReplayLoadRequest interface {
	IGTReplayRequest

	// Topic: Methods

	GputraceURL() foundation.NSURL
	SetGputraceURL(value foundation.NSURL)
}

// Init initializes the instance.
func (g GTReplayLoadRequest) Init() GTReplayLoadRequest {
	rv := objc.SendIfResponds[GTReplayLoadRequest](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayLoadRequest) Autorelease() GTReplayLoadRequest {
	rv := objc.SendIfResponds[GTReplayLoadRequest](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayLoadRequest creates a new GTReplayLoadRequest instance.
func NewGTReplayLoadRequest() GTReplayLoadRequest {
	class := getGTReplayLoadRequestClass()
	rv := objc.SendIfResponds[GTReplayLoadRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayLoadRequestNoRequestID() GTReplayLoadRequest {
	instance := getGTReplayLoadRequestClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayLoadRequest{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayLoadRequestFromID(rv)
}

func NewGTReplayLoadRequestWithCoder(coder objectivec.IObject) GTReplayLoadRequest {
	instance := getGTReplayLoadRequestClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayLoadRequest{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayLoadRequestFromID(rv)
}

func (g GTReplayLoadRequest) GputraceURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("gputraceURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}
func (g GTReplayLoadRequest) SetGputraceURL(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setGputraceURL:"), value)
}
