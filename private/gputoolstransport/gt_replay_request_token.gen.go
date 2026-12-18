// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayRequestToken] class.
var (
	_GTReplayRequestTokenClass     GTReplayRequestTokenClass
	_GTReplayRequestTokenClassOnce sync.Once
)

func getGTReplayRequestTokenClass() GTReplayRequestTokenClass {
	_GTReplayRequestTokenClassOnce.Do(func() {
		_GTReplayRequestTokenClass = GTReplayRequestTokenClass{class: objc.GetClass("GTReplayRequestToken")}
	})
	return _GTReplayRequestTokenClass
}

// GetGTReplayRequestTokenClass returns the class object for GTReplayRequestToken.
func GetGTReplayRequestTokenClass() GTReplayRequestTokenClass {
	return getGTReplayRequestTokenClass()
}

type GTReplayRequestTokenClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayRequestTokenClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayRequestTokenClass) Alloc() GTReplayRequestToken {
	rv := objc.SendIfResponds[GTReplayRequestToken](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayRequestToken.Cancel]
//   - [GTReplayRequestToken.Completed]
//   - [GTReplayRequestToken.Pause]
//   - [GTReplayRequestToken.Resume]
//   - [GTReplayRequestToken.TokenId]
//   - [GTReplayRequestToken.WaitUntilCompleted]
//   - [GTReplayRequestToken.InitWithServiceAndTokenId]
type GTReplayRequestToken struct {
	objectivec.Object
}

// GTReplayRequestTokenFromID constructs a [GTReplayRequestToken] from an objc.ID.
func GTReplayRequestTokenFromID(id objc.ID) GTReplayRequestToken {
	return GTReplayRequestToken{objectivec.Object{ID: id}}
}

// Ensure GTReplayRequestToken implements IGTReplayRequestToken.
var _ IGTReplayRequestToken = GTReplayRequestToken{}

// An interface definition for the [GTReplayRequestToken] class.
//
// # Methods
//
//   - [IGTReplayRequestToken.Cancel]
//   - [IGTReplayRequestToken.Completed]
//   - [IGTReplayRequestToken.Pause]
//   - [IGTReplayRequestToken.Resume]
//   - [IGTReplayRequestToken.TokenId]
//   - [IGTReplayRequestToken.WaitUntilCompleted]
//   - [IGTReplayRequestToken.InitWithServiceAndTokenId]
type IGTReplayRequestToken interface {
	objectivec.IObject

	// Topic: Methods

	Cancel() bool
	Completed()
	Pause() bool
	Resume() bool
	TokenId() uint64
	WaitUntilCompleted()
	InitWithServiceAndTokenId(service objectivec.IObject, id uint64) GTReplayRequestToken
}

// Init initializes the instance.
func (g GTReplayRequestToken) Init() GTReplayRequestToken {
	rv := objc.SendIfResponds[GTReplayRequestToken](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayRequestToken) Autorelease() GTReplayRequestToken {
	rv := objc.SendIfResponds[GTReplayRequestToken](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayRequestToken creates a new GTReplayRequestToken instance.
func NewGTReplayRequestToken() GTReplayRequestToken {
	class := getGTReplayRequestTokenClass()
	rv := objc.SendIfResponds[GTReplayRequestToken](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayRequestTokenWithServiceAndTokenId(service objectivec.IObject, id uint64) GTReplayRequestToken {
	instance := getGTReplayRequestTokenClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithService:andTokenId:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayRequestToken{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithService:andTokenId:"), service, id)
	return GTReplayRequestTokenFromID(rv)
}

func (g GTReplayRequestToken) Cancel() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("cancel"))
	return rv
}
func (g GTReplayRequestToken) Completed() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("completed"))
}
func (g GTReplayRequestToken) Pause() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("pause"))
	return rv
}
func (g GTReplayRequestToken) Resume() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("resume"))
	return rv
}
func (g GTReplayRequestToken) WaitUntilCompleted() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("waitUntilCompleted"))
}
func (g GTReplayRequestToken) InitWithServiceAndTokenId(service objectivec.IObject, id uint64) GTReplayRequestToken {
	rv := objc.SendIfResponds[GTReplayRequestToken](g.ID, objc.Sel("initWithService:andTokenId:"), service, id)
	return rv
}

func (g GTReplayRequestToken) TokenId() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("tokenId"))
	return rv
}
