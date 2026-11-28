// Code generated from Apple documentation for performancetrace. DO NOT EDIT.

package performancetrace

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PTPassiveTraceConfig] class.
var (
	_PTPassiveTraceConfigClass     PTPassiveTraceConfigClass
	_PTPassiveTraceConfigClassOnce sync.Once
)

func getPTPassiveTraceConfigClass() PTPassiveTraceConfigClass {
	_PTPassiveTraceConfigClassOnce.Do(func() {
		_PTPassiveTraceConfigClass = PTPassiveTraceConfigClass{class: objc.GetClass("PTPassiveTraceConfig")}
	})
	return _PTPassiveTraceConfigClass
}

// GetPTPassiveTraceConfigClass returns the class object for PTPassiveTraceConfig.
func GetPTPassiveTraceConfigClass() PTPassiveTraceConfigClass {
	return getPTPassiveTraceConfigClass()
}

type PTPassiveTraceConfigClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PTPassiveTraceConfigClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PTPassiveTraceConfigClass) Alloc() PTPassiveTraceConfig {
	rv := objc.SendIfResponds[PTPassiveTraceConfig](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PTPassiveTraceConfig.ApplySetting]
//   - [PTPassiveTraceConfig.CancelCurrentSettingWithoutCollecting]
//   - [PTPassiveTraceConfig.CollectLookbackIntervalWithTraceNamePrefixTriggerUserNotificationErrorOut]
//   - [PTPassiveTraceConfig.CollectThenClearCurrentSettingWithTraceNamePrefixTriggerUserNotificationErrorOut]
//   - [PTPassiveTraceConfig.CollectWithStartDateEndDateTraceNamePrefixTriggerUserNotificationErrorOut]
//   - [PTPassiveTraceConfig.ConnectionInvalidated]
//   - [PTPassiveTraceConfig.FetchCollectAppInFocus]
//   - [PTPassiveTraceConfig.FetchCollectLoggingAppLaunch]
//   - [PTPassiveTraceConfig.FetchCollectLoggingHangs]
//   - [PTPassiveTraceConfig.FetchCollectLoggingMetalFramePacing]
//   - [PTPassiveTraceConfig.FetchCollectLoggingPerfPowerMetrics]
//   - [PTPassiveTraceConfig.FetchCollectLoggingScrolling]
//   - [PTPassiveTraceConfig.FetchCollectLoggingUserInteraction]
//   - [PTPassiveTraceConfig.FetchCollectLookbackInterval]
//   - [PTPassiveTraceConfig.FetchCollectMSS]
//   - [PTPassiveTraceConfig.FetchCurrentSetting]
//   - [PTPassiveTraceConfig.FetchMSSPMICycleInterval]
//   - [PTPassiveTraceConfig.FetchMetalPerDrawableSignpostsEnabled]
//   - [PTPassiveTraceConfig.FetchPerfPowerMetricMonitorEnabled]
//   - [PTPassiveTraceConfig.FetchPerfPowerMetricMonitoredProcesses]
//   - [PTPassiveTraceConfig.FetchRecordingStartDate]
//   - [PTPassiveTraceConfig.InstrumentationConfigLocked]
//   - [PTPassiveTraceConfig.PingServiceErrorOut]
//   - [PTPassiveTraceConfig.ResetPassiveCollectionSettings]
//   - [PTPassiveTraceConfig.UpdateCollectAppInFocus]
//   - [PTPassiveTraceConfig.UpdateCollectLoggingAppLaunch]
//   - [PTPassiveTraceConfig.UpdateCollectLoggingHangs]
//   - [PTPassiveTraceConfig.UpdateCollectLoggingMetalFramePacing]
//   - [PTPassiveTraceConfig.UpdateCollectLoggingPerfPowerMetrics]
//   - [PTPassiveTraceConfig.UpdateCollectLoggingScrolling]
//   - [PTPassiveTraceConfig.UpdateCollectLoggingUserInteraction]
//   - [PTPassiveTraceConfig.UpdateCollectLookbackInterval]
//   - [PTPassiveTraceConfig.UpdateCollectMSS]
//   - [PTPassiveTraceConfig.UpdateMSSPMICycleInterval]
//   - [PTPassiveTraceConfig.UpdateMetalPerDrawableSignpostsEnabled]
//   - [PTPassiveTraceConfig.UpdatePerfPowerMetricMonitorEnabled]
//   - [PTPassiveTraceConfig.UpdatePerfPowerMetricMonitoredProcesses]
//   - [PTPassiveTraceConfig.UpdateRecordingStartDate]
type PTPassiveTraceConfig struct {
	objectivec.Object
}

// PTPassiveTraceConfigFromID constructs a [PTPassiveTraceConfig] from an objc.ID.
func PTPassiveTraceConfigFromID(id objc.ID) PTPassiveTraceConfig {
	return PTPassiveTraceConfig{objectivec.Object{ID: id}}
}

// Ensure PTPassiveTraceConfig implements IPTPassiveTraceConfig.
var _ IPTPassiveTraceConfig = PTPassiveTraceConfig{}

// An interface definition for the [PTPassiveTraceConfig] class.
//
// # Methods
//
//   - [IPTPassiveTraceConfig.ApplySetting]
//   - [IPTPassiveTraceConfig.CancelCurrentSettingWithoutCollecting]
//   - [IPTPassiveTraceConfig.CollectLookbackIntervalWithTraceNamePrefixTriggerUserNotificationErrorOut]
//   - [IPTPassiveTraceConfig.CollectThenClearCurrentSettingWithTraceNamePrefixTriggerUserNotificationErrorOut]
//   - [IPTPassiveTraceConfig.CollectWithStartDateEndDateTraceNamePrefixTriggerUserNotificationErrorOut]
//   - [IPTPassiveTraceConfig.ConnectionInvalidated]
//   - [IPTPassiveTraceConfig.FetchCollectAppInFocus]
//   - [IPTPassiveTraceConfig.FetchCollectLoggingAppLaunch]
//   - [IPTPassiveTraceConfig.FetchCollectLoggingHangs]
//   - [IPTPassiveTraceConfig.FetchCollectLoggingMetalFramePacing]
//   - [IPTPassiveTraceConfig.FetchCollectLoggingPerfPowerMetrics]
//   - [IPTPassiveTraceConfig.FetchCollectLoggingScrolling]
//   - [IPTPassiveTraceConfig.FetchCollectLoggingUserInteraction]
//   - [IPTPassiveTraceConfig.FetchCollectLookbackInterval]
//   - [IPTPassiveTraceConfig.FetchCollectMSS]
//   - [IPTPassiveTraceConfig.FetchCurrentSetting]
//   - [IPTPassiveTraceConfig.FetchMSSPMICycleInterval]
//   - [IPTPassiveTraceConfig.FetchMetalPerDrawableSignpostsEnabled]
//   - [IPTPassiveTraceConfig.FetchPerfPowerMetricMonitorEnabled]
//   - [IPTPassiveTraceConfig.FetchPerfPowerMetricMonitoredProcesses]
//   - [IPTPassiveTraceConfig.FetchRecordingStartDate]
//   - [IPTPassiveTraceConfig.InstrumentationConfigLocked]
//   - [IPTPassiveTraceConfig.PingServiceErrorOut]
//   - [IPTPassiveTraceConfig.ResetPassiveCollectionSettings]
//   - [IPTPassiveTraceConfig.UpdateCollectAppInFocus]
//   - [IPTPassiveTraceConfig.UpdateCollectLoggingAppLaunch]
//   - [IPTPassiveTraceConfig.UpdateCollectLoggingHangs]
//   - [IPTPassiveTraceConfig.UpdateCollectLoggingMetalFramePacing]
//   - [IPTPassiveTraceConfig.UpdateCollectLoggingPerfPowerMetrics]
//   - [IPTPassiveTraceConfig.UpdateCollectLoggingScrolling]
//   - [IPTPassiveTraceConfig.UpdateCollectLoggingUserInteraction]
//   - [IPTPassiveTraceConfig.UpdateCollectLookbackInterval]
//   - [IPTPassiveTraceConfig.UpdateCollectMSS]
//   - [IPTPassiveTraceConfig.UpdateMSSPMICycleInterval]
//   - [IPTPassiveTraceConfig.UpdateMetalPerDrawableSignpostsEnabled]
//   - [IPTPassiveTraceConfig.UpdatePerfPowerMetricMonitorEnabled]
//   - [IPTPassiveTraceConfig.UpdatePerfPowerMetricMonitoredProcesses]
//   - [IPTPassiveTraceConfig.UpdateRecordingStartDate]
type IPTPassiveTraceConfig interface {
	objectivec.IObject

	// Topic: Methods

	ApplySetting(setting uint64) objectivec.IObject
	CancelCurrentSettingWithoutCollecting() objectivec.IObject
	CollectLookbackIntervalWithTraceNamePrefixTriggerUserNotificationErrorOut(prefix objectivec.IObject, notification bool, out []objectivec.IObject) objectivec.IObject
	CollectThenClearCurrentSettingWithTraceNamePrefixTriggerUserNotificationErrorOut(prefix objectivec.IObject, notification bool, out []objectivec.IObject) objectivec.IObject
	CollectWithStartDateEndDateTraceNamePrefixTriggerUserNotificationErrorOut(date objectivec.IObject, date2 objectivec.IObject, prefix objectivec.IObject, notification bool, out []objectivec.IObject) objectivec.IObject
	ConnectionInvalidated() bool
	FetchCollectAppInFocus(focus []objectivec.IObject) objectivec.IObject
	FetchCollectLoggingAppLaunch(launch []objectivec.IObject) objectivec.IObject
	FetchCollectLoggingHangs(hangs []objectivec.IObject) objectivec.IObject
	FetchCollectLoggingMetalFramePacing(pacing []objectivec.IObject) objectivec.IObject
	FetchCollectLoggingPerfPowerMetrics(metrics []objectivec.IObject) objectivec.IObject
	FetchCollectLoggingScrolling(scrolling []objectivec.IObject) objectivec.IObject
	FetchCollectLoggingUserInteraction(interaction []objectivec.IObject) objectivec.IObject
	FetchCollectLookbackInterval(interval []objectivec.IObject) objectivec.IObject
	FetchCollectMSS(mss []objectivec.IObject) objectivec.IObject
	FetchCurrentSetting(setting []objectivec.IObject) objectivec.IObject
	FetchMSSPMICycleInterval(interval []objectivec.IObject) objectivec.IObject
	FetchMetalPerDrawableSignpostsEnabled(enabled []objectivec.IObject) objectivec.IObject
	FetchPerfPowerMetricMonitorEnabled(enabled []objectivec.IObject) objectivec.IObject
	FetchPerfPowerMetricMonitoredProcesses(processes []objectivec.IObject) objectivec.IObject
	FetchRecordingStartDate(date []objectivec.IObject) objectivec.IObject
	InstrumentationConfigLocked(locked []objectivec.IObject) objectivec.IObject
	PingServiceErrorOut(service objectivec.IObject, out []objectivec.IObject) objectivec.IObject
	ResetPassiveCollectionSettings(settings []objectivec.IObject) bool
	UpdateCollectAppInFocus(focus objectivec.IObject) objectivec.IObject
	UpdateCollectLoggingAppLaunch(launch objectivec.IObject) objectivec.IObject
	UpdateCollectLoggingHangs(hangs objectivec.IObject) objectivec.IObject
	UpdateCollectLoggingMetalFramePacing(pacing objectivec.IObject) objectivec.IObject
	UpdateCollectLoggingPerfPowerMetrics(metrics objectivec.IObject) objectivec.IObject
	UpdateCollectLoggingScrolling(scrolling objectivec.IObject) objectivec.IObject
	UpdateCollectLoggingUserInteraction(interaction objectivec.IObject) objectivec.IObject
	UpdateCollectLookbackInterval(interval objectivec.IObject) objectivec.IObject
	UpdateCollectMSS(mss objectivec.IObject) objectivec.IObject
	UpdateMSSPMICycleInterval(interval objectivec.IObject) objectivec.IObject
	UpdateMetalPerDrawableSignpostsEnabled(enabled objectivec.IObject) objectivec.IObject
	UpdatePerfPowerMetricMonitorEnabled(enabled objectivec.IObject) objectivec.IObject
	UpdatePerfPowerMetricMonitoredProcesses(processes objectivec.IObject) objectivec.IObject
	UpdateRecordingStartDate(date objectivec.IObject) objectivec.IObject
}

// Init initializes the instance.
func (p PTPassiveTraceConfig) Init() PTPassiveTraceConfig {
	rv := objc.SendIfResponds[PTPassiveTraceConfig](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PTPassiveTraceConfig) Autorelease() PTPassiveTraceConfig {
	rv := objc.SendIfResponds[PTPassiveTraceConfig](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPTPassiveTraceConfig creates a new PTPassiveTraceConfig instance.
func NewPTPassiveTraceConfig() PTPassiveTraceConfig {
	class := getPTPassiveTraceConfigClass()
	rv := objc.SendIfResponds[PTPassiveTraceConfig](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PTPassiveTraceConfig) ApplySetting(setting uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("applySetting:"), setting)
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) CancelCurrentSettingWithoutCollecting() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("cancelCurrentSettingWithoutCollecting"))
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) CollectLookbackIntervalWithTraceNamePrefixTriggerUserNotificationErrorOut(prefix objectivec.IObject, notification bool, out []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("collectLookbackIntervalWithTraceNamePrefix:triggerUserNotification:errorOut:"), prefix, notification, objectivec.IObjectSliceToNSArray(out))
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) CollectThenClearCurrentSettingWithTraceNamePrefixTriggerUserNotificationErrorOut(prefix objectivec.IObject, notification bool, out []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("collectThenClearCurrentSettingWithTraceNamePrefix:triggerUserNotification:errorOut:"), prefix, notification, objectivec.IObjectSliceToNSArray(out))
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) CollectWithStartDateEndDateTraceNamePrefixTriggerUserNotificationErrorOut(date objectivec.IObject, date2 objectivec.IObject, prefix objectivec.IObject, notification bool, out []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("collectWithStartDate:endDate:traceNamePrefix:triggerUserNotification:errorOut:"), date, date2, prefix, notification, objectivec.IObjectSliceToNSArray(out))
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) FetchCollectAppInFocus(focus []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("fetchCollectAppInFocus:"), objectivec.IObjectSliceToNSArray(focus))
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) FetchCollectLoggingAppLaunch(launch []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("fetchCollectLoggingAppLaunch:"), objectivec.IObjectSliceToNSArray(launch))
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) FetchCollectLoggingHangs(hangs []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("fetchCollectLoggingHangs:"), objectivec.IObjectSliceToNSArray(hangs))
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) FetchCollectLoggingMetalFramePacing(pacing []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("fetchCollectLoggingMetalFramePacing:"), objectivec.IObjectSliceToNSArray(pacing))
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) FetchCollectLoggingPerfPowerMetrics(metrics []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("fetchCollectLoggingPerfPowerMetrics:"), objectivec.IObjectSliceToNSArray(metrics))
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) FetchCollectLoggingScrolling(scrolling []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("fetchCollectLoggingScrolling:"), objectivec.IObjectSliceToNSArray(scrolling))
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) FetchCollectLoggingUserInteraction(interaction []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("fetchCollectLoggingUserInteraction:"), objectivec.IObjectSliceToNSArray(interaction))
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) FetchCollectLookbackInterval(interval []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("fetchCollectLookbackInterval:"), objectivec.IObjectSliceToNSArray(interval))
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) FetchCollectMSS(mss []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("fetchCollectMSS:"), objectivec.IObjectSliceToNSArray(mss))
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) FetchCurrentSetting(setting []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("fetchCurrentSetting:"), objectivec.IObjectSliceToNSArray(setting))
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) FetchMSSPMICycleInterval(interval []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("fetchMSSPMICycleInterval:"), objectivec.IObjectSliceToNSArray(interval))
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) FetchMetalPerDrawableSignpostsEnabled(enabled []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("fetchMetalPerDrawableSignpostsEnabled:"), objectivec.IObjectSliceToNSArray(enabled))
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) FetchPerfPowerMetricMonitorEnabled(enabled []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("fetchPerfPowerMetricMonitorEnabled:"), objectivec.IObjectSliceToNSArray(enabled))
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) FetchPerfPowerMetricMonitoredProcesses(processes []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("fetchPerfPowerMetricMonitoredProcesses:"), objectivec.IObjectSliceToNSArray(processes))
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) FetchRecordingStartDate(date []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("fetchRecordingStartDate:"), objectivec.IObjectSliceToNSArray(date))
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) InstrumentationConfigLocked(locked []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("instrumentationConfigLocked:"), objectivec.IObjectSliceToNSArray(locked))
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) PingServiceErrorOut(service objectivec.IObject, out []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("pingService:errorOut:"), service, objectivec.IObjectSliceToNSArray(out))
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) ResetPassiveCollectionSettings(settings []objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("resetPassiveCollectionSettings:"), objectivec.IObjectSliceToNSArray(settings))
	return rv
}
func (p PTPassiveTraceConfig) UpdateCollectAppInFocus(focus objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("updateCollectAppInFocus:"), focus)
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) UpdateCollectLoggingAppLaunch(launch objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("updateCollectLoggingAppLaunch:"), launch)
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) UpdateCollectLoggingHangs(hangs objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("updateCollectLoggingHangs:"), hangs)
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) UpdateCollectLoggingMetalFramePacing(pacing objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("updateCollectLoggingMetalFramePacing:"), pacing)
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) UpdateCollectLoggingPerfPowerMetrics(metrics objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("updateCollectLoggingPerfPowerMetrics:"), metrics)
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) UpdateCollectLoggingScrolling(scrolling objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("updateCollectLoggingScrolling:"), scrolling)
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) UpdateCollectLoggingUserInteraction(interaction objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("updateCollectLoggingUserInteraction:"), interaction)
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) UpdateCollectLookbackInterval(interval objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("updateCollectLookbackInterval:"), interval)
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) UpdateCollectMSS(mss objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("updateCollectMSS:"), mss)
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) UpdateMSSPMICycleInterval(interval objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("updateMSSPMICycleInterval:"), interval)
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) UpdateMetalPerDrawableSignpostsEnabled(enabled objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("updateMetalPerDrawableSignpostsEnabled:"), enabled)
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) UpdatePerfPowerMetricMonitorEnabled(enabled objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("updatePerfPowerMetricMonitorEnabled:"), enabled)
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) UpdatePerfPowerMetricMonitoredProcesses(processes objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("updatePerfPowerMetricMonitoredProcesses:"), processes)
	return objectivec.Object{ID: rv}
}
func (p PTPassiveTraceConfig) UpdateRecordingStartDate(date objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("updateRecordingStartDate:"), date)
	return objectivec.Object{ID: rv}
}

func (_PTPassiveTraceConfigClass PTPassiveTraceConfigClass) SharedConfig(config []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PTPassiveTraceConfigClass.class), objc.Sel("sharedConfig:"), objectivec.IObjectSliceToNSArray(config))
	return objectivec.Object{ID: rv}
}
func (_PTPassiveTraceConfigClass PTPassiveTraceConfigClass) SmallMSSPMIInterval() uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_PTPassiveTraceConfigClass.class), objc.Sel("smallMSSPMIInterval"))
	return rv
}

func (p PTPassiveTraceConfig) ConnectionInvalidated() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("connectionInvalidated"))
	return rv
}
