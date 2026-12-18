// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"context"
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVVoiceTriggerClient] class.
var (
	_AVVoiceTriggerClientClass     AVVoiceTriggerClientClass
	_AVVoiceTriggerClientClassOnce sync.Once
)

func getAVVoiceTriggerClientClass() AVVoiceTriggerClientClass {
	_AVVoiceTriggerClientClassOnce.Do(func() {
		_AVVoiceTriggerClientClass = AVVoiceTriggerClientClass{class: objc.GetClass("AVVoiceTriggerClient")}
	})
	return _AVVoiceTriggerClientClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAVVoiceTriggerClientClass returns the class object for AVVoiceTriggerClient.
func GetAVVoiceTriggerClientClass() AVVoiceTriggerClientClass {
	return getAVVoiceTriggerClientClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AVVoiceTriggerClientClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AVVoiceTriggerClientClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (ac AVVoiceTriggerClientClass) Alloc() AVVoiceTriggerClient {
	rv := objc.SendIfResponds[AVVoiceTriggerClient](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [AVVoiceTriggerClient.ActivateSecureSession]
//   - [AVVoiceTriggerClient.CallServerCrashedBlock]
//   - [AVVoiceTriggerClient.CallServerResetBlock]
//   - [AVVoiceTriggerClient.ClientType]
//   - [AVVoiceTriggerClient.SetClientType]
//   - [AVVoiceTriggerClient.EnableBargeInModeCompletionBlock]
//   - [AVVoiceTriggerClient.EnableListeningOnPortsCompletionBlock]
//   - [AVVoiceTriggerClient.EnableSpeakerStateListening]
//   - [AVVoiceTriggerClient.EnableSpeakerStateListeningCompletionBlock]
//   - [AVVoiceTriggerClient.EnableVoiceTriggerListening]
//   - [AVVoiceTriggerClient.EnableVoiceTriggerListeningCompletionBlock]
//   - [AVVoiceTriggerClient.GetInputChannelInfoCompletion]
//   - [AVVoiceTriggerClient.IsSiriClient]
//   - [AVVoiceTriggerClient.ListeningEnabledCompletionBlock]
//   - [AVVoiceTriggerClient.PortStateActiveCompletionBlock]
//   - [AVVoiceTriggerClient.PortStateChangedNotification]
//   - [AVVoiceTriggerClient.RecordingAuditTokenList]
//   - [AVVoiceTriggerClient.RecordingPIDList]
//   - [AVVoiceTriggerClient.SecureSessionServerCrash]
//   - [AVVoiceTriggerClient.SecureSessionServerReset]
//   - [AVVoiceTriggerClient.SetAvvcServerCrashedBlock]
//   - [AVVoiceTriggerClient.SetAvvcServerResetBlock]
//   - [AVVoiceTriggerClient.SetAggressiveECModeCompletionBlock]
//   - [AVVoiceTriggerClient.SetListeningPropertyCompletionBlock]
//   - [AVVoiceTriggerClient.SetPortStateChangedBlock]
//   - [AVVoiceTriggerClient.SetServerCrashedBlock]
//   - [AVVoiceTriggerClient.SetServerResetBlock]
//   - [AVVoiceTriggerClient.SetSiriClientRecordStateChangedBlock]
//   - [AVVoiceTriggerClient.SetSpeakerMuteStateChangedBlock]
//   - [AVVoiceTriggerClient.SetSpeakerStateChangedBlock]
//   - [AVVoiceTriggerClient.SetVoiceTriggerBlock]
//   - [AVVoiceTriggerClient.SiriClientRecordStateChangedNotificationRecordingCount]
//   - [AVVoiceTriggerClient.SiriClientsRecordingCompletionBlock]
//   - [AVVoiceTriggerClient.SpeakerMuteStateChangedNotification]
//   - [AVVoiceTriggerClient.SpeakerStateActive]
//   - [AVVoiceTriggerClient.SpeakerStateActiveCompletionBlock]
//   - [AVVoiceTriggerClient.SpeakerStateChangedNotification]
//   - [AVVoiceTriggerClient.SpeakerStateMuted]
//   - [AVVoiceTriggerClient.SpeakerStateMutedCompletionBlock]
//   - [AVVoiceTriggerClient.UpdateVoiceTriggerConfiguration]
//   - [AVVoiceTriggerClient.UpdateVoiceTriggerConfigurationCompletionBlock]
//   - [AVVoiceTriggerClient.VoiceTriggerNotification]
//   - [AVVoiceTriggerClient.VoiceTriggerPastDataFramesAvailable]
//   - [AVVoiceTriggerClient.VoiceTriggerPastDataFramesAvailableCompletion]
//   - [AVVoiceTriggerClient.VoiceTriggerServerConnection]
//   - [AVVoiceTriggerClient.InitWithValue]
type AVVoiceTriggerClient struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVVoiceTriggerClientFromID constructs a [AVVoiceTriggerClient] from an objc.ID.
func AVVoiceTriggerClientFromID(id objc.ID) AVVoiceTriggerClient {
	return AVVoiceTriggerClient{objectivec.Object{ID: id}}
}

// Ensure AVVoiceTriggerClient implements IAVVoiceTriggerClient.
var _ IAVVoiceTriggerClient = AVVoiceTriggerClient{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [AVVoiceTriggerClient] class.
//
// # Methods
//
//   - [IAVVoiceTriggerClient.ActivateSecureSession]
//   - [IAVVoiceTriggerClient.CallServerCrashedBlock]
//   - [IAVVoiceTriggerClient.CallServerResetBlock]
//   - [IAVVoiceTriggerClient.ClientType]
//   - [IAVVoiceTriggerClient.SetClientType]
//   - [IAVVoiceTriggerClient.EnableBargeInModeCompletionBlock]
//   - [IAVVoiceTriggerClient.EnableListeningOnPortsCompletionBlock]
//   - [IAVVoiceTriggerClient.EnableSpeakerStateListening]
//   - [IAVVoiceTriggerClient.EnableSpeakerStateListeningCompletionBlock]
//   - [IAVVoiceTriggerClient.EnableVoiceTriggerListening]
//   - [IAVVoiceTriggerClient.EnableVoiceTriggerListeningCompletionBlock]
//   - [IAVVoiceTriggerClient.GetInputChannelInfoCompletion]
//   - [IAVVoiceTriggerClient.IsSiriClient]
//   - [IAVVoiceTriggerClient.ListeningEnabledCompletionBlock]
//   - [IAVVoiceTriggerClient.PortStateActiveCompletionBlock]
//   - [IAVVoiceTriggerClient.PortStateChangedNotification]
//   - [IAVVoiceTriggerClient.RecordingAuditTokenList]
//   - [IAVVoiceTriggerClient.RecordingPIDList]
//   - [IAVVoiceTriggerClient.SecureSessionServerCrash]
//   - [IAVVoiceTriggerClient.SecureSessionServerReset]
//   - [IAVVoiceTriggerClient.SetAvvcServerCrashedBlock]
//   - [IAVVoiceTriggerClient.SetAvvcServerResetBlock]
//   - [IAVVoiceTriggerClient.SetAggressiveECModeCompletionBlock]
//   - [IAVVoiceTriggerClient.SetListeningPropertyCompletionBlock]
//   - [IAVVoiceTriggerClient.SetPortStateChangedBlock]
//   - [IAVVoiceTriggerClient.SetServerCrashedBlock]
//   - [IAVVoiceTriggerClient.SetServerResetBlock]
//   - [IAVVoiceTriggerClient.SetSiriClientRecordStateChangedBlock]
//   - [IAVVoiceTriggerClient.SetSpeakerMuteStateChangedBlock]
//   - [IAVVoiceTriggerClient.SetSpeakerStateChangedBlock]
//   - [IAVVoiceTriggerClient.SetVoiceTriggerBlock]
//   - [IAVVoiceTriggerClient.SiriClientRecordStateChangedNotificationRecordingCount]
//   - [IAVVoiceTriggerClient.SiriClientsRecordingCompletionBlock]
//   - [IAVVoiceTriggerClient.SpeakerMuteStateChangedNotification]
//   - [IAVVoiceTriggerClient.SpeakerStateActive]
//   - [IAVVoiceTriggerClient.SpeakerStateActiveCompletionBlock]
//   - [IAVVoiceTriggerClient.SpeakerStateChangedNotification]
//   - [IAVVoiceTriggerClient.SpeakerStateMuted]
//   - [IAVVoiceTriggerClient.SpeakerStateMutedCompletionBlock]
//   - [IAVVoiceTriggerClient.UpdateVoiceTriggerConfiguration]
//   - [IAVVoiceTriggerClient.UpdateVoiceTriggerConfigurationCompletionBlock]
//   - [IAVVoiceTriggerClient.VoiceTriggerNotification]
//   - [IAVVoiceTriggerClient.VoiceTriggerPastDataFramesAvailable]
//   - [IAVVoiceTriggerClient.VoiceTriggerPastDataFramesAvailableCompletion]
//   - [IAVVoiceTriggerClient.VoiceTriggerServerConnection]
//   - [IAVVoiceTriggerClient.InitWithValue]
type IAVVoiceTriggerClient interface {
	objectivec.IObject

	// Topic: Methods

	ActivateSecureSession(session bool) objectivec.IObject
	CallServerCrashedBlock()
	CallServerResetBlock()
	ClientType() int64
	SetClientType(value int64)
	EnableBargeInModeCompletionBlock(mode bool, block VoidHandler)
	EnableListeningOnPortsCompletionBlock(ports objectivec.IObject, block VoidHandler)
	EnableSpeakerStateListening(listening bool)
	EnableSpeakerStateListeningCompletionBlock(listening bool, block VoidHandler)
	EnableVoiceTriggerListening(listening bool)
	EnableVoiceTriggerListeningCompletionBlock(listening bool, block VoidHandler)
	GetInputChannelInfoCompletion(completion VoidHandler)
	IsSiriClient() bool
	ListeningEnabledCompletionBlock(block VoidHandler)
	PortStateActiveCompletionBlock(block VoidHandler)
	PortStateChangedNotification(notification objectivec.IObject)
	RecordingAuditTokenList() objectivec.IObject
	RecordingPIDList() objectivec.IObject
	SecureSessionServerCrash()
	SecureSessionServerReset()
	SetAvvcServerCrashedBlock(block VoidHandler)
	SetAvvcServerResetBlock(block VoidHandler)
	SetAggressiveECModeCompletionBlock(eCMode bool, block VoidHandler)
	SetListeningPropertyCompletionBlock(property bool, block VoidHandler)
	SetPortStateChangedBlock(block VoidHandler)
	SetServerCrashedBlock(block VoidHandler)
	SetServerResetBlock(block VoidHandler)
	SetSiriClientRecordStateChangedBlock(block VoidHandler)
	SetSpeakerMuteStateChangedBlock(block VoidHandler)
	SetSpeakerStateChangedBlock(block VoidHandler)
	SetVoiceTriggerBlock(block VoidHandler)
	SiriClientRecordStateChangedNotificationRecordingCount(notification bool, count uint64)
	SiriClientsRecordingCompletionBlock(block VoidHandler)
	SpeakerMuteStateChangedNotification(notification bool)
	SpeakerStateActive() bool
	SpeakerStateActiveCompletionBlock(block VoidHandler)
	SpeakerStateChangedNotification(notification objectivec.IObject)
	SpeakerStateMuted() bool
	SpeakerStateMutedCompletionBlock(block VoidHandler)
	UpdateVoiceTriggerConfiguration(configuration objectivec.IObject)
	UpdateVoiceTriggerConfigurationCompletionBlock(configuration objectivec.IObject, block VoidHandler)
	VoiceTriggerNotification(notification objectivec.IObject)
	VoiceTriggerPastDataFramesAvailable() uint64
	VoiceTriggerPastDataFramesAvailableCompletion(completion VoidHandler)
	VoiceTriggerServerConnection() objectivec.IObject
	InitWithValue(init_ int64) AVVoiceTriggerClient
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (a AVVoiceTriggerClient) Init() AVVoiceTriggerClient {
	rv := objc.SendIfResponds[AVVoiceTriggerClient](a.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (a AVVoiceTriggerClient) Autorelease() AVVoiceTriggerClient {
	rv := objc.SendIfResponds[AVVoiceTriggerClient](a.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewAVVoiceTriggerClient creates a new AVVoiceTriggerClient instance.
func NewAVVoiceTriggerClient() AVVoiceTriggerClient {
	class := getAVVoiceTriggerClientClass()
	rv := objc.SendIfResponds[AVVoiceTriggerClient](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewAVVoiceTriggerClientWithValue(init_ int64) AVVoiceTriggerClient {
	instance := getAVVoiceTriggerClientClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("init:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return AVVoiceTriggerClient{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("init:"), init_)
	return AVVoiceTriggerClientFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) ActivateSecureSession(session bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("activateSecureSession:"), session)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) CallServerCrashedBlock() {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("callServerCrashedBlock"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) CallServerResetBlock() {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("callServerResetBlock"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) EnableBargeInModeCompletionBlock(mode bool, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("enableBargeInMode:completionBlock:"), mode, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) EnableListeningOnPortsCompletionBlock(ports objectivec.IObject, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("enableListeningOnPorts:completionBlock:"), ports, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) EnableSpeakerStateListening(listening bool) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("enableSpeakerStateListening:"), listening)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) EnableSpeakerStateListeningCompletionBlock(listening bool, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("enableSpeakerStateListening:completionBlock:"), listening, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) EnableVoiceTriggerListening(listening bool) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("enableVoiceTriggerListening:"), listening)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) EnableVoiceTriggerListeningCompletionBlock(listening bool, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("enableVoiceTriggerListening:completionBlock:"), listening, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) GetInputChannelInfoCompletion(completion VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(completion)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("getInputChannelInfoCompletion:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) IsSiriClient() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("isSiriClient"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) ListeningEnabledCompletionBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("listeningEnabledCompletionBlock:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) PortStateActiveCompletionBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("portStateActiveCompletionBlock:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) PortStateChangedNotification(notification objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("portStateChangedNotification:"), notification)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) RecordingAuditTokenList() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("recordingAuditTokenList"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) RecordingPIDList() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("recordingPIDList"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) SecureSessionServerCrash() {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("secureSessionServerCrash"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) SecureSessionServerReset() {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("secureSessionServerReset"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) SetAggressiveECModeCompletionBlock(eCMode bool, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setAggressiveECMode:completionBlock:"), eCMode, _block1)
}

var _avvoicetriggerclient_setavvcservercrashedblock_p0_key byte

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) SetAvvcServerCrashedBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setAvvcServerCrashedBlock:"), _block0)
}

var _avvoicetriggerclient_setavvcserverresetblock_p0_key byte

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) SetAvvcServerResetBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setAvvcServerResetBlock:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) SetListeningPropertyCompletionBlock(property bool, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setListeningProperty:completionBlock:"), property, _block1)
}

var _avvoicetriggerclient_setportstatechangedblock_p0_key byte

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) SetPortStateChangedBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setPortStateChangedBlock:"), _block0)
}

var _avvoicetriggerclient_setservercrashedblock_p0_key byte

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) SetServerCrashedBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setServerCrashedBlock:"), _block0)
}

var _avvoicetriggerclient_setserverresetblock_p0_key byte

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) SetServerResetBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setServerResetBlock:"), _block0)
}

