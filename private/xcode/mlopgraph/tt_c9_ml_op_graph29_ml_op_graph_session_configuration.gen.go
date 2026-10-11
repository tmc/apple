// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphSessionConfiguration] class.
var (
	_MLOpGraphSessionConfigurationClass     MLOpGraphSessionConfigurationClass
	_MLOpGraphSessionConfigurationClassOnce sync.Once
)

func getMLOpGraphSessionConfigurationClass() MLOpGraphSessionConfigurationClass {
	_MLOpGraphSessionConfigurationClassOnce.Do(func() {
		_MLOpGraphSessionConfigurationClass = MLOpGraphSessionConfigurationClass{class: objc.GetClass("_TtC9MLOpGraph29MLOpGraphSessionConfiguration")}
	})
	return _MLOpGraphSessionConfigurationClass
}

// GetMLOpGraphSessionConfigurationClass returns the class object for _TtC9MLOpGraph29MLOpGraphSessionConfiguration.
func GetMLOpGraphSessionConfigurationClass() MLOpGraphSessionConfigurationClass {
	return getMLOpGraphSessionConfigurationClass()
}

type MLOpGraphSessionConfigurationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphSessionConfigurationClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphSessionConfigurationClass) Alloc() MLOpGraphSessionConfiguration {
	rv := objc.SendIfResponds[MLOpGraphSessionConfiguration](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphSessionConfiguration struct {
	objectivec.Object
}

// MLOpGraphSessionConfigurationFromID constructs a [MLOpGraphSessionConfiguration] from an objc.ID.
func MLOpGraphSessionConfigurationFromID(id objc.ID) MLOpGraphSessionConfiguration {
	return MLOpGraphSessionConfiguration{objectivec.Object{ID: id}}
}

// NOTE: MLOpGraphSessionConfiguration struct embeds objectivec.Object (parent type unavailable) but
// IMLOpGraphSessionConfiguration embeds the parent interface; skip compile-time assertion.

// An interface definition for the [MLOpGraphSessionConfiguration] class.
type IMLOpGraphSessionConfiguration interface {
	objectivec.IObject
}

// Init initializes the instance.
func (m MLOpGraphSessionConfiguration) Init() MLOpGraphSessionConfiguration {
	rv := objc.SendIfResponds[MLOpGraphSessionConfiguration](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphSessionConfiguration) Autorelease() MLOpGraphSessionConfiguration {
	rv := objc.SendIfResponds[MLOpGraphSessionConfiguration](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpGraphSessionConfiguration creates a new MLOpGraphSessionConfiguration instance.
func NewMLOpGraphSessionConfiguration() MLOpGraphSessionConfiguration {
	class := getMLOpGraphSessionConfigurationClass()
	rv := objc.SendIfResponds[MLOpGraphSessionConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}
