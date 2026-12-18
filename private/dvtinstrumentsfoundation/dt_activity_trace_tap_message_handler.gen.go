// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTActivityTraceTapMessageHandler] class.
var (
	_DTActivityTraceTapMessageHandlerClass     DTActivityTraceTapMessageHandlerClass
	_DTActivityTraceTapMessageHandlerClassOnce sync.Once
)

func getDTActivityTraceTapMessageHandlerClass() DTActivityTraceTapMessageHandlerClass {
	_DTActivityTraceTapMessageHandlerClassOnce.Do(func() {
		_DTActivityTraceTapMessageHandlerClass = DTActivityTraceTapMessageHandlerClass{class: objc.GetClass("DTActivityTraceTapMessageHandler")}
	})
	return _DTActivityTraceTapMessageHandlerClass
}

// GetDTActivityTraceTapMessageHandlerClass returns the class object for DTActivityTraceTapMessageHandler.
func GetDTActivityTraceTapMessageHandlerClass() DTActivityTraceTapMessageHandlerClass {
	return getDTActivityTraceTapMessageHandlerClass()
}

type DTActivityTraceTapMessageHandlerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTActivityTraceTapMessageHandlerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTActivityTraceTapMessageHandlerClass) Alloc() DTActivityTraceTapMessageHandler {
	rv := objc.SendIfResponds[DTActivityTraceTapMessageHandler](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DTActivityTraceTapMessageHandler struct {
	DTTapMessageHandler
}

// DTActivityTraceTapMessageHandlerFromID constructs a [DTActivityTraceTapMessageHandler] from an objc.ID.
func DTActivityTraceTapMessageHandlerFromID(id objc.ID) DTActivityTraceTapMessageHandler {
	return DTActivityTraceTapMessageHandler{DTTapMessageHandler: DTTapMessageHandlerFromID(id)}
}

// Ensure DTActivityTraceTapMessageHandler implements IDTActivityTraceTapMessageHandler.
var _ IDTActivityTraceTapMessageHandler = DTActivityTraceTapMessageHandler{}

// An interface definition for the [DTActivityTraceTapMessageHandler] class.
type IDTActivityTraceTapMessageHandler interface {
	IDTTapMessageHandler
}

// Init initializes the instance.
func (d DTActivityTraceTapMessageHandler) Init() DTActivityTraceTapMessageHandler {
	rv := objc.SendIfResponds[DTActivityTraceTapMessageHandler](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTActivityTraceTapMessageHandler) Autorelease() DTActivityTraceTapMessageHandler {
	rv := objc.SendIfResponds[DTActivityTraceTapMessageHandler](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTActivityTraceTapMessageHandler creates a new DTActivityTraceTapMessageHandler instance.
func NewDTActivityTraceTapMessageHandler() DTActivityTraceTapMessageHandler {
	class := getDTActivityTraceTapMessageHandlerClass()
	rv := objc.SendIfResponds[DTActivityTraceTapMessageHandler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTActivityTraceTapMessageHandlerWithConfig(config objectivec.IObject) DTActivityTraceTapMessageHandler {
	instance := getDTActivityTraceTapMessageHandlerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfig:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTActivityTraceTapMessageHandler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfig:"), config)
	return DTActivityTraceTapMessageHandlerFromID(rv)
}
