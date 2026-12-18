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

// The class instance for the [DTTapService] class.
var (
	_DTTapServiceClass     DTTapServiceClass
	_DTTapServiceClassOnce sync.Once
)

func getDTTapServiceClass() DTTapServiceClass {
	_DTTapServiceClassOnce.Do(func() {
		_DTTapServiceClass = DTTapServiceClass{class: objc.GetClass("DTTapService")}
	})
	return _DTTapServiceClass
}

// GetDTTapServiceClass returns the class object for DTTapService.
func GetDTTapServiceClass() DTTapServiceClass {
	return getDTTapServiceClass()
}

type DTTapServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTTapServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTTapServiceClass) Alloc() DTTapService {
	rv := objc.SendIfResponds[DTTapService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTTapService.FetchDataNow]
//   - [DTTapService.HandleBulkData]
//   - [DTTapService.HandleBulkDataSizeDestructor]
//   - [DTTapService.MessageReceived]
//   - [DTTapService.Pause]
//   - [DTTapService.SendFrameMessage]
//   - [DTTapService.SendHeartbeatTime]
//   - [DTTapService.SetConfig]
//   - [DTTapService.Start]
//   - [DTTapService.Stop]
//   - [DTTapService.Unpause]
//   - [DTTapService.InitWithChannel]
//   - [DTTapService.DebugDescription]
//   - [DTTapService.Description]
//   - [DTTapService.Hash]
//   - [DTTapService.Superclass]
type DTTapService struct {
	objectivec.Object
}

// DTTapServiceFromID constructs a [DTTapService] from an objc.ID.
func DTTapServiceFromID(id objc.ID) DTTapService {
	return DTTapService{objectivec.Object{ID: id}}
}

// NOTE: DTTapService embeds objectivec.Object because the parent type is
// unavailable, but IDTTapService embeds IDTXService, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [DTTapService] class.
//
// # Methods
//
//   - [IDTTapService.FetchDataNow]
//   - [IDTTapService.HandleBulkData]
//   - [IDTTapService.HandleBulkDataSizeDestructor]
//   - [IDTTapService.MessageReceived]
//   - [IDTTapService.Pause]
//   - [IDTTapService.SendFrameMessage]
//   - [IDTTapService.SendHeartbeatTime]
//   - [IDTTapService.SetConfig]
//   - [IDTTapService.Start]
//   - [IDTTapService.Stop]
//   - [IDTTapService.Unpause]
//   - [IDTTapService.InitWithChannel]
//   - [IDTTapService.DebugDescription]
//   - [IDTTapService.Description]
//   - [IDTTapService.Hash]
//   - [IDTTapService.Superclass]
type IDTTapService interface {
	IDTXService

	// Topic: Methods

	FetchDataNow()
	HandleBulkData(data objectivec.IObject)
	HandleBulkDataSizeDestructor(data unsafe.Pointer, size uint64, destructor VoidHandler)
	MessageReceived(received objectivec.IObject)
	Pause()
	SendFrameMessage(message objectivec.IObject)
	SendHeartbeatTime(time uint64)
	SetConfig(config objectivec.IObject)
	Start()
	Stop()
	Unpause()
	InitWithChannel(channel objectivec.IObject) DTTapService
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTTapService) Init() DTTapService {
	rv := objc.SendIfResponds[DTTapService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTTapService) Autorelease() DTTapService {
	rv := objc.SendIfResponds[DTTapService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTTapService creates a new DTTapService instance.
func NewDTTapService() DTTapService {
	class := getDTTapServiceClass()
	rv := objc.SendIfResponds[DTTapService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTTapServiceWithChannel(channel objectivec.IObject) DTTapService {
	instance := getDTTapServiceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithChannel:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTTapService{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithChannel:"), channel)
	return DTTapServiceFromID(rv)
}

func (d DTTapService) FetchDataNow() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("fetchDataNow"))
}
func (d DTTapService) HandleBulkData(data objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("handleBulkData:"), data)
}
func (d DTTapService) HandleBulkDataSizeDestructor(data unsafe.Pointer, size uint64, destructor VoidHandler) {
	_block2, _ := NewVoidBlock(destructor)
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("handleBulkData:size:destructor:"), data, size, _block2)
}
func (d DTTapService) MessageReceived(received objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("messageReceived:"), received)
}
func (d DTTapService) Pause() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("pause"))
}
func (d DTTapService) SendFrameMessage(message objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("sendFrameMessage:"), message)
}
func (d DTTapService) SendHeartbeatTime(time uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("sendHeartbeatTime:"), time)
}
func (d DTTapService) SetConfig(config objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setConfig:"), config)
}
func (d DTTapService) Start() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("start"))
}
func (d DTTapService) Stop() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("stop"))
}
func (d DTTapService) Unpause() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("unpause"))
}
func (d DTTapService) InitWithChannel(channel objectivec.IObject) DTTapService {
	rv := objc.SendIfResponds[DTTapService](d.ID, objc.Sel("initWithChannel:"), channel)
	return rv
}

func (_DTTapServiceClass DTTapServiceClass) RegisterCapabilitiesForDelegateClassForConnection(capabilities objectivec.IObject, class objc.Class, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DTTapServiceClass.class), objc.Sel("registerCapabilities:forDelegateClass:forConnection:"), capabilities, class, connection)
}

func (d DTTapService) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTTapService) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTTapService) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTTapService) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}

// HandleBulkDataSizeDestructorSync is a synchronous wrapper around [DTTapService.HandleBulkDataSizeDestructor].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTTapService) HandleBulkDataSizeDestructorSync(ctx context.Context, data unsafe.Pointer, size uint64) error {
	done := make(chan struct{}, 1)
	d.HandleBulkDataSizeDestructor(data, size, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
