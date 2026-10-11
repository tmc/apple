// Code generated from Apple documentation for performancecontrolkit. DO NOT EDIT.

package performancecontrolkit

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CLPCUtils] class.
var (
	_CLPCUtilsClass     CLPCUtilsClass
	_CLPCUtilsClassOnce sync.Once
)

func getCLPCUtilsClass() CLPCUtilsClass {
	_CLPCUtilsClassOnce.Do(func() {
		_CLPCUtilsClass = CLPCUtilsClass{class: objc.GetClass("CLPCUtils")}
	})
	return _CLPCUtilsClass
}

// GetCLPCUtilsClass returns the class object for CLPCUtils.
func GetCLPCUtilsClass() CLPCUtilsClass {
	return getCLPCUtilsClass()
}

type CLPCUtilsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CLPCUtilsClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CLPCUtilsClass) Alloc() CLPCUtils {
	rv := objc.SendIfResponds[CLPCUtils](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

type CLPCUtils struct {
	objectivec.Object
}

// CLPCUtilsFromID constructs a [CLPCUtils] from an objc.ID.
func CLPCUtilsFromID(id objc.ID) CLPCUtils {
	return CLPCUtils{objectivec.Object{ID: id}}
}

// Ensure CLPCUtils implements ICLPCUtils.
var _ ICLPCUtils = CLPCUtils{}

// An interface definition for the [CLPCUtils] class.
type ICLPCUtils interface {
	objectivec.IObject
}

// Init initializes the instance.
func (c CLPCUtils) Init() CLPCUtils {
	rv := objc.SendIfResponds[CLPCUtils](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CLPCUtils) Autorelease() CLPCUtils {
	rv := objc.SendIfResponds[CLPCUtils](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCLPCUtils creates a new CLPCUtils instance.
func NewCLPCUtils() CLPCUtils {
	class := getCLPCUtilsClass()
	rv := objc.SendIfResponds[CLPCUtils](objc.ID(class.class), objc.Sel("new"))
	return rv
}
