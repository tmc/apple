// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTConditionInducerService] class.
var (
	_DTConditionInducerServiceClass     DTConditionInducerServiceClass
	_DTConditionInducerServiceClassOnce sync.Once
)

func getDTConditionInducerServiceClass() DTConditionInducerServiceClass {
	_DTConditionInducerServiceClassOnce.Do(func() {
		_DTConditionInducerServiceClass = DTConditionInducerServiceClass{class: objc.GetClass("DTConditionInducerService")}
	})
	return _DTConditionInducerServiceClass
}

// GetDTConditionInducerServiceClass returns the class object for DTConditionInducerService.
func GetDTConditionInducerServiceClass() DTConditionInducerServiceClass {
	return getDTConditionInducerServiceClass()
}

type DTConditionInducerServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTConditionInducerServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTConditionInducerServiceClass) Alloc() DTConditionInducerService {
	rv := objc.SendIfResponds[DTConditionInducerService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTConditionInducerService._disconnectServiceConnection]
//   - [DTConditionInducerService._requestAvailableConditionInducersWithCompletion]
//   - [DTConditionInducerService._requestDisableActiveConditionInducerWithCompletion]
//   - [DTConditionInducerService._requestDisableConditionInducerWithIdentifierCompletion]
//   - [DTConditionInducerService._requestEnableConditionInducerWithIdentifierProfileIdentifierCompletion]
//   - [DTConditionInducerService.ActiveConditionsDidStop]
//   - [DTConditionInducerService.ActiveConditionsWillStop]
//   - [DTConditionInducerService.AvailableConditionInducers]
//   - [DTConditionInducerService.ConnectionToService]
//   - [DTConditionInducerService.SetConnectionToService]
//   - [DTConditionInducerService.DisableActiveCondition]
//   - [DTConditionInducerService.DisableConditionWithIdentifier]
//   - [DTConditionInducerService.EnableConditionWithIdentifierProfileIdentifier]
//   - [DTConditionInducerService.InitWithChannel]
//   - [DTConditionInducerService.DebugDescription]
//   - [DTConditionInducerService.Description]
//   - [DTConditionInducerService.Hash]
//   - [DTConditionInducerService.Superclass]
type DTConditionInducerService struct {
	DTXService
}

// DTConditionInducerServiceFromID constructs a [DTConditionInducerService] from an objc.ID.
func DTConditionInducerServiceFromID(id objc.ID) DTConditionInducerService {
	return DTConditionInducerService{DTXService: DTXServiceFromID(id)}
}

// Ensure DTConditionInducerService implements IDTConditionInducerService.
var _ IDTConditionInducerService = DTConditionInducerService{}

// An interface definition for the [DTConditionInducerService] class.
//
// # Methods
//
//   - [IDTConditionInducerService._disconnectServiceConnection]
//   - [IDTConditionInducerService._requestAvailableConditionInducersWithCompletion]
//   - [IDTConditionInducerService._requestDisableActiveConditionInducerWithCompletion]
//   - [IDTConditionInducerService._requestDisableConditionInducerWithIdentifierCompletion]
//   - [IDTConditionInducerService._requestEnableConditionInducerWithIdentifierProfileIdentifierCompletion]
//   - [IDTConditionInducerService.ActiveConditionsDidStop]
//   - [IDTConditionInducerService.ActiveConditionsWillStop]
//   - [IDTConditionInducerService.AvailableConditionInducers]
//   - [IDTConditionInducerService.ConnectionToService]
//   - [IDTConditionInducerService.SetConnectionToService]
//   - [IDTConditionInducerService.DisableActiveCondition]
//   - [IDTConditionInducerService.DisableConditionWithIdentifier]
//   - [IDTConditionInducerService.EnableConditionWithIdentifierProfileIdentifier]
//   - [IDTConditionInducerService.InitWithChannel]
//   - [IDTConditionInducerService.DebugDescription]
//   - [IDTConditionInducerService.Description]
//   - [IDTConditionInducerService.Hash]
//   - [IDTConditionInducerService.Superclass]
type IDTConditionInducerService interface {
	IDTXService

	// Topic: Methods

	_disconnectServiceConnection()
	_requestAvailableConditionInducersWithCompletion(completion VoidHandler)
	_requestDisableActiveConditionInducerWithCompletion(completion VoidHandler)
	_requestDisableConditionInducerWithIdentifierCompletion(identifier objectivec.IObject, completion VoidHandler)
	_requestEnableConditionInducerWithIdentifierProfileIdentifierCompletion(identifier objectivec.IObject, identifier2 objectivec.IObject, completion VoidHandler)
	ActiveConditionsDidStop()
	ActiveConditionsWillStop()
	AvailableConditionInducers() objectivec.IObject
	ConnectionToService() foundation.NSXPCConnection
	SetConnectionToService(value foundation.NSXPCConnection)
	DisableActiveCondition() objectivec.IObject
	DisableConditionWithIdentifier(identifier objectivec.IObject) objectivec.IObject
	EnableConditionWithIdentifierProfileIdentifier(identifier objectivec.IObject, identifier2 objectivec.IObject) objectivec.IObject
	InitWithChannel(channel objectivec.IObject) DTConditionInducerService
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTConditionInducerService) Init() DTConditionInducerService {
	rv := objc.SendIfResponds[DTConditionInducerService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTConditionInducerService) Autorelease() DTConditionInducerService {
	rv := objc.SendIfResponds[DTConditionInducerService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTConditionInducerService creates a new DTConditionInducerService instance.
func NewDTConditionInducerService() DTConditionInducerService {
	class := getDTConditionInducerServiceClass()
	rv := objc.SendIfResponds[DTConditionInducerService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTConditionInducerServiceWithChannel(channel objectivec.IObject) DTConditionInducerService {
	instance := getDTConditionInducerServiceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithChannel:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTConditionInducerService{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithChannel:"), channel)
	return DTConditionInducerServiceFromID(rv)
}

func (d DTConditionInducerService) _disconnectServiceConnection() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_disconnectServiceConnection"))
}

// DisconnectServiceConnection is an exported wrapper for the private method _disconnectServiceConnection.
func (d DTConditionInducerService) DisconnectServiceConnection() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_disconnectServiceConnection")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_disconnectServiceConnection"}
		return err
	}
	d._disconnectServiceConnection()
	return nil
}

// CanDisconnectServiceConnection reports whether the receiver responds to the private selector _disconnectServiceConnection.
func (d DTConditionInducerService) CanDisconnectServiceConnection() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_disconnectServiceConnection"))
}
func (d DTConditionInducerService) _requestAvailableConditionInducersWithCompletion(completion VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(completion)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_requestAvailableConditionInducersWithCompletion:"), _block0)
}

// RequestAvailableConditionInducersWithCompletion is an exported wrapper for the private method _requestAvailableConditionInducersWithCompletion.
func (d DTConditionInducerService) RequestAvailableConditionInducersWithCompletion(completion VoidHandler) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_requestAvailableConditionInducersWithCompletion:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_requestAvailableConditionInducersWithCompletion:"}
		return err
	}
	d._requestAvailableConditionInducersWithCompletion(completion)
	return nil
}

