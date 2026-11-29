// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZSpiceAgentCoreSession] class.
var (
	_VZSpiceAgentCoreSessionClass     VZSpiceAgentCoreSessionClass
	_VZSpiceAgentCoreSessionClassOnce sync.Once
)

func getVZSpiceAgentCoreSessionClass() VZSpiceAgentCoreSessionClass {
	_VZSpiceAgentCoreSessionClassOnce.Do(func() {
		_VZSpiceAgentCoreSessionClass = VZSpiceAgentCoreSessionClass{class: objc.GetClass("_VZSpiceAgentCoreSession")}
	})
	return _VZSpiceAgentCoreSessionClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZSpiceAgentCoreSessionClass returns the class object for _VZSpiceAgentCoreSession.
func GetVZSpiceAgentCoreSessionClass() VZSpiceAgentCoreSessionClass {
	return getVZSpiceAgentCoreSessionClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZSpiceAgentCoreSessionClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZSpiceAgentCoreSessionClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZSpiceAgentCoreSessionClass) Alloc() VZSpiceAgentCoreSession {
	rv := objc.SendIfResponds[VZSpiceAgentCoreSession](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VZSpiceAgentCoreSession struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZSpiceAgentCoreSessionFromID constructs a [VZSpiceAgentCoreSession] from an objc.ID.
func VZSpiceAgentCoreSessionFromID(id objc.ID) VZSpiceAgentCoreSession {
	return VZSpiceAgentCoreSession{objectivec.Object{ID: id}}
}

// Ensure VZSpiceAgentCoreSession implements IVZSpiceAgentCoreSession.
var _ IVZSpiceAgentCoreSession = VZSpiceAgentCoreSession{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZSpiceAgentCoreSession] class.
type IVZSpiceAgentCoreSession interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZSpiceAgentCoreSession) Init() VZSpiceAgentCoreSession {
	rv := objc.SendIfResponds[VZSpiceAgentCoreSession](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZSpiceAgentCoreSession) Autorelease() VZSpiceAgentCoreSession {
	rv := objc.SendIfResponds[VZSpiceAgentCoreSession](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZSpiceAgentCoreSession creates a new VZSpiceAgentCoreSession instance.
func NewVZSpiceAgentCoreSession() VZSpiceAgentCoreSession {
	class := getVZSpiceAgentCoreSessionClass()
	rv := objc.SendIfResponds[VZSpiceAgentCoreSession](objc.ID(class.class), objc.Sel("new"))
	return rv
}
