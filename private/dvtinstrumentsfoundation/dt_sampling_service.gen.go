// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTSamplingService] class.
var (
	_DTSamplingServiceClass     DTSamplingServiceClass
	_DTSamplingServiceClassOnce sync.Once
)

func getDTSamplingServiceClass() DTSamplingServiceClass {
	_DTSamplingServiceClassOnce.Do(func() {
		_DTSamplingServiceClass = DTSamplingServiceClass{class: objc.GetClass("DTSamplingService")}
	})
	return _DTSamplingServiceClass
}

// GetDTSamplingServiceClass returns the class object for DTSamplingService.
func GetDTSamplingServiceClass() DTSamplingServiceClass {
	return getDTSamplingServiceClass()
}

type DTSamplingServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTSamplingServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTSamplingServiceClass) Alloc() DTSamplingService {
	rv := objc.SendIfResponds[DTSamplingService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTSamplingService._allocateBuffer]
//   - [DTSamplingService._outputData]
//   - [DTSamplingService._resetBuffer]
//   - [DTSamplingService.AddSampleWithTimeInfoUseZeroDelta]
//   - [DTSamplingService.CollectData]
//   - [DTSamplingService.SetOutputRate]
//   - [DTSamplingService.SetSamplingRate]
//   - [DTSamplingService.SetTargetPid]
//   - [DTSamplingService.StartSampling]
//   - [DTSamplingService.StopSampling]
//   - [DTSamplingService.InitWithChannel]
//   - [DTSamplingService.DebugDescription]
//   - [DTSamplingService.Description]
//   - [DTSamplingService.Hash]
//   - [DTSamplingService.Superclass]
type DTSamplingService struct {
	objectivec.Object
}

// DTSamplingServiceFromID constructs a [DTSamplingService] from an objc.ID.
func DTSamplingServiceFromID(id objc.ID) DTSamplingService {
	return DTSamplingService{objectivec.Object{ID: id}}
}

// NOTE: DTSamplingService embeds objectivec.Object because the parent type is
// unavailable, but IDTSamplingService embeds IDTXService, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [DTSamplingService] class.
//
// # Methods
//
//   - [IDTSamplingService._allocateBuffer]
//   - [IDTSamplingService._outputData]
//   - [IDTSamplingService._resetBuffer]
//   - [IDTSamplingService.AddSampleWithTimeInfoUseZeroDelta]
//   - [IDTSamplingService.CollectData]
//   - [IDTSamplingService.SetOutputRate]
//   - [IDTSamplingService.SetSamplingRate]
//   - [IDTSamplingService.SetTargetPid]
//   - [IDTSamplingService.StartSampling]
//   - [IDTSamplingService.StopSampling]
//   - [IDTSamplingService.InitWithChannel]
//   - [IDTSamplingService.DebugDescription]
//   - [IDTSamplingService.Description]
//   - [IDTSamplingService.Hash]
//   - [IDTSamplingService.Superclass]
type IDTSamplingService interface {
	IDTXService

	// Topic: Methods

	_allocateBuffer()
	_outputData()
	_resetBuffer()
	AddSampleWithTimeInfoUseZeroDelta(info corefoundation.CFDictionaryRef, delta bool)
	CollectData()
	SetOutputRate(rate objectivec.IObject)
	SetSamplingRate(rate objectivec.IObject)
	SetTargetPid(pid objectivec.IObject)
	StartSampling()
	StopSampling()
	InitWithChannel(channel objectivec.IObject) DTSamplingService
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTSamplingService) Init() DTSamplingService {
	rv := objc.SendIfResponds[DTSamplingService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTSamplingService) Autorelease() DTSamplingService {
	rv := objc.SendIfResponds[DTSamplingService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTSamplingService creates a new DTSamplingService instance.
func NewDTSamplingService() DTSamplingService {
	class := getDTSamplingServiceClass()
	rv := objc.SendIfResponds[DTSamplingService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTSamplingServiceWithChannel(channel objectivec.IObject) DTSamplingService {
	instance := getDTSamplingServiceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithChannel:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTSamplingService{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithChannel:"), channel)
	return DTSamplingServiceFromID(rv)
}

func (d DTSamplingService) _allocateBuffer() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_allocateBuffer"))
}

// AllocateBuffer is an exported wrapper for the private method _allocateBuffer.
func (d DTSamplingService) AllocateBuffer() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_allocateBuffer")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_allocateBuffer"}
		return err
	}
	d._allocateBuffer()
	return nil
}

// CanAllocateBuffer reports whether the receiver responds to the private selector _allocateBuffer.
func (d DTSamplingService) CanAllocateBuffer() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_allocateBuffer"))
}
func (d DTSamplingService) _outputData() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_outputData"))
}

// OutputData is an exported wrapper for the private method _outputData.
func (d DTSamplingService) OutputData() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_outputData")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_outputData"}
		return err
	}
	d._outputData()
	return nil
}

// CanOutputData reports whether the receiver responds to the private selector _outputData.
func (d DTSamplingService) CanOutputData() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_outputData"))
}
func (d DTSamplingService) _resetBuffer() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_resetBuffer"))
}

// ResetBuffer is an exported wrapper for the private method _resetBuffer.
func (d DTSamplingService) ResetBuffer() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_resetBuffer")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_resetBuffer"}
		return err
	}
	d._resetBuffer()
	return nil
}

// CanResetBuffer reports whether the receiver responds to the private selector _resetBuffer.
func (d DTSamplingService) CanResetBuffer() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_resetBuffer"))
}
func (d DTSamplingService) AddSampleWithTimeInfoUseZeroDelta(info corefoundation.CFDictionaryRef, delta bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addSampleWithTimeInfo:useZeroDelta:"), info, delta)
}
func (d DTSamplingService) CollectData() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("collectData"))
}
func (d DTSamplingService) SetOutputRate(rate objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setOutputRate:"), rate)
}
func (d DTSamplingService) SetSamplingRate(rate objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSamplingRate:"), rate)
}
func (d DTSamplingService) SetTargetPid(pid objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTargetPid:"), pid)
}
func (d DTSamplingService) StartSampling() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("startSampling"))
}
func (d DTSamplingService) StopSampling() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("stopSampling"))
}
func (d DTSamplingService) InitWithChannel(channel objectivec.IObject) DTSamplingService {
	rv := objc.SendIfResponds[DTSamplingService](d.ID, objc.Sel("initWithChannel:"), channel)
	return rv
}

func (_DTSamplingServiceClass DTSamplingServiceClass) RegisterCapabilities(capabilities objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DTSamplingServiceClass.class), objc.Sel("registerCapabilities:"), capabilities)
}

func (d DTSamplingService) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTSamplingService) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTSamplingService) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTSamplingService) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