// CanRequestAvailableConditionInducersWithCompletion reports whether the receiver responds to the private selector _requestAvailableConditionInducersWithCompletion:.
func (d DTConditionInducerService) CanRequestAvailableConditionInducersWithCompletion() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_requestAvailableConditionInducersWithCompletion:"))
}
func (d DTConditionInducerService) _requestDisableActiveConditionInducerWithCompletion(completion VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(completion)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_requestDisableActiveConditionInducerWithCompletion:"), _block0)
}

// RequestDisableActiveConditionInducerWithCompletion is an exported wrapper for the private method _requestDisableActiveConditionInducerWithCompletion.
func (d DTConditionInducerService) RequestDisableActiveConditionInducerWithCompletion(completion VoidHandler) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_requestDisableActiveConditionInducerWithCompletion:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_requestDisableActiveConditionInducerWithCompletion:"}
		return err
	}
	d._requestDisableActiveConditionInducerWithCompletion(completion)
	return nil
}

// CanRequestDisableActiveConditionInducerWithCompletion reports whether the receiver responds to the private selector _requestDisableActiveConditionInducerWithCompletion:.
func (d DTConditionInducerService) CanRequestDisableActiveConditionInducerWithCompletion() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_requestDisableActiveConditionInducerWithCompletion:"))
}
func (d DTConditionInducerService) _requestDisableConditionInducerWithIdentifierCompletion(identifier objectivec.IObject, completion VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(completion)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_requestDisableConditionInducerWithIdentifier:completion:"), identifier, _block1)
}

// RequestDisableConditionInducerWithIdentifierCompletion is an exported wrapper for the private method _requestDisableConditionInducerWithIdentifierCompletion.
func (d DTConditionInducerService) RequestDisableConditionInducerWithIdentifierCompletion(identifier objectivec.IObject, completion VoidHandler) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_requestDisableConditionInducerWithIdentifier:completion:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_requestDisableConditionInducerWithIdentifier:completion:"}
		return err
	}
	d._requestDisableConditionInducerWithIdentifierCompletion(identifier, completion)
	return nil
}

