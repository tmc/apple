// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PPSCoreUtilities] class.
var (
	_PPSCoreUtilitiesClass     PPSCoreUtilitiesClass
	_PPSCoreUtilitiesClassOnce sync.Once
)

func getPPSCoreUtilitiesClass() PPSCoreUtilitiesClass {
	_PPSCoreUtilitiesClassOnce.Do(func() {
		_PPSCoreUtilitiesClass = PPSCoreUtilitiesClass{class: objc.GetClass("PPSCoreUtilities")}
	})
	return _PPSCoreUtilitiesClass
}

// GetPPSCoreUtilitiesClass returns the class object for PPSCoreUtilities.
func GetPPSCoreUtilitiesClass() PPSCoreUtilitiesClass {
	return getPPSCoreUtilitiesClass()
}

type PPSCoreUtilitiesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PPSCoreUtilitiesClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PPSCoreUtilitiesClass) Alloc() PPSCoreUtilities {
	rv := objc.SendIfResponds[PPSCoreUtilities](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

type PPSCoreUtilities struct {
	objectivec.Object
}

// PPSCoreUtilitiesFromID constructs a [PPSCoreUtilities] from an objc.ID.
func PPSCoreUtilitiesFromID(id objc.ID) PPSCoreUtilities {
	return PPSCoreUtilities{objectivec.Object{ID: id}}
}

// Ensure PPSCoreUtilities implements IPPSCoreUtilities.
var _ IPPSCoreUtilities = PPSCoreUtilities{}

// An interface definition for the [PPSCoreUtilities] class.
type IPPSCoreUtilities interface {
	objectivec.IObject
}

// Init initializes the instance.
func (p PPSCoreUtilities) Init() PPSCoreUtilities {
	rv := objc.SendIfResponds[PPSCoreUtilities](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PPSCoreUtilities) Autorelease() PPSCoreUtilities {
	rv := objc.SendIfResponds[PPSCoreUtilities](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPPSCoreUtilities creates a new PPSCoreUtilities instance.
func NewPPSCoreUtilities() PPSCoreUtilities {
	class := getPPSCoreUtilitiesClass()
	rv := objc.SendIfResponds[PPSCoreUtilities](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_PPSCoreUtilitiesClass PPSCoreUtilitiesClass) DeviceCapabilityMapping() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSCoreUtilitiesClass.class), objc.Sel("deviceCapabilityMapping"))
	return objectivec.Object{ID: rv}
}
func (_PPSCoreUtilitiesClass PPSCoreUtilitiesClass) GetAllowlist() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSCoreUtilitiesClass.class), objc.Sel("getAllowlist"))
	return objectivec.Object{ID: rv}
}
func (_PPSCoreUtilitiesClass PPSCoreUtilitiesClass) GetPrivacyAllowlist() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSCoreUtilitiesClass.class), objc.Sel("getPrivacyAllowlist"))
	return objectivec.Object{ID: rv}
}
func (_PPSCoreUtilitiesClass PPSCoreUtilitiesClass) GetTestAllowlist() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSCoreUtilitiesClass.class), objc.Sel("getTestAllowlist"))
	return objectivec.Object{ID: rv}
}
func (_PPSCoreUtilitiesClass PPSCoreUtilitiesClass) HasCapability(capability int32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PPSCoreUtilitiesClass.class), objc.Sel("hasCapability:"), capability)
	return rv
}
func (_PPSCoreUtilitiesClass PPSCoreUtilitiesClass) IsAllowedMetric(metric objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PPSCoreUtilitiesClass.class), objc.Sel("isAllowedMetric:"), metric)
	return rv
}
func (_PPSCoreUtilitiesClass PPSCoreUtilitiesClass) IsAllowedPopulation(population int32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PPSCoreUtilitiesClass.class), objc.Sel("isAllowedPopulation:"), population)
	return rv
}
func (_PPSCoreUtilitiesClass PPSCoreUtilitiesClass) IsAllowedSubsystem(subsystem objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PPSCoreUtilitiesClass.class), objc.Sel("isAllowedSubsystem:"), subsystem)
	return rv
}
func (_PPSCoreUtilitiesClass PPSCoreUtilitiesClass) IsAllowedSubsystemCategory(subsystem objectivec.IObject, category objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PPSCoreUtilitiesClass.class), objc.Sel("isAllowedSubsystem:category:"), subsystem, category)
	return rv
}
func (_PPSCoreUtilitiesClass PPSCoreUtilitiesClass) IsPrivacySensitive(sensitive objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PPSCoreUtilitiesClass.class), objc.Sel("isPrivacySensitive:"), sensitive)
	return rv
}
func (_PPSCoreUtilitiesClass PPSCoreUtilitiesClass) IsSetupAllowedForMetric(metric objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PPSCoreUtilitiesClass.class), objc.Sel("isSetupAllowedForMetric:"), metric)
	return rv
}
func (_PPSCoreUtilitiesClass PPSCoreUtilitiesClass) IsValidModeForMetric(metric objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PPSCoreUtilitiesClass.class), objc.Sel("isValidModeForMetric:"), metric)
	return rv
}
func (_PPSCoreUtilitiesClass PPSCoreUtilitiesClass) Md5Hash(hash objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSCoreUtilitiesClass.class), objc.Sel("md5Hash:"), hash)
	return objectivec.Object{ID: rv}
}
func (_PPSCoreUtilitiesClass PPSCoreUtilitiesClass) MergeNestedDictionaryWithDict(dictionary objectivec.IObject, dict objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSCoreUtilitiesClass.class), objc.Sel("mergeNestedDictionary:withDict:"), dictionary, dict)
	return objectivec.Object{ID: rv}
}
func (_PPSCoreUtilitiesClass PPSCoreUtilitiesClass) ShouldLogMetric(metric objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PPSCoreUtilitiesClass.class), objc.Sel("shouldLogMetric:"), metric)
	return rv
}
func (_PPSCoreUtilitiesClass PPSCoreUtilitiesClass) ShouldOverrideAllowlist(allowlist objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PPSCoreUtilitiesClass.class), objc.Sel("shouldOverrideAllowlist:"), allowlist)
	return rv
}
func (_PPSCoreUtilitiesClass PPSCoreUtilitiesClass) ShouldSetupMetric(metric objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PPSCoreUtilitiesClass.class), objc.Sel("shouldSetupMetric:"), metric)
	return rv
}
