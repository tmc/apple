// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTelemetryRequestToken] class.
var (
	_GTTelemetryRequestTokenClass     GTTelemetryRequestTokenClass
	_GTTelemetryRequestTokenClassOnce sync.Once
)

func getGTTelemetryRequestTokenClass() GTTelemetryRequestTokenClass {
	_GTTelemetryRequestTokenClassOnce.Do(func() {
		_GTTelemetryRequestTokenClass = GTTelemetryRequestTokenClass{class: objc.GetClass("GTTelemetryRequestToken")}
	})
	return _GTTelemetryRequestTokenClass
}

// GetGTTelemetryRequestTokenClass returns the class object for GTTelemetryRequestToken.
func GetGTTelemetryRequestTokenClass() GTTelemetryRequestTokenClass {
	return getGTTelemetryRequestTokenClass()
}

type GTTelemetryRequestTokenClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTelemetryRequestTokenClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTelemetryRequestTokenClass) Alloc() GTTelemetryRequestToken {
	rv := objc.SendIfResponds[GTTelemetryRequestToken](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTelemetryRequestToken.Completed]
//   - [GTTelemetryRequestToken.TokenId]
//   - [GTTelemetryRequestToken.WaitUntilCompleted]
//   - [GTTelemetryRequestToken.InitWithServiceAndTokenId]
type GTTelemetryRequestToken struct {
	objectivec.Object
}

// GTTelemetryRequestTokenFromID constructs a [GTTelemetryRequestToken] from an objc.ID.
func GTTelemetryRequestTokenFromID(id objc.ID) GTTelemetryRequestToken {
	return GTTelemetryRequestToken{objectivec.Object{ID: id}}
}

// Ensure GTTelemetryRequestToken implements IGTTelemetryRequestToken.
var _ IGTTelemetryRequestToken = GTTelemetryRequestToken{}

// An interface definition for the [GTTelemetryRequestToken] class.
//
// # Methods
//
//   - [IGTTelemetryRequestToken.Completed]
//   - [IGTTelemetryRequestToken.TokenId]
//   - [IGTTelemetryRequestToken.WaitUntilCompleted]
//   - [IGTTelemetryRequestToken.InitWithServiceAndTokenId]
type IGTTelemetryRequestToken interface {
	objectivec.IObject

	// Topic: Methods

	Completed()
	TokenId() uint64
	WaitUntilCompleted()
	InitWithServiceAndTokenId(service objectivec.IObject, id uint64) GTTelemetryRequestToken
}

// Init initializes the instance.
func (g GTTelemetryRequestToken) Init() GTTelemetryRequestToken {
	rv := objc.SendIfResponds[GTTelemetryRequestToken](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTelemetryRequestToken) Autorelease() GTTelemetryRequestToken {
	rv := objc.SendIfResponds[GTTelemetryRequestToken](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTelemetryRequestToken creates a new GTTelemetryRequestToken instance.
func NewGTTelemetryRequestToken() GTTelemetryRequestToken {
	class := getGTTelemetryRequestTokenClass()
	rv := objc.SendIfResponds[GTTelemetryRequestToken](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTelemetryRequestTokenWithServiceAndTokenId(service objectivec.IObject, id uint64) GTTelemetryRequestToken {
	instance := getGTTelemetryRequestTokenClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithService:andTokenId:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTTelemetryRequestToken{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithService:andTokenId:"), service, id)
	return GTTelemetryRequestTokenFromID(rv)
}

func (g GTTelemetryRequestToken) Completed() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("completed"))
}
func (g GTTelemetryRequestToken) WaitUntilCompleted() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("waitUntilCompleted"))
}
func (g GTTelemetryRequestToken) InitWithServiceAndTokenId(service objectivec.IObject, id uint64) GTTelemetryRequestToken {
	rv := objc.SendIfResponds[GTTelemetryRequestToken](g.ID, objc.Sel("initWithService:andTokenId:"), service, id)
	return rv
}

func (g GTTelemetryRequestToken) TokenId() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("tokenId"))
	return rv
}
