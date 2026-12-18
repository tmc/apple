// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTTapMemoHandler] class.
var (
	_DTTapMemoHandlerClass     DTTapMemoHandlerClass
	_DTTapMemoHandlerClassOnce sync.Once
)

func getDTTapMemoHandlerClass() DTTapMemoHandlerClass {
	_DTTapMemoHandlerClassOnce.Do(func() {
		_DTTapMemoHandlerClass = DTTapMemoHandlerClass{class: objc.GetClass("DTTapMemoHandler")}
	})
	return _DTTapMemoHandlerClass
}

// GetDTTapMemoHandlerClass returns the class object for DTTapMemoHandler.
func GetDTTapMemoHandlerClass() DTTapMemoHandlerClass {
	return getDTTapMemoHandlerClass()
}

type DTTapMemoHandlerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTTapMemoHandlerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTTapMemoHandlerClass) Alloc() DTTapMemoHandler {
	rv := objc.SendIfResponds[DTTapMemoHandler](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTTapMemoHandler.Config]
//   - [DTTapMemoHandler.HandleMemo]
//   - [DTTapMemoHandler.ProcessPendingMemos]
//   - [DTTapMemoHandler.Resume]
//   - [DTTapMemoHandler.Suspend]
//   - [DTTapMemoHandler.InitWithConfigDelegate]
type DTTapMemoHandler struct {
	objectivec.Object
}

// DTTapMemoHandlerFromID constructs a [DTTapMemoHandler] from an objc.ID.
func DTTapMemoHandlerFromID(id objc.ID) DTTapMemoHandler {
	return DTTapMemoHandler{objectivec.Object{ID: id}}
}

// Ensure DTTapMemoHandler implements IDTTapMemoHandler.
var _ IDTTapMemoHandler = DTTapMemoHandler{}

// An interface definition for the [DTTapMemoHandler] class.
//
// # Methods
//
//   - [IDTTapMemoHandler.Config]
//   - [IDTTapMemoHandler.HandleMemo]
//   - [IDTTapMemoHandler.ProcessPendingMemos]
//   - [IDTTapMemoHandler.Resume]
//   - [IDTTapMemoHandler.Suspend]
//   - [IDTTapMemoHandler.InitWithConfigDelegate]
type IDTTapMemoHandler interface {
	objectivec.IObject

	// Topic: Methods

	Config() IDTTapConfig
	HandleMemo(memo objectivec.IObject) objectivec.IObject
	ProcessPendingMemos()
	Resume()
	Suspend()
	InitWithConfigDelegate(config objectivec.IObject, delegate objectivec.IObject) DTTapMemoHandler
}

// Init initializes the instance.
func (d DTTapMemoHandler) Init() DTTapMemoHandler {
	rv := objc.SendIfResponds[DTTapMemoHandler](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTTapMemoHandler) Autorelease() DTTapMemoHandler {
	rv := objc.SendIfResponds[DTTapMemoHandler](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTTapMemoHandler creates a new DTTapMemoHandler instance.
func NewDTTapMemoHandler() DTTapMemoHandler {
	class := getDTTapMemoHandlerClass()
	rv := objc.SendIfResponds[DTTapMemoHandler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTTapMemoHandlerWithConfigDelegate(config objectivec.IObject, delegate objectivec.IObject) DTTapMemoHandler {
	instance := getDTTapMemoHandlerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfig:delegate:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTTapMemoHandler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfig:delegate:"), config, delegate)
	return DTTapMemoHandlerFromID(rv)
}

func (d DTTapMemoHandler) HandleMemo(memo objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("handleMemo:"), memo)
	return objectivec.Object{ID: rv}
}
func (d DTTapMemoHandler) ProcessPendingMemos() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("processPendingMemos"))
}
func (d DTTapMemoHandler) Resume() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("resume"))
}
func (d DTTapMemoHandler) Suspend() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("suspend"))
}
func (d DTTapMemoHandler) InitWithConfigDelegate(config objectivec.IObject, delegate objectivec.IObject) DTTapMemoHandler {
	rv := objc.SendIfResponds[DTTapMemoHandler](d.ID, objc.Sel("initWithConfig:delegate:"), config, delegate)
	return rv
}

func (d DTTapMemoHandler) Config() IDTTapConfig {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("config"))
	return DTTapConfigFromID(objc.ID(rv))
}
