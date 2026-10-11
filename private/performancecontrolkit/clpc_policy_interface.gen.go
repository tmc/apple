// Code generated from Apple documentation for performancecontrolkit. DO NOT EDIT.

package performancecontrolkit

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CLPCPolicyInterface] class.
var (
	_CLPCPolicyInterfaceClass     CLPCPolicyInterfaceClass
	_CLPCPolicyInterfaceClassOnce sync.Once
)

func getCLPCPolicyInterfaceClass() CLPCPolicyInterfaceClass {
	_CLPCPolicyInterfaceClassOnce.Do(func() {
		_CLPCPolicyInterfaceClass = CLPCPolicyInterfaceClass{class: objc.GetClass("CLPCPolicyInterface")}
	})
	return _CLPCPolicyInterfaceClass
}

// GetCLPCPolicyInterfaceClass returns the class object for CLPCPolicyInterface.
func GetCLPCPolicyInterfaceClass() CLPCPolicyInterfaceClass {
	return getCLPCPolicyInterfaceClass()
}

type CLPCPolicyInterfaceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CLPCPolicyInterfaceClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CLPCPolicyInterfaceClass) Alloc() CLPCPolicyInterface {
	rv := objc.SendIfResponds[CLPCPolicyInterface](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

type CLPCPolicyInterface struct {
	objectivec.Object
}

// CLPCPolicyInterfaceFromID constructs a [CLPCPolicyInterface] from an objc.ID.
func CLPCPolicyInterfaceFromID(id objc.ID) CLPCPolicyInterface {
	return CLPCPolicyInterface{objectivec.Object{ID: id}}
}

// Ensure CLPCPolicyInterface implements ICLPCPolicyInterface.
var _ ICLPCPolicyInterface = CLPCPolicyInterface{}

// An interface definition for the [CLPCPolicyInterface] class.
type ICLPCPolicyInterface interface {
	objectivec.IObject
}

// Init initializes the instance.
func (c CLPCPolicyInterface) Init() CLPCPolicyInterface {
	rv := objc.SendIfResponds[CLPCPolicyInterface](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CLPCPolicyInterface) Autorelease() CLPCPolicyInterface {
	rv := objc.SendIfResponds[CLPCPolicyInterface](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCLPCPolicyInterface creates a new CLPCPolicyInterface instance.
func NewCLPCPolicyInterface() CLPCPolicyInterface {
	class := getCLPCPolicyInterfaceClass()
	rv := objc.SendIfResponds[CLPCPolicyInterface](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_CLPCPolicyInterfaceClass CLPCPolicyInterfaceClass) CreateClient(client []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_CLPCPolicyInterfaceClass.class), objc.Sel("createClient:"), objectivec.IObjectSliceToNSArray(client))
	return objectivec.Object{ID: rv}
}
