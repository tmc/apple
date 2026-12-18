// Code generated from Apple documentation for performancetrace. DO NOT EDIT.

package performancetrace

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PTPassiveCollectionConfig] class.
var (
	_PTPassiveCollectionConfigClass     PTPassiveCollectionConfigClass
	_PTPassiveCollectionConfigClassOnce sync.Once
)

func getPTPassiveCollectionConfigClass() PTPassiveCollectionConfigClass {
	_PTPassiveCollectionConfigClassOnce.Do(func() {
		_PTPassiveCollectionConfigClass = PTPassiveCollectionConfigClass{class: objc.GetClass("PTPassiveCollectionConfig")}
	})
	return _PTPassiveCollectionConfigClass
}

// GetPTPassiveCollectionConfigClass returns the class object for PTPassiveCollectionConfig.
func GetPTPassiveCollectionConfigClass() PTPassiveCollectionConfigClass {
	return getPTPassiveCollectionConfigClass()
}

type PTPassiveCollectionConfigClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PTPassiveCollectionConfigClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PTPassiveCollectionConfigClass) Alloc() PTPassiveCollectionConfig {
	rv := objc.SendIfResponds[PTPassiveCollectionConfig](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PTPassiveCollectionConfig._hasLoggingCategory]
//   - [PTPassiveCollectionConfig._setLoggingCategoryEnabled]
//   - [PTPassiveCollectionConfig.AddDataSourceDataCategory]
//   - [PTPassiveCollectionConfig.CollectAppInFocus]
//   - [PTPassiveCollectionConfig.SetCollectAppInFocus]
//   - [PTPassiveCollectionConfig.CollectLoggingAppLaunch]
//   - [PTPassiveCollectionConfig.SetCollectLoggingAppLaunch]
//   - [PTPassiveCollectionConfig.CollectLoggingHangs]
//   - [PTPassiveCollectionConfig.SetCollectLoggingHangs]
//   - [PTPassiveCollectionConfig.CollectLoggingInteractionTracking]
//   - [PTPassiveCollectionConfig.SetCollectLoggingInteractionTracking]
//   - [PTPassiveCollectionConfig.CollectLoggingMetalFramePacing]
//   - [PTPassiveCollectionConfig.SetCollectLoggingMetalFramePacing]
//   - [PTPassiveCollectionConfig.CollectLoggingMetricKit]
//   - [PTPassiveCollectionConfig.SetCollectLoggingMetricKit]
//   - [PTPassiveCollectionConfig.CollectLoggingPerfPowerMetrics]
//   - [PTPassiveCollectionConfig.SetCollectLoggingPerfPowerMetrics]
//   - [PTPassiveCollectionConfig.CollectLoggingPointsOfInterest]
//   - [PTPassiveCollectionConfig.SetCollectLoggingPointsOfInterest]
//   - [PTPassiveCollectionConfig.CollectLoggingScrolling]
//   - [PTPassiveCollectionConfig.SetCollectLoggingScrolling]
//   - [PTPassiveCollectionConfig.CollectLoggingStateReporting]
//   - [PTPassiveCollectionConfig.SetCollectLoggingStateReporting]
//   - [PTPassiveCollectionConfig.CollectMicrostackshot]
//   - [PTPassiveCollectionConfig.SetCollectMicrostackshot]
//   - [PTPassiveCollectionConfig.ConfigForDataSource]
//   - [PTPassiveCollectionConfig.DictionaryRepresentation]
//   - [PTPassiveCollectionConfig.RemoveDataSourceDataCategory]
//   - [PTPassiveCollectionConfig.SetCollectionConfigForDataSource]
//   - [PTPassiveCollectionConfig.InitWithDictionary]
type PTPassiveCollectionConfig struct {
	objectivec.Object
}

// PTPassiveCollectionConfigFromID constructs a [PTPassiveCollectionConfig] from an objc.ID.
func PTPassiveCollectionConfigFromID(id objc.ID) PTPassiveCollectionConfig {
	return PTPassiveCollectionConfig{objectivec.Object{ID: id}}
}

// Ensure PTPassiveCollectionConfig implements IPTPassiveCollectionConfig.
var _ IPTPassiveCollectionConfig = PTPassiveCollectionConfig{}

// An interface definition for the [PTPassiveCollectionConfig] class.
//
// # Methods
//
//   - [IPTPassiveCollectionConfig._hasLoggingCategory]
//   - [IPTPassiveCollectionConfig._setLoggingCategoryEnabled]
//   - [IPTPassiveCollectionConfig.AddDataSourceDataCategory]
//   - [IPTPassiveCollectionConfig.CollectAppInFocus]
//   - [IPTPassiveCollectionConfig.SetCollectAppInFocus]
//   - [IPTPassiveCollectionConfig.CollectLoggingAppLaunch]
//   - [IPTPassiveCollectionConfig.SetCollectLoggingAppLaunch]
//   - [IPTPassiveCollectionConfig.CollectLoggingHangs]
//   - [IPTPassiveCollectionConfig.SetCollectLoggingHangs]
//   - [IPTPassiveCollectionConfig.CollectLoggingInteractionTracking]
//   - [IPTPassiveCollectionConfig.SetCollectLoggingInteractionTracking]
//   - [IPTPassiveCollectionConfig.CollectLoggingMetalFramePacing]
//   - [IPTPassiveCollectionConfig.SetCollectLoggingMetalFramePacing]
//   - [IPTPassiveCollectionConfig.CollectLoggingMetricKit]
//   - [IPTPassiveCollectionConfig.SetCollectLoggingMetricKit]
//   - [IPTPassiveCollectionConfig.CollectLoggingPerfPowerMetrics]
//   - [IPTPassiveCollectionConfig.SetCollectLoggingPerfPowerMetrics]
//   - [IPTPassiveCollectionConfig.CollectLoggingPointsOfInterest]
//   - [IPTPassiveCollectionConfig.SetCollectLoggingPointsOfInterest]
//   - [IPTPassiveCollectionConfig.CollectLoggingScrolling]
//   - [IPTPassiveCollectionConfig.SetCollectLoggingScrolling]
//   - [IPTPassiveCollectionConfig.CollectLoggingStateReporting]
//   - [IPTPassiveCollectionConfig.SetCollectLoggingStateReporting]
//   - [IPTPassiveCollectionConfig.CollectMicrostackshot]
//   - [IPTPassiveCollectionConfig.SetCollectMicrostackshot]
//   - [IPTPassiveCollectionConfig.ConfigForDataSource]
//   - [IPTPassiveCollectionConfig.DictionaryRepresentation]
//   - [IPTPassiveCollectionConfig.RemoveDataSourceDataCategory]
//   - [IPTPassiveCollectionConfig.SetCollectionConfigForDataSource]
//   - [IPTPassiveCollectionConfig.InitWithDictionary]
type IPTPassiveCollectionConfig interface {
	objectivec.IObject

	// Topic: Methods

	_hasLoggingCategory(category objectivec.IObject) bool
	_setLoggingCategoryEnabled(category objectivec.IObject, enabled bool)
	AddDataSourceDataCategory(source objectivec.IObject, category objectivec.IObject)
	CollectAppInFocus() bool
	SetCollectAppInFocus(value bool)
	CollectLoggingAppLaunch() bool
	SetCollectLoggingAppLaunch(value bool)
	CollectLoggingHangs() bool
	SetCollectLoggingHangs(value bool)
	CollectLoggingInteractionTracking() bool
	SetCollectLoggingInteractionTracking(value bool)
	CollectLoggingMetalFramePacing() bool
	SetCollectLoggingMetalFramePacing(value bool)
	CollectLoggingMetricKit() bool
	SetCollectLoggingMetricKit(value bool)
	CollectLoggingPerfPowerMetrics() bool
	SetCollectLoggingPerfPowerMetrics(value bool)
	CollectLoggingPointsOfInterest() bool
	SetCollectLoggingPointsOfInterest(value bool)
	CollectLoggingScrolling() bool
	SetCollectLoggingScrolling(value bool)
	CollectLoggingStateReporting() bool
	SetCollectLoggingStateReporting(value bool)
	CollectMicrostackshot() bool
	SetCollectMicrostackshot(value bool)
	ConfigForDataSource(source objectivec.IObject) objectivec.IObject
	DictionaryRepresentation() objectivec.IObject
	RemoveDataSourceDataCategory(source objectivec.IObject, category objectivec.IObject)
	SetCollectionConfigForDataSource(config objectivec.IObject, source objectivec.IObject)
	InitWithDictionary(dictionary objectivec.IObject) PTPassiveCollectionConfig
}

// Init initializes the instance.
func (p PTPassiveCollectionConfig) Init() PTPassiveCollectionConfig {
	rv := objc.SendIfResponds[PTPassiveCollectionConfig](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PTPassiveCollectionConfig) Autorelease() PTPassiveCollectionConfig {
	rv := objc.SendIfResponds[PTPassiveCollectionConfig](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPTPassiveCollectionConfig creates a new PTPassiveCollectionConfig instance.
func NewPTPassiveCollectionConfig() PTPassiveCollectionConfig {
	class := getPTPassiveCollectionConfigClass()
	rv := objc.SendIfResponds[PTPassiveCollectionConfig](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPTPassiveCollectionConfigWithDictionary(dictionary objectivec.IObject) PTPassiveCollectionConfig {
	instance := getPTPassiveCollectionConfigClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDictionary:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PTPassiveCollectionConfig{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDictionary:"), dictionary)
	return PTPassiveCollectionConfigFromID(rv)
}

func (p PTPassiveCollectionConfig) _hasLoggingCategory(category objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("_hasLoggingCategory:"), category)
	return rv
}

// HasLoggingCategory is an exported wrapper for the private method _hasLoggingCategory.
func (p PTPassiveCollectionConfig) HasLoggingCategory(category objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(p.ID, objc.Sel("_hasLoggingCategory:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_hasLoggingCategory:"}
		return false, err
	}
	return p._hasLoggingCategory(category), nil
}

// CanHasLoggingCategory reports whether the receiver responds to the private selector _hasLoggingCategory:.
func (p PTPassiveCollectionConfig) CanHasLoggingCategory() bool {
	return objc.RespondsToSelector(p.ID, objc.Sel("_hasLoggingCategory:"))
}
func (p PTPassiveCollectionConfig) _setLoggingCategoryEnabled(category objectivec.IObject, enabled bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("_setLoggingCategory:enabled:"), category, enabled)
}

// SetLoggingCategoryEnabled is an exported wrapper for the private method _setLoggingCategoryEnabled.
func (p PTPassiveCollectionConfig) SetLoggingCategoryEnabled(category objectivec.IObject, enabled bool) error {
	if !objc.RespondsToSelector(p.ID, objc.Sel("_setLoggingCategory:enabled:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setLoggingCategory:enabled:"}
		return err
	}
	p._setLoggingCategoryEnabled(category, enabled)
	return nil
}

// CanSetLoggingCategoryEnabled reports whether the receiver responds to the private selector _setLoggingCategory:enabled:.
func (p PTPassiveCollectionConfig) CanSetLoggingCategoryEnabled() bool {
	return objc.RespondsToSelector(p.ID, objc.Sel("_setLoggingCategory:enabled:"))
}
func (p PTPassiveCollectionConfig) AddDataSourceDataCategory(source objectivec.IObject, category objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("addDataSource:dataCategory:"), source, category)
}
func (p PTPassiveCollectionConfig) ConfigForDataSource(source objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("configForDataSource:"), source)
	return objectivec.Object{ID: rv}
}
func (p PTPassiveCollectionConfig) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (p PTPassiveCollectionConfig) RemoveDataSourceDataCategory(source objectivec.IObject, category objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("removeDataSource:dataCategory:"), source, category)
}
func (p PTPassiveCollectionConfig) SetCollectionConfigForDataSource(config objectivec.IObject, source objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCollectionConfig:forDataSource:"), config, source)
}
func (p PTPassiveCollectionConfig) InitWithDictionary(dictionary objectivec.IObject) PTPassiveCollectionConfig {
	rv := objc.SendIfResponds[PTPassiveCollectionConfig](p.ID, objc.Sel("initWithDictionary:"), dictionary)
	return rv
}

func (p PTPassiveCollectionConfig) CollectAppInFocus() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("collectAppInFocus"))
	return rv
}
func (p PTPassiveCollectionConfig) SetCollectAppInFocus(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCollectAppInFocus:"), value)
}
func (p PTPassiveCollectionConfig) CollectLoggingAppLaunch() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("collectLoggingAppLaunch"))
	return rv
}
func (p PTPassiveCollectionConfig) SetCollectLoggingAppLaunch(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCollectLoggingAppLaunch:"), value)
}
func (p PTPassiveCollectionConfig) CollectLoggingHangs() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("collectLoggingHangs"))
	return rv
}
func (p PTPassiveCollectionConfig) SetCollectLoggingHangs(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCollectLoggingHangs:"), value)
}
func (p PTPassiveCollectionConfig) CollectLoggingInteractionTracking() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("collectLoggingInteractionTracking"))
	return rv
}
func (p PTPassiveCollectionConfig) SetCollectLoggingInteractionTracking(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCollectLoggingInteractionTracking:"), value)
}
func (p PTPassiveCollectionConfig) CollectLoggingMetalFramePacing() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("collectLoggingMetalFramePacing"))
	return rv
}
func (p PTPassiveCollectionConfig) SetCollectLoggingMetalFramePacing(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCollectLoggingMetalFramePacing:"), value)
}
func (p PTPassiveCollectionConfig) CollectLoggingMetricKit() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("collectLoggingMetricKit"))
	return rv
}
func (p PTPassiveCollectionConfig) SetCollectLoggingMetricKit(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCollectLoggingMetricKit:"), value)
}
func (p PTPassiveCollectionConfig) CollectLoggingPerfPowerMetrics() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("collectLoggingPerfPowerMetrics"))
	return rv
}
func (p PTPassiveCollectionConfig) SetCollectLoggingPerfPowerMetrics(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCollectLoggingPerfPowerMetrics:"), value)
}
func (p PTPassiveCollectionConfig) CollectLoggingPointsOfInterest() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("collectLoggingPointsOfInterest"))
	return rv
}
func (p PTPassiveCollectionConfig) SetCollectLoggingPointsOfInterest(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCollectLoggingPointsOfInterest:"), value)
}
func (p PTPassiveCollectionConfig) CollectLoggingScrolling() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("collectLoggingScrolling"))
	return rv
}
func (p PTPassiveCollectionConfig) SetCollectLoggingScrolling(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCollectLoggingScrolling:"), value)
}
func (p PTPassiveCollectionConfig) CollectLoggingStateReporting() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("collectLoggingStateReporting"))
	return rv
}
func (p PTPassiveCollectionConfig) SetCollectLoggingStateReporting(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCollectLoggingStateReporting:"), value)
}
func (p PTPassiveCollectionConfig) CollectMicrostackshot() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("collectMicrostackshot"))
	return rv
}
func (p PTPassiveCollectionConfig) SetCollectMicrostackshot(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCollectMicrostackshot:"), value)
}
