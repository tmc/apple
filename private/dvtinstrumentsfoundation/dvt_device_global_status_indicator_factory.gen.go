// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DVTDeviceGlobalStatusIndicatorFactory] class.
var (
	_DVTDeviceGlobalStatusIndicatorFactoryClass     DVTDeviceGlobalStatusIndicatorFactoryClass
	_DVTDeviceGlobalStatusIndicatorFactoryClassOnce sync.Once
)

func getDVTDeviceGlobalStatusIndicatorFactoryClass() DVTDeviceGlobalStatusIndicatorFactoryClass {
	_DVTDeviceGlobalStatusIndicatorFactoryClassOnce.Do(func() {
		_DVTDeviceGlobalStatusIndicatorFactoryClass = DVTDeviceGlobalStatusIndicatorFactoryClass{class: objc.GetClass("DVTDeviceGlobalStatusIndicatorFactory")}
	})
	return _DVTDeviceGlobalStatusIndicatorFactoryClass
}

// GetDVTDeviceGlobalStatusIndicatorFactoryClass returns the class object for DVTDeviceGlobalStatusIndicatorFactory.
func GetDVTDeviceGlobalStatusIndicatorFactoryClass() DVTDeviceGlobalStatusIndicatorFactoryClass {
	return getDVTDeviceGlobalStatusIndicatorFactoryClass()
}

type DVTDeviceGlobalStatusIndicatorFactoryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DVTDeviceGlobalStatusIndicatorFactoryClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DVTDeviceGlobalStatusIndicatorFactoryClass) Alloc() DVTDeviceGlobalStatusIndicatorFactory {
	rv := objc.SendIfResponds[DVTDeviceGlobalStatusIndicatorFactory](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DVTDeviceGlobalStatusIndicatorFactory struct {
	objectivec.Object
}

// DVTDeviceGlobalStatusIndicatorFactoryFromID constructs a [DVTDeviceGlobalStatusIndicatorFactory] from an objc.ID.
func DVTDeviceGlobalStatusIndicatorFactoryFromID(id objc.ID) DVTDeviceGlobalStatusIndicatorFactory {
	return DVTDeviceGlobalStatusIndicatorFactory{objectivec.Object{ID: id}}
}

// Ensure DVTDeviceGlobalStatusIndicatorFactory implements IDVTDeviceGlobalStatusIndicatorFactory.
var _ IDVTDeviceGlobalStatusIndicatorFactory = DVTDeviceGlobalStatusIndicatorFactory{}

// An interface definition for the [DVTDeviceGlobalStatusIndicatorFactory] class.
type IDVTDeviceGlobalStatusIndicatorFactory interface {
	objectivec.IObject
}

// Init initializes the instance.
func (d DVTDeviceGlobalStatusIndicatorFactory) Init() DVTDeviceGlobalStatusIndicatorFactory {
	rv := objc.SendIfResponds[DVTDeviceGlobalStatusIndicatorFactory](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DVTDeviceGlobalStatusIndicatorFactory) Autorelease() DVTDeviceGlobalStatusIndicatorFactory {
	rv := objc.SendIfResponds[DVTDeviceGlobalStatusIndicatorFactory](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDVTDeviceGlobalStatusIndicatorFactory creates a new DVTDeviceGlobalStatusIndicatorFactory instance.
func NewDVTDeviceGlobalStatusIndicatorFactory() DVTDeviceGlobalStatusIndicatorFactory {
	class := getDVTDeviceGlobalStatusIndicatorFactoryClass()
	rv := objc.SendIfResponds[DVTDeviceGlobalStatusIndicatorFactory](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_DVTDeviceGlobalStatusIndicatorFactoryClass DVTDeviceGlobalStatusIndicatorFactoryClass) DeviceStatusIndicatorWithConfigurationStoppedByUserBlock(configuration objectivec.IObject, block VoidHandler) objectivec.IObject {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DVTDeviceGlobalStatusIndicatorFactoryClass.class), objc.Sel("deviceStatusIndicatorWithConfiguration:stoppedByUserBlock:"), configuration, _block1)
	return objectivec.Object{ID: rv}
}

// DeviceStatusIndicatorWithConfigurationStoppedByUserBlockSync is a synchronous wrapper around [DVTDeviceGlobalStatusIndicatorFactory.DeviceStatusIndicatorWithConfigurationStoppedByUserBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (dc DVTDeviceGlobalStatusIndicatorFactoryClass) DeviceStatusIndicatorWithConfigurationStoppedByUserBlockSync(ctx context.Context, configuration objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	dc.DeviceStatusIndicatorWithConfigurationStoppedByUserBlock(configuration, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
