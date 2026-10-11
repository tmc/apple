// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpDataFormat] class.
var (
	_MLOpDataFormatClass     MLOpDataFormatClass
	_MLOpDataFormatClassOnce sync.Once
)

func getMLOpDataFormatClass() MLOpDataFormatClass {
	_MLOpDataFormatClassOnce.Do(func() {
		_MLOpDataFormatClass = MLOpDataFormatClass{class: objc.GetClass("_TtC9MLOpGraph14MLOpDataFormat")}
	})
	return _MLOpDataFormatClass
}

// GetMLOpDataFormatClass returns the class object for _TtC9MLOpGraph14MLOpDataFormat.
func GetMLOpDataFormatClass() MLOpDataFormatClass {
	return getMLOpDataFormatClass()
}

type MLOpDataFormatClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpDataFormatClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpDataFormatClass) Alloc() MLOpDataFormat {
	rv := objc.SendIfResponds[MLOpDataFormat](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpDataFormat struct {
	objectivec.Object
}

// MLOpDataFormatFromID constructs a [MLOpDataFormat] from an objc.ID.
func MLOpDataFormatFromID(id objc.ID) MLOpDataFormat {
	return MLOpDataFormat{objectivec.Object{ID: id}}
}

// NOTE: MLOpDataFormat struct embeds objectivec.Object (parent type unavailable) but
// IMLOpDataFormat embeds the parent interface; skip compile-time assertion.

// An interface definition for the [MLOpDataFormat] class.
type IMLOpDataFormat interface {
	objectivec.IObject
}

// Init initializes the instance.
func (m MLOpDataFormat) Init() MLOpDataFormat {
	rv := objc.SendIfResponds[MLOpDataFormat](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpDataFormat) Autorelease() MLOpDataFormat {
	rv := objc.SendIfResponds[MLOpDataFormat](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpDataFormat creates a new MLOpDataFormat instance.
func NewMLOpDataFormat() MLOpDataFormat {
	class := getMLOpDataFormatClass()
	rv := objc.SendIfResponds[MLOpDataFormat](objc.ID(class.class), objc.Sel("new"))
	return rv
}
