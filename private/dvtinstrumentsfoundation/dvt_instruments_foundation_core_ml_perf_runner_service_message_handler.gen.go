// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandler] class.
var (
	_DVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandlerClass     DVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandlerClass
	_DVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandlerClassOnce sync.Once
)

func getDVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandlerClass() DVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandlerClass {
	_DVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandlerClassOnce.Do(func() {
		_DVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandlerClass = DVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandlerClass{class: objc.GetClass("DVTInstrumentsFoundation.CoreMLPerfRunnerServiceMessageHandler")}
	})
	return _DVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandlerClass
}

// GetDVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandlerClass returns the class object for DVTInstrumentsFoundation.CoreMLPerfRunnerServiceMessageHandler.
func GetDVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandlerClass() DVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandlerClass {
	return getDVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandlerClass()
}

type DVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandlerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandlerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandlerClass) Alloc() DVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandler {
	rv := objc.SendIfResponds[DVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandler](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandler struct {
	objectivec.Object
}

// DVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandlerFromID constructs a [DVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandler] from an objc.ID.
func DVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandlerFromID(id objc.ID) DVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandler {
	return DVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandler{objectivec.Object{ID: id}}
}

// Ensure DVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandler implements IDVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandler.
var _ IDVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandler = DVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandler{}

// An interface definition for the [DVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandler] class.
type IDVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandler interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandler) Autorelease() DVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandler {
	rv := objc.SendIfResponds[DVTInstrumentsFoundationCoreMLPerfRunnerServiceMessageHandler](d.ID, objc.Sel("autorelease"))
	return rv
}
