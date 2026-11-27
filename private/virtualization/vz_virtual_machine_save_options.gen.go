// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZVirtualMachineSaveOptions] class.
var (
	_VZVirtualMachineSaveOptionsClass     VZVirtualMachineSaveOptionsClass
	_VZVirtualMachineSaveOptionsClassOnce sync.Once
)

func getVZVirtualMachineSaveOptionsClass() VZVirtualMachineSaveOptionsClass {
	_VZVirtualMachineSaveOptionsClassOnce.Do(func() {
		_VZVirtualMachineSaveOptionsClass = VZVirtualMachineSaveOptionsClass{class: objc.GetClass("_VZVirtualMachineSaveOptions")}
	})
	return _VZVirtualMachineSaveOptionsClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZVirtualMachineSaveOptionsClass returns the class object for _VZVirtualMachineSaveOptions.
func GetVZVirtualMachineSaveOptionsClass() VZVirtualMachineSaveOptionsClass {
	return getVZVirtualMachineSaveOptionsClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZVirtualMachineSaveOptionsClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZVirtualMachineSaveOptionsClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZVirtualMachineSaveOptionsClass) Alloc() VZVirtualMachineSaveOptions {
	rv := objc.SendIfResponds[VZVirtualMachineSaveOptions](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZVirtualMachineSaveOptions.Compress]
//   - [VZVirtualMachineSaveOptions.SetCompress]
//   - [VZVirtualMachineSaveOptions.Encrypt]
//   - [VZVirtualMachineSaveOptions.SetEncrypt]
type VZVirtualMachineSaveOptions struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVirtualMachineSaveOptionsFromID constructs a [VZVirtualMachineSaveOptions] from an objc.ID.
func VZVirtualMachineSaveOptionsFromID(id objc.ID) VZVirtualMachineSaveOptions {
	return VZVirtualMachineSaveOptions{objectivec.Object{ID: id}}
}

// Ensure VZVirtualMachineSaveOptions implements IVZVirtualMachineSaveOptions.
var _ IVZVirtualMachineSaveOptions = VZVirtualMachineSaveOptions{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZVirtualMachineSaveOptions] class.
//
// # Methods
//
//   - [IVZVirtualMachineSaveOptions.Compress]
//   - [IVZVirtualMachineSaveOptions.SetCompress]
//   - [IVZVirtualMachineSaveOptions.Encrypt]
//   - [IVZVirtualMachineSaveOptions.SetEncrypt]
type IVZVirtualMachineSaveOptions interface {
	objectivec.IObject

	// Topic: Methods

	Compress() bool
	SetCompress(value bool)
	Encrypt() bool
	SetEncrypt(value bool)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZVirtualMachineSaveOptions) Init() VZVirtualMachineSaveOptions {
	rv := objc.SendIfResponds[VZVirtualMachineSaveOptions](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZVirtualMachineSaveOptions) Autorelease() VZVirtualMachineSaveOptions {
	rv := objc.SendIfResponds[VZVirtualMachineSaveOptions](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZVirtualMachineSaveOptions creates a new VZVirtualMachineSaveOptions instance.
func NewVZVirtualMachineSaveOptions() VZVirtualMachineSaveOptions {
	class := getVZVirtualMachineSaveOptionsClass()
	rv := objc.SendIfResponds[VZVirtualMachineSaveOptions](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineSaveOptions) Compress() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("compress"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineSaveOptions) SetCompress(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setCompress:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineSaveOptions) Encrypt() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("encrypt"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineSaveOptions) SetEncrypt(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setEncrypt:"), value)
}
