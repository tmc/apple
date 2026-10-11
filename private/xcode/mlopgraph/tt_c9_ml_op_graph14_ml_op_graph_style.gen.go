// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphStyle] class.
var (
	_MLOpGraphStyleClass     MLOpGraphStyleClass
	_MLOpGraphStyleClassOnce sync.Once
)

func getMLOpGraphStyleClass() MLOpGraphStyleClass {
	_MLOpGraphStyleClassOnce.Do(func() {
		_MLOpGraphStyleClass = MLOpGraphStyleClass{class: objc.GetClass("_TtC9MLOpGraph14MLOpGraphStyle")}
	})
	return _MLOpGraphStyleClass
}

// GetMLOpGraphStyleClass returns the class object for _TtC9MLOpGraph14MLOpGraphStyle.
func GetMLOpGraphStyleClass() MLOpGraphStyleClass {
	return getMLOpGraphStyleClass()
}

type MLOpGraphStyleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphStyleClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphStyleClass) Alloc() MLOpGraphStyle {
	rv := objc.SendIfResponds[MLOpGraphStyle](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphStyle struct {
	objectivec.Object
}

// MLOpGraphStyleFromID constructs a [MLOpGraphStyle] from an objc.ID.
func MLOpGraphStyleFromID(id objc.ID) MLOpGraphStyle {
	return MLOpGraphStyle{objectivec.Object{ID: id}}
}

// NOTE: MLOpGraphStyle struct embeds objectivec.Object (parent type unavailable) but
// IMLOpGraphStyle embeds the parent interface; skip compile-time assertion.

// An interface definition for the [MLOpGraphStyle] class.
type IMLOpGraphStyle interface {
	objectivec.IObject
}

// Init initializes the instance.
func (m MLOpGraphStyle) Init() MLOpGraphStyle {
	rv := objc.SendIfResponds[MLOpGraphStyle](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphStyle) Autorelease() MLOpGraphStyle {
	rv := objc.SendIfResponds[MLOpGraphStyle](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpGraphStyle creates a new MLOpGraphStyle instance.
func NewMLOpGraphStyle() MLOpGraphStyle {
	class := getMLOpGraphStyleClass()
	rv := objc.SendIfResponds[MLOpGraphStyle](objc.ID(class.class), objc.Sel("new"))
	return rv
}
