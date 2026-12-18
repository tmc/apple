// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTCoreAIModelWriterServiceMessageHandler] class.
var (
	_DTCoreAIModelWriterServiceMessageHandlerClass     DTCoreAIModelWriterServiceMessageHandlerClass
	_DTCoreAIModelWriterServiceMessageHandlerClassOnce sync.Once
)

func getDTCoreAIModelWriterServiceMessageHandlerClass() DTCoreAIModelWriterServiceMessageHandlerClass {
	_DTCoreAIModelWriterServiceMessageHandlerClassOnce.Do(func() {
		_DTCoreAIModelWriterServiceMessageHandlerClass = DTCoreAIModelWriterServiceMessageHandlerClass{class: objc.GetClass("_TtCO24DVTInstrumentsFoundation8DTCoreAI32ModelWriterServiceMessageHandler")}
	})
	return _DTCoreAIModelWriterServiceMessageHandlerClass
}

// GetDTCoreAIModelWriterServiceMessageHandlerClass returns the class object for _TtCO24DVTInstrumentsFoundation8DTCoreAI32ModelWriterServiceMessageHandler.
func GetDTCoreAIModelWriterServiceMessageHandlerClass() DTCoreAIModelWriterServiceMessageHandlerClass {
	return getDTCoreAIModelWriterServiceMessageHandlerClass()
}

type DTCoreAIModelWriterServiceMessageHandlerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTCoreAIModelWriterServiceMessageHandlerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTCoreAIModelWriterServiceMessageHandlerClass) Alloc() DTCoreAIModelWriterServiceMessageHandler {
	rv := objc.SendIfResponds[DTCoreAIModelWriterServiceMessageHandler](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DTCoreAIModelWriterServiceMessageHandler struct {
	objectivec.Object
}

// DTCoreAIModelWriterServiceMessageHandlerFromID constructs a [DTCoreAIModelWriterServiceMessageHandler] from an objc.ID.
func DTCoreAIModelWriterServiceMessageHandlerFromID(id objc.ID) DTCoreAIModelWriterServiceMessageHandler {
	return DTCoreAIModelWriterServiceMessageHandler{objectivec.Object{ID: id}}
}

// Ensure DTCoreAIModelWriterServiceMessageHandler implements IDTCoreAIModelWriterServiceMessageHandler.
var _ IDTCoreAIModelWriterServiceMessageHandler = DTCoreAIModelWriterServiceMessageHandler{}

// An interface definition for the [DTCoreAIModelWriterServiceMessageHandler] class.
type IDTCoreAIModelWriterServiceMessageHandler interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTCoreAIModelWriterServiceMessageHandler) Autorelease() DTCoreAIModelWriterServiceMessageHandler {
	rv := objc.SendIfResponds[DTCoreAIModelWriterServiceMessageHandler](d.ID, objc.Sel("autorelease"))
	return rv
}
