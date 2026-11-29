// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVVCDuckLevel] class.
var (
	_AVVCDuckLevelClass     AVVCDuckLevelClass
	_AVVCDuckLevelClassOnce sync.Once
)

func getAVVCDuckLevelClass() AVVCDuckLevelClass {
	_AVVCDuckLevelClassOnce.Do(func() {
		_AVVCDuckLevelClass = AVVCDuckLevelClass{class: objc.GetClass("AVVCDuckLevel")}
	})
	return _AVVCDuckLevelClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAVVCDuckLevelClass returns the class object for AVVCDuckLevel.
func GetAVVCDuckLevelClass() AVVCDuckLevelClass {
	return getAVVCDuckLevelClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AVVCDuckLevelClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AVVCDuckLevelClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (ac AVVCDuckLevelClass) Alloc() AVVCDuckLevel {
	rv := objc.SendIfResponds[AVVCDuckLevel](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [AVVCDuckLevel.IsBlur]
//   - [AVVCDuckLevel.SetIsBlur]
//   - [AVVCDuckLevel.Value]
//   - [AVVCDuckLevel.SetValue]
type AVVCDuckLevel struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVVCDuckLevelFromID constructs a [AVVCDuckLevel] from an objc.ID.
func AVVCDuckLevelFromID(id objc.ID) AVVCDuckLevel {
	return AVVCDuckLevel{objectivec.Object{ID: id}}
}

// Ensure AVVCDuckLevel implements IAVVCDuckLevel.
var _ IAVVCDuckLevel = AVVCDuckLevel{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [AVVCDuckLevel] class.
//
// # Methods
//
//   - [IAVVCDuckLevel.IsBlur]
//   - [IAVVCDuckLevel.SetIsBlur]
//   - [IAVVCDuckLevel.Value]
//   - [IAVVCDuckLevel.SetValue]
type IAVVCDuckLevel interface {
	objectivec.IObject

	// Topic: Methods

	IsBlur() bool
	SetIsBlur(value bool)
	Value() foundation.NSNumber
	SetValue(value foundation.NSNumber)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (a AVVCDuckLevel) Init() AVVCDuckLevel {
	rv := objc.SendIfResponds[AVVCDuckLevel](a.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (a AVVCDuckLevel) Autorelease() AVVCDuckLevel {
	rv := objc.SendIfResponds[AVVCDuckLevel](a.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewAVVCDuckLevel creates a new AVVCDuckLevel instance.
func NewAVVCDuckLevel() AVVCDuckLevel {
	class := getAVVCDuckLevelClass()
	rv := objc.SendIfResponds[AVVCDuckLevel](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCDuckLevel) IsBlur() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("isBlur"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCDuckLevel) SetIsBlur(value bool) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setIsBlur:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCDuckLevel) Value() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("value"))
	return foundation.NSNumberFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCDuckLevel) SetValue(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setValue:"), value)
}
