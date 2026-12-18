// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
)

// The class instance for the [WSMouseEventProcessor] class.
var (
	_WSMouseEventProcessorClass     WSMouseEventProcessorClass
	_WSMouseEventProcessorClassOnce sync.Once
)

func getWSMouseEventProcessorClass() WSMouseEventProcessorClass {
	_WSMouseEventProcessorClassOnce.Do(func() {
		_WSMouseEventProcessorClass = WSMouseEventProcessorClass{class: objc.GetClass("WSMouseEventProcessor")}
	})
	return _WSMouseEventProcessorClass
}

// GetWSMouseEventProcessorClass returns the class object for WSMouseEventProcessor.
func GetWSMouseEventProcessorClass() WSMouseEventProcessorClass {
	return getWSMouseEventProcessorClass()
}

type WSMouseEventProcessorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (wc WSMouseEventProcessorClass) Class() objc.Class {
	return wc.class
}

// Alloc allocates memory for a new instance of the class.
func (wc WSMouseEventProcessorClass) Alloc() WSMouseEventProcessor {
	rv := objc.SendIfResponds[WSMouseEventProcessor](objc.ID(wc.class), objc.Sel("alloc"))
	return rv
}

type WSMouseEventProcessor struct {
	WSEventProcessor
}

// WSMouseEventProcessorFromID constructs a [WSMouseEventProcessor] from an objc.ID.
func WSMouseEventProcessorFromID(id objc.ID) WSMouseEventProcessor {
	return WSMouseEventProcessor{WSEventProcessor: WSEventProcessorFromID(id)}
}

// Ensure WSMouseEventProcessor implements IWSMouseEventProcessor.
var _ IWSMouseEventProcessor = WSMouseEventProcessor{}

// An interface definition for the [WSMouseEventProcessor] class.
type IWSMouseEventProcessor interface {
	IWSEventProcessor
}

// Init initializes the instance.
func (w WSMouseEventProcessor) Init() WSMouseEventProcessor {
	rv := objc.SendIfResponds[WSMouseEventProcessor](w.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (w WSMouseEventProcessor) Autorelease() WSMouseEventProcessor {
	rv := objc.SendIfResponds[WSMouseEventProcessor](w.ID, objc.Sel("autorelease"))
	return rv
}

// NewWSMouseEventProcessor creates a new WSMouseEventProcessor instance.
func NewWSMouseEventProcessor() WSMouseEventProcessor {
	class := getWSMouseEventProcessorClass()
	rv := objc.SendIfResponds[WSMouseEventProcessor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewWSMouseEventProcessorWithSession(session *CGXSession) WSMouseEventProcessor {
	instance := getWSMouseEventProcessorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSession:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return WSMouseEventProcessor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSession:"), unsafe.Pointer(session))
	return WSMouseEventProcessorFromID(rv)
}
