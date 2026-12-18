// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVVCStartRecordSettings] class.
var (
	_AVVCStartRecordSettingsClass     AVVCStartRecordSettingsClass
	_AVVCStartRecordSettingsClassOnce sync.Once
)

func getAVVCStartRecordSettingsClass() AVVCStartRecordSettingsClass {
	_AVVCStartRecordSettingsClassOnce.Do(func() {
		_AVVCStartRecordSettingsClass = AVVCStartRecordSettingsClass{class: objc.GetClass("AVVCStartRecordSettings")}
	})
	return _AVVCStartRecordSettingsClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAVVCStartRecordSettingsClass returns the class object for AVVCStartRecordSettings.
func GetAVVCStartRecordSettingsClass() AVVCStartRecordSettingsClass {
	return getAVVCStartRecordSettingsClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AVVCStartRecordSettingsClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AVVCStartRecordSettingsClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (ac AVVCStartRecordSettingsClass) Alloc() AVVCStartRecordSettings {
	rv := objc.SendIfResponds[AVVCStartRecordSettings](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [AVVCStartRecordSettings.SkipAlert]
//   - [AVVCStartRecordSettings.SetSkipAlert]
//   - [AVVCStartRecordSettings.StartAlert]
//   - [AVVCStartRecordSettings.SetStartAlert]
//   - [AVVCStartRecordSettings.StartAnchorPoint]
//   - [AVVCStartRecordSettings.SetStartAnchorPoint]
//   - [AVVCStartRecordSettings.StartHostTime]
//   - [AVVCStartRecordSettings.SetStartHostTime]
//   - [AVVCStartRecordSettings.StopAlert]
//   - [AVVCStartRecordSettings.SetStopAlert]
//   - [AVVCStartRecordSettings.StopOnErrorAlert]
//   - [AVVCStartRecordSettings.SetStopOnErrorAlert]
//   - [AVVCStartRecordSettings.StreamID]
//   - [AVVCStartRecordSettings.SetStreamID]
//   - [AVVCStartRecordSettings.InitWithStreamIDAtStartHostTime]
type AVVCStartRecordSettings struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVVCStartRecordSettingsFromID constructs a [AVVCStartRecordSettings] from an objc.ID.
func AVVCStartRecordSettingsFromID(id objc.ID) AVVCStartRecordSettings {
	return AVVCStartRecordSettings{objectivec.Object{ID: id}}
}

// Ensure AVVCStartRecordSettings implements IAVVCStartRecordSettings.
var _ IAVVCStartRecordSettings = AVVCStartRecordSettings{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [AVVCStartRecordSettings] class.
//
// # Methods
//
//   - [IAVVCStartRecordSettings.SkipAlert]
//   - [IAVVCStartRecordSettings.SetSkipAlert]
//   - [IAVVCStartRecordSettings.StartAlert]
//   - [IAVVCStartRecordSettings.SetStartAlert]
//   - [IAVVCStartRecordSettings.StartAnchorPoint]
//   - [IAVVCStartRecordSettings.SetStartAnchorPoint]
//   - [IAVVCStartRecordSettings.StartHostTime]
//   - [IAVVCStartRecordSettings.SetStartHostTime]
//   - [IAVVCStartRecordSettings.StopAlert]
//   - [IAVVCStartRecordSettings.SetStopAlert]
//   - [IAVVCStartRecordSettings.StopOnErrorAlert]
//   - [IAVVCStartRecordSettings.SetStopOnErrorAlert]
//   - [IAVVCStartRecordSettings.StreamID]
//   - [IAVVCStartRecordSettings.SetStreamID]
//   - [IAVVCStartRecordSettings.InitWithStreamIDAtStartHostTime]
type IAVVCStartRecordSettings interface {
	objectivec.IObject

	// Topic: Methods

	SkipAlert() bool
	SetSkipAlert(value bool)
	StartAlert() int64
	SetStartAlert(value int64)
	StartAnchorPoint() uint32
	SetStartAnchorPoint(value uint32)
	StartHostTime() uint64
	SetStartHostTime(value uint64)
	StopAlert() int64
	SetStopAlert(value int64)
	StopOnErrorAlert() int64
	SetStopOnErrorAlert(value int64)
	StreamID() uint64
	SetStreamID(value uint64)
	InitWithStreamIDAtStartHostTime(id uint64, time uint64) AVVCStartRecordSettings
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (a AVVCStartRecordSettings) Init() AVVCStartRecordSettings {
	rv := objc.SendIfResponds[AVVCStartRecordSettings](a.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (a AVVCStartRecordSettings) Autorelease() AVVCStartRecordSettings {
	rv := objc.SendIfResponds[AVVCStartRecordSettings](a.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewAVVCStartRecordSettings creates a new AVVCStartRecordSettings instance.
func NewAVVCStartRecordSettings() AVVCStartRecordSettings {
	class := getAVVCStartRecordSettingsClass()
	rv := objc.SendIfResponds[AVVCStartRecordSettings](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewAVVCStartRecordSettingsWithStreamIDAtStartHostTime(id uint64, time uint64) AVVCStartRecordSettings {
	instance := getAVVCStartRecordSettingsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStreamID:atStartHostTime:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return AVVCStartRecordSettings{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStreamID:atStartHostTime:"), id, time)
	return AVVCStartRecordSettingsFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCStartRecordSettings) InitWithStreamIDAtStartHostTime(id uint64, time uint64) AVVCStartRecordSettings {
	rv := objc.SendIfResponds[AVVCStartRecordSettings](a.ID, objc.Sel("initWithStreamID:atStartHostTime:"), id, time)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCStartRecordSettings) SkipAlert() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("skipAlert"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCStartRecordSettings) SetSkipAlert(value bool) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setSkipAlert:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCStartRecordSettings) StartAlert() int64 {
	rv := objc.SendIfResponds[int64](a.ID, objc.Sel("startAlert"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCStartRecordSettings) SetStartAlert(value int64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setStartAlert:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCStartRecordSettings) StartAnchorPoint() uint32 {
	rv := objc.SendIfResponds[uint32](a.ID, objc.Sel("startAnchorPoint"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCStartRecordSettings) SetStartAnchorPoint(value uint32) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setStartAnchorPoint:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCStartRecordSettings) StartHostTime() uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("startHostTime"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCStartRecordSettings) SetStartHostTime(value uint64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setStartHostTime:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCStartRecordSettings) StopAlert() int64 {
	rv := objc.SendIfResponds[int64](a.ID, objc.Sel("stopAlert"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCStartRecordSettings) SetStopAlert(value int64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setStopAlert:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCStartRecordSettings) StopOnErrorAlert() int64 {
	rv := objc.SendIfResponds[int64](a.ID, objc.Sel("stopOnErrorAlert"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCStartRecordSettings) SetStopOnErrorAlert(value int64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setStopOnErrorAlert:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCStartRecordSettings) StreamID() uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("streamID"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCStartRecordSettings) SetStreamID(value uint64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setStreamID:"), value)
}
