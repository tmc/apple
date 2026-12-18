// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
)

// The class instance for the [WSTouchBarEventProcessor] class.
var (
	_WSTouchBarEventProcessorClass     WSTouchBarEventProcessorClass
	_WSTouchBarEventProcessorClassOnce sync.Once
)

func getWSTouchBarEventProcessorClass() WSTouchBarEventProcessorClass {
	_WSTouchBarEventProcessorClassOnce.Do(func() {
		_WSTouchBarEventProcessorClass = WSTouchBarEventProcessorClass{class: objc.GetClass("WSTouchBarEventProcessor")}
	})
	return _WSTouchBarEventProcessorClass
}

// GetWSTouchBarEventProcessorClass returns the class object for WSTouchBarEventProcessor.
func GetWSTouchBarEventProcessorClass() WSTouchBarEventProcessorClass {
	return getWSTouchBarEventProcessorClass()
}

type WSTouchBarEventProcessorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (wc WSTouchBarEventProcessorClass) Class() objc.Class {
	return wc.class
}

// Alloc allocates memory for a new instance of the class.
func (wc WSTouchBarEventProcessorClass) Alloc() WSTouchBarEventProcessor {
	rv := objc.SendIfResponds[WSTouchBarEventProcessor](objc.ID(wc.class), objc.Sel("alloc"))
	return rv
}

type WSTouchBarEventProcessor struct {
	WSEventProcessor
}

// WSTouchBarEventProcessorFromID constructs a [WSTouchBarEventProcessor] from an objc.ID.
func WSTouchBarEventProcessorFromID(id objc.ID) WSTouchBarEventProcessor {
	return WSTouchBarEventProcessor{WSEventProcessor: WSEventProcessorFromID(id)}
}

// Ensure WSTouchBarEventProcessor implements IWSTouchBarEventProcessor.
var _ IWSTouchBarEventProcessor = WSTouchBarEventProcessor{}

// An interface definition for the [WSTouchBarEventProcessor] class.
type IWSTouchBarEventProcessor interface {
	IWSEventProcessor
}

// Init initializes the instance.
func (w WSTouchBarEventProcessor) Init() WSTouchBarEventProcessor {
	rv := objc.SendIfResponds[WSTouchBarEventProcessor](w.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (w WSTouchBarEventProcessor) Autorelease() WSTouchBarEventProcessor {
	rv := objc.SendIfResponds[WSTouchBarEventProcessor](w.ID, objc.Sel("autorelease"))
	return rv
}

// NewWSTouchBarEventProcessor creates a new WSTouchBarEventProcessor instance.
func NewWSTouchBarEventProcessor() WSTouchBarEventProcessor {
	class := getWSTouchBarEventProcessorClass()
	rv := objc.SendIfResponds[WSTouchBarEventProcessor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewWSTouchBarEventProcessorWithSession(session *CGXSession) WSTouchBarEventProcessor {
	instance := getWSTouchBarEventProcessorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSession:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return WSTouchBarEventProcessor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSession:"), unsafe.Pointer(session))
	return WSTouchBarEventProcessorFromID(rv)
}
