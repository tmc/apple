// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTCaptureRequestToken] class.
var (
	_GTCaptureRequestTokenClass     GTCaptureRequestTokenClass
	_GTCaptureRequestTokenClassOnce sync.Once
)

func getGTCaptureRequestTokenClass() GTCaptureRequestTokenClass {
	_GTCaptureRequestTokenClassOnce.Do(func() {
		_GTCaptureRequestTokenClass = GTCaptureRequestTokenClass{class: objc.GetClass("GTCaptureRequestToken")}
	})
	return _GTCaptureRequestTokenClass
}

// GetGTCaptureRequestTokenClass returns the class object for GTCaptureRequestToken.
func GetGTCaptureRequestTokenClass() GTCaptureRequestTokenClass {
	return getGTCaptureRequestTokenClass()
}

type GTCaptureRequestTokenClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTCaptureRequestTokenClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTCaptureRequestTokenClass) Alloc() GTCaptureRequestToken {
	rv := objc.SendIfResponds[GTCaptureRequestToken](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTCaptureRequestToken.Completed]
//   - [GTCaptureRequestToken.TokenId]
//   - [GTCaptureRequestToken.WaitUntilCompleted]
//   - [GTCaptureRequestToken.InitWithCaptureServiceAndTokenId]
type GTCaptureRequestToken struct {
	objectivec.Object
}

// GTCaptureRequestTokenFromID constructs a [GTCaptureRequestToken] from an objc.ID.
func GTCaptureRequestTokenFromID(id objc.ID) GTCaptureRequestToken {
	return GTCaptureRequestToken{objectivec.Object{ID: id}}
}

// Ensure GTCaptureRequestToken implements IGTCaptureRequestToken.
var _ IGTCaptureRequestToken = GTCaptureRequestToken{}

// An interface definition for the [GTCaptureRequestToken] class.
//
// # Methods
//
//   - [IGTCaptureRequestToken.Completed]
//   - [IGTCaptureRequestToken.TokenId]
//   - [IGTCaptureRequestToken.WaitUntilCompleted]
//   - [IGTCaptureRequestToken.InitWithCaptureServiceAndTokenId]
type IGTCaptureRequestToken interface {
	objectivec.IObject

	// Topic: Methods

	Completed()
	TokenId() uint64
	WaitUntilCompleted()
	InitWithCaptureServiceAndTokenId(service objectivec.IObject, id uint64) GTCaptureRequestToken
}

// Init initializes the instance.
func (g GTCaptureRequestToken) Init() GTCaptureRequestToken {
	rv := objc.SendIfResponds[GTCaptureRequestToken](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTCaptureRequestToken) Autorelease() GTCaptureRequestToken {
	rv := objc.SendIfResponds[GTCaptureRequestToken](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTCaptureRequestToken creates a new GTCaptureRequestToken instance.
func NewGTCaptureRequestToken() GTCaptureRequestToken {
	class := getGTCaptureRequestTokenClass()
	rv := objc.SendIfResponds[GTCaptureRequestToken](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTCaptureRequestTokenWithCaptureServiceAndTokenId(service objectivec.IObject, id uint64) GTCaptureRequestToken {
	instance := getGTCaptureRequestTokenClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCaptureService:andTokenId:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCaptureRequestToken{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCaptureService:andTokenId:"), service, id)
	return GTCaptureRequestTokenFromID(rv)
}

func (g GTCaptureRequestToken) Completed() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("completed"))
}
func (g GTCaptureRequestToken) WaitUntilCompleted() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("waitUntilCompleted"))
}
func (g GTCaptureRequestToken) InitWithCaptureServiceAndTokenId(service objectivec.IObject, id uint64) GTCaptureRequestToken {
	rv := objc.SendIfResponds[GTCaptureRequestToken](g.ID, objc.Sel("initWithCaptureService:andTokenId:"), service, id)
	return rv
}

func (g GTCaptureRequestToken) TokenId() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("tokenId"))
	return rv
}
