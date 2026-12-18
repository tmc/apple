// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTProcessorTraceTapMessageHandler] class.
var (
	_DTProcessorTraceTapMessageHandlerClass     DTProcessorTraceTapMessageHandlerClass
	_DTProcessorTraceTapMessageHandlerClassOnce sync.Once
)

func getDTProcessorTraceTapMessageHandlerClass() DTProcessorTraceTapMessageHandlerClass {
	_DTProcessorTraceTapMessageHandlerClassOnce.Do(func() {
		_DTProcessorTraceTapMessageHandlerClass = DTProcessorTraceTapMessageHandlerClass{class: objc.GetClass("DTProcessorTraceTapMessageHandler")}
	})
	return _DTProcessorTraceTapMessageHandlerClass
}

// GetDTProcessorTraceTapMessageHandlerClass returns the class object for DTProcessorTraceTapMessageHandler.
func GetDTProcessorTraceTapMessageHandlerClass() DTProcessorTraceTapMessageHandlerClass {
	return getDTProcessorTraceTapMessageHandlerClass()
}

type DTProcessorTraceTapMessageHandlerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTProcessorTraceTapMessageHandlerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTProcessorTraceTapMessageHandlerClass) Alloc() DTProcessorTraceTapMessageHandler {
	rv := objc.SendIfResponds[DTProcessorTraceTapMessageHandler](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DTProcessorTraceTapMessageHandler struct {
	DTTapMessageHandler
}

// DTProcessorTraceTapMessageHandlerFromID constructs a [DTProcessorTraceTapMessageHandler] from an objc.ID.
func DTProcessorTraceTapMessageHandlerFromID(id objc.ID) DTProcessorTraceTapMessageHandler {
	return DTProcessorTraceTapMessageHandler{DTTapMessageHandler: DTTapMessageHandlerFromID(id)}
}

// Ensure DTProcessorTraceTapMessageHandler implements IDTProcessorTraceTapMessageHandler.
var _ IDTProcessorTraceTapMessageHandler = DTProcessorTraceTapMessageHandler{}

// An interface definition for the [DTProcessorTraceTapMessageHandler] class.
type IDTProcessorTraceTapMessageHandler interface {
	IDTTapMessageHandler
}

// Init initializes the instance.
func (d DTProcessorTraceTapMessageHandler) Init() DTProcessorTraceTapMessageHandler {
	rv := objc.SendIfResponds[DTProcessorTraceTapMessageHandler](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTProcessorTraceTapMessageHandler) Autorelease() DTProcessorTraceTapMessageHandler {
	rv := objc.SendIfResponds[DTProcessorTraceTapMessageHandler](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTProcessorTraceTapMessageHandler creates a new DTProcessorTraceTapMessageHandler instance.
func NewDTProcessorTraceTapMessageHandler() DTProcessorTraceTapMessageHandler {
	class := getDTProcessorTraceTapMessageHandlerClass()
	rv := objc.SendIfResponds[DTProcessorTraceTapMessageHandler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTProcessorTraceTapMessageHandlerWithConfig(config objectivec.IObject) DTProcessorTraceTapMessageHandler {
	instance := getDTProcessorTraceTapMessageHandlerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfig:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTProcessorTraceTapMessageHandler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfig:"), config)
	return DTProcessorTraceTapMessageHandlerFromID(rv)
}
