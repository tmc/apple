// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZFramebuffer] class.
var (
	_VZFramebufferClass     VZFramebufferClass
	_VZFramebufferClassOnce sync.Once
)

func getVZFramebufferClass() VZFramebufferClass {
	_VZFramebufferClassOnce.Do(func() {
		_VZFramebufferClass = VZFramebufferClass{class: objc.GetClass("_VZFramebuffer")}
	})
	return _VZFramebufferClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZFramebufferClass returns the class object for _VZFramebuffer.
func GetVZFramebufferClass() VZFramebufferClass {
	return getVZFramebufferClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZFramebufferClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZFramebufferClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZFramebufferClass) Alloc() VZFramebuffer {
	rv := objc.SendIfResponds[VZFramebuffer](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZFramebuffer._takeScreenshotWithCompletionHandlerImageConversionBlock]
type VZFramebuffer struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZFramebufferFromID constructs a [VZFramebuffer] from an objc.ID.
func VZFramebufferFromID(id objc.ID) VZFramebuffer {
	return VZFramebuffer{objectivec.Object{ID: id}}
}

// Ensure VZFramebuffer implements IVZFramebuffer.
var _ IVZFramebuffer = VZFramebuffer{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZFramebuffer] class.
//
// # Methods
//
//   - [IVZFramebuffer._takeScreenshotWithCompletionHandlerImageConversionBlock]
type IVZFramebuffer interface {
	objectivec.IObject

	// Topic: Methods

	_takeScreenshotWithCompletionHandlerImageConversionBlock(handler VoidHandler, block VoidHandler)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZFramebuffer) Init() VZFramebuffer {
	rv := objc.SendIfResponds[VZFramebuffer](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZFramebuffer) Autorelease() VZFramebuffer {
	rv := objc.SendIfResponds[VZFramebuffer](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZFramebuffer creates a new VZFramebuffer instance.
func NewVZFramebuffer() VZFramebuffer {
	class := getVZFramebufferClass()
	rv := objc.SendIfResponds[VZFramebuffer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VZFramebuffer) _takeScreenshotWithCompletionHandlerImageConversionBlock(handler VoidHandler, block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_takeScreenshotWithCompletionHandler:imageConversionBlock:"), _block0, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// TakeScreenshotWithCompletionHandlerImageConversionBlock is an exported wrapper for the private method _takeScreenshotWithCompletionHandlerImageConversionBlock.
func (v VZFramebuffer) TakeScreenshotWithCompletionHandlerImageConversionBlock(handler VoidHandler, block VoidHandler) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_takeScreenshotWithCompletionHandler:imageConversionBlock:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_takeScreenshotWithCompletionHandler:imageConversionBlock:"}
		return err
	}
	v._takeScreenshotWithCompletionHandlerImageConversionBlock(handler, block)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanTakeScreenshotWithCompletionHandlerImageConversionBlock reports whether the receiver responds to the private selector _takeScreenshotWithCompletionHandler:imageConversionBlock:.
func (v VZFramebuffer) CanTakeScreenshotWithCompletionHandlerImageConversionBlock() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_takeScreenshotWithCompletionHandler:imageConversionBlock:"))
}

// _takeScreenshotWithCompletionHandlerImageConversionBlockSync is a synchronous wrapper around [VZFramebuffer._takeScreenshotWithCompletionHandlerImageConversionBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (v VZFramebuffer) _takeScreenshotWithCompletionHandlerImageConversionBlockSync(ctx context.Context, handler VoidHandler) error {
	done := objcresult.New(func(*struct{}) {})
	v._takeScreenshotWithCompletionHandlerImageConversionBlock(handler, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
