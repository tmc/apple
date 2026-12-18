// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTLeaksService] class.
var (
	_DTLeaksServiceClass     DTLeaksServiceClass
	_DTLeaksServiceClassOnce sync.Once
)

func getDTLeaksServiceClass() DTLeaksServiceClass {
	_DTLeaksServiceClassOnce.Do(func() {
		_DTLeaksServiceClass = DTLeaksServiceClass{class: objc.GetClass("DTLeaksService")}
	})
	return _DTLeaksServiceClass
}

// GetDTLeaksServiceClass returns the class object for DTLeaksService.
func GetDTLeaksServiceClass() DTLeaksServiceClass {
	return getDTLeaksServiceClass()
}

type DTLeaksServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTLeaksServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTLeaksServiceClass) Alloc() DTLeaksService {
	rv := objc.SendIfResponds[DTLeaksService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTLeaksService._internalRequestForPidMessageCompletion]
//   - [DTLeaksService._lookupGraphByTokenResponse]
//   - [DTLeaksService._preserveDictForPid]
//   - [DTLeaksService.CancelAllRequests]
//   - [DTLeaksService.MessageReceived]
//   - [DTLeaksService.RequestGraphOptions]
//   - [DTLeaksService.RequestMallocStackLogForAddressSizeIsLiteZone]
//   - [DTLeaksService.RequestVMregionStackLogForAddressSize]
//   - [DTLeaksService.SetMallocStackLoggingModeForPid]
//   - [DTLeaksService.InitWithChannel]
//   - [DTLeaksService.DebugDescription]
//   - [DTLeaksService.Description]
//   - [DTLeaksService.Hash]
//   - [DTLeaksService.Superclass]
type DTLeaksService struct {
	objectivec.Object
}

// DTLeaksServiceFromID constructs a [DTLeaksService] from an objc.ID.
func DTLeaksServiceFromID(id objc.ID) DTLeaksService {
	return DTLeaksService{objectivec.Object{ID: id}}
}

// NOTE: DTLeaksService embeds objectivec.Object because the parent type is
// unavailable, but IDTLeaksService embeds IDTXService, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [DTLeaksService] class.
//
// # Methods
//
//   - [IDTLeaksService._internalRequestForPidMessageCompletion]
//   - [IDTLeaksService._lookupGraphByTokenResponse]
//   - [IDTLeaksService._preserveDictForPid]
//   - [IDTLeaksService.CancelAllRequests]
//   - [IDTLeaksService.MessageReceived]
//   - [IDTLeaksService.RequestGraphOptions]
//   - [IDTLeaksService.RequestMallocStackLogForAddressSizeIsLiteZone]
//   - [IDTLeaksService.RequestVMregionStackLogForAddressSize]
//   - [IDTLeaksService.SetMallocStackLoggingModeForPid]
//   - [IDTLeaksService.InitWithChannel]
//   - [IDTLeaksService.DebugDescription]
//   - [IDTLeaksService.Description]
//   - [IDTLeaksService.Hash]
//   - [IDTLeaksService.Superclass]
type IDTLeaksService interface {
	IDTXService

	// Topic: Methods

	_internalRequestForPidMessageCompletion(pid int32, message objectivec.IObject, completion VoidHandler)
	_lookupGraphByTokenResponse(token uint64, response objectivec.IObject)
	_preserveDictForPid(dict objectivec.IObject, pid int32) objectivec.IObject
	CancelAllRequests()
	MessageReceived(received objectivec.IObject)
	RequestGraphOptions(graph uint64, options objectivec.IObject) objectivec.IObject
	RequestMallocStackLogForAddressSizeIsLiteZone(log int32, address *uint64, size uint64, zone uint32) objectivec.IObject
	RequestVMregionStackLogForAddressSize(log int32, address *uint64, size uint64) objectivec.IObject
	SetMallocStackLoggingModeForPid(mode int32, pid int32) int32
	InitWithChannel(channel objectivec.IObject) DTLeaksService
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTLeaksService) Init() DTLeaksService {
	rv := objc.SendIfResponds[DTLeaksService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTLeaksService) Autorelease() DTLeaksService {
	rv := objc.SendIfResponds[DTLeaksService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTLeaksService creates a new DTLeaksService instance.
func NewDTLeaksService() DTLeaksService {
	class := getDTLeaksServiceClass()
	rv := objc.SendIfResponds[DTLeaksService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTLeaksServiceWithChannel(channel objectivec.IObject) DTLeaksService {
	instance := getDTLeaksServiceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithChannel:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTLeaksService{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithChannel:"), channel)
	return DTLeaksServiceFromID(rv)
}

func (d DTLeaksService) _internalRequestForPidMessageCompletion(pid int32, message objectivec.IObject, completion VoidHandler) {
	_block2, _ := NewVoidBlock(completion)
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_internalRequestForPid:message:completion:"), pid, message, _block2)
}

// InternalRequestForPidMessageCompletion is an exported wrapper for the private method _internalRequestForPidMessageCompletion.
func (d DTLeaksService) InternalRequestForPidMessageCompletion(pid int32, message objectivec.IObject, completion VoidHandler) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_internalRequestForPid:message:completion:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_internalRequestForPid:message:completion:"}
		return err
	}
	d._internalRequestForPidMessageCompletion(pid, message, completion)
	return nil
}

// CanInternalRequestForPidMessageCompletion reports whether the receiver responds to the private selector _internalRequestForPid:message:completion:.
func (d DTLeaksService) CanInternalRequestForPidMessageCompletion() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_internalRequestForPid:message:completion:"))
}
func (d DTLeaksService) _lookupGraphByTokenResponse(token uint64, response objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_lookupGraphByToken:response:"), token, response)
}

// LookupGraphByTokenResponse is an exported wrapper for the private method _lookupGraphByTokenResponse.
func (d DTLeaksService) LookupGraphByTokenResponse(token uint64, response objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_lookupGraphByToken:response:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_lookupGraphByToken:response:"}
		return err
	}
	d._lookupGraphByTokenResponse(token, response)
	return nil
}

// CanLookupGraphByTokenResponse reports whether the receiver responds to the private selector _lookupGraphByToken:response:.
func (d DTLeaksService) CanLookupGraphByTokenResponse() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_lookupGraphByToken:response:"))
}
func (d DTLeaksService) _preserveDictForPid(dict objectivec.IObject, pid int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_preserveDict:forPid:"), dict, pid)
	return objectivec.Object{ID: rv}
}

// PreserveDictForPid is an exported wrapper for the private method _preserveDictForPid.
func (d DTLeaksService) PreserveDictForPid(dict objectivec.IObject, pid int32) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_preserveDict:forPid:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_preserveDict:forPid:"}
		return nil, err
	}
	return d._preserveDictForPid(dict, pid), nil
}

