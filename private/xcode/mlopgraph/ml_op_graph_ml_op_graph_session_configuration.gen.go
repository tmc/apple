// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphMLOpGraphSessionConfiguration] class.
var (
	_MLOpGraphMLOpGraphSessionConfigurationClass     MLOpGraphMLOpGraphSessionConfigurationClass
	_MLOpGraphMLOpGraphSessionConfigurationClassOnce sync.Once
)

func getMLOpGraphMLOpGraphSessionConfigurationClass() MLOpGraphMLOpGraphSessionConfigurationClass {
	_MLOpGraphMLOpGraphSessionConfigurationClassOnce.Do(func() {
		_MLOpGraphMLOpGraphSessionConfigurationClass = MLOpGraphMLOpGraphSessionConfigurationClass{class: objc.GetClass("MLOpGraph.MLOpGraphSessionConfiguration")}
	})
	return _MLOpGraphMLOpGraphSessionConfigurationClass
}

// GetMLOpGraphMLOpGraphSessionConfigurationClass returns the class object for MLOpGraph.MLOpGraphSessionConfiguration.
func GetMLOpGraphMLOpGraphSessionConfigurationClass() MLOpGraphMLOpGraphSessionConfigurationClass {
	return getMLOpGraphMLOpGraphSessionConfigurationClass()
}

type MLOpGraphMLOpGraphSessionConfigurationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphMLOpGraphSessionConfigurationClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphMLOpGraphSessionConfigurationClass) Alloc() MLOpGraphMLOpGraphSessionConfiguration {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphSessionConfiguration](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphMLOpGraphSessionConfiguration struct {
	objectivec.Object
}

// MLOpGraphMLOpGraphSessionConfigurationFromID constructs a [MLOpGraphMLOpGraphSessionConfiguration] from an objc.ID.
func MLOpGraphMLOpGraphSessionConfigurationFromID(id objc.ID) MLOpGraphMLOpGraphSessionConfiguration {
	return MLOpGraphMLOpGraphSessionConfiguration{objectivec.Object{ID: id}}
}

// Ensure MLOpGraphMLOpGraphSessionConfiguration implements IMLOpGraphMLOpGraphSessionConfiguration.
var _ IMLOpGraphMLOpGraphSessionConfiguration = MLOpGraphMLOpGraphSessionConfiguration{}

// An interface definition for the [MLOpGraphMLOpGraphSessionConfiguration] class.
type IMLOpGraphMLOpGraphSessionConfiguration interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphMLOpGraphSessionConfiguration) Autorelease() MLOpGraphMLOpGraphSessionConfiguration {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphSessionConfiguration](m.ID, objc.Sel("autorelease"))
	return rv
}
