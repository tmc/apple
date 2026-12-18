// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTCaptureArchiveOverrideKey] class.
var (
	_GTCaptureArchiveOverrideKeyClass     GTCaptureArchiveOverrideKeyClass
	_GTCaptureArchiveOverrideKeyClassOnce sync.Once
)

func getGTCaptureArchiveOverrideKeyClass() GTCaptureArchiveOverrideKeyClass {
	_GTCaptureArchiveOverrideKeyClassOnce.Do(func() {
		_GTCaptureArchiveOverrideKeyClass = GTCaptureArchiveOverrideKeyClass{class: objc.GetClass("GTCaptureArchiveOverrideKey")}
	})
	return _GTCaptureArchiveOverrideKeyClass
}

// GetGTCaptureArchiveOverrideKeyClass returns the class object for GTCaptureArchiveOverrideKey.
func GetGTCaptureArchiveOverrideKeyClass() GTCaptureArchiveOverrideKeyClass {
	return getGTCaptureArchiveOverrideKeyClass()
}

type GTCaptureArchiveOverrideKeyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTCaptureArchiveOverrideKeyClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTCaptureArchiveOverrideKeyClass) Alloc() GTCaptureArchiveOverrideKey {
	rv := objc.SendIfResponds[GTCaptureArchiveOverrideKey](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTCaptureArchiveOverrideKey.EncodeWithCoder]
//   - [GTCaptureArchiveOverrideKey.Platform]
//   - [GTCaptureArchiveOverrideKey.SetPlatform]
//   - [GTCaptureArchiveOverrideKey.RiaGeneration]
//   - [GTCaptureArchiveOverrideKey.SetRiaGeneration]
//   - [GTCaptureArchiveOverrideKey.InitWithCoder]
type GTCaptureArchiveOverrideKey struct {
	objectivec.Object
}

// GTCaptureArchiveOverrideKeyFromID constructs a [GTCaptureArchiveOverrideKey] from an objc.ID.
func GTCaptureArchiveOverrideKeyFromID(id objc.ID) GTCaptureArchiveOverrideKey {
	return GTCaptureArchiveOverrideKey{objectivec.Object{ID: id}}
}

// Ensure GTCaptureArchiveOverrideKey implements IGTCaptureArchiveOverrideKey.
var _ IGTCaptureArchiveOverrideKey = GTCaptureArchiveOverrideKey{}

// An interface definition for the [GTCaptureArchiveOverrideKey] class.
//
// # Methods
//
//   - [IGTCaptureArchiveOverrideKey.EncodeWithCoder]
//   - [IGTCaptureArchiveOverrideKey.Platform]
//   - [IGTCaptureArchiveOverrideKey.SetPlatform]
//   - [IGTCaptureArchiveOverrideKey.RiaGeneration]
//   - [IGTCaptureArchiveOverrideKey.SetRiaGeneration]
//   - [IGTCaptureArchiveOverrideKey.InitWithCoder]
type IGTCaptureArchiveOverrideKey interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	Platform() string
	SetPlatform(value string)
	RiaGeneration() foundation.NSNumber
	SetRiaGeneration(value foundation.NSNumber)
	InitWithCoder(coder foundation.INSCoder) GTCaptureArchiveOverrideKey
}

// Init initializes the instance.
func (g GTCaptureArchiveOverrideKey) Init() GTCaptureArchiveOverrideKey {
	rv := objc.SendIfResponds[GTCaptureArchiveOverrideKey](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTCaptureArchiveOverrideKey) Autorelease() GTCaptureArchiveOverrideKey {
	rv := objc.SendIfResponds[GTCaptureArchiveOverrideKey](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTCaptureArchiveOverrideKey creates a new GTCaptureArchiveOverrideKey instance.
func NewGTCaptureArchiveOverrideKey() GTCaptureArchiveOverrideKey {
	class := getGTCaptureArchiveOverrideKeyClass()
	rv := objc.SendIfResponds[GTCaptureArchiveOverrideKey](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTCaptureArchiveOverrideKeyWithCoder(coder objectivec.IObject) GTCaptureArchiveOverrideKey {
	instance := getGTCaptureArchiveOverrideKeyClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCaptureArchiveOverrideKey{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTCaptureArchiveOverrideKeyFromID(rv)
}

func (g GTCaptureArchiveOverrideKey) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTCaptureArchiveOverrideKey) InitWithCoder(coder foundation.INSCoder) GTCaptureArchiveOverrideKey {
	rv := objc.SendIfResponds[GTCaptureArchiveOverrideKey](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTCaptureArchiveOverrideKeyClass GTCaptureArchiveOverrideKeyClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTCaptureArchiveOverrideKeyClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTCaptureArchiveOverrideKey) Platform() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("platform"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTCaptureArchiveOverrideKey) SetPlatform(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPlatform:"), objc.String(value))
}
func (g GTCaptureArchiveOverrideKey) RiaGeneration() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("riaGeneration"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (g GTCaptureArchiveOverrideKey) SetRiaGeneration(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRiaGeneration:"), value)
}
