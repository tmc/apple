// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLSequnceAsFeatureValueArray] class.
var (
	_MLSequnceAsFeatureValueArrayClass     MLSequnceAsFeatureValueArrayClass
	_MLSequnceAsFeatureValueArrayClassOnce sync.Once
)

func getMLSequnceAsFeatureValueArrayClass() MLSequnceAsFeatureValueArrayClass {
	_MLSequnceAsFeatureValueArrayClassOnce.Do(func() {
		_MLSequnceAsFeatureValueArrayClass = MLSequnceAsFeatureValueArrayClass{class: objc.GetClass("MLSequnceAsFeatureValueArray")}
	})
	return _MLSequnceAsFeatureValueArrayClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLSequnceAsFeatureValueArrayClass returns the class object for MLSequnceAsFeatureValueArray.
func GetMLSequnceAsFeatureValueArrayClass() MLSequnceAsFeatureValueArrayClass {
	return getMLSequnceAsFeatureValueArrayClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLSequnceAsFeatureValueArrayClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLSequnceAsFeatureValueArrayClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLSequnceAsFeatureValueArrayClass) Alloc() MLSequnceAsFeatureValueArray {
	rv := objc.SendIfResponds[MLSequnceAsFeatureValueArray](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLSequnceAsFeatureValueArray.Sequence]
//   - [MLSequnceAsFeatureValueArray.InitWrappingSequence]
type MLSequnceAsFeatureValueArray struct {
	foundation.NSArray
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLSequnceAsFeatureValueArrayFromID constructs a [MLSequnceAsFeatureValueArray] from an objc.ID.
func MLSequnceAsFeatureValueArrayFromID(id objc.ID) MLSequnceAsFeatureValueArray {
	return MLSequnceAsFeatureValueArray{NSArray: foundation.NSArrayFromID(id)}
}

// Ensure MLSequnceAsFeatureValueArray implements IMLSequnceAsFeatureValueArray.
var _ IMLSequnceAsFeatureValueArray = MLSequnceAsFeatureValueArray{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLSequnceAsFeatureValueArray] class.
//
// # Methods
//
//   - [IMLSequnceAsFeatureValueArray.Sequence]
//   - [IMLSequnceAsFeatureValueArray.InitWrappingSequence]
type IMLSequnceAsFeatureValueArray interface {
	foundation.INSArray

	// Topic: Methods

	Sequence() publicapi.IMLSequence
	InitWrappingSequence(sequence objectivec.IObject) MLSequnceAsFeatureValueArray
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLSequnceAsFeatureValueArray) Init() MLSequnceAsFeatureValueArray {
	rv := objc.SendIfResponds[MLSequnceAsFeatureValueArray](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLSequnceAsFeatureValueArray) Autorelease() MLSequnceAsFeatureValueArray {
	rv := objc.SendIfResponds[MLSequnceAsFeatureValueArray](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLSequnceAsFeatureValueArray creates a new MLSequnceAsFeatureValueArray instance.
func NewMLSequnceAsFeatureValueArray() MLSequnceAsFeatureValueArray {
	class := getMLSequnceAsFeatureValueArrayClass()
	rv := objc.SendIfResponds[MLSequnceAsFeatureValueArray](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLSequnceAsFeatureValueArrayWrappingSequence(sequence objectivec.IObject) MLSequnceAsFeatureValueArray {
	instance := getMLSequnceAsFeatureValueArrayClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWrappingSequence:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLSequnceAsFeatureValueArray{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWrappingSequence:"), sequence)
	return MLSequnceAsFeatureValueArrayFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSequnceAsFeatureValueArray) InitWrappingSequence(sequence objectivec.IObject) MLSequnceAsFeatureValueArray {
	rv := objc.SendIfResponds[MLSequnceAsFeatureValueArray](m.ID, objc.Sel("initWrappingSequence:"), sequence)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSequnceAsFeatureValueArray) Sequence() publicapi.IMLSequence {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("sequence"))
	return publicapi.MLSequenceFromID(objc.ID(rv))
}
