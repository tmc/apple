// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageProcessorContext] class.
var (
	_GanacheImageProcessorContextClass     GanacheImageProcessorContextClass
	_GanacheImageProcessorContextClassOnce sync.Once
)

func getGanacheImageProcessorContextClass() GanacheImageProcessorContextClass {
	_GanacheImageProcessorContextClassOnce.Do(func() {
		_GanacheImageProcessorContextClass = GanacheImageProcessorContextClass{class: objc.GetClass("GanacheImageProcessor.Context")}
	})
	return _GanacheImageProcessorContextClass
}

// GetGanacheImageProcessorContextClass returns the class object for GanacheImageProcessor.Context.
func GetGanacheImageProcessorContextClass() GanacheImageProcessorContextClass {
	return getGanacheImageProcessorContextClass()
}

type GanacheImageProcessorContextClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageProcessorContextClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageProcessorContextClass) Alloc() GanacheImageProcessorContext {
	rv := objc.SendIfResponds[GanacheImageProcessorContext](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageProcessorContext struct {
	objectivec.Object
}

// GanacheImageProcessorContextFromID constructs a [GanacheImageProcessorContext] from an objc.ID.
func GanacheImageProcessorContextFromID(id objc.ID) GanacheImageProcessorContext {
	return GanacheImageProcessorContext{objectivec.Object{ID: id}}
}

// Ensure GanacheImageProcessorContext implements IGanacheImageProcessorContext.
var _ IGanacheImageProcessorContext = GanacheImageProcessorContext{}

// An interface definition for the [GanacheImageProcessorContext] class.
type IGanacheImageProcessorContext interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageProcessorContext) Autorelease() GanacheImageProcessorContext {
	rv := objc.SendIfResponds[GanacheImageProcessorContext](g.ID, objc.Sel("autorelease"))
	return rv
}
