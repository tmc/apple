// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DVTDeviceGlobalStatusIndicatorConfiguration] class.
var (
	_DVTDeviceGlobalStatusIndicatorConfigurationClass     DVTDeviceGlobalStatusIndicatorConfigurationClass
	_DVTDeviceGlobalStatusIndicatorConfigurationClassOnce sync.Once
)

func getDVTDeviceGlobalStatusIndicatorConfigurationClass() DVTDeviceGlobalStatusIndicatorConfigurationClass {
	_DVTDeviceGlobalStatusIndicatorConfigurationClassOnce.Do(func() {
		_DVTDeviceGlobalStatusIndicatorConfigurationClass = DVTDeviceGlobalStatusIndicatorConfigurationClass{class: objc.GetClass("DVTDeviceGlobalStatusIndicatorConfiguration")}
	})
	return _DVTDeviceGlobalStatusIndicatorConfigurationClass
}

// GetDVTDeviceGlobalStatusIndicatorConfigurationClass returns the class object for DVTDeviceGlobalStatusIndicatorConfiguration.
func GetDVTDeviceGlobalStatusIndicatorConfigurationClass() DVTDeviceGlobalStatusIndicatorConfigurationClass {
	return getDVTDeviceGlobalStatusIndicatorConfigurationClass()
}

type DVTDeviceGlobalStatusIndicatorConfigurationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DVTDeviceGlobalStatusIndicatorConfigurationClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DVTDeviceGlobalStatusIndicatorConfigurationClass) Alloc() DVTDeviceGlobalStatusIndicatorConfiguration {
	rv := objc.SendIfResponds[DVTDeviceGlobalStatusIndicatorConfiguration](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DVTDeviceGlobalStatusIndicatorConfiguration.InformationText]
//   - [DVTDeviceGlobalStatusIndicatorConfiguration.Title]
//   - [DVTDeviceGlobalStatusIndicatorConfiguration.InitWithTitleInformationText]
type DVTDeviceGlobalStatusIndicatorConfiguration struct {
	objectivec.Object
}

// DVTDeviceGlobalStatusIndicatorConfigurationFromID constructs a [DVTDeviceGlobalStatusIndicatorConfiguration] from an objc.ID.
func DVTDeviceGlobalStatusIndicatorConfigurationFromID(id objc.ID) DVTDeviceGlobalStatusIndicatorConfiguration {
	return DVTDeviceGlobalStatusIndicatorConfiguration{objectivec.Object{ID: id}}
}

// Ensure DVTDeviceGlobalStatusIndicatorConfiguration implements IDVTDeviceGlobalStatusIndicatorConfiguration.
var _ IDVTDeviceGlobalStatusIndicatorConfiguration = DVTDeviceGlobalStatusIndicatorConfiguration{}

// An interface definition for the [DVTDeviceGlobalStatusIndicatorConfiguration] class.
//
// # Methods
//
//   - [IDVTDeviceGlobalStatusIndicatorConfiguration.InformationText]
//   - [IDVTDeviceGlobalStatusIndicatorConfiguration.Title]
//   - [IDVTDeviceGlobalStatusIndicatorConfiguration.InitWithTitleInformationText]
type IDVTDeviceGlobalStatusIndicatorConfiguration interface {
	objectivec.IObject

	// Topic: Methods

	InformationText() string
	Title() string
	InitWithTitleInformationText(title objectivec.IObject, text objectivec.IObject) DVTDeviceGlobalStatusIndicatorConfiguration
}

// Init initializes the instance.
func (d DVTDeviceGlobalStatusIndicatorConfiguration) Init() DVTDeviceGlobalStatusIndicatorConfiguration {
	rv := objc.SendIfResponds[DVTDeviceGlobalStatusIndicatorConfiguration](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DVTDeviceGlobalStatusIndicatorConfiguration) Autorelease() DVTDeviceGlobalStatusIndicatorConfiguration {
	rv := objc.SendIfResponds[DVTDeviceGlobalStatusIndicatorConfiguration](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDVTDeviceGlobalStatusIndicatorConfiguration creates a new DVTDeviceGlobalStatusIndicatorConfiguration instance.
func NewDVTDeviceGlobalStatusIndicatorConfiguration() DVTDeviceGlobalStatusIndicatorConfiguration {
	class := getDVTDeviceGlobalStatusIndicatorConfigurationClass()
	rv := objc.SendIfResponds[DVTDeviceGlobalStatusIndicatorConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVTDeviceGlobalStatusIndicatorConfigurationWithTitleInformationText(title objectivec.IObject, text objectivec.IObject) DVTDeviceGlobalStatusIndicatorConfiguration {
	instance := getDVTDeviceGlobalStatusIndicatorConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTitle:informationText:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DVTDeviceGlobalStatusIndicatorConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTitle:informationText:"), title, text)
	return DVTDeviceGlobalStatusIndicatorConfigurationFromID(rv)
}

func (d DVTDeviceGlobalStatusIndicatorConfiguration) InitWithTitleInformationText(title objectivec.IObject, text objectivec.IObject) DVTDeviceGlobalStatusIndicatorConfiguration {
	rv := objc.SendIfResponds[DVTDeviceGlobalStatusIndicatorConfiguration](d.ID, objc.Sel("initWithTitle:informationText:"), title, text)
	return rv
}

func (d DVTDeviceGlobalStatusIndicatorConfiguration) InformationText() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("informationText"))
	return foundation.NSStringFromID(rv).String()
}
func (d DVTDeviceGlobalStatusIndicatorConfiguration) Title() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("title"))
	return foundation.NSStringFromID(rv).String()
}
