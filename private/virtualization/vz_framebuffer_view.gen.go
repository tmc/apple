// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZFramebufferView] class.
var (
	_VZFramebufferViewClass     VZFramebufferViewClass
	_VZFramebufferViewClassOnce sync.Once
)

func getVZFramebufferViewClass() VZFramebufferViewClass {
	_VZFramebufferViewClassOnce.Do(func() {
		_VZFramebufferViewClass = VZFramebufferViewClass{class: objc.GetClass("_VZFramebufferView")}
	})
	return _VZFramebufferViewClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZFramebufferViewClass returns the class object for _VZFramebufferView.
func GetVZFramebufferViewClass() VZFramebufferViewClass {
	return getVZFramebufferViewClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZFramebufferViewClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZFramebufferViewClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZFramebufferViewClass) Alloc() VZFramebufferView {
	rv := objc.SendIfResponds[VZFramebufferView](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZFramebufferView.FramebufferDidUpdateGraphicsOrientation]
//   - [VZFramebufferView.FramebufferDidUpdateColorSpace]
//   - [VZFramebufferView.SetFramebuffer]
//   - [VZFramebufferView.Framebuffer]
//   - [VZFramebufferView.ActionForLayerForKey]
//   - [VZFramebufferView.Cursor]
//   - [VZFramebufferView.SetCursor]
//   - [VZFramebufferView.DisplayProtectionOptions]
//   - [VZFramebufferView.FramebufferSize]
//   - [VZFramebufferView.ShowsCursor]
//   - [VZFramebufferView.SetShowsCursor]
//   - [VZFramebufferView.SuppressFrameUpdates]
//   - [VZFramebufferView.SetSuppressFrameUpdates]
//   - [VZFramebufferView.DebugDescription]
//   - [VZFramebufferView.Description]
//   - [VZFramebufferView.Hash]
//   - [VZFramebufferView.Superclass]
type VZFramebufferView struct {
	appkit.NSView
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZFramebufferViewFromID constructs a [VZFramebufferView] from an objc.ID.
func VZFramebufferViewFromID(id objc.ID) VZFramebufferView {
	return VZFramebufferView{NSView: appkit.NSViewFromID(id)}
}

// Ensure VZFramebufferView implements IVZFramebufferView.
var _ IVZFramebufferView = VZFramebufferView{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZFramebufferView] class.
//
// # Methods
//
//   - [IVZFramebufferView.FramebufferDidUpdateGraphicsOrientation]
//   - [IVZFramebufferView.FramebufferDidUpdateColorSpace]
//   - [IVZFramebufferView.SetFramebuffer]
//   - [IVZFramebufferView.Framebuffer]
//   - [IVZFramebufferView.ActionForLayerForKey]
//   - [IVZFramebufferView.Cursor]
//   - [IVZFramebufferView.SetCursor]
//   - [IVZFramebufferView.DisplayProtectionOptions]
//   - [IVZFramebufferView.FramebufferSize]
//   - [IVZFramebufferView.ShowsCursor]
//   - [IVZFramebufferView.SetShowsCursor]
//   - [IVZFramebufferView.SuppressFrameUpdates]
//   - [IVZFramebufferView.SetSuppressFrameUpdates]
//   - [IVZFramebufferView.DebugDescription]
//   - [IVZFramebufferView.Description]
//   - [IVZFramebufferView.Hash]
//   - [IVZFramebufferView.Superclass]
type IVZFramebufferView interface {
	appkit.INSView

	// Topic: Methods

	FramebufferDidUpdateGraphicsOrientation(framebuffer objectivec.IObject, orientation int64)
	FramebufferDidUpdateColorSpace(space objectivec.IObject)
	SetFramebuffer(value IVZFramebuffer)
	Framebuffer() IVZFramebuffer
	ActionForLayerForKey(layer objectivec.IObject, key objectivec.IObject) objectivec.IObject
	Cursor() appkit.NSCursor
	SetCursor(value appkit.NSCursor)
	DisplayProtectionOptions() foundation.NSNumber
	FramebufferSize() corefoundation.CGSize
	ShowsCursor() bool
	SetShowsCursor(value bool)
	SuppressFrameUpdates() bool
	SetSuppressFrameUpdates(value bool)
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZFramebufferView) Init() VZFramebufferView {
	rv := objc.SendIfResponds[VZFramebufferView](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZFramebufferView) Autorelease() VZFramebufferView {
	rv := objc.SendIfResponds[VZFramebufferView](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZFramebufferView creates a new VZFramebufferView instance.
func NewVZFramebufferView() VZFramebufferView {
	class := getVZFramebufferViewClass()
	rv := objc.SendIfResponds[VZFramebufferView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZFramebufferViewWithCoder(coder objectivec.IObject) VZFramebufferView {
	instance := getVZFramebufferViewClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZFramebufferView{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return VZFramebufferViewFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZFramebufferViewWithFrame(frame corefoundation.CGRect) VZFramebufferView {
	instance := getVZFramebufferViewClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFrame:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZFramebufferView{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return VZFramebufferViewFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZFramebufferView) FramebufferDidUpdateGraphicsOrientation(framebuffer objectivec.IObject, orientation int64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("framebuffer:didUpdateGraphicsOrientation:"), framebuffer, orientation)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZFramebufferView) FramebufferDidUpdateColorSpace(space objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("framebufferDidUpdateColorSpace:"), space)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZFramebufferView) SetFramebuffer(value IVZFramebuffer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setFramebuffer:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZFramebufferView) Framebuffer() IVZFramebuffer {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("framebuffer"))
	return VZFramebufferFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZFramebufferView) ActionForLayerForKey(layer objectivec.IObject, key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("actionForLayer:forKey:"), layer, key)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZFramebufferView) Cursor() appkit.NSCursor {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("cursor"))
	return appkit.NSCursorFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZFramebufferView) SetCursor(value appkit.NSCursor) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setCursor:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZFramebufferView) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZFramebufferView) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZFramebufferView) DisplayProtectionOptions() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("displayProtectionOptions"))
	return foundation.NSNumberFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZFramebufferView) FramebufferSize() corefoundation.CGSize {
	rv := objc.SendIfResponds[corefoundation.CGSize](v.ID, objc.Sel("framebufferSize"))
	return corefoundation.CGSize(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZFramebufferView) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZFramebufferView) ShowsCursor() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("showsCursor"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZFramebufferView) SetShowsCursor(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setShowsCursor:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZFramebufferView) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZFramebufferView) SuppressFrameUpdates() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("suppressFrameUpdates"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZFramebufferView) SetSuppressFrameUpdates(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setSuppressFrameUpdates:"), value)
}
