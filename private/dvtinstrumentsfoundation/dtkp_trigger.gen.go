// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTKPTrigger] class.
var (
	_DTKPTriggerClass     DTKPTriggerClass
	_DTKPTriggerClassOnce sync.Once
)

func getDTKPTriggerClass() DTKPTriggerClass {
	_DTKPTriggerClassOnce.Do(func() {
		_DTKPTriggerClass = DTKPTriggerClass{class: objc.GetClass("DTKPTrigger")}
	})
	return _DTKPTriggerClass
}

// GetDTKPTriggerClass returns the class object for DTKPTrigger.
func GetDTKPTriggerClass() DTKPTriggerClass {
	return getDTKPTriggerClass()
}

type DTKPTriggerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTKPTriggerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTKPTriggerClass) Alloc() DTKPTrigger {
	rv := objc.SendIfResponds[DTKPTrigger](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTKPTrigger._actionAlloc]
//   - [DTKPTrigger._actionDealloc]
//   - [DTKPTrigger._setFilterByPidForAction]
//   - [DTKPTrigger._setSamplersForAction]
//   - [DTKPTrigger.ActionID]
//   - [DTKPTrigger.SetActionID]
//   - [DTKPTrigger.AddPMCEventNamedError]
//   - [DTKPTrigger.CollectKernelStacks]
//   - [DTKPTrigger.SetCollectKernelStacks]
//   - [DTKPTrigger.CollectUserStacks]
//   - [DTKPTrigger.SetCollectUserStacks]
//   - [DTKPTrigger.CounterAllocator]
//   - [DTKPTrigger.CounterAllocatorProvider]
//   - [DTKPTrigger.Lock]
//   - [DTKPTrigger.PmcEventCount]
//   - [DTKPTrigger.QueryCounterAllocator]
//   - [DTKPTrigger.RecountConfiguration]
//   - [DTKPTrigger.RequestsPMCSampling]
//   - [DTKPTrigger.Samplers]
//   - [DTKPTrigger.SetSamplers]
//   - [DTKPTrigger.Start]
//   - [DTKPTrigger.Stop]
//   - [DTKPTrigger.TargetPid]
//   - [DTKPTrigger.SetTargetPid]
//   - [DTKPTrigger.TriggerID]
//   - [DTKPTrigger.TriggerKind]
//   - [DTKPTrigger.TriggerKindRepr]
//   - [DTKPTrigger.InitWithCounterAllocatorProviderRecountConfiguration]
type DTKPTrigger struct {
	objectivec.Object
}

// DTKPTriggerFromID constructs a [DTKPTrigger] from an objc.ID.
func DTKPTriggerFromID(id objc.ID) DTKPTrigger {
	return DTKPTrigger{objectivec.Object{ID: id}}
}

// Ensure DTKPTrigger implements IDTKPTrigger.
var _ IDTKPTrigger = DTKPTrigger{}

// An interface definition for the [DTKPTrigger] class.
//
// # Methods
//
//   - [IDTKPTrigger._actionAlloc]
//   - [IDTKPTrigger._actionDealloc]
//   - [IDTKPTrigger._setFilterByPidForAction]
//   - [IDTKPTrigger._setSamplersForAction]
//   - [IDTKPTrigger.ActionID]
//   - [IDTKPTrigger.SetActionID]
//   - [IDTKPTrigger.AddPMCEventNamedError]
//   - [IDTKPTrigger.CollectKernelStacks]
//   - [IDTKPTrigger.SetCollectKernelStacks]
//   - [IDTKPTrigger.CollectUserStacks]
//   - [IDTKPTrigger.SetCollectUserStacks]
//   - [IDTKPTrigger.CounterAllocator]
//   - [IDTKPTrigger.CounterAllocatorProvider]
//   - [IDTKPTrigger.Lock]
//   - [IDTKPTrigger.PmcEventCount]
//   - [IDTKPTrigger.QueryCounterAllocator]
//   - [IDTKPTrigger.RecountConfiguration]
//   - [IDTKPTrigger.RequestsPMCSampling]
//   - [IDTKPTrigger.Samplers]
//   - [IDTKPTrigger.SetSamplers]
//   - [IDTKPTrigger.Start]
//   - [IDTKPTrigger.Stop]
//   - [IDTKPTrigger.TargetPid]
//   - [IDTKPTrigger.SetTargetPid]
//   - [IDTKPTrigger.TriggerID]
//   - [IDTKPTrigger.TriggerKind]
//   - [IDTKPTrigger.TriggerKindRepr]
//   - [IDTKPTrigger.InitWithCounterAllocatorProviderRecountConfiguration]
type IDTKPTrigger interface {
	objectivec.IObject

	// Topic: Methods

	_actionAlloc() uint32
	_actionDealloc(dealloc uint32)
	_setFilterByPidForAction(pid int32, action uint32) int32
	_setSamplersForAction(samplers uint32, action uint32) int32
	ActionID() uint32
	SetActionID(value uint32)
	AddPMCEventNamedError(named objectivec.IObject) (int32, error)
	CollectKernelStacks() bool
	SetCollectKernelStacks(value bool)
	CollectUserStacks() bool
	SetCollectUserStacks(value bool)
	CounterAllocator() IDTKPCPUCounterAllocator
	CounterAllocatorProvider() unsafe.Pointer
	Lock() objectivec.Object
	PmcEventCount() uint64
	QueryCounterAllocator() IDTKPCPUCounterAllocator
	RecountConfiguration() IXRRecountConfiguration
	RequestsPMCSampling() bool
	Samplers() uint32
	SetSamplers(value uint32)
	Start(start *objc.ID) int32
	Stop(stop *objc.ID) int32
	TargetPid() int32
	SetTargetPid(value int32)
	TriggerID() uint32
	TriggerKind() uint64
	TriggerKindRepr() objectivec.IObject
	InitWithCounterAllocatorProviderRecountConfiguration(provider objectivec.IObject, configuration objectivec.IObject) DTKPTrigger
}

// Init initializes the instance.
func (d DTKPTrigger) Init() DTKPTrigger {
	rv := objc.SendIfResponds[DTKPTrigger](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTKPTrigger) Autorelease() DTKPTrigger {
	rv := objc.SendIfResponds[DTKPTrigger](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTKPTrigger creates a new DTKPTrigger instance.
func NewDTKPTrigger() DTKPTrigger {
	class := getDTKPTriggerClass()
	rv := objc.SendIfResponds[DTKPTrigger](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTKPTriggerWithCounterAllocatorProviderRecountConfiguration(provider objectivec.IObject, configuration objectivec.IObject) DTKPTrigger {
	instance := getDTKPTriggerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCounterAllocatorProvider:recountConfiguration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTKPTrigger{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCounterAllocatorProvider:recountConfiguration:"), provider, configuration)
	return DTKPTriggerFromID(rv)
}

func (d DTKPTrigger) _actionAlloc() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("_actionAlloc"))
	return rv
}

// ActionAlloc is an exported wrapper for the private method _actionAlloc.
func (d DTKPTrigger) ActionAlloc() (uint32, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_actionAlloc")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_actionAlloc"}
		return 0, err
	}
	return d._actionAlloc(), nil
}

// CanActionAlloc reports whether the receiver responds to the private selector _actionAlloc.
func (d DTKPTrigger) CanActionAlloc() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_actionAlloc"))
}
func (d DTKPTrigger) _actionDealloc(dealloc uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_actionDealloc:"), dealloc)
}

// ActionDealloc is an exported wrapper for the private method _actionDealloc.
func (d DTKPTrigger) ActionDealloc(dealloc uint32) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_actionDealloc:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_actionDealloc:"}
		return err
	}
	d._actionDealloc(dealloc)
	return nil
}

