// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTKTraceTapMessageHandler] class.
var (
	_DTKTraceTapMessageHandlerClass     DTKTraceTapMessageHandlerClass
	_DTKTraceTapMessageHandlerClassOnce sync.Once
)

func getDTKTraceTapMessageHandlerClass() DTKTraceTapMessageHandlerClass {
	_DTKTraceTapMessageHandlerClassOnce.Do(func() {
		_DTKTraceTapMessageHandlerClass = DTKTraceTapMessageHandlerClass{class: objc.GetClass("DTKTraceTapMessageHandler")}
	})
	return _DTKTraceTapMessageHandlerClass
}

// GetDTKTraceTapMessageHandlerClass returns the class object for DTKTraceTapMessageHandler.
func GetDTKTraceTapMessageHandlerClass() DTKTraceTapMessageHandlerClass {
	return getDTKTraceTapMessageHandlerClass()
}

type DTKTraceTapMessageHandlerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTKTraceTapMessageHandlerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTKTraceTapMessageHandlerClass) Alloc() DTKTraceTapMessageHandler {
	rv := objc.SendIfResponds[DTKTraceTapMessageHandler](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DTKTraceTapMessageHandler struct {
	DTTapMessageHandler
}

// DTKTraceTapMessageHandlerFromID constructs a [DTKTraceTapMessageHandler] from an objc.ID.
func DTKTraceTapMessageHandlerFromID(id objc.ID) DTKTraceTapMessageHandler {
	return DTKTraceTapMessageHandler{DTTapMessageHandler: DTTapMessageHandlerFromID(id)}
}

// Ensure DTKTraceTapMessageHandler implements IDTKTraceTapMessageHandler.
var _ IDTKTraceTapMessageHandler = DTKTraceTapMessageHandler{}

// An interface definition for the [DTKTraceTapMessageHandler] class.
type IDTKTraceTapMessageHandler interface {
	IDTTapMessageHandler
}

// Init initializes the instance.
func (d DTKTraceTapMessageHandler) Init() DTKTraceTapMessageHandler {
	rv := objc.SendIfResponds[DTKTraceTapMessageHandler](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTKTraceTapMessageHandler) Autorelease() DTKTraceTapMessageHandler {
	rv := objc.SendIfResponds[DTKTraceTapMessageHandler](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTKTraceTapMessageHandler creates a new DTKTraceTapMessageHandler instance.
func NewDTKTraceTapMessageHandler() DTKTraceTapMessageHandler {
	class := getDTKTraceTapMessageHandlerClass()
	rv := objc.SendIfResponds[DTKTraceTapMessageHandler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTKTraceTapMessageHandlerWithConfig(config objectivec.IObject) DTKTraceTapMessageHandler {
	instance := getDTKTraceTapMessageHandlerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfig:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTKTraceTapMessageHandler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfig:"), config)
	return DTKTraceTapMessageHandlerFromID(rv)
}
