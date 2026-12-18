// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVVCDuckOverride] class.
var (
	_AVVCDuckOverrideClass     AVVCDuckOverrideClass
	_AVVCDuckOverrideClassOnce sync.Once
)

func getAVVCDuckOverrideClass() AVVCDuckOverrideClass {
	_AVVCDuckOverrideClassOnce.Do(func() {
		_AVVCDuckOverrideClass = AVVCDuckOverrideClass{class: objc.GetClass("AVVCDuckOverride")}
	})
	return _AVVCDuckOverrideClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAVVCDuckOverrideClass returns the class object for AVVCDuckOverride.
func GetAVVCDuckOverrideClass() AVVCDuckOverrideClass {
	return getAVVCDuckOverrideClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AVVCDuckOverrideClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AVVCDuckOverrideClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (ac AVVCDuckOverrideClass) Alloc() AVVCDuckOverride {
	rv := objc.SendIfResponds[AVVCDuckOverride](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [AVVCDuckOverride.DuckOthers]
//   - [AVVCDuckOverride.SetDuckOthers]
//   - [AVVCDuckOverride.DuckToLevel]
//   - [AVVCDuckOverride.SetDuckToLevel]
//   - [AVVCDuckOverride.IsBlur]
//   - [AVVCDuckOverride.SetIsBlur]
//   - [AVVCDuckOverride.MixWithOthers]
//   - [AVVCDuckOverride.SetMixWithOthers]
//   - [AVVCDuckOverride.InitWithDuckOthersDuckToLevelMixWithOthers]
type AVVCDuckOverride struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVVCDuckOverrideFromID constructs a [AVVCDuckOverride] from an objc.ID.
func AVVCDuckOverrideFromID(id objc.ID) AVVCDuckOverride {
	return AVVCDuckOverride{objectivec.Object{ID: id}}
}

// Ensure AVVCDuckOverride implements IAVVCDuckOverride.
var _ IAVVCDuckOverride = AVVCDuckOverride{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [AVVCDuckOverride] class.
//
// # Methods
//
//   - [IAVVCDuckOverride.DuckOthers]
//   - [IAVVCDuckOverride.SetDuckOthers]
//   - [IAVVCDuckOverride.DuckToLevel]
//   - [IAVVCDuckOverride.SetDuckToLevel]
//   - [IAVVCDuckOverride.IsBlur]
//   - [IAVVCDuckOverride.SetIsBlur]
//   - [IAVVCDuckOverride.MixWithOthers]
//   - [IAVVCDuckOverride.SetMixWithOthers]
//   - [IAVVCDuckOverride.InitWithDuckOthersDuckToLevelMixWithOthers]
type IAVVCDuckOverride interface {
	objectivec.IObject

	// Topic: Methods

	DuckOthers() foundation.NSNumber
	SetDuckOthers(value foundation.NSNumber)
	DuckToLevel() foundation.NSNumber
	SetDuckToLevel(value foundation.NSNumber)
	IsBlur() bool
	SetIsBlur(value bool)
	MixWithOthers() foundation.NSNumber
	SetMixWithOthers(value foundation.NSNumber)
	InitWithDuckOthersDuckToLevelMixWithOthers(others objectivec.IObject, level objectivec.IObject, others2 objectivec.IObject) AVVCDuckOverride
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (a AVVCDuckOverride) Init() AVVCDuckOverride {
	rv := objc.SendIfResponds[AVVCDuckOverride](a.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (a AVVCDuckOverride) Autorelease() AVVCDuckOverride {
	rv := objc.SendIfResponds[AVVCDuckOverride](a.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewAVVCDuckOverride creates a new AVVCDuckOverride instance.
func NewAVVCDuckOverride() AVVCDuckOverride {
	class := getAVVCDuckOverrideClass()
	rv := objc.SendIfResponds[AVVCDuckOverride](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewAVVCDuckOverrideWithDuckOthersDuckToLevelMixWithOthers(others objectivec.IObject, level objectivec.IObject, others2 objectivec.IObject) AVVCDuckOverride {
	instance := getAVVCDuckOverrideClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDuckOthers:duckToLevel:mixWithOthers:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return AVVCDuckOverride{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDuckOthers:duckToLevel:mixWithOthers:"), others, level, others2)
	return AVVCDuckOverrideFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCDuckOverride) InitWithDuckOthersDuckToLevelMixWithOthers(others objectivec.IObject, level objectivec.IObject, others2 objectivec.IObject) AVVCDuckOverride {
	rv := objc.SendIfResponds[AVVCDuckOverride](a.ID, objc.Sel("initWithDuckOthers:duckToLevel:mixWithOthers:"), others, level, others2)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCDuckOverride) DuckOthers() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("duckOthers"))
	return foundation.NSNumberFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCDuckOverride) SetDuckOthers(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setDuckOthers:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCDuckOverride) DuckToLevel() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("duckToLevel"))
	return foundation.NSNumberFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCDuckOverride) SetDuckToLevel(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setDuckToLevel:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCDuckOverride) IsBlur() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("isBlur"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCDuckOverride) SetIsBlur(value bool) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setIsBlur:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCDuckOverride) MixWithOthers() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("mixWithOthers"))
	return foundation.NSNumberFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCDuckOverride) SetMixWithOthers(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setMixWithOthers:"), value)
}
