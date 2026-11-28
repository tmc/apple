// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTSysmonTapMemoHandlerDelegate] class.
var (
	_DTSysmonTapMemoHandlerDelegateClass     DTSysmonTapMemoHandlerDelegateClass
	_DTSysmonTapMemoHandlerDelegateClassOnce sync.Once
)

func getDTSysmonTapMemoHandlerDelegateClass() DTSysmonTapMemoHandlerDelegateClass {
	_DTSysmonTapMemoHandlerDelegateClassOnce.Do(func() {
		_DTSysmonTapMemoHandlerDelegateClass = DTSysmonTapMemoHandlerDelegateClass{class: objc.GetClass("DTSysmonTapMemoHandlerDelegate")}
	})
	return _DTSysmonTapMemoHandlerDelegateClass
}

// GetDTSysmonTapMemoHandlerDelegateClass returns the class object for DTSysmonTapMemoHandlerDelegate.
func GetDTSysmonTapMemoHandlerDelegateClass() DTSysmonTapMemoHandlerDelegateClass {
	return getDTSysmonTapMemoHandlerDelegateClass()
}

type DTSysmonTapMemoHandlerDelegateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTSysmonTapMemoHandlerDelegateClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTSysmonTapMemoHandlerDelegateClass) Alloc() DTSysmonTapMemoHandlerDelegate {
	rv := objc.SendIfResponds[DTSysmonTapMemoHandlerDelegate](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTSysmonTapMemoHandlerDelegate.PeekAtMemo]
//   - [DTSysmonTapMemoHandlerDelegate.SendDataMemoToBulkReceiver]
//   - [DTSysmonTapMemoHandlerDelegate.SendDataMemoToClientUsingConfig]
//   - [DTSysmonTapMemoHandlerDelegate.SendHeartbeatMemoToClientUsingConfig]
//   - [DTSysmonTapMemoHandlerDelegate.DebugDescription]
//   - [DTSysmonTapMemoHandlerDelegate.Description]
//   - [DTSysmonTapMemoHandlerDelegate.Hash]
//   - [DTSysmonTapMemoHandlerDelegate.Superclass]
type DTSysmonTapMemoHandlerDelegate struct {
	objectivec.Object
}

// DTSysmonTapMemoHandlerDelegateFromID constructs a [DTSysmonTapMemoHandlerDelegate] from an objc.ID.
func DTSysmonTapMemoHandlerDelegateFromID(id objc.ID) DTSysmonTapMemoHandlerDelegate {
	return DTSysmonTapMemoHandlerDelegate{objectivec.Object{ID: id}}
}

// Ensure DTSysmonTapMemoHandlerDelegate implements IDTSysmonTapMemoHandlerDelegate.
var _ IDTSysmonTapMemoHandlerDelegate = DTSysmonTapMemoHandlerDelegate{}

// An interface definition for the [DTSysmonTapMemoHandlerDelegate] class.
//
// # Methods
//
//   - [IDTSysmonTapMemoHandlerDelegate.PeekAtMemo]
//   - [IDTSysmonTapMemoHandlerDelegate.SendDataMemoToBulkReceiver]
//   - [IDTSysmonTapMemoHandlerDelegate.SendDataMemoToClientUsingConfig]
//   - [IDTSysmonTapMemoHandlerDelegate.SendHeartbeatMemoToClientUsingConfig]
//   - [IDTSysmonTapMemoHandlerDelegate.DebugDescription]
//   - [IDTSysmonTapMemoHandlerDelegate.Description]
//   - [IDTSysmonTapMemoHandlerDelegate.Hash]
//   - [IDTSysmonTapMemoHandlerDelegate.Superclass]
type IDTSysmonTapMemoHandlerDelegate interface {
	objectivec.IObject

	// Topic: Methods

	PeekAtMemo(memo objectivec.IObject) objectivec.IObject
	SendDataMemoToBulkReceiver(memo objectivec.IObject, receiver objectivec.IObject)
	SendDataMemoToClientUsingConfig(memo objectivec.IObject, config objectivec.IObject)
	SendHeartbeatMemoToClientUsingConfig(memo objectivec.IObject, config objectivec.IObject)
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTSysmonTapMemoHandlerDelegate) Init() DTSysmonTapMemoHandlerDelegate {
	rv := objc.SendIfResponds[DTSysmonTapMemoHandlerDelegate](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTSysmonTapMemoHandlerDelegate) Autorelease() DTSysmonTapMemoHandlerDelegate {
	rv := objc.SendIfResponds[DTSysmonTapMemoHandlerDelegate](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTSysmonTapMemoHandlerDelegate creates a new DTSysmonTapMemoHandlerDelegate instance.
func NewDTSysmonTapMemoHandlerDelegate() DTSysmonTapMemoHandlerDelegate {
	class := getDTSysmonTapMemoHandlerDelegateClass()
	rv := objc.SendIfResponds[DTSysmonTapMemoHandlerDelegate](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTSysmonTapMemoHandlerDelegate) PeekAtMemo(memo objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("peekAtMemo:"), memo)
	return objectivec.Object{ID: rv}
}
func (d DTSysmonTapMemoHandlerDelegate) SendDataMemoToBulkReceiver(memo objectivec.IObject, receiver objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("sendDataMemo:toBulkReceiver:"), memo, receiver)
}
func (d DTSysmonTapMemoHandlerDelegate) SendDataMemoToClientUsingConfig(memo objectivec.IObject, config objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("sendDataMemo:toClientUsingConfig:"), memo, config)
}
func (d DTSysmonTapMemoHandlerDelegate) SendHeartbeatMemoToClientUsingConfig(memo objectivec.IObject, config objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("sendHeartbeatMemo:toClientUsingConfig:"), memo, config)
}

func (d DTSysmonTapMemoHandlerDelegate) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTSysmonTapMemoHandlerDelegate) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTSysmonTapMemoHandlerDelegate) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTSysmonTapMemoHandlerDelegate) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
