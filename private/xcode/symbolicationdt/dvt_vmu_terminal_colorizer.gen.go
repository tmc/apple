// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUTerminalColorizer] class.
var (
	_DvtVMUTerminalColorizerClass     DvtVMUTerminalColorizerClass
	_DvtVMUTerminalColorizerClassOnce sync.Once
)

func getDvtVMUTerminalColorizerClass() DvtVMUTerminalColorizerClass {
	_DvtVMUTerminalColorizerClassOnce.Do(func() {
		_DvtVMUTerminalColorizerClass = DvtVMUTerminalColorizerClass{class: objc.GetClass("DVT_VMUTerminalColorizer")}
	})
	return _DvtVMUTerminalColorizerClass
}

// GetDvtVMUTerminalColorizerClass returns the class object for DVT_VMUTerminalColorizer.
func GetDvtVMUTerminalColorizerClass() DvtVMUTerminalColorizerClass {
	return getDvtVMUTerminalColorizerClass()
}

type DvtVMUTerminalColorizerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUTerminalColorizerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUTerminalColorizerClass) Alloc() DvtVMUTerminalColorizer {
	rv := objc.SendIfResponds[DvtVMUTerminalColorizer](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DvtVMUTerminalColorizer struct {
	objectivec.Object
}

// DvtVMUTerminalColorizerFromID constructs a [DvtVMUTerminalColorizer] from an objc.ID.
func DvtVMUTerminalColorizerFromID(id objc.ID) DvtVMUTerminalColorizer {
	return DvtVMUTerminalColorizer{objectivec.Object{ID: id}}
}

// DVT_VMUTerminalColorizerFromID is an alias for [DvtVMUTerminalColorizerFromID] for cross-framework compatibility.
func DVT_VMUTerminalColorizerFromID(id objc.ID) DvtVMUTerminalColorizer {
	return DvtVMUTerminalColorizerFromID(id)
}

// Ensure DvtVMUTerminalColorizer implements IDvtVMUTerminalColorizer.
var _ IDvtVMUTerminalColorizer = DvtVMUTerminalColorizer{}

// An interface definition for the [DvtVMUTerminalColorizer] class.
type IDvtVMUTerminalColorizer interface {
	objectivec.IObject
}

// Init initializes the instance.
func (d DvtVMUTerminalColorizer) Init() DvtVMUTerminalColorizer {
	rv := objc.SendIfResponds[DvtVMUTerminalColorizer](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUTerminalColorizer) Autorelease() DvtVMUTerminalColorizer {
	rv := objc.SendIfResponds[DvtVMUTerminalColorizer](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUTerminalColorizer creates a new DvtVMUTerminalColorizer instance.
func NewDvtVMUTerminalColorizer() DvtVMUTerminalColorizer {
	class := getDvtVMUTerminalColorizerClass()
	rv := objc.SendIfResponds[DvtVMUTerminalColorizer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_DvtVMUTerminalColorizerClass DvtVMUTerminalColorizerClass) ColorizeWithColorBold(colorize objectivec.IObject, color uint32, bold bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUTerminalColorizerClass.class), objc.Sel("colorize:withColor:bold:"), colorize, color, bold)
	return objectivec.Object{ID: rv}
}
func (_DvtVMUTerminalColorizerClass DvtVMUTerminalColorizerClass) StartColorCodeString(string_ uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUTerminalColorizerClass.class), objc.Sel("startColorCodeString:"), string_)
	return objectivec.Object{ID: rv}
}
func (_DvtVMUTerminalColorizerClass DvtVMUTerminalColorizerClass) ControlCodeResetString() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUTerminalColorizerClass.class), objc.Sel("controlCodeResetString"))
	return objectivec.Object{ID: rv}
}
