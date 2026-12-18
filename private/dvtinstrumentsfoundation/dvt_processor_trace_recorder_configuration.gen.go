// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DVTProcessorTraceRecorderConfiguration] class.
var (
	_DVTProcessorTraceRecorderConfigurationClass     DVTProcessorTraceRecorderConfigurationClass
	_DVTProcessorTraceRecorderConfigurationClassOnce sync.Once
)

func getDVTProcessorTraceRecorderConfigurationClass() DVTProcessorTraceRecorderConfigurationClass {
	_DVTProcessorTraceRecorderConfigurationClassOnce.Do(func() {
		_DVTProcessorTraceRecorderConfigurationClass = DVTProcessorTraceRecorderConfigurationClass{class: objc.GetClass("DVTProcessorTraceRecorderConfiguration")}
	})
	return _DVTProcessorTraceRecorderConfigurationClass
}

// GetDVTProcessorTraceRecorderConfigurationClass returns the class object for DVTProcessorTraceRecorderConfiguration.
func GetDVTProcessorTraceRecorderConfigurationClass() DVTProcessorTraceRecorderConfigurationClass {
	return getDVTProcessorTraceRecorderConfigurationClass()
}

type DVTProcessorTraceRecorderConfigurationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DVTProcessorTraceRecorderConfigurationClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DVTProcessorTraceRecorderConfigurationClass) Alloc() DVTProcessorTraceRecorderConfiguration {
	rv := objc.SendIfResponds[DVTProcessorTraceRecorderConfiguration](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DVTProcessorTraceRecorderConfiguration.EncodeWithCoder]
//   - [DVTProcessorTraceRecorderConfiguration.InitWithCoder]
type DVTProcessorTraceRecorderConfiguration struct {
	objectivec.Object
}

// DVTProcessorTraceRecorderConfigurationFromID constructs a [DVTProcessorTraceRecorderConfiguration] from an objc.ID.
func DVTProcessorTraceRecorderConfigurationFromID(id objc.ID) DVTProcessorTraceRecorderConfiguration {
	return DVTProcessorTraceRecorderConfiguration{objectivec.Object{ID: id}}
}

// Ensure DVTProcessorTraceRecorderConfiguration implements IDVTProcessorTraceRecorderConfiguration.
var _ IDVTProcessorTraceRecorderConfiguration = DVTProcessorTraceRecorderConfiguration{}

// An interface definition for the [DVTProcessorTraceRecorderConfiguration] class.
//
// # Methods
//
//   - [IDVTProcessorTraceRecorderConfiguration.EncodeWithCoder]
//   - [IDVTProcessorTraceRecorderConfiguration.InitWithCoder]
type IDVTProcessorTraceRecorderConfiguration interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	InitWithCoder(coder foundation.INSCoder) DVTProcessorTraceRecorderConfiguration
}

// Init initializes the instance.
func (d DVTProcessorTraceRecorderConfiguration) Init() DVTProcessorTraceRecorderConfiguration {
	rv := objc.SendIfResponds[DVTProcessorTraceRecorderConfiguration](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DVTProcessorTraceRecorderConfiguration) Autorelease() DVTProcessorTraceRecorderConfiguration {
	rv := objc.SendIfResponds[DVTProcessorTraceRecorderConfiguration](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDVTProcessorTraceRecorderConfiguration creates a new DVTProcessorTraceRecorderConfiguration instance.
func NewDVTProcessorTraceRecorderConfiguration() DVTProcessorTraceRecorderConfiguration {
	class := getDVTProcessorTraceRecorderConfigurationClass()
	rv := objc.SendIfResponds[DVTProcessorTraceRecorderConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVTProcessorTraceRecorderConfigurationWithCoder(coder objectivec.IObject) DVTProcessorTraceRecorderConfiguration {
	instance := getDVTProcessorTraceRecorderConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DVTProcessorTraceRecorderConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DVTProcessorTraceRecorderConfigurationFromID(rv)
}

func (d DVTProcessorTraceRecorderConfiguration) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DVTProcessorTraceRecorderConfiguration) InitWithCoder(coder foundation.INSCoder) DVTProcessorTraceRecorderConfiguration {
	rv := objc.SendIfResponds[DVTProcessorTraceRecorderConfiguration](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_DVTProcessorTraceRecorderConfigurationClass DVTProcessorTraceRecorderConfigurationClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DVTProcessorTraceRecorderConfigurationClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
