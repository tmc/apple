// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTCADebugService] class.
var (
	_DTCADebugServiceClass     DTCADebugServiceClass
	_DTCADebugServiceClassOnce sync.Once
)

func getDTCADebugServiceClass() DTCADebugServiceClass {
	_DTCADebugServiceClassOnce.Do(func() {
		_DTCADebugServiceClass = DTCADebugServiceClass{class: objc.GetClass("DTCADebugService")}
	})
	return _DTCADebugServiceClass
}

// GetDTCADebugServiceClass returns the class object for DTCADebugService.
func GetDTCADebugServiceClass() DTCADebugServiceClass {
	return getDTCADebugServiceClass()
}

type DTCADebugServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTCADebugServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTCADebugServiceClass) Alloc() DTCADebugService {
	rv := objc.SendIfResponds[DTCADebugService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTCADebugService._switchNamedToDebugOption]
//   - [DTCADebugService.CleanupSwitches]
//   - [DTCADebugService.EnabledSwitches]
//   - [DTCADebugService.SetEnabledSwitches]
type DTCADebugService struct {
	DTGraphicsService
}

// DTCADebugServiceFromID constructs a [DTCADebugService] from an objc.ID.
func DTCADebugServiceFromID(id objc.ID) DTCADebugService {
	return DTCADebugService{DTGraphicsService: DTGraphicsServiceFromID(id)}
}

// Ensure DTCADebugService implements IDTCADebugService.
var _ IDTCADebugService = DTCADebugService{}

// An interface definition for the [DTCADebugService] class.
//
// # Methods
//
//   - [IDTCADebugService._switchNamedToDebugOption]
//   - [IDTCADebugService.CleanupSwitches]
//   - [IDTCADebugService.EnabledSwitches]
//   - [IDTCADebugService.SetEnabledSwitches]
type IDTCADebugService interface {
	IDTGraphicsService

	// Topic: Methods

	_switchNamedToDebugOption(named objectivec.IObject, option *uint32) bool
	CleanupSwitches()
	EnabledSwitches() foundation.INSDictionary
	SetEnabledSwitches(value foundation.INSDictionary)
}

// Init initializes the instance.
func (d DTCADebugService) Init() DTCADebugService {
	rv := objc.SendIfResponds[DTCADebugService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTCADebugService) Autorelease() DTCADebugService {
	rv := objc.SendIfResponds[DTCADebugService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTCADebugService creates a new DTCADebugService instance.
func NewDTCADebugService() DTCADebugService {
	class := getDTCADebugServiceClass()
	rv := objc.SendIfResponds[DTCADebugService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTCADebugServiceWithChannel(channel objectivec.IObject) DTCADebugService {
	instance := getDTCADebugServiceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithChannel:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTCADebugService{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithChannel:"), channel)
	return DTCADebugServiceFromID(rv)
}

func (d DTCADebugService) _switchNamedToDebugOption(named objectivec.IObject, option *uint32) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_switchNamed:toDebugOption:"), named, unsafe.Pointer(option))
	return rv
}

// SwitchNamedToDebugOption is an exported wrapper for the private method _switchNamedToDebugOption.
func (d DTCADebugService) SwitchNamedToDebugOption(named objectivec.IObject, option *uint32) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_switchNamed:toDebugOption:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_switchNamed:toDebugOption:"}
		return false, err
	}
	return d._switchNamedToDebugOption(named, option), nil
}

// CanSwitchNamedToDebugOption reports whether the receiver responds to the private selector _switchNamed:toDebugOption:.
func (d DTCADebugService) CanSwitchNamedToDebugOption() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_switchNamed:toDebugOption:"))
}
func (d DTCADebugService) CleanupSwitches() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("cleanupSwitches"))
}

func (d DTCADebugService) EnabledSwitches() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("enabledSwitches"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DTCADebugService) SetEnabledSwitches(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEnabledSwitches:"), value)
}
