// Code generated from Apple documentation for signpostcollection. DO NOT EDIT.

package signpostcollection

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/private/signpostsupport"
)

// The class instance for the [SignpostSerializationFilterConfiguration] class.
var (
	_SignpostSerializationFilterConfigurationClass     SignpostSerializationFilterConfigurationClass
	_SignpostSerializationFilterConfigurationClassOnce sync.Once
)

func getSignpostSerializationFilterConfigurationClass() SignpostSerializationFilterConfigurationClass {
	_SignpostSerializationFilterConfigurationClassOnce.Do(func() {
		_SignpostSerializationFilterConfigurationClass = SignpostSerializationFilterConfigurationClass{class: objc.GetClass("SignpostSerializationFilterConfiguration")}
	})
	return _SignpostSerializationFilterConfigurationClass
}

// GetSignpostSerializationFilterConfigurationClass returns the class object for SignpostSerializationFilterConfiguration.
func GetSignpostSerializationFilterConfigurationClass() SignpostSerializationFilterConfigurationClass {
	return getSignpostSerializationFilterConfigurationClass()
}

type SignpostSerializationFilterConfigurationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSerializationFilterConfigurationClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSerializationFilterConfigurationClass) Alloc() SignpostSerializationFilterConfiguration {
	rv := objc.SendIfResponds[SignpostSerializationFilterConfiguration](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostSerializationFilterConfiguration.PidFilter]
//   - [SignpostSerializationFilterConfiguration.SetPidFilter]
//   - [SignpostSerializationFilterConfiguration.ProcessNameFilter]
//   - [SignpostSerializationFilterConfiguration.SetProcessNameFilter]
//   - [SignpostSerializationFilterConfiguration.SubsystemCategoryFilter]
//   - [SignpostSerializationFilterConfiguration.SetSubsystemCategoryFilter]
//   - [SignpostSerializationFilterConfiguration.UniquePidFilter]
//   - [SignpostSerializationFilterConfiguration.SetUniquePidFilter]
type SignpostSerializationFilterConfiguration struct {
	objectivec.Object
}

// SignpostSerializationFilterConfigurationFromID constructs a [SignpostSerializationFilterConfiguration] from an objc.ID.
func SignpostSerializationFilterConfigurationFromID(id objc.ID) SignpostSerializationFilterConfiguration {
	return SignpostSerializationFilterConfiguration{objectivec.Object{ID: id}}
}

// Ensure SignpostSerializationFilterConfiguration implements ISignpostSerializationFilterConfiguration.
var _ ISignpostSerializationFilterConfiguration = SignpostSerializationFilterConfiguration{}

// An interface definition for the [SignpostSerializationFilterConfiguration] class.
//
// # Methods
//
//   - [ISignpostSerializationFilterConfiguration.PidFilter]
//   - [ISignpostSerializationFilterConfiguration.SetPidFilter]
//   - [ISignpostSerializationFilterConfiguration.ProcessNameFilter]
//   - [ISignpostSerializationFilterConfiguration.SetProcessNameFilter]
//   - [ISignpostSerializationFilterConfiguration.SubsystemCategoryFilter]
//   - [ISignpostSerializationFilterConfiguration.SetSubsystemCategoryFilter]
//   - [ISignpostSerializationFilterConfiguration.UniquePidFilter]
//   - [ISignpostSerializationFilterConfiguration.SetUniquePidFilter]
type ISignpostSerializationFilterConfiguration interface {
	objectivec.IObject

	// Topic: Methods

	PidFilter() signpostsupport.SignpostSupportPIDFilter
	SetPidFilter(value signpostsupport.SignpostSupportPIDFilter)
	ProcessNameFilter() signpostsupport.SignpostSupportExactProcessNameFilter
	SetProcessNameFilter(value signpostsupport.SignpostSupportExactProcessNameFilter)
	SubsystemCategoryFilter() signpostsupport.SignpostSupportSubsystemCategoryFilter
	SetSubsystemCategoryFilter(value signpostsupport.SignpostSupportSubsystemCategoryFilter)
	UniquePidFilter() signpostsupport.SignpostSupportUniquePIDFilter
	SetUniquePidFilter(value signpostsupport.SignpostSupportUniquePIDFilter)
}

// Init initializes the instance.
func (s SignpostSerializationFilterConfiguration) Init() SignpostSerializationFilterConfiguration {
	rv := objc.SendIfResponds[SignpostSerializationFilterConfiguration](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSerializationFilterConfiguration) Autorelease() SignpostSerializationFilterConfiguration {
	rv := objc.SendIfResponds[SignpostSerializationFilterConfiguration](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSerializationFilterConfiguration creates a new SignpostSerializationFilterConfiguration instance.
func NewSignpostSerializationFilterConfiguration() SignpostSerializationFilterConfiguration {
	class := getSignpostSerializationFilterConfigurationClass()
	rv := objc.SendIfResponds[SignpostSerializationFilterConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SignpostSerializationFilterConfiguration) PidFilter() signpostsupport.SignpostSupportPIDFilter {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("pidFilter"))
	return signpostsupport.SignpostSupportPIDFilterFromID(objc.ID(rv))
}
func (s SignpostSerializationFilterConfiguration) SetPidFilter(value signpostsupport.SignpostSupportPIDFilter) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setPidFilter:"), value)
}
func (s SignpostSerializationFilterConfiguration) ProcessNameFilter() signpostsupport.SignpostSupportExactProcessNameFilter {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processNameFilter"))
	return signpostsupport.SignpostSupportExactProcessNameFilterFromID(objc.ID(rv))
}
func (s SignpostSerializationFilterConfiguration) SetProcessNameFilter(value signpostsupport.SignpostSupportExactProcessNameFilter) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setProcessNameFilter:"), value)
}
func (s SignpostSerializationFilterConfiguration) SubsystemCategoryFilter() signpostsupport.SignpostSupportSubsystemCategoryFilter {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("subsystemCategoryFilter"))
	return signpostsupport.SignpostSupportSubsystemCategoryFilterFromID(objc.ID(rv))
}
func (s SignpostSerializationFilterConfiguration) SetSubsystemCategoryFilter(value signpostsupport.SignpostSupportSubsystemCategoryFilter) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSubsystemCategoryFilter:"), value)
}
func (s SignpostSerializationFilterConfiguration) UniquePidFilter() signpostsupport.SignpostSupportUniquePIDFilter {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("uniquePidFilter"))
	return signpostsupport.SignpostSupportUniquePIDFilterFromID(objc.ID(rv))
}
func (s SignpostSerializationFilterConfiguration) SetUniquePidFilter(value signpostsupport.SignpostSupportUniquePIDFilter) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setUniquePidFilter:"), value)
}
