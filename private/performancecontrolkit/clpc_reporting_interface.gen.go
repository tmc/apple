// Code generated from Apple documentation for performancecontrolkit. DO NOT EDIT.

package performancecontrolkit

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CLPCReportingInterface] class.
var (
	_CLPCReportingInterfaceClass     CLPCReportingInterfaceClass
	_CLPCReportingInterfaceClassOnce sync.Once
)

func getCLPCReportingInterfaceClass() CLPCReportingInterfaceClass {
	_CLPCReportingInterfaceClassOnce.Do(func() {
		_CLPCReportingInterfaceClass = CLPCReportingInterfaceClass{class: objc.GetClass("CLPCReportingInterface")}
	})
	return _CLPCReportingInterfaceClass
}

// GetCLPCReportingInterfaceClass returns the class object for CLPCReportingInterface.
func GetCLPCReportingInterfaceClass() CLPCReportingInterfaceClass {
	return getCLPCReportingInterfaceClass()
}

type CLPCReportingInterfaceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CLPCReportingInterfaceClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CLPCReportingInterfaceClass) Alloc() CLPCReportingInterface {
	rv := objc.SendIfResponds[CLPCReportingInterface](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

type CLPCReportingInterface struct {
	objectivec.Object
}

// CLPCReportingInterfaceFromID constructs a [CLPCReportingInterface] from an objc.ID.
func CLPCReportingInterfaceFromID(id objc.ID) CLPCReportingInterface {
	return CLPCReportingInterface{objectivec.Object{ID: id}}
}

// Ensure CLPCReportingInterface implements ICLPCReportingInterface.
var _ ICLPCReportingInterface = CLPCReportingInterface{}

// An interface definition for the [CLPCReportingInterface] class.
type ICLPCReportingInterface interface {
	objectivec.IObject
}

// Init initializes the instance.
func (c CLPCReportingInterface) Init() CLPCReportingInterface {
	rv := objc.SendIfResponds[CLPCReportingInterface](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CLPCReportingInterface) Autorelease() CLPCReportingInterface {
	rv := objc.SendIfResponds[CLPCReportingInterface](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCLPCReportingInterface creates a new CLPCReportingInterface instance.
func NewCLPCReportingInterface() CLPCReportingInterface {
	class := getCLPCReportingInterfaceClass()
	rv := objc.SendIfResponds[CLPCReportingInterface](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_CLPCReportingInterfaceClass CLPCReportingInterfaceClass) CreateClient(client []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_CLPCReportingInterfaceClass.class), objc.Sel("createClient:"), objectivec.IObjectSliceToNSArray(client))
	return objectivec.Object{ID: rv}
}
