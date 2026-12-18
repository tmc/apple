// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/coreaudiotypes"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVVCMetricsManager] class.
var (
	_AVVCMetricsManagerClass     AVVCMetricsManagerClass
	_AVVCMetricsManagerClassOnce sync.Once
)

func getAVVCMetricsManagerClass() AVVCMetricsManagerClass {
	_AVVCMetricsManagerClassOnce.Do(func() {
		_AVVCMetricsManagerClass = AVVCMetricsManagerClass{class: objc.GetClass("AVVCMetricsManager")}
	})
	return _AVVCMetricsManagerClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAVVCMetricsManagerClass returns the class object for AVVCMetricsManager.
func GetAVVCMetricsManagerClass() AVVCMetricsManagerClass {
	return getAVVCMetricsManagerClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AVVCMetricsManagerClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AVVCMetricsManagerClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (ac AVVCMetricsManagerClass) Alloc() AVVCMetricsManager {
	rv := objc.SendIfResponds[AVVCMetricsManager](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [AVVCMetricsManager._disposeADAM]
//   - [AVVCMetricsManager.AdamAnalyzeBufferNumFramesTimeStampShouldAnalyze]
//   - [AVVCMetricsManager.AudioIssueDetectorAnalyzeBufferNumFramesTimeStampShouldAnalyze]
//   - [AVVCMetricsManager.AvvcProfilingInfoDictionary]
//   - [AVVCMetricsManager.SetAvvcProfilingInfoDictionary]
//   - [AVVCMetricsManager.CallToStartRecordHostTime]
//   - [AVVCMetricsManager.SetCallToStartRecordHostTime]
//   - [AVVCMetricsManager.CheckAndUpdateReporterID]
//   - [AVVCMetricsManager.DisposeADAM]
//   - [AVVCMetricsManager.GetStringDate]
//   - [AVVCMetricsManager.LogABCMetricCategoryTypeReporterID]
//   - [AVVCMetricsManager.LogProfileMetrics]
//   - [AVVCMetricsManager.LogRecordAudioFormatReporterID]
//   - [AVVCMetricsManager.LogRecordRouteAndPlaybackRouteReporterID]
//   - [AVVCMetricsManager.LogSessionMetricValueCategoryTypeContextReporterID]
//   - [AVVCMetricsManager.LogSessionMetricValueCategoryTypeReporterID]
//   - [AVVCMetricsManager.LogSingleMetricValueCategoryTypeReporterID]
//   - [AVVCMetricsManager.MeasureElapseTimeForMetricBlock]
//   - [AVVCMetricsManager.PublicMetrics]
//   - [AVVCMetricsManager.SetPublicMetrics]
//   - [AVVCMetricsManager.ReporterID]
//   - [AVVCMetricsManager.ResetAudioIssueDetector]
//   - [AVVCMetricsManager.ResetProfileMetrics]
//   - [AVVCMetricsManager.RetrieveMetrics]
//   - [AVVCMetricsManager.RetrieveProfileMetrics]
//   - [AVVCMetricsManager.SetADAMFormatNumFrames]
//   - [AVVCMetricsManager.SetAudioIssueDetectorFormatNumFrames]
//   - [AVVCMetricsManager.UpdateWithReporterID]
//   - [AVVCMetricsManager.VoiceTriggerStartHostTime]
//   - [AVVCMetricsManager.SetVoiceTriggerStartHostTime]
type AVVCMetricsManager struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVVCMetricsManagerFromID constructs a [AVVCMetricsManager] from an objc.ID.
func AVVCMetricsManagerFromID(id objc.ID) AVVCMetricsManager {
	return AVVCMetricsManager{objectivec.Object{ID: id}}
}

// Ensure AVVCMetricsManager implements IAVVCMetricsManager.
var _ IAVVCMetricsManager = AVVCMetricsManager{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [AVVCMetricsManager] class.
//
// # Methods
//
//   - [IAVVCMetricsManager._disposeADAM]
//   - [IAVVCMetricsManager.AdamAnalyzeBufferNumFramesTimeStampShouldAnalyze]
//   - [IAVVCMetricsManager.AudioIssueDetectorAnalyzeBufferNumFramesTimeStampShouldAnalyze]
//   - [IAVVCMetricsManager.AvvcProfilingInfoDictionary]
//   - [IAVVCMetricsManager.SetAvvcProfilingInfoDictionary]
//   - [IAVVCMetricsManager.CallToStartRecordHostTime]
//   - [IAVVCMetricsManager.SetCallToStartRecordHostTime]
//   - [IAVVCMetricsManager.CheckAndUpdateReporterID]
//   - [IAVVCMetricsManager.DisposeADAM]
//   - [IAVVCMetricsManager.GetStringDate]
//   - [IAVVCMetricsManager.LogABCMetricCategoryTypeReporterID]
//   - [IAVVCMetricsManager.LogProfileMetrics]
//   - [IAVVCMetricsManager.LogRecordAudioFormatReporterID]
//   - [IAVVCMetricsManager.LogRecordRouteAndPlaybackRouteReporterID]
//   - [IAVVCMetricsManager.LogSessionMetricValueCategoryTypeContextReporterID]
//   - [IAVVCMetricsManager.LogSessionMetricValueCategoryTypeReporterID]
//   - [IAVVCMetricsManager.LogSingleMetricValueCategoryTypeReporterID]
//   - [IAVVCMetricsManager.MeasureElapseTimeForMetricBlock]
//   - [IAVVCMetricsManager.PublicMetrics]
//   - [IAVVCMetricsManager.SetPublicMetrics]
//   - [IAVVCMetricsManager.ReporterID]
//   - [IAVVCMetricsManager.ResetAudioIssueDetector]
//   - [IAVVCMetricsManager.ResetProfileMetrics]
//   - [IAVVCMetricsManager.RetrieveMetrics]
//   - [IAVVCMetricsManager.RetrieveProfileMetrics]
//   - [IAVVCMetricsManager.SetADAMFormatNumFrames]
//   - [IAVVCMetricsManager.SetAudioIssueDetectorFormatNumFrames]
//   - [IAVVCMetricsManager.UpdateWithReporterID]
//   - [IAVVCMetricsManager.VoiceTriggerStartHostTime]
//   - [IAVVCMetricsManager.SetVoiceTriggerStartHostTime]
type IAVVCMetricsManager interface {
	objectivec.IObject

	// Topic: Methods

	_disposeADAM() int32
	AdamAnalyzeBufferNumFramesTimeStampShouldAnalyze(buffer coreaudiotypes.AudioBufferList, frames uint32, stamp *coreaudiotypes.AudioTimeStamp, analyze bool) int32
	AudioIssueDetectorAnalyzeBufferNumFramesTimeStampShouldAnalyze(buffer coreaudiotypes.AudioBufferList, frames uint32, stamp *coreaudiotypes.AudioTimeStamp, analyze bool) int32
	AvvcProfilingInfoDictionary() foundation.INSDictionary
	SetAvvcProfilingInfoDictionary(value foundation.INSDictionary)
	CallToStartRecordHostTime() uint64
	SetCallToStartRecordHostTime(value uint64)
	CheckAndUpdateReporterID(id int64)
	DisposeADAM() int32
	GetStringDate(date objectivec.IObject) objectivec.IObject
	LogABCMetricCategoryTypeReporterID(aBCMetric objectivec.IObject, category uint32, type_ uint16, id int64)
	LogProfileMetrics(metrics objectivec.IObject)
	LogRecordAudioFormatReporterID(format CAStreamBasicDescription, id int64)
	LogRecordRouteAndPlaybackRouteReporterID(route objectivec.IObject, route2 objectivec.IObject, id int64)
	LogSessionMetricValueCategoryTypeContextReporterID(metric objectivec.IObject, value objectivec.IObject, category uint32, type_ uint16, context objectivec.IObject, id int64)
	LogSessionMetricValueCategoryTypeReporterID(metric objectivec.IObject, value objectivec.IObject, category uint32, type_ uint16, id int64)
	LogSingleMetricValueCategoryTypeReporterID(metric objectivec.IObject, value objectivec.IObject, category uint32, type_ uint16, id int64)
	MeasureElapseTimeForMetricBlock(metric objectivec.IObject, block VoidHandler) bool
	PublicMetrics() foundation.INSDictionary
	SetPublicMetrics(value foundation.INSDictionary)
	ReporterID() int64
	ResetAudioIssueDetector() int32
	ResetProfileMetrics()
	RetrieveMetrics() objectivec.IObject
	RetrieveProfileMetrics() objectivec.IObject
	SetADAMFormatNumFrames(aDAMFormat CAStreamBasicDescription, frames uint32) int32
	SetAudioIssueDetectorFormatNumFrames(format CAStreamBasicDescription, frames uint32) int32
	UpdateWithReporterID(id int64)
	VoiceTriggerStartHostTime() uint64
	SetVoiceTriggerStartHostTime(value uint64)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (a AVVCMetricsManager) Init() AVVCMetricsManager {
	rv := objc.SendIfResponds[AVVCMetricsManager](a.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (a AVVCMetricsManager) Autorelease() AVVCMetricsManager {
	rv := objc.SendIfResponds[AVVCMetricsManager](a.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewAVVCMetricsManager creates a new AVVCMetricsManager instance.
func NewAVVCMetricsManager() AVVCMetricsManager {
	class := getAVVCMetricsManagerClass()
	rv := objc.SendIfResponds[AVVCMetricsManager](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (a AVVCMetricsManager) _disposeADAM() int32 {
	rv := objc.SendIfResponds[int32](a.ID, objc.Sel("_disposeADAM"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCMetricsManager) AdamAnalyzeBufferNumFramesTimeStampShouldAnalyze(buffer coreaudiotypes.AudioBufferList, frames uint32, stamp *coreaudiotypes.AudioTimeStamp, analyze bool) int32 {
	rv := objc.SendIfResponds[int32](a.ID, objc.Sel("adamAnalyzeBuffer:numFrames:timeStamp:shouldAnalyze:"), buffer, frames, unsafe.Pointer(stamp), analyze)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCMetricsManager) AudioIssueDetectorAnalyzeBufferNumFramesTimeStampShouldAnalyze(buffer coreaudiotypes.AudioBufferList, frames uint32, stamp *coreaudiotypes.AudioTimeStamp, analyze bool) int32 {
	rv := objc.SendIfResponds[int32](a.ID, objc.Sel("audioIssueDetectorAnalyzeBuffer:numFrames:timeStamp:shouldAnalyze:"), buffer, frames, unsafe.Pointer(stamp), analyze)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCMetricsManager) CheckAndUpdateReporterID(id int64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("checkAndUpdateReporterID:"), id)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCMetricsManager) DisposeADAM() int32 {
	rv := objc.SendIfResponds[int32](a.ID, objc.Sel("disposeADAM"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCMetricsManager) GetStringDate(date objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("getStringDate:"), date)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCMetricsManager) LogABCMetricCategoryTypeReporterID(aBCMetric objectivec.IObject, category uint32, type_ uint16, id int64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("logABCMetric:category:type:reporterID:"), aBCMetric, category, type_, id)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCMetricsManager) LogProfileMetrics(metrics objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("logProfileMetrics:"), metrics)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCMetricsManager) LogRecordAudioFormatReporterID(format CAStreamBasicDescription, id int64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("logRecordAudioFormat:reporterID:"), format, id)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCMetricsManager) LogRecordRouteAndPlaybackRouteReporterID(route objectivec.IObject, route2 objectivec.IObject, id int64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("logRecordRoute:andPlaybackRoute:reporterID:"), route, route2, id)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCMetricsManager) LogSessionMetricValueCategoryTypeContextReporterID(metric objectivec.IObject, value objectivec.IObject, category uint32, type_ uint16, context objectivec.IObject, id int64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("logSessionMetric:value:category:type:context:reporterID:"), metric, value, category, type_, context, id)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCMetricsManager) LogSessionMetricValueCategoryTypeReporterID(metric objectivec.IObject, value objectivec.IObject, category uint32, type_ uint16, id int64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("logSessionMetric:value:category:type:reporterID:"), metric, value, category, type_, id)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCMetricsManager) LogSingleMetricValueCategoryTypeReporterID(metric objectivec.IObject, value objectivec.IObject, category uint32, type_ uint16, id int64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("logSingleMetric:value:category:type:reporterID:"), metric, value, category, type_, id)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCMetricsManager) MeasureElapseTimeForMetricBlock(metric objectivec.IObject, block VoidHandler) bool {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("measureElapseTimeForMetric:block:"), metric, _block1)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCMetricsManager) ReporterID() int64 {
	rv := objc.SendIfResponds[int64](a.ID, objc.Sel("reporterID"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCMetricsManager) ResetAudioIssueDetector() int32 {
	rv := objc.SendIfResponds[int32](a.ID, objc.Sel("resetAudioIssueDetector"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCMetricsManager) ResetProfileMetrics() {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("resetProfileMetrics"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCMetricsManager) RetrieveMetrics() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("retrieveMetrics"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCMetricsManager) RetrieveProfileMetrics() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("retrieveProfileMetrics"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCMetricsManager) SetADAMFormatNumFrames(aDAMFormat CAStreamBasicDescription, frames uint32) int32 {
	rv := objc.SendIfResponds[int32](a.ID, objc.Sel("setADAMFormat:numFrames:"), aDAMFormat, frames)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCMetricsManager) SetAudioIssueDetectorFormatNumFrames(format CAStreamBasicDescription, frames uint32) int32 {
	rv := objc.SendIfResponds[int32](a.ID, objc.Sel("setAudioIssueDetectorFormat:numFrames:"), format, frames)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCMetricsManager) UpdateWithReporterID(id int64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("updateWithReporterID:"), id)
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCMetricsManagerClass AVVCMetricsManagerClass) CreateSharedManager() {
	objc.SendIfResponds[struct{}](objc.ID(_AVVCMetricsManagerClass.class), objc.Sel("createSharedManager"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCMetricsManagerClass AVVCMetricsManagerClass) DestroySharedManager() {
	objc.SendIfResponds[struct{}](objc.ID(_AVVCMetricsManagerClass.class), objc.Sel("destroySharedManager"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCMetricsManagerClass AVVCMetricsManagerClass) GetLock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](objc.ID(_AVVCMetricsManagerClass.class), objc.Sel("getLock"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCMetricsManagerClass AVVCMetricsManagerClass) SharedManager() AVVCMetricsManager {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_AVVCMetricsManagerClass.class), objc.Sel("sharedManager"))
	return AVVCMetricsManagerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCMetricsManager) AvvcProfilingInfoDictionary() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("avvcProfilingInfoDictionary"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCMetricsManager) SetAvvcProfilingInfoDictionary(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setAvvcProfilingInfoDictionary:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCMetricsManager) CallToStartRecordHostTime() uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("callToStartRecordHostTime"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCMetricsManager) SetCallToStartRecordHostTime(value uint64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setCallToStartRecordHostTime:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCMetricsManager) PublicMetrics() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("publicMetrics"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCMetricsManager) SetPublicMetrics(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setPublicMetrics:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCMetricsManager) VoiceTriggerStartHostTime() uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("voiceTriggerStartHostTime"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCMetricsManager) SetVoiceTriggerStartHostTime(value uint64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setVoiceTriggerStartHostTime:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MeasureElapseTimeForMetricBlockSync is a synchronous wrapper around [AVVCMetricsManager.MeasureElapseTimeForMetricBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVCMetricsManager) MeasureElapseTimeForMetricBlockSync(ctx context.Context, metric objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	a.MeasureElapseTimeForMetricBlock(metric, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
