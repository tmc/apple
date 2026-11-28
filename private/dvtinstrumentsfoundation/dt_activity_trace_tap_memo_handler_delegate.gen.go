// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTActivityTraceTapMemoHandlerDelegate] class.
var (
	_DTActivityTraceTapMemoHandlerDelegateClass     DTActivityTraceTapMemoHandlerDelegateClass
	_DTActivityTraceTapMemoHandlerDelegateClassOnce sync.Once
)

func getDTActivityTraceTapMemoHandlerDelegateClass() DTActivityTraceTapMemoHandlerDelegateClass {
	_DTActivityTraceTapMemoHandlerDelegateClassOnce.Do(func() {
		_DTActivityTraceTapMemoHandlerDelegateClass = DTActivityTraceTapMemoHandlerDelegateClass{class: objc.GetClass("DTActivityTraceTapMemoHandlerDelegate")}
	})
	return _DTActivityTraceTapMemoHandlerDelegateClass
}

// GetDTActivityTraceTapMemoHandlerDelegateClass returns the class object for DTActivityTraceTapMemoHandlerDelegate.
func GetDTActivityTraceTapMemoHandlerDelegateClass() DTActivityTraceTapMemoHandlerDelegateClass {
	return getDTActivityTraceTapMemoHandlerDelegateClass()
}

type DTActivityTraceTapMemoHandlerDelegateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTActivityTraceTapMemoHandlerDelegateClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTActivityTraceTapMemoHandlerDelegateClass) Alloc() DTActivityTraceTapMemoHandlerDelegate {
	rv := objc.SendIfResponds[DTActivityTraceTapMemoHandlerDelegate](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTActivityTraceTapMemoHandlerDelegate.PeekAtMemo]
//   - [DTActivityTraceTapMemoHandlerDelegate.SendDataMemoToBulkReceiver]
//   - [DTActivityTraceTapMemoHandlerDelegate.SendDataMemoToClientUsingConfig]
//   - [DTActivityTraceTapMemoHandlerDelegate.SendHeartbeatMemoToClientUsingConfig]
//   - [DTActivityTraceTapMemoHandlerDelegate.DebugDescription]
//   - [DTActivityTraceTapMemoHandlerDelegate.Description]
//   - [DTActivityTraceTapMemoHandlerDelegate.Hash]
//   - [DTActivityTraceTapMemoHandlerDelegate.Superclass]
type DTActivityTraceTapMemoHandlerDelegate struct {
	objectivec.Object
}

// DTActivityTraceTapMemoHandlerDelegateFromID constructs a [DTActivityTraceTapMemoHandlerDelegate] from an objc.ID.
func DTActivityTraceTapMemoHandlerDelegateFromID(id objc.ID) DTActivityTraceTapMemoHandlerDelegate {
	return DTActivityTraceTapMemoHandlerDelegate{objectivec.Object{ID: id}}
}

// Ensure DTActivityTraceTapMemoHandlerDelegate implements IDTActivityTraceTapMemoHandlerDelegate.
var _ IDTActivityTraceTapMemoHandlerDelegate = DTActivityTraceTapMemoHandlerDelegate{}

// An interface definition for the [DTActivityTraceTapMemoHandlerDelegate] class.
//
// # Methods
//
//   - [IDTActivityTraceTapMemoHandlerDelegate.PeekAtMemo]
//   - [IDTActivityTraceTapMemoHandlerDelegate.SendDataMemoToBulkReceiver]
//   - [IDTActivityTraceTapMemoHandlerDelegate.SendDataMemoToClientUsingConfig]
//   - [IDTActivityTraceTapMemoHandlerDelegate.SendHeartbeatMemoToClientUsingConfig]
//   - [IDTActivityTraceTapMemoHandlerDelegate.DebugDescription]
//   - [IDTActivityTraceTapMemoHandlerDelegate.Description]
//   - [IDTActivityTraceTapMemoHandlerDelegate.Hash]
//   - [IDTActivityTraceTapMemoHandlerDelegate.Superclass]
type IDTActivityTraceTapMemoHandlerDelegate interface {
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
func (d DTActivityTraceTapMemoHandlerDelegate) Init() DTActivityTraceTapMemoHandlerDelegate {
	rv := objc.SendIfResponds[DTActivityTraceTapMemoHandlerDelegate](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTActivityTraceTapMemoHandlerDelegate) Autorelease() DTActivityTraceTapMemoHandlerDelegate {
	rv := objc.SendIfResponds[DTActivityTraceTapMemoHandlerDelegate](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTActivityTraceTapMemoHandlerDelegate creates a new DTActivityTraceTapMemoHandlerDelegate instance.
func NewDTActivityTraceTapMemoHandlerDelegate() DTActivityTraceTapMemoHandlerDelegate {
	class := getDTActivityTraceTapMemoHandlerDelegateClass()
	rv := objc.SendIfResponds[DTActivityTraceTapMemoHandlerDelegate](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTActivityTraceTapMemoHandlerDelegate) PeekAtMemo(memo objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("peekAtMemo:"), memo)
	return objectivec.Object{ID: rv}
}
func (d DTActivityTraceTapMemoHandlerDelegate) SendDataMemoToBulkReceiver(memo objectivec.IObject, receiver objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("sendDataMemo:toBulkReceiver:"), memo, receiver)
}
func (d DTActivityTraceTapMemoHandlerDelegate) SendDataMemoToClientUsingConfig(memo objectivec.IObject, config objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("sendDataMemo:toClientUsingConfig:"), memo, config)
}
func (d DTActivityTraceTapMemoHandlerDelegate) SendHeartbeatMemoToClientUsingConfig(memo objectivec.IObject, config objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("sendHeartbeatMemo:toClientUsingConfig:"), memo, config)
}

func (d DTActivityTraceTapMemoHandlerDelegate) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTActivityTraceTapMemoHandlerDelegate) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTActivityTraceTapMemoHandlerDelegate) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTActivityTraceTapMemoHandlerDelegate) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
