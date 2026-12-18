// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTProcessorTraceTapMemoHandlerDelegate] class.
var (
	_DTProcessorTraceTapMemoHandlerDelegateClass     DTProcessorTraceTapMemoHandlerDelegateClass
	_DTProcessorTraceTapMemoHandlerDelegateClassOnce sync.Once
)

func getDTProcessorTraceTapMemoHandlerDelegateClass() DTProcessorTraceTapMemoHandlerDelegateClass {
	_DTProcessorTraceTapMemoHandlerDelegateClassOnce.Do(func() {
		_DTProcessorTraceTapMemoHandlerDelegateClass = DTProcessorTraceTapMemoHandlerDelegateClass{class: objc.GetClass("DTProcessorTraceTapMemoHandlerDelegate")}
	})
	return _DTProcessorTraceTapMemoHandlerDelegateClass
}

// GetDTProcessorTraceTapMemoHandlerDelegateClass returns the class object for DTProcessorTraceTapMemoHandlerDelegate.
func GetDTProcessorTraceTapMemoHandlerDelegateClass() DTProcessorTraceTapMemoHandlerDelegateClass {
	return getDTProcessorTraceTapMemoHandlerDelegateClass()
}

type DTProcessorTraceTapMemoHandlerDelegateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTProcessorTraceTapMemoHandlerDelegateClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTProcessorTraceTapMemoHandlerDelegateClass) Alloc() DTProcessorTraceTapMemoHandlerDelegate {
	rv := objc.SendIfResponds[DTProcessorTraceTapMemoHandlerDelegate](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTProcessorTraceTapMemoHandlerDelegate.SendDataMemoToBulkReceiver]
//   - [DTProcessorTraceTapMemoHandlerDelegate.SendDataMemoToClientUsingConfig]
//   - [DTProcessorTraceTapMemoHandlerDelegate.SendHeartbeatMemoToClientUsingConfig]
//   - [DTProcessorTraceTapMemoHandlerDelegate.InitWithFileReadLength]
type DTProcessorTraceTapMemoHandlerDelegate struct {
	objectivec.Object
}

// DTProcessorTraceTapMemoHandlerDelegateFromID constructs a [DTProcessorTraceTapMemoHandlerDelegate] from an objc.ID.
func DTProcessorTraceTapMemoHandlerDelegateFromID(id objc.ID) DTProcessorTraceTapMemoHandlerDelegate {
	return DTProcessorTraceTapMemoHandlerDelegate{objectivec.Object{ID: id}}
}

// Ensure DTProcessorTraceTapMemoHandlerDelegate implements IDTProcessorTraceTapMemoHandlerDelegate.
var _ IDTProcessorTraceTapMemoHandlerDelegate = DTProcessorTraceTapMemoHandlerDelegate{}

// An interface definition for the [DTProcessorTraceTapMemoHandlerDelegate] class.
//
// # Methods
//
//   - [IDTProcessorTraceTapMemoHandlerDelegate.SendDataMemoToBulkReceiver]
//   - [IDTProcessorTraceTapMemoHandlerDelegate.SendDataMemoToClientUsingConfig]
//   - [IDTProcessorTraceTapMemoHandlerDelegate.SendHeartbeatMemoToClientUsingConfig]
//   - [IDTProcessorTraceTapMemoHandlerDelegate.InitWithFileReadLength]
type IDTProcessorTraceTapMemoHandlerDelegate interface {
	objectivec.IObject

	// Topic: Methods

	SendDataMemoToBulkReceiver(memo objectivec.IObject, receiver objectivec.IObject)
	SendDataMemoToClientUsingConfig(memo objectivec.IObject, config objectivec.IObject)
	SendHeartbeatMemoToClientUsingConfig(memo objectivec.IObject, config objectivec.IObject)
	InitWithFileReadLength(length uint64) DTProcessorTraceTapMemoHandlerDelegate
}

// Init initializes the instance.
func (d DTProcessorTraceTapMemoHandlerDelegate) Init() DTProcessorTraceTapMemoHandlerDelegate {
	rv := objc.SendIfResponds[DTProcessorTraceTapMemoHandlerDelegate](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTProcessorTraceTapMemoHandlerDelegate) Autorelease() DTProcessorTraceTapMemoHandlerDelegate {
	rv := objc.SendIfResponds[DTProcessorTraceTapMemoHandlerDelegate](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTProcessorTraceTapMemoHandlerDelegate creates a new DTProcessorTraceTapMemoHandlerDelegate instance.
func NewDTProcessorTraceTapMemoHandlerDelegate() DTProcessorTraceTapMemoHandlerDelegate {
	class := getDTProcessorTraceTapMemoHandlerDelegateClass()
	rv := objc.SendIfResponds[DTProcessorTraceTapMemoHandlerDelegate](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTProcessorTraceTapMemoHandlerDelegateWithFileReadLength(length uint64) DTProcessorTraceTapMemoHandlerDelegate {
	instance := getDTProcessorTraceTapMemoHandlerDelegateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFileReadLength:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTProcessorTraceTapMemoHandlerDelegate{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFileReadLength:"), length)
	return DTProcessorTraceTapMemoHandlerDelegateFromID(rv)
}

func (d DTProcessorTraceTapMemoHandlerDelegate) SendDataMemoToBulkReceiver(memo objectivec.IObject, receiver objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("sendDataMemo:toBulkReceiver:"), memo, receiver)
}
func (d DTProcessorTraceTapMemoHandlerDelegate) SendDataMemoToClientUsingConfig(memo objectivec.IObject, config objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("sendDataMemo:toClientUsingConfig:"), memo, config)
}
func (d DTProcessorTraceTapMemoHandlerDelegate) SendHeartbeatMemoToClientUsingConfig(memo objectivec.IObject, config objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("sendHeartbeatMemo:toClientUsingConfig:"), memo, config)
}
func (d DTProcessorTraceTapMemoHandlerDelegate) InitWithFileReadLength(length uint64) DTProcessorTraceTapMemoHandlerDelegate {
	rv := objc.SendIfResponds[DTProcessorTraceTapMemoHandlerDelegate](d.ID, objc.Sel("initWithFileReadLength:"), length)
	return rv
}