// CanActionDealloc reports whether the receiver responds to the private selector _actionDealloc:.
func (d DTKPTrigger) CanActionDealloc() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_actionDealloc:"))
}
func (d DTKPTrigger) _setFilterByPidForAction(pid int32, action uint32) int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("_setFilterByPid:forAction:"), pid, action)
	return rv
}

// SetFilterByPidForAction is an exported wrapper for the private method _setFilterByPidForAction.
func (d DTKPTrigger) SetFilterByPidForAction(pid int32, action uint32) (int32, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_setFilterByPid:forAction:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setFilterByPid:forAction:"}
		return 0, err
	}
	return d._setFilterByPidForAction(pid, action), nil
}

// CanSetFilterByPidForAction reports whether the receiver responds to the private selector _setFilterByPid:forAction:.
func (d DTKPTrigger) CanSetFilterByPidForAction() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_setFilterByPid:forAction:"))
}
func (d DTKPTrigger) _setSamplersForAction(samplers uint32, action uint32) int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("_setSamplers:forAction:"), samplers, action)
	return rv
}

// SetSamplersForAction is an exported wrapper for the private method _setSamplersForAction.
func (d DTKPTrigger) SetSamplersForAction(samplers uint32, action uint32) (int32, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_setSamplers:forAction:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setSamplers:forAction:"}
		return 0, err
	}
	return d._setSamplersForAction(samplers, action), nil
}

