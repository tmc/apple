// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphSessionModel] class.
var (
	_MLOpGraphSessionModelClass     MLOpGraphSessionModelClass
	_MLOpGraphSessionModelClassOnce sync.Once
)

func getMLOpGraphSessionModelClass() MLOpGraphSessionModelClass {
	_MLOpGraphSessionModelClassOnce.Do(func() {
		_MLOpGraphSessionModelClass = MLOpGraphSessionModelClass{class: objc.GetClass("_TtC9MLOpGraph21MLOpGraphSessionModel")}
	})
	return _MLOpGraphSessionModelClass
}

// GetMLOpGraphSessionModelClass returns the class object for _TtC9MLOpGraph21MLOpGraphSessionModel.
func GetMLOpGraphSessionModelClass() MLOpGraphSessionModelClass {
	return getMLOpGraphSessionModelClass()
}

type MLOpGraphSessionModelClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphSessionModelClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphSessionModelClass) Alloc() MLOpGraphSessionModel {
	rv := objc.SendIfResponds[MLOpGraphSessionModel](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphSessionModel struct {
	objectivec.Object
}

// MLOpGraphSessionModelFromID constructs a [MLOpGraphSessionModel] from an objc.ID.
func MLOpGraphSessionModelFromID(id objc.ID) MLOpGraphSessionModel {
	return MLOpGraphSessionModel{objectivec.Object{ID: id}}
}

// NOTE: MLOpGraphSessionModel struct embeds objectivec.Object (parent type unavailable) but
// IMLOpGraphSessionModel embeds the parent interface; skip compile-time assertion.

// An interface definition for the [MLOpGraphSessionModel] class.
type IMLOpGraphSessionModel interface {
	objectivec.IObject
}

// Init initializes the instance.
func (m MLOpGraphSessionModel) Init() MLOpGraphSessionModel {
	rv := objc.SendIfResponds[MLOpGraphSessionModel](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphSessionModel) Autorelease() MLOpGraphSessionModel {
	rv := objc.SendIfResponds[MLOpGraphSessionModel](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpGraphSessionModel creates a new MLOpGraphSessionModel instance.
func NewMLOpGraphSessionModel() MLOpGraphSessionModel {
	class := getMLOpGraphSessionModelClass()
	rv := objc.SendIfResponds[MLOpGraphSessionModel](objc.ID(class.class), objc.Sel("new"))
	return rv
}
