// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphMLOpGraphStyle] class.
var (
	_MLOpGraphMLOpGraphStyleClass     MLOpGraphMLOpGraphStyleClass
	_MLOpGraphMLOpGraphStyleClassOnce sync.Once
)

func getMLOpGraphMLOpGraphStyleClass() MLOpGraphMLOpGraphStyleClass {
	_MLOpGraphMLOpGraphStyleClassOnce.Do(func() {
		_MLOpGraphMLOpGraphStyleClass = MLOpGraphMLOpGraphStyleClass{class: objc.GetClass("MLOpGraph.MLOpGraphStyle")}
	})
	return _MLOpGraphMLOpGraphStyleClass
}

// GetMLOpGraphMLOpGraphStyleClass returns the class object for MLOpGraph.MLOpGraphStyle.
func GetMLOpGraphMLOpGraphStyleClass() MLOpGraphMLOpGraphStyleClass {
	return getMLOpGraphMLOpGraphStyleClass()
}

type MLOpGraphMLOpGraphStyleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphMLOpGraphStyleClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphMLOpGraphStyleClass) Alloc() MLOpGraphMLOpGraphStyle {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphStyle](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphMLOpGraphStyle struct {
	objectivec.Object
}

// MLOpGraphMLOpGraphStyleFromID constructs a [MLOpGraphMLOpGraphStyle] from an objc.ID.
func MLOpGraphMLOpGraphStyleFromID(id objc.ID) MLOpGraphMLOpGraphStyle {
	return MLOpGraphMLOpGraphStyle{objectivec.Object{ID: id}}
}

// Ensure MLOpGraphMLOpGraphStyle implements IMLOpGraphMLOpGraphStyle.
var _ IMLOpGraphMLOpGraphStyle = MLOpGraphMLOpGraphStyle{}

// An interface definition for the [MLOpGraphMLOpGraphStyle] class.
type IMLOpGraphMLOpGraphStyle interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphMLOpGraphStyle) Autorelease() MLOpGraphMLOpGraphStyle {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphStyle](m.ID, objc.Sel("autorelease"))
	return rv
}
