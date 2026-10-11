// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandler] class.
var (
	_DVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandlerClass     DVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandlerClass
	_DVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandlerClassOnce sync.Once
)

func getDVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandlerClass() DVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandlerClass {
	_DVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandlerClassOnce.Do(func() {
		_DVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandlerClass = DVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandlerClass{class: objc.GetClass("DVTInstrumentsFoundation.CoreMLModelWriterServiceMessageHandler")}
	})
	return _DVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandlerClass
}

// GetDVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandlerClass returns the class object for DVTInstrumentsFoundation.CoreMLModelWriterServiceMessageHandler.
func GetDVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandlerClass() DVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandlerClass {
	return getDVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandlerClass()
}

type DVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandlerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandlerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandlerClass) Alloc() DVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandler {
	rv := objc.SendIfResponds[DVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandler](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandler struct {
	objectivec.Object
}

// DVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandlerFromID constructs a [DVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandler] from an objc.ID.
func DVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandlerFromID(id objc.ID) DVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandler {
	return DVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandler{objectivec.Object{ID: id}}
}

// Ensure DVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandler implements IDVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandler.
var _ IDVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandler = DVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandler{}

// An interface definition for the [DVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandler] class.
type IDVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandler interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandler) Autorelease() DVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandler {
	rv := objc.SendIfResponds[DVTInstrumentsFoundationCoreMLModelWriterServiceMessageHandler](d.ID, objc.Sel("autorelease"))
	return rv
}
