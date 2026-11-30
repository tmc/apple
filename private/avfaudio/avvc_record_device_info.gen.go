// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVVCRecordDeviceInfo] class.
var (
	_AVVCRecordDeviceInfoClass     AVVCRecordDeviceInfoClass
	_AVVCRecordDeviceInfoClassOnce sync.Once
)

func getAVVCRecordDeviceInfoClass() AVVCRecordDeviceInfoClass {
	_AVVCRecordDeviceInfoClassOnce.Do(func() {
		_AVVCRecordDeviceInfoClass = AVVCRecordDeviceInfoClass{class: objc.GetClass("AVVCRecordDeviceInfo")}
	})
	return _AVVCRecordDeviceInfoClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAVVCRecordDeviceInfoClass returns the class object for AVVCRecordDeviceInfo.
func GetAVVCRecordDeviceInfoClass() AVVCRecordDeviceInfoClass {
	return getAVVCRecordDeviceInfoClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AVVCRecordDeviceInfoClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AVVCRecordDeviceInfoClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (ac AVVCRecordDeviceInfoClass) Alloc() AVVCRecordDeviceInfo {
	rv := objc.SendIfResponds[AVVCRecordDeviceInfo](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [AVVCRecordDeviceInfo.HalDeviceUID]
//   - [AVVCRecordDeviceInfo.IsRemoteDevice]
//   - [AVVCRecordDeviceInfo.IsUpsamplingSourceAudio]
//   - [AVVCRecordDeviceInfo.RecordRoute]
//   - [AVVCRecordDeviceInfo.RemoteDeviceCategory]
//   - [AVVCRecordDeviceInfo.RemoteDeviceUID]
//   - [AVVCRecordDeviceInfo.RemoteDeviceUIDString]
//   - [AVVCRecordDeviceInfo.RemoteProductIdentifier]
type AVVCRecordDeviceInfo struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVVCRecordDeviceInfoFromID constructs a [AVVCRecordDeviceInfo] from an objc.ID.
func AVVCRecordDeviceInfoFromID(id objc.ID) AVVCRecordDeviceInfo {
	return AVVCRecordDeviceInfo{objectivec.Object{ID: id}}
}

// Ensure AVVCRecordDeviceInfo implements IAVVCRecordDeviceInfo.
var _ IAVVCRecordDeviceInfo = AVVCRecordDeviceInfo{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [AVVCRecordDeviceInfo] class.
//
// # Methods
//
//   - [IAVVCRecordDeviceInfo.HalDeviceUID]
//   - [IAVVCRecordDeviceInfo.IsRemoteDevice]
//   - [IAVVCRecordDeviceInfo.IsUpsamplingSourceAudio]
//   - [IAVVCRecordDeviceInfo.RecordRoute]
//   - [IAVVCRecordDeviceInfo.RemoteDeviceCategory]
//   - [IAVVCRecordDeviceInfo.RemoteDeviceUID]
//   - [IAVVCRecordDeviceInfo.RemoteDeviceUIDString]
//   - [IAVVCRecordDeviceInfo.RemoteProductIdentifier]
type IAVVCRecordDeviceInfo interface {
	objectivec.IObject

	// Topic: Methods

	HalDeviceUID() string
	IsRemoteDevice() bool
	IsUpsamplingSourceAudio() bool
	RecordRoute() string
	RemoteDeviceCategory() uint32
	RemoteDeviceUID() foundation.NSUUID
	RemoteDeviceUIDString() string
	RemoteProductIdentifier() string
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (a AVVCRecordDeviceInfo) Init() AVVCRecordDeviceInfo {
	rv := objc.SendIfResponds[AVVCRecordDeviceInfo](a.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (a AVVCRecordDeviceInfo) Autorelease() AVVCRecordDeviceInfo {
	rv := objc.SendIfResponds[AVVCRecordDeviceInfo](a.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewAVVCRecordDeviceInfo creates a new AVVCRecordDeviceInfo instance.
func NewAVVCRecordDeviceInfo() AVVCRecordDeviceInfo {
	class := getAVVCRecordDeviceInfoClass()
	rv := objc.SendIfResponds[AVVCRecordDeviceInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCRecordDeviceInfo) HalDeviceUID() string {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("halDeviceUID"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCRecordDeviceInfo) IsRemoteDevice() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("isRemoteDevice"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCRecordDeviceInfo) IsUpsamplingSourceAudio() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("isUpsamplingSourceAudio"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCRecordDeviceInfo) RecordRoute() string {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("recordRoute"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCRecordDeviceInfo) RemoteDeviceCategory() uint32 {
	rv := objc.SendIfResponds[uint32](a.ID, objc.Sel("remoteDeviceCategory"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCRecordDeviceInfo) RemoteDeviceUID() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("remoteDeviceUID"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCRecordDeviceInfo) RemoteDeviceUIDString() string {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("remoteDeviceUIDString"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCRecordDeviceInfo) RemoteProductIdentifier() string {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("remoteProductIdentifier"))
	return foundation.NSStringFromID(rv).String()
}
