// Code generated from Apple documentation for espresso. DO NOT EDIT.

package espresso

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [EspressoDataFrameStorageExecutor] class.
var (
	_EspressoDataFrameStorageExecutorClass     EspressoDataFrameStorageExecutorClass
	_EspressoDataFrameStorageExecutorClassOnce sync.Once
)

func getEspressoDataFrameStorageExecutorClass() EspressoDataFrameStorageExecutorClass {
	_EspressoDataFrameStorageExecutorClassOnce.Do(func() {
		_EspressoDataFrameStorageExecutorClass = EspressoDataFrameStorageExecutorClass{class: objc.GetClass("EspressoDataFrameStorageExecutor")}
	})
	return _EspressoDataFrameStorageExecutorClass
}

// GetEspressoDataFrameStorageExecutorClass returns the class object for EspressoDataFrameStorageExecutor.
func GetEspressoDataFrameStorageExecutorClass() EspressoDataFrameStorageExecutorClass {
	return getEspressoDataFrameStorageExecutorClass()
}

type EspressoDataFrameStorageExecutorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ec EspressoDataFrameStorageExecutorClass) Class() objc.Class {
	return ec.class
}

// Alloc allocates memory for a new instance of the class.
func (ec EspressoDataFrameStorageExecutorClass) Alloc() EspressoDataFrameStorageExecutor {
	rv := objc.SendIfResponds[EspressoDataFrameStorageExecutor](objc.ID(ec.class), objc.Sel("alloc"))
	return rv
}

type EspressoDataFrameStorageExecutor struct {
	objectivec.Object
}

// EspressoDataFrameStorageExecutorFromID constructs a [EspressoDataFrameStorageExecutor] from an objc.ID.
func EspressoDataFrameStorageExecutorFromID(id objc.ID) EspressoDataFrameStorageExecutor {
	return EspressoDataFrameStorageExecutor{objectivec.Object{ID: id}}
}

// Ensure EspressoDataFrameStorageExecutor implements IEspressoDataFrameStorageExecutor.
var _ IEspressoDataFrameStorageExecutor = EspressoDataFrameStorageExecutor{}

// An interface definition for the [EspressoDataFrameStorageExecutor] class.
type IEspressoDataFrameStorageExecutor interface {
	objectivec.IObject
}

// Init initializes the instance.
func (e EspressoDataFrameStorageExecutor) Init() EspressoDataFrameStorageExecutor {
	rv := objc.SendIfResponds[EspressoDataFrameStorageExecutor](e.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (e EspressoDataFrameStorageExecutor) Autorelease() EspressoDataFrameStorageExecutor {
	rv := objc.SendIfResponds[EspressoDataFrameStorageExecutor](e.ID, objc.Sel("autorelease"))
	return rv
}

// NewEspressoDataFrameStorageExecutor creates a new EspressoDataFrameStorageExecutor instance.
func NewEspressoDataFrameStorageExecutor() EspressoDataFrameStorageExecutor {
	class := getEspressoDataFrameStorageExecutorClass()
	rv := objc.SendIfResponds[EspressoDataFrameStorageExecutor](objc.ID(class.class), objc.Sel("new"))
	return rv
}
