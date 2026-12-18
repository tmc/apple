// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDisplayRequestToken] class.
var (
	_GTDisplayRequestTokenClass     GTDisplayRequestTokenClass
	_GTDisplayRequestTokenClassOnce sync.Once
)

func getGTDisplayRequestTokenClass() GTDisplayRequestTokenClass {
	_GTDisplayRequestTokenClassOnce.Do(func() {
		_GTDisplayRequestTokenClass = GTDisplayRequestTokenClass{class: objc.GetClass("GTDisplayRequestToken")}
	})
	return _GTDisplayRequestTokenClass
}

// GetGTDisplayRequestTokenClass returns the class object for GTDisplayRequestToken.
func GetGTDisplayRequestTokenClass() GTDisplayRequestTokenClass {
	return getGTDisplayRequestTokenClass()
}

type GTDisplayRequestTokenClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDisplayRequestTokenClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDisplayRequestTokenClass) Alloc() GTDisplayRequestToken {
	rv := objc.SendIfResponds[GTDisplayRequestToken](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDisplayRequestToken.Completed]
//   - [GTDisplayRequestToken.RequestID]
//   - [GTDisplayRequestToken.WaitUntilCompleted]
//   - [GTDisplayRequestToken.InitWithID]
type GTDisplayRequestToken struct {
	objectivec.Object
}

// GTDisplayRequestTokenFromID constructs a [GTDisplayRequestToken] from an objc.ID.
func GTDisplayRequestTokenFromID(id objc.ID) GTDisplayRequestToken {
	return GTDisplayRequestToken{objectivec.Object{ID: id}}
}

// Ensure GTDisplayRequestToken implements IGTDisplayRequestToken.
var _ IGTDisplayRequestToken = GTDisplayRequestToken{}

// An interface definition for the [GTDisplayRequestToken] class.
//
// # Methods
//
//   - [IGTDisplayRequestToken.Completed]
//   - [IGTDisplayRequestToken.RequestID]
//   - [IGTDisplayRequestToken.WaitUntilCompleted]
//   - [IGTDisplayRequestToken.InitWithID]
type IGTDisplayRequestToken interface {
	objectivec.IObject

	// Topic: Methods

	Completed()
	RequestID() uint64
	WaitUntilCompleted()
	InitWithID(id uint64) GTDisplayRequestToken
}

// Init initializes the instance.
func (g GTDisplayRequestToken) Init() GTDisplayRequestToken {
	rv := objc.SendIfResponds[GTDisplayRequestToken](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDisplayRequestToken) Autorelease() GTDisplayRequestToken {
	rv := objc.SendIfResponds[GTDisplayRequestToken](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDisplayRequestToken creates a new GTDisplayRequestToken instance.
func NewGTDisplayRequestToken() GTDisplayRequestToken {
	class := getGTDisplayRequestTokenClass()
	rv := objc.SendIfResponds[GTDisplayRequestToken](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDisplayRequestTokenWithID(id uint64) GTDisplayRequestToken {
	instance := getGTDisplayRequestTokenClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithID:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDisplayRequestToken{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithID:"), id)
	return GTDisplayRequestTokenFromID(rv)
}

func (g GTDisplayRequestToken) Completed() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("completed"))
}
func (g GTDisplayRequestToken) WaitUntilCompleted() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("waitUntilCompleted"))
}
func (g GTDisplayRequestToken) InitWithID(id uint64) GTDisplayRequestToken {
	rv := objc.SendIfResponds[GTDisplayRequestToken](g.ID, objc.Sel("initWithID:"), id)
	return rv
}

func (g GTDisplayRequestToken) RequestID() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("requestID"))
	return rv
}
