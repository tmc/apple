// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTTapMessageHandler] class.
var (
	_DTTapMessageHandlerClass     DTTapMessageHandlerClass
	_DTTapMessageHandlerClassOnce sync.Once
)

func getDTTapMessageHandlerClass() DTTapMessageHandlerClass {
	_DTTapMessageHandlerClassOnce.Do(func() {
		_DTTapMessageHandlerClass = DTTapMessageHandlerClass{class: objc.GetClass("DTTapMessageHandler")}
	})
	return _DTTapMessageHandlerClass
}

// GetDTTapMessageHandlerClass returns the class object for DTTapMessageHandler.
func GetDTTapMessageHandlerClass() DTTapMessageHandlerClass {
	return getDTTapMessageHandlerClass()
}

type DTTapMessageHandlerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTTapMessageHandlerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTTapMessageHandlerClass) Alloc() DTTapMessageHandler {
	rv := objc.SendIfResponds[DTTapMessageHandler](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTTapMessageHandler.Config]
//   - [DTTapMessageHandler.MessageReceived]
//   - [DTTapMessageHandler.Stop]
//   - [DTTapMessageHandler.InitWithConfig]
type DTTapMessageHandler struct {
	objectivec.Object
}

// DTTapMessageHandlerFromID constructs a [DTTapMessageHandler] from an objc.ID.
func DTTapMessageHandlerFromID(id objc.ID) DTTapMessageHandler {
	return DTTapMessageHandler{objectivec.Object{ID: id}}
}

// Ensure DTTapMessageHandler implements IDTTapMessageHandler.
var _ IDTTapMessageHandler = DTTapMessageHandler{}

// An interface definition for the [DTTapMessageHandler] class.
//
// # Methods
//
//   - [IDTTapMessageHandler.Config]
//   - [IDTTapMessageHandler.MessageReceived]
//   - [IDTTapMessageHandler.Stop]
//   - [IDTTapMessageHandler.InitWithConfig]
type IDTTapMessageHandler interface {
	objectivec.IObject

	// Topic: Methods

	Config() IDTTapConfig
	MessageReceived(received objectivec.IObject) objectivec.IObject
	Stop()
	InitWithConfig(config objectivec.IObject) DTTapMessageHandler
}

// Init initializes the instance.
func (d DTTapMessageHandler) Init() DTTapMessageHandler {
	rv := objc.SendIfResponds[DTTapMessageHandler](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTTapMessageHandler) Autorelease() DTTapMessageHandler {
	rv := objc.SendIfResponds[DTTapMessageHandler](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTTapMessageHandler creates a new DTTapMessageHandler instance.
func NewDTTapMessageHandler() DTTapMessageHandler {
	class := getDTTapMessageHandlerClass()
	rv := objc.SendIfResponds[DTTapMessageHandler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTTapMessageHandlerWithConfig(config objectivec.IObject) DTTapMessageHandler {
	instance := getDTTapMessageHandlerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfig:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTTapMessageHandler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfig:"), config)
	return DTTapMessageHandlerFromID(rv)
}

func (d DTTapMessageHandler) MessageReceived(received objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("messageReceived:"), received)
	return objectivec.Object{ID: rv}
}
func (d DTTapMessageHandler) Stop() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("stop"))
}
func (d DTTapMessageHandler) InitWithConfig(config objectivec.IObject) DTTapMessageHandler {
	rv := objc.SendIfResponds[DTTapMessageHandler](d.ID, objc.Sel("initWithConfig:"), config)
	return rv
}

func (d DTTapMessageHandler) Config() IDTTapConfig {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("config"))
	return DTTapConfigFromID(objc.ID(rv))
}
