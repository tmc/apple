// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayQuerySessionInfo] class.
var (
	_GTReplayQuerySessionInfoClass     GTReplayQuerySessionInfoClass
	_GTReplayQuerySessionInfoClassOnce sync.Once
)

func getGTReplayQuerySessionInfoClass() GTReplayQuerySessionInfoClass {
	_GTReplayQuerySessionInfoClassOnce.Do(func() {
		_GTReplayQuerySessionInfoClass = GTReplayQuerySessionInfoClass{class: objc.GetClass("GTReplayQuerySessionInfo")}
	})
	return _GTReplayQuerySessionInfoClass
}

// GetGTReplayQuerySessionInfoClass returns the class object for GTReplayQuerySessionInfo.
func GetGTReplayQuerySessionInfoClass() GTReplayQuerySessionInfoClass {
	return getGTReplayQuerySessionInfoClass()
}

type GTReplayQuerySessionInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayQuerySessionInfoClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayQuerySessionInfoClass) Alloc() GTReplayQuerySessionInfo {
	rv := objc.SendIfResponds[GTReplayQuerySessionInfo](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTReplayQuerySessionInfo struct {
	GTReplayRequest
}

// GTReplayQuerySessionInfoFromID constructs a [GTReplayQuerySessionInfo] from an objc.ID.
func GTReplayQuerySessionInfoFromID(id objc.ID) GTReplayQuerySessionInfo {
	return GTReplayQuerySessionInfo{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayQuerySessionInfo implements IGTReplayQuerySessionInfo.
var _ IGTReplayQuerySessionInfo = GTReplayQuerySessionInfo{}

// An interface definition for the [GTReplayQuerySessionInfo] class.
type IGTReplayQuerySessionInfo interface {
	IGTReplayRequest
}

// Init initializes the instance.
func (g GTReplayQuerySessionInfo) Init() GTReplayQuerySessionInfo {
	rv := objc.SendIfResponds[GTReplayQuerySessionInfo](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayQuerySessionInfo) Autorelease() GTReplayQuerySessionInfo {
	rv := objc.SendIfResponds[GTReplayQuerySessionInfo](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayQuerySessionInfo creates a new GTReplayQuerySessionInfo instance.
func NewGTReplayQuerySessionInfo() GTReplayQuerySessionInfo {
	class := getGTReplayQuerySessionInfoClass()
	rv := objc.SendIfResponds[GTReplayQuerySessionInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayQuerySessionInfoNoRequestID() GTReplayQuerySessionInfo {
	instance := getGTReplayQuerySessionInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayQuerySessionInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayQuerySessionInfoFromID(rv)
}

func NewGTReplayQuerySessionInfoWithCoder(coder objectivec.IObject) GTReplayQuerySessionInfo {
	instance := getGTReplayQuerySessionInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayQuerySessionInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayQuerySessionInfoFromID(rv)
}
