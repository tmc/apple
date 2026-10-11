// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [XRMobileAgent] class.
var (
	_XRMobileAgentClass     XRMobileAgentClass
	_XRMobileAgentClassOnce sync.Once
)

func getXRMobileAgentClass() XRMobileAgentClass {
	_XRMobileAgentClassOnce.Do(func() {
		_XRMobileAgentClass = XRMobileAgentClass{class: objc.GetClass("XRMobileAgent")}
	})
	return _XRMobileAgentClass
}

// GetXRMobileAgentClass returns the class object for XRMobileAgent.
func GetXRMobileAgentClass() XRMobileAgentClass {
	return getXRMobileAgentClass()
}

type XRMobileAgentClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (xc XRMobileAgentClass) Class() objc.Class {
	return xc.class
}

// Alloc allocates memory for a new instance of the class.
func (xc XRMobileAgentClass) Alloc() XRMobileAgent {
	rv := objc.SendIfResponds[XRMobileAgent](objc.ID(xc.class), objc.Sel("alloc"))
	return rv
}

// A parent class referenced by other dvtinstrumentsfoundation classes. [Full Topic]
type XRMobileAgent struct {
	objectivec.Object
}

// XRMobileAgentFromID constructs a [XRMobileAgent] from an objc.ID.
//
// A parent class referenced by other dvtinstrumentsfoundation classes.
func XRMobileAgentFromID(id objc.ID) XRMobileAgent {
	return XRMobileAgent{objectivec.Object{ID: id}}
}

// Ensure XRMobileAgent implements IXRMobileAgent.
var _ IXRMobileAgent = XRMobileAgent{}

// An interface definition for the [XRMobileAgent] class.
type IXRMobileAgent interface {
	objectivec.IObject
}

// Init initializes the instance.
func (x XRMobileAgent) Init() XRMobileAgent {
	rv := objc.SendIfResponds[XRMobileAgent](x.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (x XRMobileAgent) Autorelease() XRMobileAgent {
	rv := objc.SendIfResponds[XRMobileAgent](x.ID, objc.Sel("autorelease"))
	return rv
}

// NewXRMobileAgent creates a new XRMobileAgent instance.
func NewXRMobileAgent() XRMobileAgent {
	class := getXRMobileAgentClass()
	rv := objc.SendIfResponds[XRMobileAgent](objc.ID(class.class), objc.Sel("new"))
	return rv
}
