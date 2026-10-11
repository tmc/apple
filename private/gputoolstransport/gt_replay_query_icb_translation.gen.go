// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayQueryICBTranslation] class.
var (
	_GTReplayQueryICBTranslationClass     GTReplayQueryICBTranslationClass
	_GTReplayQueryICBTranslationClassOnce sync.Once
)

func getGTReplayQueryICBTranslationClass() GTReplayQueryICBTranslationClass {
	_GTReplayQueryICBTranslationClassOnce.Do(func() {
		_GTReplayQueryICBTranslationClass = GTReplayQueryICBTranslationClass{class: objc.GetClass("GTReplayQueryICBTranslation")}
	})
	return _GTReplayQueryICBTranslationClass
}

// GetGTReplayQueryICBTranslationClass returns the class object for GTReplayQueryICBTranslation.
func GetGTReplayQueryICBTranslationClass() GTReplayQueryICBTranslationClass {
	return getGTReplayQueryICBTranslationClass()
}

type GTReplayQueryICBTranslationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayQueryICBTranslationClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayQueryICBTranslationClass) Alloc() GTReplayQueryICBTranslation {
	rv := objc.SendIfResponds[GTReplayQueryICBTranslation](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayQueryICBTranslation.DispatchUID]
//   - [GTReplayQueryICBTranslation.SetDispatchUID]
type GTReplayQueryICBTranslation struct {
	GTReplayRequest
}

// GTReplayQueryICBTranslationFromID constructs a [GTReplayQueryICBTranslation] from an objc.ID.
func GTReplayQueryICBTranslationFromID(id objc.ID) GTReplayQueryICBTranslation {
	return GTReplayQueryICBTranslation{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayQueryICBTranslation implements IGTReplayQueryICBTranslation.
var _ IGTReplayQueryICBTranslation = GTReplayQueryICBTranslation{}

// An interface definition for the [GTReplayQueryICBTranslation] class.
//
// # Methods
//
//   - [IGTReplayQueryICBTranslation.DispatchUID]
//   - [IGTReplayQueryICBTranslation.SetDispatchUID]
type IGTReplayQueryICBTranslation interface {
	IGTReplayRequest

	// Topic: Methods

	DispatchUID() unsafe.Pointer
	SetDispatchUID(value unsafe.Pointer)
}

// Init initializes the instance.
func (g GTReplayQueryICBTranslation) Init() GTReplayQueryICBTranslation {
	rv := objc.SendIfResponds[GTReplayQueryICBTranslation](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayQueryICBTranslation) Autorelease() GTReplayQueryICBTranslation {
	rv := objc.SendIfResponds[GTReplayQueryICBTranslation](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayQueryICBTranslation creates a new GTReplayQueryICBTranslation instance.
func NewGTReplayQueryICBTranslation() GTReplayQueryICBTranslation {
	class := getGTReplayQueryICBTranslationClass()
	rv := objc.SendIfResponds[GTReplayQueryICBTranslation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayQueryICBTranslationNoRequestID() GTReplayQueryICBTranslation {
	instance := getGTReplayQueryICBTranslationClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayQueryICBTranslationFromID(rv)
}

func NewGTReplayQueryICBTranslationWithCoder(coder objectivec.IObject) GTReplayQueryICBTranslation {
	instance := getGTReplayQueryICBTranslationClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayQueryICBTranslationFromID(rv)
}

func (g GTReplayQueryICBTranslation) DispatchUID() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("dispatchUID"))
	return rv
}
func (g GTReplayQueryICBTranslation) SetDispatchUID(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDispatchUID:"), value)
}
