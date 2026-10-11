// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [XRMobileAgentQueueStop] class.
var (
	_XRMobileAgentQueueStopClass     XRMobileAgentQueueStopClass
	_XRMobileAgentQueueStopClassOnce sync.Once
)

func getXRMobileAgentQueueStopClass() XRMobileAgentQueueStopClass {
	_XRMobileAgentQueueStopClassOnce.Do(func() {
		_XRMobileAgentQueueStopClass = XRMobileAgentQueueStopClass{class: objc.GetClass("XRMobileAgentQueueStop")}
	})
	return _XRMobileAgentQueueStopClass
}

// GetXRMobileAgentQueueStopClass returns the class object for XRMobileAgentQueueStop.
func GetXRMobileAgentQueueStopClass() XRMobileAgentQueueStopClass {
	return getXRMobileAgentQueueStopClass()
}

type XRMobileAgentQueueStopClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (xc XRMobileAgentQueueStopClass) Class() objc.Class {
	return xc.class
}

// Alloc allocates memory for a new instance of the class.
func (xc XRMobileAgentQueueStopClass) Alloc() XRMobileAgentQueueStop {
	rv := objc.SendIfResponds[XRMobileAgentQueueStop](objc.ID(xc.class), objc.Sel("alloc"))
	return rv
}

// A parent class referenced by other dvtinstrumentsfoundation classes. [Full Topic]
type XRMobileAgentQueueStop struct {
	objectivec.Object
}

// XRMobileAgentQueueStopFromID constructs a [XRMobileAgentQueueStop] from an objc.ID.
//
// A parent class referenced by other dvtinstrumentsfoundation classes.
func XRMobileAgentQueueStopFromID(id objc.ID) XRMobileAgentQueueStop {
	return XRMobileAgentQueueStop{objectivec.Object{ID: id}}
}

// Ensure XRMobileAgentQueueStop implements IXRMobileAgentQueueStop.
var _ IXRMobileAgentQueueStop = XRMobileAgentQueueStop{}

// An interface definition for the [XRMobileAgentQueueStop] class.
type IXRMobileAgentQueueStop interface {
	objectivec.IObject
}

// Init initializes the instance.
func (x XRMobileAgentQueueStop) Init() XRMobileAgentQueueStop {
	rv := objc.SendIfResponds[XRMobileAgentQueueStop](x.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (x XRMobileAgentQueueStop) Autorelease() XRMobileAgentQueueStop {
	rv := objc.SendIfResponds[XRMobileAgentQueueStop](x.ID, objc.Sel("autorelease"))
	return rv
}

// NewXRMobileAgentQueueStop creates a new XRMobileAgentQueueStop instance.
func NewXRMobileAgentQueueStop() XRMobileAgentQueueStop {
	class := getXRMobileAgentQueueStopClass()
	rv := objc.SendIfResponds[XRMobileAgentQueueStop](objc.ID(class.class), objc.Sel("new"))
	return rv
}
