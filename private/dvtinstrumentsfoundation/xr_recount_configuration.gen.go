// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [XRRecountConfiguration] class.
var (
	_XRRecountConfigurationClass     XRRecountConfigurationClass
	_XRRecountConfigurationClassOnce sync.Once
)

func getXRRecountConfigurationClass() XRRecountConfigurationClass {
	_XRRecountConfigurationClassOnce.Do(func() {
		_XRRecountConfigurationClass = XRRecountConfigurationClass{class: objc.GetClass("XRRecountConfiguration")}
	})
	return _XRRecountConfigurationClass
}

// GetXRRecountConfigurationClass returns the class object for XRRecountConfiguration.
func GetXRRecountConfigurationClass() XRRecountConfigurationClass {
	return getXRRecountConfigurationClass()
}

type XRRecountConfigurationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (xc XRRecountConfigurationClass) Class() objc.Class {
	return xc.class
}

// Alloc allocates memory for a new instance of the class.
func (xc XRRecountConfigurationClass) Alloc() XRRecountConfiguration {
	rv := objc.SendIfResponds[XRRecountConfiguration](objc.ID(xc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [XRRecountConfiguration.AnalysisMode]
//   - [XRRecountConfiguration.CountingLevelDescription]
//   - [XRRecountConfiguration.CountingMode]
//   - [XRRecountConfiguration.EncodeWithCoder]
//   - [XRRecountConfiguration.InitFromAttribute]
//   - [XRRecountConfiguration.InitWithAnalysisModeCountingModeCountingLevelDescription]
//   - [XRRecountConfiguration.InitWithCoder]
type XRRecountConfiguration struct {
	objectivec.Object
}

// XRRecountConfigurationFromID constructs a [XRRecountConfiguration] from an objc.ID.
func XRRecountConfigurationFromID(id objc.ID) XRRecountConfiguration {
	return XRRecountConfiguration{objectivec.Object{ID: id}}
}

// Ensure XRRecountConfiguration implements IXRRecountConfiguration.
var _ IXRRecountConfiguration = XRRecountConfiguration{}

// An interface definition for the [XRRecountConfiguration] class.
//
// # Methods
//
//   - [IXRRecountConfiguration.AnalysisMode]
//   - [IXRRecountConfiguration.CountingLevelDescription]
//   - [IXRRecountConfiguration.CountingMode]
//   - [IXRRecountConfiguration.EncodeWithCoder]
//   - [IXRRecountConfiguration.InitFromAttribute]
//   - [IXRRecountConfiguration.InitWithAnalysisModeCountingModeCountingLevelDescription]
//   - [IXRRecountConfiguration.InitWithCoder]
type IXRRecountConfiguration interface {
	objectivec.IObject

	// Topic: Methods

	AnalysisMode() string
	CountingLevelDescription() string
	CountingMode() string
	EncodeWithCoder(coder foundation.INSCoder)
	InitFromAttribute(attribute objectivec.IObject) XRRecountConfiguration
	InitWithAnalysisModeCountingModeCountingLevelDescription(mode objectivec.IObject, mode2 objectivec.IObject, description objectivec.IObject) XRRecountConfiguration
	InitWithCoder(coder foundation.INSCoder) XRRecountConfiguration
}

// Init initializes the instance.
func (x XRRecountConfiguration) Init() XRRecountConfiguration {
	rv := objc.SendIfResponds[XRRecountConfiguration](x.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (x XRRecountConfiguration) Autorelease() XRRecountConfiguration {
	rv := objc.SendIfResponds[XRRecountConfiguration](x.ID, objc.Sel("autorelease"))
	return rv
}

// NewXRRecountConfiguration creates a new XRRecountConfiguration instance.
func NewXRRecountConfiguration() XRRecountConfiguration {
	class := getXRRecountConfigurationClass()
	rv := objc.SendIfResponds[XRRecountConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewXRRecountConfigurationFromAttribute(attribute objectivec.IObject) XRRecountConfiguration {
	instance := getXRRecountConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initFromAttribute:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return XRRecountConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initFromAttribute:"), attribute)
	return XRRecountConfigurationFromID(rv)
}

func NewXRRecountConfigurationWithAnalysisModeCountingModeCountingLevelDescription(mode objectivec.IObject, mode2 objectivec.IObject, description objectivec.IObject) XRRecountConfiguration {
	instance := getXRRecountConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithAnalysisMode:countingMode:countingLevelDescription:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return XRRecountConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithAnalysisMode:countingMode:countingLevelDescription:"), mode, mode2, description)
	return XRRecountConfigurationFromID(rv)
}

func NewXRRecountConfigurationWithCoder(coder objectivec.IObject) XRRecountConfiguration {
	instance := getXRRecountConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return XRRecountConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return XRRecountConfigurationFromID(rv)
}

func (x XRRecountConfiguration) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (x XRRecountConfiguration) InitFromAttribute(attribute objectivec.IObject) XRRecountConfiguration {
	rv := objc.SendIfResponds[XRRecountConfiguration](x.ID, objc.Sel("initFromAttribute:"), attribute)
	return rv
}
func (x XRRecountConfiguration) InitWithAnalysisModeCountingModeCountingLevelDescription(mode objectivec.IObject, mode2 objectivec.IObject, description objectivec.IObject) XRRecountConfiguration {
	rv := objc.SendIfResponds[XRRecountConfiguration](x.ID, objc.Sel("initWithAnalysisMode:countingMode:countingLevelDescription:"), mode, mode2, description)
	return rv
}
func (x XRRecountConfiguration) InitWithCoder(coder foundation.INSCoder) XRRecountConfiguration {
	rv := objc.SendIfResponds[XRRecountConfiguration](x.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_XRRecountConfigurationClass XRRecountConfigurationClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_XRRecountConfigurationClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (x XRRecountConfiguration) AnalysisMode() string {
	rv := objc.SendIfResponds[objc.ID](x.ID, objc.Sel("analysisMode"))
	return foundation.NSStringFromID(rv).String()
}
func (x XRRecountConfiguration) CountingLevelDescription() string {
	rv := objc.SendIfResponds[objc.ID](x.ID, objc.Sel("countingLevelDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (x XRRecountConfiguration) CountingMode() string {
	rv := objc.SendIfResponds[objc.ID](x.ID, objc.Sel("countingMode"))
	return foundation.NSStringFromID(rv).String()
}
