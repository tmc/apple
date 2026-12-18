// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTAssetResponseBroker] class.
var (
	_DTAssetResponseBrokerClass     DTAssetResponseBrokerClass
	_DTAssetResponseBrokerClassOnce sync.Once
)

func getDTAssetResponseBrokerClass() DTAssetResponseBrokerClass {
	_DTAssetResponseBrokerClassOnce.Do(func() {
		_DTAssetResponseBrokerClass = DTAssetResponseBrokerClass{class: objc.GetClass("DTAssetResponseBroker")}
	})
	return _DTAssetResponseBrokerClass
}

// GetDTAssetResponseBrokerClass returns the class object for DTAssetResponseBroker.
func GetDTAssetResponseBrokerClass() DTAssetResponseBrokerClass {
	return getDTAssetResponseBrokerClass()
}

type DTAssetResponseBrokerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTAssetResponseBrokerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTAssetResponseBrokerClass) Alloc() DTAssetResponseBroker {
	rv := objc.SendIfResponds[DTAssetResponseBroker](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTAssetResponseBroker.CanContinueServingRequestWithIdentifier]
//   - [DTAssetResponseBroker.ForwardMessage]
//   - [DTAssetResponseBroker.HandlerForIdentifier]
//   - [DTAssetResponseBroker.Handlers]
//   - [DTAssetResponseBroker.SetHandlers]
//   - [DTAssetResponseBroker.HandlersQueue]
//   - [DTAssetResponseBroker.SetHandlersQueue]
//   - [DTAssetResponseBroker.RegisterHandlerForIdentifier]
//   - [DTAssetResponseBroker.UnregisterIdentifier]
type DTAssetResponseBroker struct {
	objectivec.Object
}

// DTAssetResponseBrokerFromID constructs a [DTAssetResponseBroker] from an objc.ID.
func DTAssetResponseBrokerFromID(id objc.ID) DTAssetResponseBroker {
	return DTAssetResponseBroker{objectivec.Object{ID: id}}
}

// Ensure DTAssetResponseBroker implements IDTAssetResponseBroker.
var _ IDTAssetResponseBroker = DTAssetResponseBroker{}

// An interface definition for the [DTAssetResponseBroker] class.
//
// # Methods
//
//   - [IDTAssetResponseBroker.CanContinueServingRequestWithIdentifier]
//   - [IDTAssetResponseBroker.ForwardMessage]
//   - [IDTAssetResponseBroker.HandlerForIdentifier]
//   - [IDTAssetResponseBroker.Handlers]
//   - [IDTAssetResponseBroker.SetHandlers]
//   - [IDTAssetResponseBroker.HandlersQueue]
//   - [IDTAssetResponseBroker.SetHandlersQueue]
//   - [IDTAssetResponseBroker.RegisterHandlerForIdentifier]
//   - [IDTAssetResponseBroker.UnregisterIdentifier]
type IDTAssetResponseBroker interface {
	objectivec.IObject

	// Topic: Methods

	CanContinueServingRequestWithIdentifier(identifier objectivec.IObject) bool
	ForwardMessage(message objectivec.IObject)
	HandlerForIdentifier(identifier objectivec.IObject)
	Handlers() foundation.INSDictionary
	SetHandlers(value foundation.INSDictionary)
	HandlersQueue() objectivec.Object
	SetHandlersQueue(value objectivec.Object)
	RegisterHandlerForIdentifier(handler VoidHandler, identifier objectivec.IObject)
	UnregisterIdentifier(identifier objectivec.IObject)
}

// Init initializes the instance.
func (d DTAssetResponseBroker) Init() DTAssetResponseBroker {
	rv := objc.SendIfResponds[DTAssetResponseBroker](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTAssetResponseBroker) Autorelease() DTAssetResponseBroker {
	rv := objc.SendIfResponds[DTAssetResponseBroker](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTAssetResponseBroker creates a new DTAssetResponseBroker instance.
func NewDTAssetResponseBroker() DTAssetResponseBroker {
	class := getDTAssetResponseBrokerClass()
	rv := objc.SendIfResponds[DTAssetResponseBroker](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTAssetResponseBroker) CanContinueServingRequestWithIdentifier(identifier objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("canContinueServingRequestWithIdentifier:"), identifier)
	return rv
}
func (d DTAssetResponseBroker) ForwardMessage(message objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("forwardMessage:"), message)
}
func (d DTAssetResponseBroker) HandlerForIdentifier(identifier objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("handlerForIdentifier:"), identifier)
}
func (d DTAssetResponseBroker) RegisterHandlerForIdentifier(handler VoidHandler, identifier objectivec.IObject) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("registerHandler:forIdentifier:"), _block0, identifier)
}
func (d DTAssetResponseBroker) UnregisterIdentifier(identifier objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("unregisterIdentifier:"), identifier)
}

func (_DTAssetResponseBrokerClass DTAssetResponseBrokerClass) SharedBroker() DTAssetResponseBroker {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTAssetResponseBrokerClass.class), objc.Sel("sharedBroker"))
	return DTAssetResponseBrokerFromID(rv)
}

func (d DTAssetResponseBroker) Handlers() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("handlers"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DTAssetResponseBroker) SetHandlers(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setHandlers:"), value)
}
func (d DTAssetResponseBroker) HandlersQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("handlersQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (d DTAssetResponseBroker) SetHandlersQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setHandlersQueue:"), value)
}
