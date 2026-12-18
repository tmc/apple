// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTCoreAIPerfRunnerServiceMessageHandler] class.
var (
	_DTCoreAIPerfRunnerServiceMessageHandlerClass     DTCoreAIPerfRunnerServiceMessageHandlerClass
	_DTCoreAIPerfRunnerServiceMessageHandlerClassOnce sync.Once
)

func getDTCoreAIPerfRunnerServiceMessageHandlerClass() DTCoreAIPerfRunnerServiceMessageHandlerClass {
	_DTCoreAIPerfRunnerServiceMessageHandlerClassOnce.Do(func() {
		_DTCoreAIPerfRunnerServiceMessageHandlerClass = DTCoreAIPerfRunnerServiceMessageHandlerClass{class: objc.GetClass("_TtCO24DVTInstrumentsFoundation8DTCoreAI31PerfRunnerServiceMessageHandler")}
	})
	return _DTCoreAIPerfRunnerServiceMessageHandlerClass
}

// GetDTCoreAIPerfRunnerServiceMessageHandlerClass returns the class object for _TtCO24DVTInstrumentsFoundation8DTCoreAI31PerfRunnerServiceMessageHandler.
func GetDTCoreAIPerfRunnerServiceMessageHandlerClass() DTCoreAIPerfRunnerServiceMessageHandlerClass {
	return getDTCoreAIPerfRunnerServiceMessageHandlerClass()
}

type DTCoreAIPerfRunnerServiceMessageHandlerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTCoreAIPerfRunnerServiceMessageHandlerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTCoreAIPerfRunnerServiceMessageHandlerClass) Alloc() DTCoreAIPerfRunnerServiceMessageHandler {
	rv := objc.SendIfResponds[DTCoreAIPerfRunnerServiceMessageHandler](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DTCoreAIPerfRunnerServiceMessageHandler struct {
	objectivec.Object
}

// DTCoreAIPerfRunnerServiceMessageHandlerFromID constructs a [DTCoreAIPerfRunnerServiceMessageHandler] from an objc.ID.
func DTCoreAIPerfRunnerServiceMessageHandlerFromID(id objc.ID) DTCoreAIPerfRunnerServiceMessageHandler {
	return DTCoreAIPerfRunnerServiceMessageHandler{objectivec.Object{ID: id}}
}

// Ensure DTCoreAIPerfRunnerServiceMessageHandler implements IDTCoreAIPerfRunnerServiceMessageHandler.
var _ IDTCoreAIPerfRunnerServiceMessageHandler = DTCoreAIPerfRunnerServiceMessageHandler{}

// An interface definition for the [DTCoreAIPerfRunnerServiceMessageHandler] class.
type IDTCoreAIPerfRunnerServiceMessageHandler interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTCoreAIPerfRunnerServiceMessageHandler) Autorelease() DTCoreAIPerfRunnerServiceMessageHandler {
	rv := objc.SendIfResponds[DTCoreAIPerfRunnerServiceMessageHandler](d.ID, objc.Sel("autorelease"))
	return rv
}
