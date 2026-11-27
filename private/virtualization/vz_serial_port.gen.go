// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// The class instance for the [VZSerialPort] class.
var (
	_VZSerialPortClass     VZSerialPortClass
	_VZSerialPortClassOnce sync.Once
)

func getVZSerialPortClass() VZSerialPortClass {
	_VZSerialPortClassOnce.Do(func() {
		_VZSerialPortClass = VZSerialPortClass{class: objc.GetClass("_VZSerialPort")}
	})
	return _VZSerialPortClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZSerialPortClass returns the class object for _VZSerialPort.
func GetVZSerialPortClass() VZSerialPortClass {
	return getVZSerialPortClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZSerialPortClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZSerialPortClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZSerialPortClass) Alloc() VZSerialPort {
	rv := objc.SendIfResponds[VZSerialPort](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZSerialPort.Attachment]
//   - [VZSerialPort.SetAttachment]
//   - [VZSerialPort.Type]
type VZSerialPort struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZSerialPortFromID constructs a [VZSerialPort] from an objc.ID.
func VZSerialPortFromID(id objc.ID) VZSerialPort {
	return VZSerialPort{objectivec.Object{ID: id}}
}

// Ensure VZSerialPort implements IVZSerialPort.
var _ IVZSerialPort = VZSerialPort{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZSerialPort] class.
//
// # Methods
//
//   - [IVZSerialPort.Attachment]
//   - [IVZSerialPort.SetAttachment]
//   - [IVZSerialPort.Type]
type IVZSerialPort interface {
	objectivec.IObject

	// Topic: Methods

	Attachment() publicapi.IVZSerialPortAttachment
	SetAttachment(value publicapi.IVZSerialPortAttachment)
	Type() int64
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZSerialPort) Init() VZSerialPort {
	rv := objc.SendIfResponds[VZSerialPort](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZSerialPort) Autorelease() VZSerialPort {
	rv := objc.SendIfResponds[VZSerialPort](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZSerialPort creates a new VZSerialPort instance.
func NewVZSerialPort() VZSerialPort {
	class := getVZSerialPortClass()
	rv := objc.SendIfResponds[VZSerialPort](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSerialPort) Attachment() publicapi.IVZSerialPortAttachment {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("attachment"))
	return publicapi.VZSerialPortAttachmentFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSerialPort) SetAttachment(value publicapi.IVZSerialPortAttachment) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setAttachment:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSerialPort) Type() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("type"))
	return rv
}
