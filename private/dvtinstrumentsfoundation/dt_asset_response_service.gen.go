// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTAssetResponseService] class.
var (
	_DTAssetResponseServiceClass     DTAssetResponseServiceClass
	_DTAssetResponseServiceClassOnce sync.Once
)

func getDTAssetResponseServiceClass() DTAssetResponseServiceClass {
	_DTAssetResponseServiceClassOnce.Do(func() {
		_DTAssetResponseServiceClass = DTAssetResponseServiceClass{class: objc.GetClass("DTAssetResponseService")}
	})
	return _DTAssetResponseServiceClass
}

// GetDTAssetResponseServiceClass returns the class object for DTAssetResponseService.
func GetDTAssetResponseServiceClass() DTAssetResponseServiceClass {
	return getDTAssetResponseServiceClass()
}

type DTAssetResponseServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTAssetResponseServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTAssetResponseServiceClass) Alloc() DTAssetResponseService {
	rv := objc.SendIfResponds[DTAssetResponseService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTAssetResponseService.CanContinueServingRequestWithIdentifier]
//   - [DTAssetResponseService.MessageReceived]
//   - [DTAssetResponseService.DebugDescription]
//   - [DTAssetResponseService.Description]
//   - [DTAssetResponseService.Hash]
//   - [DTAssetResponseService.Superclass]
type DTAssetResponseService struct {
	objectivec.Object
}

// DTAssetResponseServiceFromID constructs a [DTAssetResponseService] from an objc.ID.
func DTAssetResponseServiceFromID(id objc.ID) DTAssetResponseService {
	return DTAssetResponseService{objectivec.Object{ID: id}}
}

// NOTE: DTAssetResponseService embeds objectivec.Object because the parent type is
// unavailable, but IDTAssetResponseService embeds IDTXService, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [DTAssetResponseService] class.
//
// # Methods
//
//   - [IDTAssetResponseService.CanContinueServingRequestWithIdentifier]
//   - [IDTAssetResponseService.MessageReceived]
//   - [IDTAssetResponseService.DebugDescription]
//   - [IDTAssetResponseService.Description]
//   - [IDTAssetResponseService.Hash]
//   - [IDTAssetResponseService.Superclass]
type IDTAssetResponseService interface {
	IDTXService

	// Topic: Methods

	CanContinueServingRequestWithIdentifier(identifier objectivec.IObject) objectivec.IObject
	MessageReceived(received objectivec.IObject)
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTAssetResponseService) Init() DTAssetResponseService {
	rv := objc.SendIfResponds[DTAssetResponseService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTAssetResponseService) Autorelease() DTAssetResponseService {
	rv := objc.SendIfResponds[DTAssetResponseService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTAssetResponseService creates a new DTAssetResponseService instance.
func NewDTAssetResponseService() DTAssetResponseService {
	class := getDTAssetResponseServiceClass()
	rv := objc.SendIfResponds[DTAssetResponseService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTAssetResponseService) CanContinueServingRequestWithIdentifier(identifier objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("canContinueServingRequestWithIdentifier:"), identifier)
	return objectivec.Object{ID: rv}
}
func (d DTAssetResponseService) MessageReceived(received objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("messageReceived:"), received)
}

func (_DTAssetResponseServiceClass DTAssetResponseServiceClass) RegisterCapabilities(capabilities objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DTAssetResponseServiceClass.class), objc.Sel("registerCapabilities:"), capabilities)
}

func (d DTAssetResponseService) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTAssetResponseService) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTAssetResponseService) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTAssetResponseService) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
