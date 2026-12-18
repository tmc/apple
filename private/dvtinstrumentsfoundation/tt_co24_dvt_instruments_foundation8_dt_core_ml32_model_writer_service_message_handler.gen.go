// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTCoreMLModelWriterServiceMessageHandler] class.
var (
	_DTCoreMLModelWriterServiceMessageHandlerClass     DTCoreMLModelWriterServiceMessageHandlerClass
	_DTCoreMLModelWriterServiceMessageHandlerClassOnce sync.Once
)

func getDTCoreMLModelWriterServiceMessageHandlerClass() DTCoreMLModelWriterServiceMessageHandlerClass {
	_DTCoreMLModelWriterServiceMessageHandlerClassOnce.Do(func() {
		_DTCoreMLModelWriterServiceMessageHandlerClass = DTCoreMLModelWriterServiceMessageHandlerClass{class: objc.GetClass("_TtCO24DVTInstrumentsFoundation8DTCoreML32ModelWriterServiceMessageHandler")}
	})
	return _DTCoreMLModelWriterServiceMessageHandlerClass
}

// GetDTCoreMLModelWriterServiceMessageHandlerClass returns the class object for _TtCO24DVTInstrumentsFoundation8DTCoreML32ModelWriterServiceMessageHandler.
func GetDTCoreMLModelWriterServiceMessageHandlerClass() DTCoreMLModelWriterServiceMessageHandlerClass {
	return getDTCoreMLModelWriterServiceMessageHandlerClass()
}

type DTCoreMLModelWriterServiceMessageHandlerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTCoreMLModelWriterServiceMessageHandlerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTCoreMLModelWriterServiceMessageHandlerClass) Alloc() DTCoreMLModelWriterServiceMessageHandler {
	rv := objc.SendIfResponds[DTCoreMLModelWriterServiceMessageHandler](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DTCoreMLModelWriterServiceMessageHandler struct {
	objectivec.Object
}

// DTCoreMLModelWriterServiceMessageHandlerFromID constructs a [DTCoreMLModelWriterServiceMessageHandler] from an objc.ID.
func DTCoreMLModelWriterServiceMessageHandlerFromID(id objc.ID) DTCoreMLModelWriterServiceMessageHandler {
	return DTCoreMLModelWriterServiceMessageHandler{objectivec.Object{ID: id}}
}

// Ensure DTCoreMLModelWriterServiceMessageHandler implements IDTCoreMLModelWriterServiceMessageHandler.
var _ IDTCoreMLModelWriterServiceMessageHandler = DTCoreMLModelWriterServiceMessageHandler{}

// An interface definition for the [DTCoreMLModelWriterServiceMessageHandler] class.
type IDTCoreMLModelWriterServiceMessageHandler interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTCoreMLModelWriterServiceMessageHandler) Autorelease() DTCoreMLModelWriterServiceMessageHandler {
	rv := objc.SendIfResponds[DTCoreMLModelWriterServiceMessageHandler](d.ID, objc.Sel("autorelease"))
	return rv
}
