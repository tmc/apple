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
//   - [DTAssetResponseBroker.ActiveHandlerWithIdentifier]
//   - [DTAssetResponseBroker.ActiveHandlers]
//   - [DTAssetResponseBroker.SetActiveHandlers]
//   - [DTAssetResponseBroker.ActiveHandlersQueue]
//   - [DTAssetResponseBroker.SetActiveHandlersQueue]
//   - [DTAssetResponseBroker.CanContinueServingRequestWithIdentifier]
//   - [DTAssetResponseBroker.ForwardMessage]
//   - [DTAssetResponseBroker.RegisterHandler]
//   - [DTAssetResponseBroker.UnregisterHandler]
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
//   - [IDTAssetResponseBroker.ActiveHandlerWithIdentifier]
//   - [IDTAssetResponseBroker.ActiveHandlers]
//   - [IDTAssetResponseBroker.SetActiveHandlers]
//   - [IDTAssetResponseBroker.ActiveHandlersQueue]
//   - [IDTAssetResponseBroker.SetActiveHandlersQueue]
//   - [IDTAssetResponseBroker.CanContinueServingRequestWithIdentifier]
//   - [IDTAssetResponseBroker.ForwardMessage]
//   - [IDTAssetResponseBroker.RegisterHandler]
//   - [IDTAssetResponseBroker.UnregisterHandler]
type IDTAssetResponseBroker interface {
	objectivec.IObject

	// Topic: Methods

	ActiveHandlerWithIdentifier(identifier objectivec.IObject) objectivec.IObject
	ActiveHandlers() foundation.INSDictionary
	SetActiveHandlers(value foundation.INSDictionary)
	ActiveHandlersQueue() objectivec.Object
	SetActiveHandlersQueue(value objectivec.Object)
	CanContinueServingRequestWithIdentifier(identifier objectivec.IObject) bool
	ForwardMessage(message objectivec.IObject)
	RegisterHandler(handler objectivec.IObject)
	UnregisterHandler(handler objectivec.IObject)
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

func (d DTAssetResponseBroker) ActiveHandlerWithIdentifier(identifier objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("activeHandlerWithIdentifier:"), identifier)
	return objectivec.Object{ID: rv}
}
func (d DTAssetResponseBroker) CanContinueServingRequestWithIdentifier(identifier objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("canContinueServingRequestWithIdentifier:"), identifier)
	return rv
}
func (d DTAssetResponseBroker) ForwardMessage(message objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("forwardMessage:"), message)
}
func (d DTAssetResponseBroker) RegisterHandler(handler objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("registerHandler:"), handler)
}
func (d DTAssetResponseBroker) UnregisterHandler(handler objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("unregisterHandler:"), handler)
}

func (_DTAssetResponseBrokerClass DTAssetResponseBrokerClass) SharedBroker() DTAssetResponseBroker {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTAssetResponseBrokerClass.class), objc.Sel("sharedBroker"))
	return DTAssetResponseBrokerFromID(rv)
}

func (d DTAssetResponseBroker) ActiveHandlers() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("activeHandlers"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DTAssetResponseBroker) SetActiveHandlers(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setActiveHandlers:"), value)
}
func (d DTAssetResponseBroker) ActiveHandlersQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("activeHandlersQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (d DTAssetResponseBroker) SetActiveHandlersQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setActiveHandlersQueue:"), value)
}
