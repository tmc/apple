// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUTerminalColorizer] class.
var (
	_VMUTerminalColorizerClass     VMUTerminalColorizerClass
	_VMUTerminalColorizerClassOnce sync.Once
)

func getVMUTerminalColorizerClass() VMUTerminalColorizerClass {
	_VMUTerminalColorizerClassOnce.Do(func() {
		_VMUTerminalColorizerClass = VMUTerminalColorizerClass{class: objc.GetClass("VMUTerminalColorizer")}
	})
	return _VMUTerminalColorizerClass
}

// GetVMUTerminalColorizerClass returns the class object for VMUTerminalColorizer.
func GetVMUTerminalColorizerClass() VMUTerminalColorizerClass {
	return getVMUTerminalColorizerClass()
}

type VMUTerminalColorizerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUTerminalColorizerClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUTerminalColorizerClass) Alloc() VMUTerminalColorizer {
	rv := objc.SendIfResponds[VMUTerminalColorizer](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

type VMUTerminalColorizer struct {
	objectivec.Object
}

// VMUTerminalColorizerFromID constructs a [VMUTerminalColorizer] from an objc.ID.
func VMUTerminalColorizerFromID(id objc.ID) VMUTerminalColorizer {
	return VMUTerminalColorizer{objectivec.Object{ID: id}}
}

// Ensure VMUTerminalColorizer implements IVMUTerminalColorizer.
var _ IVMUTerminalColorizer = VMUTerminalColorizer{}

// An interface definition for the [VMUTerminalColorizer] class.
type IVMUTerminalColorizer interface {
	objectivec.IObject
}

// Init initializes the instance.
func (v VMUTerminalColorizer) Init() VMUTerminalColorizer {
	rv := objc.SendIfResponds[VMUTerminalColorizer](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUTerminalColorizer) Autorelease() VMUTerminalColorizer {
	rv := objc.SendIfResponds[VMUTerminalColorizer](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUTerminalColorizer creates a new VMUTerminalColorizer instance.
func NewVMUTerminalColorizer() VMUTerminalColorizer {
	class := getVMUTerminalColorizerClass()
	rv := objc.SendIfResponds[VMUTerminalColorizer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_VMUTerminalColorizerClass VMUTerminalColorizerClass) ColorizeWithColorBold(colorize objectivec.IObject, color uint32, bold bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUTerminalColorizerClass.class), objc.Sel("colorize:withColor:bold:"), colorize, color, bold)
	return objectivec.Object{ID: rv}
}
func (_VMUTerminalColorizerClass VMUTerminalColorizerClass) ControlCodeResetString() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUTerminalColorizerClass.class), objc.Sel("controlCodeResetString"))
	return objectivec.Object{ID: rv}
}
func (_VMUTerminalColorizerClass VMUTerminalColorizerClass) StartColorCodeString(string_ uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUTerminalColorizerClass.class), objc.Sel("startColorCodeString:"), string_)
	return objectivec.Object{ID: rv}
}
