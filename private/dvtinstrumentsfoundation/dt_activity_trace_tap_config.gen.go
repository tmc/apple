// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTActivityTraceTapConfig] class.
var (
	_DTActivityTraceTapConfigClass     DTActivityTraceTapConfigClass
	_DTActivityTraceTapConfigClassOnce sync.Once
)

func getDTActivityTraceTapConfigClass() DTActivityTraceTapConfigClass {
	_DTActivityTraceTapConfigClassOnce.Do(func() {
		_DTActivityTraceTapConfigClass = DTActivityTraceTapConfigClass{class: objc.GetClass("DTActivityTraceTapConfig")}
	})
	return _DTActivityTraceTapConfigClass
}

// GetDTActivityTraceTapConfigClass returns the class object for DTActivityTraceTapConfig.
func GetDTActivityTraceTapConfigClass() DTActivityTraceTapConfigClass {
	return getDTActivityTraceTapConfigClass()
}

type DTActivityTraceTapConfigClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTActivityTraceTapConfigClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTActivityTraceTapConfigClass) Alloc() DTActivityTraceTapConfig {
	rv := objc.SendIfResponds[DTActivityTraceTapConfig](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTActivityTraceTapConfig.DynamicTracingEnabledSubsystems]
//   - [DTActivityTraceTapConfig.SetDynamicTracingEnabledSubsystems]
//   - [DTActivityTraceTapConfig.EnableBacktraceReplacement]
//   - [DTActivityTraceTapConfig.SetEnableBacktraceReplacement]
//   - [DTActivityTraceTapConfig.EnableHTTPArchiveLogging]
//   - [DTActivityTraceTapConfig.SetEnableHTTPArchiveLogging]
//   - [DTActivityTraceTapConfig.EnablePowerLog]
//   - [DTActivityTraceTapConfig.SetEnablePowerLog]
//   - [DTActivityTraceTapConfig.ExcludeDebug]
//   - [DTActivityTraceTapConfig.SetExcludeDebug]
//   - [DTActivityTraceTapConfig.ExcludeInfo]
//   - [DTActivityTraceTapConfig.SetExcludeInfo]
//   - [DTActivityTraceTapConfig.ImportForcedEndDate]
//   - [DTActivityTraceTapConfig.SetImportForcedEndDate]
//   - [DTActivityTraceTapConfig.ImportForcedStartDate]
//   - [DTActivityTraceTapConfig.SetImportForcedStartDate]
//   - [DTActivityTraceTapConfig.ImportedFileURL]
//   - [DTActivityTraceTapConfig.SetImportedFileURL]
//   - [DTActivityTraceTapConfig.IncludeEmitLocation]
//   - [DTActivityTraceTapConfig.SetIncludeEmitLocation]
//   - [DTActivityTraceTapConfig.IncludeSenderInfo]
//   - [DTActivityTraceTapConfig.SetIncludeSenderInfo]
//   - [DTActivityTraceTapConfig.IncludeWallTime]
//   - [DTActivityTraceTapConfig.SetIncludeWallTime]
//   - [DTActivityTraceTapConfig.IsTargetAllProcesses]
//   - [DTActivityTraceTapConfig.LoggingSubsystemCategoryPairsToEnable]
//   - [DTActivityTraceTapConfig.SetLoggingSubsystemCategoryPairsToEnable]
//   - [DTActivityTraceTapConfig.MachContinuousStart]
//   - [DTActivityTraceTapConfig.SetMachContinuousStart]
//   - [DTActivityTraceTapConfig.MachTimebase]
//   - [DTActivityTraceTapConfig.SetMachTimebase]
//   - [DTActivityTraceTapConfig.Mode]
//   - [DTActivityTraceTapConfig.SetMode]
//   - [DTActivityTraceTapConfig.OnlySignposts]
//   - [DTActivityTraceTapConfig.SetOnlySignposts]
//   - [DTActivityTraceTapConfig.PredicateString]
//   - [DTActivityTraceTapConfig.SetPredicateString]
//   - [DTActivityTraceTapConfig.SetMemoHandler]
//   - [DTActivityTraceTapConfig.SetProcessDetectionCallback]
//   - [DTActivityTraceTapConfig.SignpostSubsystemCategoryPairsToEnable]
//   - [DTActivityTraceTapConfig.SetSignpostSubsystemCategoryPairsToEnable]
//   - [DTActivityTraceTapConfig.SignpostsAndLogs]
//   - [DTActivityTraceTapConfig.SetSignpostsAndLogs]
//   - [DTActivityTraceTapConfig.TargetPID]
//   - [DTActivityTraceTapConfig.SetTargetPID]
//   - [DTActivityTraceTapConfig.TrackExpiredPIDs]
//   - [DTActivityTraceTapConfig.SetTrackExpiredPIDs]
//   - [DTActivityTraceTapConfig.TrackPIDToExecNameMapping]
//   - [DTActivityTraceTapConfig.SetTrackPIDToExecNameMapping]
type DTActivityTraceTapConfig struct {
	DTTapConfig
}

// DTActivityTraceTapConfigFromID constructs a [DTActivityTraceTapConfig] from an objc.ID.
func DTActivityTraceTapConfigFromID(id objc.ID) DTActivityTraceTapConfig {
	return DTActivityTraceTapConfig{DTTapConfig: DTTapConfigFromID(id)}
}

// Ensure DTActivityTraceTapConfig implements IDTActivityTraceTapConfig.
var _ IDTActivityTraceTapConfig = DTActivityTraceTapConfig{}

// An interface definition for the [DTActivityTraceTapConfig] class.
//
// # Methods
//
//   - [IDTActivityTraceTapConfig.DynamicTracingEnabledSubsystems]
//   - [IDTActivityTraceTapConfig.SetDynamicTracingEnabledSubsystems]
//   - [IDTActivityTraceTapConfig.EnableBacktraceReplacement]
//   - [IDTActivityTraceTapConfig.SetEnableBacktraceReplacement]
//   - [IDTActivityTraceTapConfig.EnableHTTPArchiveLogging]
//   - [IDTActivityTraceTapConfig.SetEnableHTTPArchiveLogging]
//   - [IDTActivityTraceTapConfig.EnablePowerLog]
//   - [IDTActivityTraceTapConfig.SetEnablePowerLog]
//   - [IDTActivityTraceTapConfig.ExcludeDebug]
//   - [IDTActivityTraceTapConfig.SetExcludeDebug]
//   - [IDTActivityTraceTapConfig.ExcludeInfo]
//   - [IDTActivityTraceTapConfig.SetExcludeInfo]
//   - [IDTActivityTraceTapConfig.ImportForcedEndDate]
//   - [IDTActivityTraceTapConfig.SetImportForcedEndDate]
//   - [IDTActivityTraceTapConfig.ImportForcedStartDate]
//   - [IDTActivityTraceTapConfig.SetImportForcedStartDate]
//   - [IDTActivityTraceTapConfig.ImportedFileURL]
//   - [IDTActivityTraceTapConfig.SetImportedFileURL]
//   - [IDTActivityTraceTapConfig.IncludeEmitLocation]
//   - [IDTActivityTraceTapConfig.SetIncludeEmitLocation]
//   - [IDTActivityTraceTapConfig.IncludeSenderInfo]
//   - [IDTActivityTraceTapConfig.SetIncludeSenderInfo]
//   - [IDTActivityTraceTapConfig.IncludeWallTime]
//   - [IDTActivityTraceTapConfig.SetIncludeWallTime]
//   - [IDTActivityTraceTapConfig.IsTargetAllProcesses]
//   - [IDTActivityTraceTapConfig.LoggingSubsystemCategoryPairsToEnable]
//   - [IDTActivityTraceTapConfig.SetLoggingSubsystemCategoryPairsToEnable]
//   - [IDTActivityTraceTapConfig.MachContinuousStart]
//   - [IDTActivityTraceTapConfig.SetMachContinuousStart]
//   - [IDTActivityTraceTapConfig.MachTimebase]
//   - [IDTActivityTraceTapConfig.SetMachTimebase]
//   - [IDTActivityTraceTapConfig.Mode]
//   - [IDTActivityTraceTapConfig.SetMode]
//   - [IDTActivityTraceTapConfig.OnlySignposts]
//   - [IDTActivityTraceTapConfig.SetOnlySignposts]
//   - [IDTActivityTraceTapConfig.PredicateString]
//   - [IDTActivityTraceTapConfig.SetPredicateString]
//   - [IDTActivityTraceTapConfig.SetMemoHandler]
//   - [IDTActivityTraceTapConfig.SetProcessDetectionCallback]
//   - [IDTActivityTraceTapConfig.SignpostSubsystemCategoryPairsToEnable]
//   - [IDTActivityTraceTapConfig.SetSignpostSubsystemCategoryPairsToEnable]
//   - [IDTActivityTraceTapConfig.SignpostsAndLogs]
//   - [IDTActivityTraceTapConfig.SetSignpostsAndLogs]
//   - [IDTActivityTraceTapConfig.TargetPID]
//   - [IDTActivityTraceTapConfig.SetTargetPID]
//   - [IDTActivityTraceTapConfig.TrackExpiredPIDs]
//   - [IDTActivityTraceTapConfig.SetTrackExpiredPIDs]
//   - [IDTActivityTraceTapConfig.TrackPIDToExecNameMapping]
//   - [IDTActivityTraceTapConfig.SetTrackPIDToExecNameMapping]
type IDTActivityTraceTapConfig interface {
	IDTTapConfig

	// Topic: Methods

	DynamicTracingEnabledSubsystems() foundation.INSArray
	SetDynamicTracingEnabledSubsystems(value foundation.INSArray)
	EnableBacktraceReplacement() bool
	SetEnableBacktraceReplacement(value bool)
	EnableHTTPArchiveLogging() bool
	SetEnableHTTPArchiveLogging(value bool)
	EnablePowerLog() bool
	SetEnablePowerLog(value bool)
	ExcludeDebug() bool
	SetExcludeDebug(value bool)
	ExcludeInfo() bool
	SetExcludeInfo(value bool)
	ImportForcedEndDate() foundation.NSDate
	SetImportForcedEndDate(value foundation.NSDate)
	ImportForcedStartDate() foundation.NSDate
	SetImportForcedStartDate(value foundation.NSDate)
	ImportedFileURL() foundation.NSURL
	SetImportedFileURL(value foundation.NSURL)
	IncludeEmitLocation() bool
	SetIncludeEmitLocation(value bool)
	IncludeSenderInfo() bool
	SetIncludeSenderInfo(value bool)
	IncludeWallTime() bool
	SetIncludeWallTime(value bool)
	IsTargetAllProcesses() bool
	LoggingSubsystemCategoryPairsToEnable() foundation.INSDictionary
	SetLoggingSubsystemCategoryPairsToEnable(value foundation.INSDictionary)
	MachContinuousStart() uint64
	SetMachContinuousStart(value uint64)
	MachTimebase() MachTimebaseInfo
	SetMachTimebase(value MachTimebaseInfo)
	Mode() uint64
	SetMode(value uint64)
	OnlySignposts() bool
	SetOnlySignposts(value bool)
	PredicateString() string
	SetPredicateString(value string)
	SetMemoHandler(handler VoidHandler)
	SetProcessDetectionCallback(callback VoidHandler)
	SignpostSubsystemCategoryPairsToEnable() foundation.INSDictionary
	SetSignpostSubsystemCategoryPairsToEnable(value foundation.INSDictionary)
	SignpostsAndLogs() bool
	SetSignpostsAndLogs(value bool)
	TargetPID() int32
	SetTargetPID(value int32)
	TrackExpiredPIDs() bool
	SetTrackExpiredPIDs(value bool)
	TrackPIDToExecNameMapping() bool
	SetTrackPIDToExecNameMapping(value bool)
}

// Init initializes the instance.
func (d DTActivityTraceTapConfig) Init() DTActivityTraceTapConfig {
	rv := objc.SendIfResponds[DTActivityTraceTapConfig](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTActivityTraceTapConfig) Autorelease() DTActivityTraceTapConfig {
	rv := objc.SendIfResponds[DTActivityTraceTapConfig](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTActivityTraceTapConfig creates a new DTActivityTraceTapConfig instance.
func NewDTActivityTraceTapConfig() DTActivityTraceTapConfig {
	class := getDTActivityTraceTapConfigClass()
	rv := objc.SendIfResponds[DTActivityTraceTapConfig](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTActivityTraceTapConfigWithPlist(plist objectivec.IObject) DTActivityTraceTapConfig {
	instance := getDTActivityTraceTapConfigClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPlist:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTActivityTraceTapConfig{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlist:"), plist)
	return DTActivityTraceTapConfigFromID(rv)
}

func (d DTActivityTraceTapConfig) IsTargetAllProcesses() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isTargetAllProcesses"))
	return rv
}
func (d DTActivityTraceTapConfig) SetMemoHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setMemoHandler:"), _block0)
}

var _dtactivitytracetapconfig_setprocessdetectioncallback_p0_key byte

func (d DTActivityTraceTapConfig) SetProcessDetectionCallback(callback VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(callback)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setProcessDetectionCallback:"), _block0)
}

func (d DTActivityTraceTapConfig) DynamicTracingEnabledSubsystems() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dynamicTracingEnabledSubsystems"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DTActivityTraceTapConfig) SetDynamicTracingEnabledSubsystems(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDynamicTracingEnabledSubsystems:"), value)
}
func (d DTActivityTraceTapConfig) EnableBacktraceReplacement() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("enableBacktraceReplacement"))
	return rv
}
func (d DTActivityTraceTapConfig) SetEnableBacktraceReplacement(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEnableBacktraceReplacement:"), value)
}
func (d DTActivityTraceTapConfig) EnableHTTPArchiveLogging() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("enableHTTPArchiveLogging"))
	return rv
}
func (d DTActivityTraceTapConfig) SetEnableHTTPArchiveLogging(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEnableHTTPArchiveLogging:"), value)
}
func (d DTActivityTraceTapConfig) EnablePowerLog() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("enablePowerLog"))
	return rv
}
func (d DTActivityTraceTapConfig) SetEnablePowerLog(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEnablePowerLog:"), value)
}
func (d DTActivityTraceTapConfig) ExcludeDebug() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("excludeDebug"))
	return rv
}
func (d DTActivityTraceTapConfig) SetExcludeDebug(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setExcludeDebug:"), value)
}
func (d DTActivityTraceTapConfig) ExcludeInfo() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("excludeInfo"))
	return rv
}
func (d DTActivityTraceTapConfig) SetExcludeInfo(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setExcludeInfo:"), value)
}
func (d DTActivityTraceTapConfig) ImportForcedEndDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("importForcedEndDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (d DTActivityTraceTapConfig) SetImportForcedEndDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setImportForcedEndDate:"), value)
}
func (d DTActivityTraceTapConfig) ImportForcedStartDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("importForcedStartDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (d DTActivityTraceTapConfig) SetImportForcedStartDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setImportForcedStartDate:"), value)
}
func (d DTActivityTraceTapConfig) ImportedFileURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("importedFileURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}
func (d DTActivityTraceTapConfig) SetImportedFileURL(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setImportedFileURL:"), value)
}
func (d DTActivityTraceTapConfig) IncludeEmitLocation() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("includeEmitLocation"))
	return rv
}
func (d DTActivityTraceTapConfig) SetIncludeEmitLocation(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIncludeEmitLocation:"), value)
}
func (d DTActivityTraceTapConfig) IncludeSenderInfo() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("includeSenderInfo"))
	return rv
}
func (d DTActivityTraceTapConfig) SetIncludeSenderInfo(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIncludeSenderInfo:"), value)
}
func (d DTActivityTraceTapConfig) IncludeWallTime() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("includeWallTime"))
	return rv
}
func (d DTActivityTraceTapConfig) SetIncludeWallTime(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIncludeWallTime:"), value)
}
func (d DTActivityTraceTapConfig) LoggingSubsystemCategoryPairsToEnable() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("loggingSubsystemCategoryPairsToEnable"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DTActivityTraceTapConfig) SetLoggingSubsystemCategoryPairsToEnable(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setLoggingSubsystemCategoryPairsToEnable:"), value)
}
func (d DTActivityTraceTapConfig) MachContinuousStart() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("machContinuousStart"))
	return rv
}
func (d DTActivityTraceTapConfig) SetMachContinuousStart(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setMachContinuousStart:"), value)
}
func (d DTActivityTraceTapConfig) MachTimebase() MachTimebaseInfo {
	rv := objc.SendIfResponds[MachTimebaseInfo](d.ID, objc.Sel("machTimebase"))
	return MachTimebaseInfo(rv)
}
func (d DTActivityTraceTapConfig) SetMachTimebase(value MachTimebaseInfo) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setMachTimebase:"), value)
}
func (d DTActivityTraceTapConfig) Mode() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("mode"))
	return rv
}
func (d DTActivityTraceTapConfig) SetMode(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setMode:"), value)
}
func (d DTActivityTraceTapConfig) OnlySignposts() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("onlySignposts"))
	return rv
}
func (d DTActivityTraceTapConfig) SetOnlySignposts(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setOnlySignposts:"), value)
}
func (d DTActivityTraceTapConfig) PredicateString() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("predicateString"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTActivityTraceTapConfig) SetPredicateString(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setPredicateString:"), objc.String(value))
}
func (d DTActivityTraceTapConfig) SignpostSubsystemCategoryPairsToEnable() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("signpostSubsystemCategoryPairsToEnable"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DTActivityTraceTapConfig) SetSignpostSubsystemCategoryPairsToEnable(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSignpostSubsystemCategoryPairsToEnable:"), value)
}
func (d DTActivityTraceTapConfig) SignpostsAndLogs() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("signpostsAndLogs"))
	return rv
}
func (d DTActivityTraceTapConfig) SetSignpostsAndLogs(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSignpostsAndLogs:"), value)
}
func (d DTActivityTraceTapConfig) TargetPID() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("targetPID"))
	return rv
}
func (d DTActivityTraceTapConfig) SetTargetPID(value int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTargetPID:"), value)
}
func (d DTActivityTraceTapConfig) TrackExpiredPIDs() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("trackExpiredPIDs"))
	return rv
}
func (d DTActivityTraceTapConfig) SetTrackExpiredPIDs(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTrackExpiredPIDs:"), value)
}
func (d DTActivityTraceTapConfig) TrackPIDToExecNameMapping() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("trackPIDToExecNameMapping"))
	return rv
}
func (d DTActivityTraceTapConfig) SetTrackPIDToExecNameMapping(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTrackPIDToExecNameMapping:"), value)
}

// SetMemoHandlerSync is a synchronous wrapper around [DTActivityTraceTapConfig.SetMemoHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTActivityTraceTapConfig) SetMemoHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.SetMemoHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetProcessDetectionCallbackSync is a synchronous wrapper around [DTActivityTraceTapConfig.SetProcessDetectionCallback].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTActivityTraceTapConfig) SetProcessDetectionCallbackSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.SetProcessDetectionCallback(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
