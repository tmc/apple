// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTServiceObserver] class.
var (
	_GTServiceObserverClass     GTServiceObserverClass
	_GTServiceObserverClassOnce sync.Once
)

func getGTServiceObserverClass() GTServiceObserverClass {
	_GTServiceObserverClassOnce.Do(func() {
		_GTServiceObserverClass = GTServiceObserverClass{class: objc.GetClass("GTServiceObserver")}
	})
	return _GTServiceObserverClass
}

// GetGTServiceObserverClass returns the class object for GTServiceObserver.
func GetGTServiceObserverClass() GTServiceObserverClass {
	return getGTServiceObserverClass()
}

type GTServiceObserverClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTServiceObserverClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTServiceObserverClass) Alloc() GTServiceObserver {
	rv := objc.SendIfResponds[GTServiceObserver](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTServiceObserver.Connection]
//   - [GTServiceObserver.ReplyPath]
//   - [GTServiceObserver.ReplyStream]
//   - [GTServiceObserver.InitWithMessageNotifyConnection]
type GTServiceObserver struct {
	objectivec.Object
}

// GTServiceObserverFromID constructs a [GTServiceObserver] from an objc.ID.
func GTServiceObserverFromID(id objc.ID) GTServiceObserver {
	return GTServiceObserver{objectivec.Object{ID: id}}
}

// Ensure GTServiceObserver implements IGTServiceObserver.
var _ IGTServiceObserver = GTServiceObserver{}

// An interface definition for the [GTServiceObserver] class.
//
// # Methods
//
//   - [IGTServiceObserver.Connection]
//   - [IGTServiceObserver.ReplyPath]
//   - [IGTServiceObserver.ReplyStream]
//   - [IGTServiceObserver.InitWithMessageNotifyConnection]
type IGTServiceObserver interface {
	objectivec.IObject

	// Topic: Methods

	Connection() unsafe.Pointer
	ReplyPath() objectivec.Object
	ReplyStream() uint64
	InitWithMessageNotifyConnection(message objectivec.IObject, connection objectivec.IObject) GTServiceObserver
}

// Init initializes the instance.
func (g GTServiceObserver) Init() GTServiceObserver {
	rv := objc.SendIfResponds[GTServiceObserver](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTServiceObserver) Autorelease() GTServiceObserver {
	rv := objc.SendIfResponds[GTServiceObserver](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTServiceObserver creates a new GTServiceObserver instance.
func NewGTServiceObserver() GTServiceObserver {
	class := getGTServiceObserverClass()
	rv := objc.SendIfResponds[GTServiceObserver](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTServiceObserverWithMessageNotifyConnection(message objectivec.IObject, connection objectivec.IObject) GTServiceObserver {
	instance := getGTServiceObserverClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithMessage:notifyConnection:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTServiceObserver{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMessage:notifyConnection:"), message, connection)
	return GTServiceObserverFromID(rv)
}

func (g GTServiceObserver) InitWithMessageNotifyConnection(message objectivec.IObject, connection objectivec.IObject) GTServiceObserver {
	rv := objc.SendIfResponds[GTServiceObserver](g.ID, objc.Sel("initWithMessage:notifyConnection:"), message, connection)
	return rv
}

func (g GTServiceObserver) Connection() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("connection"))
	return rv
}
func (g GTServiceObserver) ReplyPath() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("replyPath"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (g GTServiceObserver) ReplyStream() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("replyStream"))
	return rv
}
