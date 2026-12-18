// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTSysmonTapMessageHandler] class.
var (
	_DTSysmonTapMessageHandlerClass     DTSysmonTapMessageHandlerClass
	_DTSysmonTapMessageHandlerClassOnce sync.Once
)

func getDTSysmonTapMessageHandlerClass() DTSysmonTapMessageHandlerClass {
	_DTSysmonTapMessageHandlerClassOnce.Do(func() {
		_DTSysmonTapMessageHandlerClass = DTSysmonTapMessageHandlerClass{class: objc.GetClass("DTSysmonTapMessageHandler")}
	})
	return _DTSysmonTapMessageHandlerClass
}

// GetDTSysmonTapMessageHandlerClass returns the class object for DTSysmonTapMessageHandler.
func GetDTSysmonTapMessageHandlerClass() DTSysmonTapMessageHandlerClass {
	return getDTSysmonTapMessageHandlerClass()
}

type DTSysmonTapMessageHandlerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTSysmonTapMessageHandlerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTSysmonTapMessageHandlerClass) Alloc() DTSysmonTapMessageHandler {
	rv := objc.SendIfResponds[DTSysmonTapMessageHandler](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DTSysmonTapMessageHandler struct {
	DTTapMessageHandler
}

// DTSysmonTapMessageHandlerFromID constructs a [DTSysmonTapMessageHandler] from an objc.ID.
func DTSysmonTapMessageHandlerFromID(id objc.ID) DTSysmonTapMessageHandler {
	return DTSysmonTapMessageHandler{DTTapMessageHandler: DTTapMessageHandlerFromID(id)}
}

// Ensure DTSysmonTapMessageHandler implements IDTSysmonTapMessageHandler.
var _ IDTSysmonTapMessageHandler = DTSysmonTapMessageHandler{}

// An interface definition for the [DTSysmonTapMessageHandler] class.
type IDTSysmonTapMessageHandler interface {
	IDTTapMessageHandler
}

// Init initializes the instance.
func (d DTSysmonTapMessageHandler) Init() DTSysmonTapMessageHandler {
	rv := objc.SendIfResponds[DTSysmonTapMessageHandler](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTSysmonTapMessageHandler) Autorelease() DTSysmonTapMessageHandler {
	rv := objc.SendIfResponds[DTSysmonTapMessageHandler](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTSysmonTapMessageHandler creates a new DTSysmonTapMessageHandler instance.
func NewDTSysmonTapMessageHandler() DTSysmonTapMessageHandler {
	class := getDTSysmonTapMessageHandlerClass()
	rv := objc.SendIfResponds[DTSysmonTapMessageHandler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTSysmonTapMessageHandlerWithConfig(config objectivec.IObject) DTSysmonTapMessageHandler {
	instance := getDTSysmonTapMessageHandlerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfig:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTSysmonTapMessageHandler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfig:"), config)
	return DTSysmonTapMessageHandlerFromID(rv)
}