var _avvoicetriggerclient_setsiriclientrecordstatechangedblock_p0_key byte

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) SetSiriClientRecordStateChangedBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setSiriClientRecordStateChangedBlock:"), _block0)
}

var _avvoicetriggerclient_setspeakermutestatechangedblock_p0_key byte

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) SetSpeakerMuteStateChangedBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setSpeakerMuteStateChangedBlock:"), _block0)
}

var _avvoicetriggerclient_setspeakerstatechangedblock_p0_key byte

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) SetSpeakerStateChangedBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setSpeakerStateChangedBlock:"), _block0)
}

var _avvoicetriggerclient_setvoicetriggerblock_p0_key byte

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) SetVoiceTriggerBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setVoiceTriggerBlock:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) SiriClientRecordStateChangedNotificationRecordingCount(notification bool, count uint64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("siriClientRecordStateChangedNotification:recordingCount:"), notification, count)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) SiriClientsRecordingCompletionBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("siriClientsRecordingCompletionBlock:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) SpeakerMuteStateChangedNotification(notification bool) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("speakerMuteStateChangedNotification:"), notification)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) SpeakerStateActive() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("speakerStateActive"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) SpeakerStateActiveCompletionBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("speakerStateActiveCompletionBlock:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) SpeakerStateChangedNotification(notification objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("speakerStateChangedNotification:"), notification)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) SpeakerStateMuted() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("speakerStateMuted"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) SpeakerStateMutedCompletionBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("speakerStateMutedCompletionBlock:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) UpdateVoiceTriggerConfiguration(configuration objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("updateVoiceTriggerConfiguration:"), configuration)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) UpdateVoiceTriggerConfigurationCompletionBlock(configuration objectivec.IObject, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("updateVoiceTriggerConfiguration:completionBlock:"), configuration, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) VoiceTriggerNotification(notification objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("voiceTriggerNotification:"), notification)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) VoiceTriggerPastDataFramesAvailableCompletion(completion VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(completion)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("voiceTriggerPastDataFramesAvailableCompletion:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) VoiceTriggerServerConnection() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("voiceTriggerServerConnection"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) InitWithValue(init_ int64) AVVoiceTriggerClient {
	rv := objc.SendIfResponds[AVVoiceTriggerClient](a.ID, objc.Sel("init:"), init_)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVoiceTriggerClientClass AVVoiceTriggerClientClass) IsAPIAvailable() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_AVVoiceTriggerClientClass.class), objc.Sel("isAPIAvailable"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVoiceTriggerClientClass AVVoiceTriggerClientClass) SharedInstance() AVVoiceTriggerClient {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_AVVoiceTriggerClientClass.class), objc.Sel("sharedInstance"))
	return AVVoiceTriggerClientFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVoiceTriggerClientClass AVVoiceTriggerClientClass) SharedInstanceWithInstance(instance int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_AVVoiceTriggerClientClass.class), objc.Sel("sharedInstance:"), instance)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVoiceTriggerClientClass AVVoiceTriggerClientClass) SupportsDuckingOnSpeakerOutput() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_AVVoiceTriggerClientClass.class), objc.Sel("supportsDuckingOnSpeakerOutput"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) ClientType() int64 {
	rv := objc.SendIfResponds[int64](a.ID, objc.Sel("clientType"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) SetClientType(value int64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setClientType:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceTriggerClient) VoiceTriggerPastDataFramesAvailable() uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("voiceTriggerPastDataFramesAvailable"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// EnableBargeInModeCompletionBlockSync is a synchronous wrapper around [AVVoiceTriggerClient.EnableBargeInModeCompletionBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceTriggerClient) EnableBargeInModeCompletionBlockSync(ctx context.Context, mode bool) error {
	done := make(chan struct{}, 1)
	a.EnableBargeInModeCompletionBlock(mode, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// EnableListeningOnPortsCompletionBlockSync is a synchronous wrapper around [AVVoiceTriggerClient.EnableListeningOnPortsCompletionBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceTriggerClient) EnableListeningOnPortsCompletionBlockSync(ctx context.Context, ports objectivec.IObject) error {
	done := make(chan struct{}, 1)
	a.EnableListeningOnPortsCompletionBlock(ports, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// EnableSpeakerStateListeningCompletionBlockSync is a synchronous wrapper around [AVVoiceTriggerClient.EnableSpeakerStateListeningCompletionBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceTriggerClient) EnableSpeakerStateListeningCompletionBlockSync(ctx context.Context, listening bool) error {
	done := make(chan struct{}, 1)
	a.EnableSpeakerStateListeningCompletionBlock(listening, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// EnableVoiceTriggerListeningCompletionBlockSync is a synchronous wrapper around [AVVoiceTriggerClient.EnableVoiceTriggerListeningCompletionBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceTriggerClient) EnableVoiceTriggerListeningCompletionBlockSync(ctx context.Context, listening bool) error {
	done := make(chan struct{}, 1)
	a.EnableVoiceTriggerListeningCompletionBlock(listening, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetInputChannelInfoCompletionSync is a synchronous wrapper around [AVVoiceTriggerClient.GetInputChannelInfoCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceTriggerClient) GetInputChannelInfoCompletionSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	a.GetInputChannelInfoCompletion(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ListeningEnabledCompletionBlockSync is a synchronous wrapper around [AVVoiceTriggerClient.ListeningEnabledCompletionBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceTriggerClient) ListeningEnabledCompletionBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	a.ListeningEnabledCompletionBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PortStateActiveCompletionBlockSync is a synchronous wrapper around [AVVoiceTriggerClient.PortStateActiveCompletionBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceTriggerClient) PortStateActiveCompletionBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	a.PortStateActiveCompletionBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetAggressiveECModeCompletionBlockSync is a synchronous wrapper around [AVVoiceTriggerClient.SetAggressiveECModeCompletionBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceTriggerClient) SetAggressiveECModeCompletionBlockSync(ctx context.Context, eCMode bool) error {
	done := make(chan struct{}, 1)
	a.SetAggressiveECModeCompletionBlock(eCMode, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetAvvcServerCrashedBlockSync is a synchronous wrapper around [AVVoiceTriggerClient.SetAvvcServerCrashedBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceTriggerClient) SetAvvcServerCrashedBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	a.SetAvvcServerCrashedBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetAvvcServerResetBlockSync is a synchronous wrapper around [AVVoiceTriggerClient.SetAvvcServerResetBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceTriggerClient) SetAvvcServerResetBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	a.SetAvvcServerResetBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetListeningPropertyCompletionBlockSync is a synchronous wrapper around [AVVoiceTriggerClient.SetListeningPropertyCompletionBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceTriggerClient) SetListeningPropertyCompletionBlockSync(ctx context.Context, property bool) error {
	done := make(chan struct{}, 1)
	a.SetListeningPropertyCompletionBlock(property, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetPortStateChangedBlockSync is a synchronous wrapper around [AVVoiceTriggerClient.SetPortStateChangedBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceTriggerClient) SetPortStateChangedBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	a.SetPortStateChangedBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetServerCrashedBlockSync is a synchronous wrapper around [AVVoiceTriggerClient.SetServerCrashedBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceTriggerClient) SetServerCrashedBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	a.SetServerCrashedBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetServerResetBlockSync is a synchronous wrapper around [AVVoiceTriggerClient.SetServerResetBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceTriggerClient) SetServerResetBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	a.SetServerResetBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetSiriClientRecordStateChangedBlockSync is a synchronous wrapper around [AVVoiceTriggerClient.SetSiriClientRecordStateChangedBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceTriggerClient) SetSiriClientRecordStateChangedBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	a.SetSiriClientRecordStateChangedBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetSpeakerMuteStateChangedBlockSync is a synchronous wrapper around [AVVoiceTriggerClient.SetSpeakerMuteStateChangedBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceTriggerClient) SetSpeakerMuteStateChangedBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	a.SetSpeakerMuteStateChangedBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetSpeakerStateChangedBlockSync is a synchronous wrapper around [AVVoiceTriggerClient.SetSpeakerStateChangedBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceTriggerClient) SetSpeakerStateChangedBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	a.SetSpeakerStateChangedBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetVoiceTriggerBlockSync is a synchronous wrapper around [AVVoiceTriggerClient.SetVoiceTriggerBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceTriggerClient) SetVoiceTriggerBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	a.SetVoiceTriggerBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SiriClientsRecordingCompletionBlockSync is a synchronous wrapper around [AVVoiceTriggerClient.SiriClientsRecordingCompletionBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceTriggerClient) SiriClientsRecordingCompletionBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	a.SiriClientsRecordingCompletionBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SpeakerStateActiveCompletionBlockSync is a synchronous wrapper around [AVVoiceTriggerClient.SpeakerStateActiveCompletionBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceTriggerClient) SpeakerStateActiveCompletionBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	a.SpeakerStateActiveCompletionBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SpeakerStateMutedCompletionBlockSync is a synchronous wrapper around [AVVoiceTriggerClient.SpeakerStateMutedCompletionBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceTriggerClient) SpeakerStateMutedCompletionBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	a.SpeakerStateMutedCompletionBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// UpdateVoiceTriggerConfigurationCompletionBlockSync is a synchronous wrapper around [AVVoiceTriggerClient.UpdateVoiceTriggerConfigurationCompletionBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceTriggerClient) UpdateVoiceTriggerConfigurationCompletionBlockSync(ctx context.Context, configuration objectivec.IObject) error {
	done := make(chan struct{}, 1)
	a.UpdateVoiceTriggerConfigurationCompletionBlock(configuration, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VoiceTriggerPastDataFramesAvailableCompletionSync is a synchronous wrapper around [AVVoiceTriggerClient.VoiceTriggerPastDataFramesAvailableCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceTriggerClient) VoiceTriggerPastDataFramesAvailableCompletionSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	a.VoiceTriggerPastDataFramesAvailableCompletion(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