// CanPreserveDictForPid reports whether the receiver responds to the private selector _preserveDict:forPid:.
func (d DTLeaksService) CanPreserveDictForPid() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_preserveDict:forPid:"))
}
func (d DTLeaksService) CancelAllRequests() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("cancelAllRequests"))
}
func (d DTLeaksService) MessageReceived(received objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("messageReceived:"), received)
}
func (d DTLeaksService) RequestGraphOptions(graph uint64, options objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("requestGraph:options:"), graph, options)
	return objectivec.Object{ID: rv}
}
func (d DTLeaksService) RequestMallocStackLogForAddressSizeIsLiteZone(log int32, address *uint64, size uint64, zone uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("requestMallocStackLog:forAddress:size:isLiteZone:"), log, unsafe.Pointer(address), size, zone)
	return objectivec.Object{ID: rv}
}
func (d DTLeaksService) RequestVMregionStackLogForAddressSize(log int32, address *uint64, size uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("requestVMregionStackLog:forAddress:size:"), log, unsafe.Pointer(address), size)
	return objectivec.Object{ID: rv}
}
func (d DTLeaksService) SetMallocStackLoggingModeForPid(mode int32, pid int32) int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("setMallocStackLoggingMode:forPid:"), mode, pid)
	return rv
}
func (d DTLeaksService) InitWithChannel(channel objectivec.IObject) DTLeaksService {
	rv := objc.SendIfResponds[DTLeaksService](d.ID, objc.Sel("initWithChannel:"), channel)
	return rv
}

func (_DTLeaksServiceClass DTLeaksServiceClass) RegisterCapabilities(capabilities objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DTLeaksServiceClass.class), objc.Sel("registerCapabilities:"), capabilities)
}

func (d DTLeaksService) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTLeaksService) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTLeaksService) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTLeaksService) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}

// _internalRequestForPidMessageCompletionSync is a synchronous wrapper around [DTLeaksService._internalRequestForPidMessageCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTLeaksService) _internalRequestForPidMessageCompletionSync(ctx context.Context, pid int32, message objectivec.IObject) error {
	done := make(chan struct{}, 1)
	d._internalRequestForPidMessageCompletion(pid, message, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