// CanRequestDisableConditionInducerWithIdentifierCompletion reports whether the receiver responds to the private selector _requestDisableConditionInducerWithIdentifier:completion:.
func (d DTConditionInducerService) CanRequestDisableConditionInducerWithIdentifierCompletion() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_requestDisableConditionInducerWithIdentifier:completion:"))
}
func (d DTConditionInducerService) _requestEnableConditionInducerWithIdentifierProfileIdentifierCompletion(identifier objectivec.IObject, identifier2 objectivec.IObject, completion VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(completion)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_requestEnableConditionInducerWithIdentifier:profileIdentifier:completion:"), identifier, identifier2, _block2)
}

// RequestEnableConditionInducerWithIdentifierProfileIdentifierCompletion is an exported wrapper for the private method _requestEnableConditionInducerWithIdentifierProfileIdentifierCompletion.
func (d DTConditionInducerService) RequestEnableConditionInducerWithIdentifierProfileIdentifierCompletion(identifier objectivec.IObject, identifier2 objectivec.IObject, completion VoidHandler) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_requestEnableConditionInducerWithIdentifier:profileIdentifier:completion:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_requestEnableConditionInducerWithIdentifier:profileIdentifier:completion:"}
		return err
	}
	d._requestEnableConditionInducerWithIdentifierProfileIdentifierCompletion(identifier, identifier2, completion)
	return nil
}

// CanRequestEnableConditionInducerWithIdentifierProfileIdentifierCompletion reports whether the receiver responds to the private selector _requestEnableConditionInducerWithIdentifier:profileIdentifier:completion:.
func (d DTConditionInducerService) CanRequestEnableConditionInducerWithIdentifierProfileIdentifierCompletion() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_requestEnableConditionInducerWithIdentifier:profileIdentifier:completion:"))
}
func (d DTConditionInducerService) ActiveConditionsDidStop() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("activeConditionsDidStop"))
}
func (d DTConditionInducerService) ActiveConditionsWillStop() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("activeConditionsWillStop"))
}
func (d DTConditionInducerService) AvailableConditionInducers() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("availableConditionInducers"))
	return objectivec.Object{ID: rv}
}
func (d DTConditionInducerService) DisableActiveCondition() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("disableActiveCondition"))
	return objectivec.Object{ID: rv}
}
func (d DTConditionInducerService) DisableConditionWithIdentifier(identifier objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("disableConditionWithIdentifier:"), identifier)
	return objectivec.Object{ID: rv}
}
func (d DTConditionInducerService) EnableConditionWithIdentifierProfileIdentifier(identifier objectivec.IObject, identifier2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("enableConditionWithIdentifier:profileIdentifier:"), identifier, identifier2)
	return objectivec.Object{ID: rv}
}
func (d DTConditionInducerService) InitWithChannel(channel objectivec.IObject) DTConditionInducerService {
	rv := objc.SendIfResponds[DTConditionInducerService](d.ID, objc.Sel("initWithChannel:"), channel)
	return rv
}

func (_DTConditionInducerServiceClass DTConditionInducerServiceClass) RegisterCapabilities(capabilities objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DTConditionInducerServiceClass.class), objc.Sel("registerCapabilities:"), capabilities)
}

func (d DTConditionInducerService) ConnectionToService() foundation.NSXPCConnection {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("connectionToService"))
	return foundation.NSXPCConnectionFromID(objc.ID(rv))
}
func (d DTConditionInducerService) SetConnectionToService(value foundation.NSXPCConnection) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setConnectionToService:"), value)
}
func (d DTConditionInducerService) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTConditionInducerService) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTConditionInducerService) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTConditionInducerService) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}

// _requestAvailableConditionInducers is a synchronous wrapper around [DTConditionInducerService._requestAvailableConditionInducersWithCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTConditionInducerService) _requestAvailableConditionInducers(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d._requestAvailableConditionInducersWithCompletion(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// _requestDisableActiveConditionInducer is a synchronous wrapper around [DTConditionInducerService._requestDisableActiveConditionInducerWithCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTConditionInducerService) _requestDisableActiveConditionInducer(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d._requestDisableActiveConditionInducerWithCompletion(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// _requestDisableConditionInducerWithIdentifierCompletionSync is a synchronous wrapper around [DTConditionInducerService._requestDisableConditionInducerWithIdentifierCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTConditionInducerService) _requestDisableConditionInducerWithIdentifierCompletionSync(ctx context.Context, identifier objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	d._requestDisableConditionInducerWithIdentifierCompletion(identifier, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// _requestEnableConditionInducerWithIdentifierProfileIdentifierCompletionSync is a synchronous wrapper around [DTConditionInducerService._requestEnableConditionInducerWithIdentifierProfileIdentifierCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTConditionInducerService) _requestEnableConditionInducerWithIdentifierProfileIdentifierCompletionSync(ctx context.Context, identifier objectivec.IObject, identifier2 objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	d._requestEnableConditionInducerWithIdentifierProfileIdentifierCompletion(identifier, identifier2, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
