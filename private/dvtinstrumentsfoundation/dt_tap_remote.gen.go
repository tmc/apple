// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTTapRemote] class.
var (
	_DTTapRemoteClass     DTTapRemoteClass
	_DTTapRemoteClassOnce sync.Once
)

func getDTTapRemoteClass() DTTapRemoteClass {
	_DTTapRemoteClassOnce.Do(func() {
		_DTTapRemoteClass = DTTapRemoteClass{class: objc.GetClass("DTTapRemote")}
	})
	return _DTTapRemoteClass
}

// GetDTTapRemoteClass returns the class object for DTTapRemote.
func GetDTTapRemoteClass() DTTapRemoteClass {
	return getDTTapRemoteClass()
}

type DTTapRemoteClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTTapRemoteClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTTapRemoteClass) Alloc() DTTapRemote {
	rv := objc.SendIfResponds[DTTapRemote](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTTapRemote._processAllPendingMessagesIncludingMemoHandler]
//   - [DTTapRemote.MessageHandler]
//   - [DTTapRemote.MessageReceived]
//   - [DTTapRemote.InitWithConfigMemoHandlerMessageHandlerConnection]
type DTTapRemote struct {
	DTTap
}

// DTTapRemoteFromID constructs a [DTTapRemote] from an objc.ID.
func DTTapRemoteFromID(id objc.ID) DTTapRemote {
	return DTTapRemote{DTTap: DTTapFromID(id)}
}

// Ensure DTTapRemote implements IDTTapRemote.
var _ IDTTapRemote = DTTapRemote{}

// An interface definition for the [DTTapRemote] class.
//
// # Methods
//
//   - [IDTTapRemote._processAllPendingMessagesIncludingMemoHandler]
//   - [IDTTapRemote.MessageHandler]
//   - [IDTTapRemote.MessageReceived]
//   - [IDTTapRemote.InitWithConfigMemoHandlerMessageHandlerConnection]
type IDTTapRemote interface {
	IDTTap

	// Topic: Methods

	_processAllPendingMessagesIncludingMemoHandler(handler bool)
	MessageHandler() IDTTapMessageHandler
	MessageReceived(received objectivec.IObject)
	InitWithConfigMemoHandlerMessageHandlerConnection(config objectivec.IObject, handler objectivec.IObject, handler2 objectivec.IObject, connection objectivec.IObject) DTTapRemote
}

// Init initializes the instance.
func (d DTTapRemote) Init() DTTapRemote {
	rv := objc.SendIfResponds[DTTapRemote](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTTapRemote) Autorelease() DTTapRemote {
	rv := objc.SendIfResponds[DTTapRemote](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTTapRemote creates a new DTTapRemote instance.
func NewDTTapRemote() DTTapRemote {
	class := getDTTapRemoteClass()
	rv := objc.SendIfResponds[DTTapRemote](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTTapRemoteWithConfig(config objectivec.IObject) DTTapRemote {
	instance := getDTTapRemoteClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfig:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTTapRemote{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfig:"), config)
	return DTTapRemoteFromID(rv)
}

func NewDTTapRemoteWithConfigMemoHandler(config objectivec.IObject, handler objectivec.IObject) DTTapRemote {
	instance := getDTTapRemoteClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfig:memoHandler:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTTapRemote{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfig:memoHandler:"), config, handler)
	return DTTapRemoteFromID(rv)
}

func NewDTTapRemoteWithConfigMemoHandlerMessageHandlerConnection(config objectivec.IObject, handler objectivec.IObject, handler2 objectivec.IObject, connection objectivec.IObject) DTTapRemote {
	instance := getDTTapRemoteClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfig:memoHandler:messageHandler:connection:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTTapRemote{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfig:memoHandler:messageHandler:connection:"), config, handler, handler2, connection)
	return DTTapRemoteFromID(rv)
}

func (d DTTapRemote) _processAllPendingMessagesIncludingMemoHandler(handler bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_processAllPendingMessagesIncludingMemoHandler:"), handler)
}

// ProcessAllPendingMessagesIncludingMemoHandler is an exported wrapper for the private method _processAllPendingMessagesIncludingMemoHandler.
func (d DTTapRemote) ProcessAllPendingMessagesIncludingMemoHandler(handler bool) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_processAllPendingMessagesIncludingMemoHandler:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processAllPendingMessagesIncludingMemoHandler:"}
		return err
	}
	d._processAllPendingMessagesIncludingMemoHandler(handler)
	return nil
}

// CanProcessAllPendingMessagesIncludingMemoHandler reports whether the receiver responds to the private selector _processAllPendingMessagesIncludingMemoHandler:.
func (d DTTapRemote) CanProcessAllPendingMessagesIncludingMemoHandler() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_processAllPendingMessagesIncludingMemoHandler:"))
}
func (d DTTapRemote) MessageReceived(received objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("messageReceived:"), received)
}
func (d DTTapRemote) InitWithConfigMemoHandlerMessageHandlerConnection(config objectivec.IObject, handler objectivec.IObject, handler2 objectivec.IObject, connection objectivec.IObject) DTTapRemote {
	rv := objc.SendIfResponds[DTTapRemote](d.ID, objc.Sel("initWithConfig:memoHandler:messageHandler:connection:"), config, handler, handler2, connection)
	return rv
}

func (d DTTapRemote) MessageHandler() IDTTapMessageHandler {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("messageHandler"))
	return DTTapMessageHandlerFromID(objc.ID(rv))
}
