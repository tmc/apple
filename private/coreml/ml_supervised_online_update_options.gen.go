// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLSupervisedOnlineUpdateOptions] class.
var (
	_MLSupervisedOnlineUpdateOptionsClass     MLSupervisedOnlineUpdateOptionsClass
	_MLSupervisedOnlineUpdateOptionsClassOnce sync.Once
)

func getMLSupervisedOnlineUpdateOptionsClass() MLSupervisedOnlineUpdateOptionsClass {
	_MLSupervisedOnlineUpdateOptionsClassOnce.Do(func() {
		_MLSupervisedOnlineUpdateOptionsClass = MLSupervisedOnlineUpdateOptionsClass{class: objc.GetClass("MLSupervisedOnlineUpdateOptions")}
	})
	return _MLSupervisedOnlineUpdateOptionsClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLSupervisedOnlineUpdateOptionsClass returns the class object for MLSupervisedOnlineUpdateOptions.
func GetMLSupervisedOnlineUpdateOptionsClass() MLSupervisedOnlineUpdateOptionsClass {
	return getMLSupervisedOnlineUpdateOptionsClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLSupervisedOnlineUpdateOptionsClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLSupervisedOnlineUpdateOptionsClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLSupervisedOnlineUpdateOptionsClass) Alloc() MLSupervisedOnlineUpdateOptions {
	rv := objc.SendIfResponds[MLSupervisedOnlineUpdateOptions](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type MLSupervisedOnlineUpdateOptions struct {
	publicapi.MLPredictionOptions
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLSupervisedOnlineUpdateOptionsFromID constructs a [MLSupervisedOnlineUpdateOptions] from an objc.ID.
func MLSupervisedOnlineUpdateOptionsFromID(id objc.ID) MLSupervisedOnlineUpdateOptions {
	return MLSupervisedOnlineUpdateOptions{MLPredictionOptions: publicapi.MLPredictionOptionsFromID(id)}
}

// Ensure MLSupervisedOnlineUpdateOptions implements IMLSupervisedOnlineUpdateOptions.
var _ IMLSupervisedOnlineUpdateOptions = MLSupervisedOnlineUpdateOptions{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLSupervisedOnlineUpdateOptions] class.
type IMLSupervisedOnlineUpdateOptions interface {
	publicapi.IMLPredictionOptions
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLSupervisedOnlineUpdateOptions) Init() MLSupervisedOnlineUpdateOptions {
	rv := objc.SendIfResponds[MLSupervisedOnlineUpdateOptions](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLSupervisedOnlineUpdateOptions) Autorelease() MLSupervisedOnlineUpdateOptions {
	rv := objc.SendIfResponds[MLSupervisedOnlineUpdateOptions](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLSupervisedOnlineUpdateOptions creates a new MLSupervisedOnlineUpdateOptions instance.
func NewMLSupervisedOnlineUpdateOptions() MLSupervisedOnlineUpdateOptions {
	class := getMLSupervisedOnlineUpdateOptionsClass()
	rv := objc.SendIfResponds[MLSupervisedOnlineUpdateOptions](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLSupervisedOnlineUpdateOptionsWithCoder(coder objectivec.IObject) MLSupervisedOnlineUpdateOptions {
	instance := getMLSupervisedOnlineUpdateOptionsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLSupervisedOnlineUpdateOptions{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return MLSupervisedOnlineUpdateOptionsFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLSupervisedOnlineUpdateOptionsWithUsesCPUOnly(cPUOnly bool) MLSupervisedOnlineUpdateOptions {
	instance := getMLSupervisedOnlineUpdateOptionsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithUsesCPUOnly:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLSupervisedOnlineUpdateOptions{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithUsesCPUOnly:"), cPUOnly)
	return MLSupervisedOnlineUpdateOptionsFromID(rv)
}