// CanSetSamplersForAction reports whether the receiver responds to the private selector _setSamplers:forAction:.
func (d DTKPTrigger) CanSetSamplersForAction() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_setSamplers:forAction:"))
}
func (d DTKPTrigger) AddPMCEventNamedError(named objectivec.IObject) (int32, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("addPMCEventNamed:error:"), named, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}
func (d DTKPTrigger) Start(start *objc.ID) int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("start:"), unsafe.Pointer(start))
	return rv
}
func (d DTKPTrigger) Stop(stop *objc.ID) int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("stop:"), unsafe.Pointer(stop))
	return rv
}
func (d DTKPTrigger) InitWithCounterAllocatorProviderRecountConfiguration(provider objectivec.IObject, configuration objectivec.IObject) DTKPTrigger {
	rv := objc.SendIfResponds[DTKPTrigger](d.ID, objc.Sel("initWithCounterAllocatorProvider:recountConfiguration:"), provider, configuration)
	return rv
}

func (_DTKPTriggerClass DTKPTriggerClass) ReinitializeKperf(kperf *objc.ID) int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_DTKPTriggerClass.class), objc.Sel("reinitializeKperf:"), unsafe.Pointer(kperf))
	return rv
}

func (d DTKPTrigger) ActionID() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("actionID"))
	return rv
}
func (d DTKPTrigger) SetActionID(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setActionID:"), value)
}
func (d DTKPTrigger) CollectKernelStacks() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("collectKernelStacks"))
	return rv
}
func (d DTKPTrigger) SetCollectKernelStacks(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCollectKernelStacks:"), value)
}
func (d DTKPTrigger) CollectUserStacks() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("collectUserStacks"))
	return rv
}
func (d DTKPTrigger) SetCollectUserStacks(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCollectUserStacks:"), value)
}
func (d DTKPTrigger) CounterAllocator() IDTKPCPUCounterAllocator {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("counterAllocator"))
	return DTKPCPUCounterAllocatorFromID(objc.ID(rv))
}
func (d DTKPTrigger) CounterAllocatorProvider() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("counterAllocatorProvider"))
	return rv
}
func (d DTKPTrigger) Lock() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("lock"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (d DTKPTrigger) PmcEventCount() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("pmcEventCount"))
	return rv
}
func (d DTKPTrigger) QueryCounterAllocator() IDTKPCPUCounterAllocator {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("queryCounterAllocator"))
	return DTKPCPUCounterAllocatorFromID(objc.ID(rv))
}
func (d DTKPTrigger) RecountConfiguration() IXRRecountConfiguration {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("recountConfiguration"))
	return XRRecountConfigurationFromID(objc.ID(rv))
}
func (d DTKPTrigger) RequestsPMCSampling() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("requestsPMCSampling"))
	return rv
}
func (d DTKPTrigger) Samplers() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("samplers"))
	return rv
}
func (d DTKPTrigger) SetSamplers(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSamplers:"), value)
}
func (d DTKPTrigger) TargetPid() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("targetPid"))
	return rv
}
func (d DTKPTrigger) SetTargetPid(value int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTargetPid:"), value)
}
func (d DTKPTrigger) TriggerID() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("triggerID"))
	return rv
}
func (d DTKPTrigger) TriggerKind() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("triggerKind"))
	return rv
}
func (d DTKPTrigger) TriggerKindRepr() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("triggerKindRepr"))
	return objectivec.Object{ID: rv}
}
