// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZDisplayPresenter] class.
var (
	_VZDisplayPresenterClass     VZDisplayPresenterClass
	_VZDisplayPresenterClassOnce sync.Once
)

func getVZDisplayPresenterClass() VZDisplayPresenterClass {
	_VZDisplayPresenterClassOnce.Do(func() {
		_VZDisplayPresenterClass = VZDisplayPresenterClass{class: objc.GetClass("_VZDisplayPresenter")}
	})
	return _VZDisplayPresenterClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZDisplayPresenterClass returns the class object for _VZDisplayPresenter.
func GetVZDisplayPresenterClass() VZDisplayPresenterClass {
	return getVZDisplayPresenterClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZDisplayPresenterClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZDisplayPresenterClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZDisplayPresenterClass) Alloc() VZDisplayPresenter {
	rv := objc.SendIfResponds[VZDisplayPresenter](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VZDisplayPresenter struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZDisplayPresenterFromID constructs a [VZDisplayPresenter] from an objc.ID.
func VZDisplayPresenterFromID(id objc.ID) VZDisplayPresenter {
	return VZDisplayPresenter{objectivec.Object{ID: id}}
}

// Ensure VZDisplayPresenter implements IVZDisplayPresenter.
var _ IVZDisplayPresenter = VZDisplayPresenter{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZDisplayPresenter] class.
type IVZDisplayPresenter interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZDisplayPresenter) Init() VZDisplayPresenter {
	rv := objc.SendIfResponds[VZDisplayPresenter](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZDisplayPresenter) Autorelease() VZDisplayPresenter {
	rv := objc.SendIfResponds[VZDisplayPresenter](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZDisplayPresenter creates a new VZDisplayPresenter instance.
func NewVZDisplayPresenter() VZDisplayPresenter {
	class := getVZDisplayPresenterClass()
	rv := objc.SendIfResponds[VZDisplayPresenter](objc.ID(class.class), objc.Sel("new"))
	return rv
}
