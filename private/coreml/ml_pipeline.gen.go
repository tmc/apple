// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLPipeline] class.
var (
	_MLPipelineClass     MLPipelineClass
	_MLPipelineClassOnce sync.Once
)

func getMLPipelineClass() MLPipelineClass {
	_MLPipelineClassOnce.Do(func() {
		_MLPipelineClass = MLPipelineClass{class: objc.GetClass("MLPipeline")}
	})
	return _MLPipelineClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLPipelineClass returns the class object for MLPipeline.
func GetMLPipelineClass() MLPipelineClass {
	return getMLPipelineClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLPipelineClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLPipelineClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLPipelineClass) Alloc() MLPipeline {
	rv := objc.SendIfResponds[MLPipeline](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// A parent class referenced by other CoreML classes. [Full Topic]
type MLPipeline struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLPipelineFromID constructs a [MLPipeline] from an objc.ID.
//
// A parent class referenced by other CoreML classes.
func MLPipelineFromID(id objc.ID) MLPipeline {
	return MLPipeline{objectivec.Object{ID: id}}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLPipelineObjectFromID is an alias for [MLPipelineFromID] for class/protocol name collisions.
func MLPipelineObjectFromID(id objc.ID) MLPipeline { return MLPipelineFromID(id) }

// Ensure MLPipeline implements IMLPipeline.
var _ IMLPipeline = MLPipeline{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLPipeline] class.
type IMLPipeline interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLPipeline) Init() MLPipeline {
	rv := objc.SendIfResponds[MLPipeline](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLPipeline) Autorelease() MLPipeline {
	rv := objc.SendIfResponds[MLPipeline](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLPipeline creates a new MLPipeline instance.
func NewMLPipeline() MLPipeline {
	class := getMLPipelineClass()
	rv := objc.SendIfResponds[MLPipeline](objc.ID(class.class), objc.Sel("new"))
	return rv
}
