// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTKTraceTapMemoHandlerDelegate] class.
var (
	_DTKTraceTapMemoHandlerDelegateClass     DTKTraceTapMemoHandlerDelegateClass
	_DTKTraceTapMemoHandlerDelegateClassOnce sync.Once
)

func getDTKTraceTapMemoHandlerDelegateClass() DTKTraceTapMemoHandlerDelegateClass {
	_DTKTraceTapMemoHandlerDelegateClassOnce.Do(func() {
		_DTKTraceTapMemoHandlerDelegateClass = DTKTraceTapMemoHandlerDelegateClass{class: objc.GetClass("DTKTraceTapMemoHandlerDelegate")}
	})
	return _DTKTraceTapMemoHandlerDelegateClass
}

// GetDTKTraceTapMemoHandlerDelegateClass returns the class object for DTKTraceTapMemoHandlerDelegate.
func GetDTKTraceTapMemoHandlerDelegateClass() DTKTraceTapMemoHandlerDelegateClass {
	return getDTKTraceTapMemoHandlerDelegateClass()
}

type DTKTraceTapMemoHandlerDelegateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTKTraceTapMemoHandlerDelegateClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTKTraceTapMemoHandlerDelegateClass) Alloc() DTKTraceTapMemoHandlerDelegate {
	rv := objc.SendIfResponds[DTKTraceTapMemoHandlerDelegate](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTKTraceTapMemoHandlerDelegate.PeekAtMemo]
//   - [DTKTraceTapMemoHandlerDelegate.SendDataMemoToBulkReceiver]
//   - [DTKTraceTapMemoHandlerDelegate.SendDataMemoToClientUsingConfig]
//   - [DTKTraceTapMemoHandlerDelegate.SendHeartbeatMemoToClientUsingConfig]
//   - [DTKTraceTapMemoHandlerDelegate.DebugDescription]
//   - [DTKTraceTapMemoHandlerDelegate.Description]
//   - [DTKTraceTapMemoHandlerDelegate.Hash]
//   - [DTKTraceTapMemoHandlerDelegate.Superclass]
type DTKTraceTapMemoHandlerDelegate struct {
	objectivec.Object
}

// DTKTraceTapMemoHandlerDelegateFromID constructs a [DTKTraceTapMemoHandlerDelegate] from an objc.ID.
func DTKTraceTapMemoHandlerDelegateFromID(id objc.ID) DTKTraceTapMemoHandlerDelegate {
	return DTKTraceTapMemoHandlerDelegate{objectivec.Object{ID: id}}
}

// Ensure DTKTraceTapMemoHandlerDelegate implements IDTKTraceTapMemoHandlerDelegate.
var _ IDTKTraceTapMemoHandlerDelegate = DTKTraceTapMemoHandlerDelegate{}

// An interface definition for the [DTKTraceTapMemoHandlerDelegate] class.
//
// # Methods
//
//   - [IDTKTraceTapMemoHandlerDelegate.PeekAtMemo]
//   - [IDTKTraceTapMemoHandlerDelegate.SendDataMemoToBulkReceiver]
//   - [IDTKTraceTapMemoHandlerDelegate.SendDataMemoToClientUsingConfig]
//   - [IDTKTraceTapMemoHandlerDelegate.SendHeartbeatMemoToClientUsingConfig]
//   - [IDTKTraceTapMemoHandlerDelegate.DebugDescription]
//   - [IDTKTraceTapMemoHandlerDelegate.Description]
//   - [IDTKTraceTapMemoHandlerDelegate.Hash]
//   - [IDTKTraceTapMemoHandlerDelegate.Superclass]
type IDTKTraceTapMemoHandlerDelegate interface {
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
func (d DTKTraceTapMemoHandlerDelegate) Init() DTKTraceTapMemoHandlerDelegate {
	rv := objc.SendIfResponds[DTKTraceTapMemoHandlerDelegate](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTKTraceTapMemoHandlerDelegate) Autorelease() DTKTraceTapMemoHandlerDelegate {
	rv := objc.SendIfResponds[DTKTraceTapMemoHandlerDelegate](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTKTraceTapMemoHandlerDelegate creates a new DTKTraceTapMemoHandlerDelegate instance.
func NewDTKTraceTapMemoHandlerDelegate() DTKTraceTapMemoHandlerDelegate {
	class := getDTKTraceTapMemoHandlerDelegateClass()
	rv := objc.SendIfResponds[DTKTraceTapMemoHandlerDelegate](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTKTraceTapMemoHandlerDelegate) PeekAtMemo(memo objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("peekAtMemo:"), memo)
	return objectivec.Object{ID: rv}
}
func (d DTKTraceTapMemoHandlerDelegate) SendDataMemoToBulkReceiver(memo objectivec.IObject, receiver objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("sendDataMemo:toBulkReceiver:"), memo, receiver)
}
func (d DTKTraceTapMemoHandlerDelegate) SendDataMemoToClientUsingConfig(memo objectivec.IObject, config objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("sendDataMemo:toClientUsingConfig:"), memo, config)
}
func (d DTKTraceTapMemoHandlerDelegate) SendHeartbeatMemoToClientUsingConfig(memo objectivec.IObject, config objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("sendHeartbeatMemo:toClientUsingConfig:"), memo, config)
}

func (d DTKTraceTapMemoHandlerDelegate) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTKTraceTapMemoHandlerDelegate) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTKTraceTapMemoHandlerDelegate) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTKTraceTapMemoHandlerDelegate) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
