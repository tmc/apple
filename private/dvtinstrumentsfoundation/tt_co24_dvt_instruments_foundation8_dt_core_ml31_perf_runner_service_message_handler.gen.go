// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTCoreMLPerfRunnerServiceMessageHandler] class.
var (
	_DTCoreMLPerfRunnerServiceMessageHandlerClass     DTCoreMLPerfRunnerServiceMessageHandlerClass
	_DTCoreMLPerfRunnerServiceMessageHandlerClassOnce sync.Once
)

func getDTCoreMLPerfRunnerServiceMessageHandlerClass() DTCoreMLPerfRunnerServiceMessageHandlerClass {
	_DTCoreMLPerfRunnerServiceMessageHandlerClassOnce.Do(func() {
		_DTCoreMLPerfRunnerServiceMessageHandlerClass = DTCoreMLPerfRunnerServiceMessageHandlerClass{class: objc.GetClass("_TtCO24DVTInstrumentsFoundation8DTCoreML31PerfRunnerServiceMessageHandler")}
	})
	return _DTCoreMLPerfRunnerServiceMessageHandlerClass
}

// GetDTCoreMLPerfRunnerServiceMessageHandlerClass returns the class object for _TtCO24DVTInstrumentsFoundation8DTCoreML31PerfRunnerServiceMessageHandler.
func GetDTCoreMLPerfRunnerServiceMessageHandlerClass() DTCoreMLPerfRunnerServiceMessageHandlerClass {
	return getDTCoreMLPerfRunnerServiceMessageHandlerClass()
}

type DTCoreMLPerfRunnerServiceMessageHandlerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTCoreMLPerfRunnerServiceMessageHandlerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTCoreMLPerfRunnerServiceMessageHandlerClass) Alloc() DTCoreMLPerfRunnerServiceMessageHandler {
	rv := objc.SendIfResponds[DTCoreMLPerfRunnerServiceMessageHandler](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DTCoreMLPerfRunnerServiceMessageHandler struct {
	objectivec.Object
}

// DTCoreMLPerfRunnerServiceMessageHandlerFromID constructs a [DTCoreMLPerfRunnerServiceMessageHandler] from an objc.ID.
func DTCoreMLPerfRunnerServiceMessageHandlerFromID(id objc.ID) DTCoreMLPerfRunnerServiceMessageHandler {
	return DTCoreMLPerfRunnerServiceMessageHandler{objectivec.Object{ID: id}}
}

// Ensure DTCoreMLPerfRunnerServiceMessageHandler implements IDTCoreMLPerfRunnerServiceMessageHandler.
var _ IDTCoreMLPerfRunnerServiceMessageHandler = DTCoreMLPerfRunnerServiceMessageHandler{}

// An interface definition for the [DTCoreMLPerfRunnerServiceMessageHandler] class.
type IDTCoreMLPerfRunnerServiceMessageHandler interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTCoreMLPerfRunnerServiceMessageHandler) Autorelease() DTCoreMLPerfRunnerServiceMessageHandler {
	rv := objc.SendIfResponds[DTCoreMLPerfRunnerServiceMessageHandler](d.ID, objc.Sel("autorelease"))
	return rv
}
