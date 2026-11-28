// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphMLOpDataFormat] class.
var (
	_MLOpGraphMLOpDataFormatClass     MLOpGraphMLOpDataFormatClass
	_MLOpGraphMLOpDataFormatClassOnce sync.Once
)

func getMLOpGraphMLOpDataFormatClass() MLOpGraphMLOpDataFormatClass {
	_MLOpGraphMLOpDataFormatClassOnce.Do(func() {
		_MLOpGraphMLOpDataFormatClass = MLOpGraphMLOpDataFormatClass{class: objc.GetClass("MLOpGraph.MLOpDataFormat")}
	})
	return _MLOpGraphMLOpDataFormatClass
}

// GetMLOpGraphMLOpDataFormatClass returns the class object for MLOpGraph.MLOpDataFormat.
func GetMLOpGraphMLOpDataFormatClass() MLOpGraphMLOpDataFormatClass {
	return getMLOpGraphMLOpDataFormatClass()
}

type MLOpGraphMLOpDataFormatClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphMLOpDataFormatClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphMLOpDataFormatClass) Alloc() MLOpGraphMLOpDataFormat {
	rv := objc.SendIfResponds[MLOpGraphMLOpDataFormat](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphMLOpDataFormat struct {
	objectivec.Object
}

// MLOpGraphMLOpDataFormatFromID constructs a [MLOpGraphMLOpDataFormat] from an objc.ID.
func MLOpGraphMLOpDataFormatFromID(id objc.ID) MLOpGraphMLOpDataFormat {
	return MLOpGraphMLOpDataFormat{objectivec.Object{ID: id}}
}

// Ensure MLOpGraphMLOpDataFormat implements IMLOpGraphMLOpDataFormat.
var _ IMLOpGraphMLOpDataFormat = MLOpGraphMLOpDataFormat{}

// An interface definition for the [MLOpGraphMLOpDataFormat] class.
type IMLOpGraphMLOpDataFormat interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphMLOpDataFormat) Autorelease() MLOpGraphMLOpDataFormat {
	rv := objc.SendIfResponds[MLOpGraphMLOpDataFormat](m.ID, objc.Sel("autorelease"))
	return rv
}
