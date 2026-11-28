// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [VZMacOSBootLoader] class.
var (
	_VZMacOSBootLoaderClass     VZMacOSBootLoaderClass
	_VZMacOSBootLoaderClassOnce sync.Once
)

func getVZMacOSBootLoaderClass() VZMacOSBootLoaderClass {
	_VZMacOSBootLoaderClassOnce.Do(func() {
		_VZMacOSBootLoaderClass = VZMacOSBootLoaderClass{class: objc.GetClass("VZMacOSBootLoader")}
	})
	return _VZMacOSBootLoaderClass
}

// GetVZMacOSBootLoaderClass returns the class object for VZMacOSBootLoader.
func GetVZMacOSBootLoaderClass() VZMacOSBootLoaderClass {
	return getVZMacOSBootLoaderClass()
}

type VZMacOSBootLoaderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VZMacOSBootLoaderClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VZMacOSBootLoaderClass) Alloc() VZMacOSBootLoader {
	rv := objc.SendIfResponds[VZMacOSBootLoader](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VZMacOSBootLoader._romURL]
//   - [VZMacOSBootLoader.Set_romURL]
//   - [VZMacOSBootLoader._setROMURL]
type VZMacOSBootLoader struct {
	VZBootLoader
}

// VZMacOSBootLoaderFromID constructs a [VZMacOSBootLoader] from an objc.ID.
func VZMacOSBootLoaderFromID(id objc.ID) VZMacOSBootLoader {
	return VZMacOSBootLoader{VZBootLoader: VZBootLoaderFromID(id)}
}

// Ensure VZMacOSBootLoader implements IVZMacOSBootLoader.
var _ IVZMacOSBootLoader = VZMacOSBootLoader{}

// An interface definition for the [VZMacOSBootLoader] class.
//
// # Methods
//
//   - [IVZMacOSBootLoader._romURL]
//   - [IVZMacOSBootLoader.Set_romURL]
//   - [IVZMacOSBootLoader._setROMURL]
type IVZMacOSBootLoader interface {
	IVZBootLoader

	// Topic: Methods

	_romURL() foundation.NSURL
	Set_romURL(value foundation.NSURL)
	_setROMURL(romurl foundation.NSURL)
}

// Init initializes the instance.
func (v VZMacOSBootLoader) Init() VZMacOSBootLoader {
	rv := objc.SendIfResponds[VZMacOSBootLoader](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VZMacOSBootLoader) Autorelease() VZMacOSBootLoader {
	rv := objc.SendIfResponds[VZMacOSBootLoader](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVZMacOSBootLoader creates a new VZMacOSBootLoader instance.
func NewVZMacOSBootLoader() VZMacOSBootLoader {
	class := getVZMacOSBootLoaderClass()
	rv := objc.SendIfResponds[VZMacOSBootLoader](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VZMacOSBootLoader) _setROMURL(romurl foundation.NSURL) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setROMURL:"), romurl)
}

// SetROMURL is an exported wrapper for the private method _setROMURL.
func (v VZMacOSBootLoader) SetROMURL(romurl foundation.NSURL) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setROMURL:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setROMURL:"}
		return err
	}
	v._setROMURL(romurl)
	return nil
}

// CanSetROMURL reports whether the receiver responds to the private selector _setROMURL:.
func (v VZMacOSBootLoader) CanSetROMURL() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setROMURL:"))
}

func (v VZMacOSBootLoader) _romURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_romURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// CanRomURL reports whether the receiver responds to the private selector _romURL.
func (v VZMacOSBootLoader) CanRomURL() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_romURL"))
}

// RomURL is an exported wrapper for the private property _romURL.
func (v VZMacOSBootLoader) RomURL() (foundation.NSURL, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_romURL")) {
		return foundation.NSURL{}, &objc.UnrecognizedSelectorError{Selector: "_romURL"}
	}
	return v._romURL(), nil
}
func (v VZMacOSBootLoader) Set_romURL(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setROMURL:"), value)
}

// CanSetRomURL reports whether the receiver responds to the private selector _setROMURL:.
func (v VZMacOSBootLoader) CanSetRomURL() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setROMURL:"))
}

// SetRomURL is an exported wrapper for the private property setter Set_romURL.
func (v VZMacOSBootLoader) SetRomURL(value foundation.NSURL) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setROMURL:")) {
		return &objc.UnrecognizedSelectorError{Selector: "_setROMURL:"}
	}
	v.Set_romURL(value)
	return nil
}
