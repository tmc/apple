// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"context"
	"errors"
	"sync"
	"unsafe"

	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVAudioApplication] class.
var (
	_AVAudioApplicationClass     AVAudioApplicationClass
	_AVAudioApplicationClassOnce sync.Once
)

func getAVAudioApplicationClass() AVAudioApplicationClass {
	_AVAudioApplicationClassOnce.Do(func() {
		_AVAudioApplicationClass = AVAudioApplicationClass{class: objc.GetClass("AVAudioApplication")}
	})
	return _AVAudioApplicationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAVAudioApplicationClass returns the class object for AVAudioApplication.
func GetAVAudioApplicationClass() AVAudioApplicationClass {
	return getAVAudioApplicationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AVAudioApplicationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AVAudioApplicationClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioApplication extends [publicapi.AVAudioApplication] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVAudioApplication{AVAudioApplication: x}
//
// # Methods
//
//   - [AVAudioApplication.PostNotificationNameUserInfo]
//   - [AVAudioApplication.PrivateCallInputMuteHandlerBlockInputMutedIsTopDownMuteContext]
//   - [AVAudioApplication.PrivateCreateAudioApplicationInServer]
//   - [AVAudioApplication.PrivateEnableSystemMute]
//   - [AVAudioApplication.PrivateGetAppProperty]
//   - [AVAudioApplication.PrivateGetMXProperty]
//   - [AVAudioApplication.PrivateHandlePing]
//   - [AVAudioApplication.PrivateOptInToStemClickMuting]
//   - [AVAudioApplication.PrivateRecreateAudioApplicationInServer]
//   - [AVAudioApplication.PrivateSetAppPropertyValue]
//   - [AVAudioApplication.PrivateSetAppPropertyValueGuard]
//   - [AVAudioApplication.PrivateSetInputMuteStateChangeHandlerError]
//   - [AVAudioApplication.PrivateSetInputMutedContextError]
//   - [AVAudioApplication.PrivateSetInputMutedPrimaryOrDelegateContextError]
//   - [AVAudioApplication.PrivateSetInputMutedProxyError]
//   - [AVAudioApplication.PrivateSetMXPropertyOnAllSessionsValue]
//   - [AVAudioApplication.PrivateUpdateAppPropertyValueContext]
//   - [AVAudioApplication.RequestRecordPermissionWithCompletionHandler]
//   - [AVAudioApplication.SessionIDs]
//   - [AVAudioApplication.SetInputMutedContextError]
//   - [AVAudioApplication.StemClickMutingEnabled]
//   - [AVAudioApplication.InitPrivate]
//   - [AVAudioApplication.InitWithSpecification]
//   - [AVAudioApplication.ClientID]
//   - [AVAudioApplication.RequestRecordPermission]
type AVAudioApplication struct {
	publicapi.AVAudioApplication
}

var _ publicapi.IAVAudioApplication = AVAudioApplication{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioApplication) PostNotificationNameUserInfo(name objectivec.IObject, info objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("postNotificationName:userInfo:"), name, info)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioApplication) PrivateCallInputMuteHandlerBlockInputMutedIsTopDownMuteContext(block VoidHandler, muted bool, mute bool, context objectivec.IObject) objectivec.IObject {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("privateCallInputMuteHandlerBlock:inputMuted:isTopDownMute:context:"), _block0, muted, mute, context)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioApplication) PrivateCreateAudioApplicationInServer(server objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("privateCreateAudioApplicationInServer:"), server)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioApplication) PrivateEnableSystemMute(mute bool) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("privateEnableSystemMute:"), mute)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioApplication) PrivateGetAppProperty(property objectivec.IObject) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](a.ID, objc.Sel("privateGetAppProperty:"), property)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioApplication) PrivateGetMXProperty(mXProperty objectivec.IObject) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](a.ID, objc.Sel("privateGetMXProperty:"), mXProperty)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioApplication) PrivateHandlePing() {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("privateHandlePing"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioApplication) PrivateOptInToStemClickMuting() {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("privateOptInToStemClickMuting"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioApplication) PrivateRecreateAudioApplicationInServer() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("privateRecreateAudioApplicationInServer"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioApplication) PrivateSetAppPropertyValue(property objectivec.IObject, value objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](a.ID, objc.Sel("privateSetAppProperty:value:"), property, value)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioApplication) PrivateSetAppPropertyValueGuard(property objectivec.IObject, value objectivec.IObject, guard unsafe.Pointer) int32 {
	rv := objc.SendIfResponds[int32](a.ID, objc.Sel("privateSetAppProperty:value:guard:"), property, value, guard)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioApplication) PrivateSetInputMuteStateChangeHandlerError(handler func()) (bool, error) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	var errorPtr objc.ID
	rv := objc.Send[bool](a.ID, objc.Sel("privateSetInputMuteStateChangeHandler:error:"), _block0, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("privateSetInputMuteStateChangeHandler:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioApplication) PrivateSetInputMutedContextError(muted bool, context objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](a.ID, objc.Sel("privateSetInputMuted:context:error:"), muted, context, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("privateSetInputMuted:context:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioApplication) PrivateSetInputMutedPrimaryOrDelegateContextError(delegate bool, context objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](a.ID, objc.Sel("privateSetInputMutedPrimaryOrDelegate:context:error:"), delegate, context, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("privateSetInputMutedPrimaryOrDelegate:context:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioApplication) PrivateSetInputMutedProxyError(proxy bool) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](a.ID, objc.Sel("privateSetInputMutedProxy:error:"), proxy, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("privateSetInputMutedProxy:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioApplication) PrivateSetMXPropertyOnAllSessionsValue(sessions objectivec.IObject, value objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](a.ID, objc.Sel("privateSetMXPropertyOnAllSessions:value:"), sessions, value)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioApplication) PrivateUpdateAppPropertyValueContext(property objectivec.IObject, value objectivec.IObject, context objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](a.ID, objc.Sel("privateUpdateAppProperty:value:context:"), property, value, context)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioApplication) RequestRecordPermissionWithCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("requestRecordPermissionWithCompletionHandler:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioApplication) SessionIDs() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("sessionIDs"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioApplication) SetInputMutedContextError(muted bool, context objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](a.ID, objc.Sel("setInputMuted:context:error:"), muted, context, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("setInputMuted:context:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioApplication) StemClickMutingEnabled() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("stemClickMutingEnabled"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioApplication) InitPrivate(private objectivec.IObject) publicapi.AVAudioApplication {
	rv := objc.SendIfResponds[publicapi.AVAudioApplication](a.ID, objc.Sel("initPrivate:"), private)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioApplication) InitWithSpecification(specification objectivec.IObject) publicapi.AVAudioApplication {
	rv := objc.SendIfResponds[publicapi.AVAudioApplication](a.ID, objc.Sel("initWithSpecification:"), specification)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVAudioApplicationClass AVAudioApplicationClass) AllowAppToInitiatePlaybackTemporarilyError(temporarily objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](objc.ID(_AVAudioApplicationClass.class), objc.Sel("allowAppToInitiatePlaybackTemporarily:error:"), temporarily, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("allowAppToInitiatePlaybackTemporarily:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVAudioApplicationClass AVAudioApplicationClass) AppleTVSupportsEnhanceDialogue() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_AVAudioApplicationClass.class), objc.Sel("appleTVSupportsEnhanceDialogue"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVAudioApplicationClass AVAudioApplicationClass) CurrentRouteSupportsEnhanceDialogue(dialogue *objc.ID) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_AVAudioApplicationClass.class), objc.Sel("currentRouteSupportsEnhanceDialogue:"), unsafe.Pointer(dialogue))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVAudioApplicationClass AVAudioApplicationClass) GetEnhanceDialogueLevelError() (int64, error) {
	var level int64
	var errorPtr objc.ID
	rv := objc.Send[bool](objc.ID(_AVAudioApplicationClass.class), objc.Sel("getEnhanceDialogueLevel:error:"), unsafe.Pointer(&level), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return 0, errors.New("getEnhanceDialogueLevel:error: returned NO with nil NSError")
	}
	return level, nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVAudioApplicationClass AVAudioApplicationClass) IosDeviceSupportsEnhanceDialogue() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_AVAudioApplicationClass.class), objc.Sel("iosDeviceSupportsEnhanceDialogue"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVAudioApplicationClass AVAudioApplicationClass) MuteRunningInputs(inputs *objc.ID) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_AVAudioApplicationClass.class), objc.Sel("muteRunningInputs:"), unsafe.Pointer(inputs))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVAudioApplicationClass AVAudioApplicationClass) SetEnhanceDialogueLevelError(level int64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](objc.ID(_AVAudioApplicationClass.class), objc.Sel("setEnhanceDialogueLevel:error:"), level, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("setEnhanceDialogueLevel:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVAudioApplicationClass AVAudioApplicationClass) SetEnhanceDialoguePreferenceError(preference int64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](objc.ID(_AVAudioApplicationClass.class), objc.Sel("setEnhanceDialoguePreference:error:"), preference, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("setEnhanceDialoguePreference:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVAudioApplicationClass AVAudioApplicationClass) ToggleInputMute(mute *objc.ID) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_AVAudioApplicationClass.class), objc.Sel("toggleInputMute:"), unsafe.Pointer(mute))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVAudioApplicationClass AVAudioApplicationClass) VisionosDeviceSupportsEnhanceDialogue() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_AVAudioApplicationClass.class), objc.Sel("visionosDeviceSupportsEnhanceDialogue"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioApplication) ClientID() uint32 {
	rv := objc.SendIfResponds[uint32](a.ID, objc.Sel("clientID"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// RequestRecordPermission is a synchronous wrapper around [AVAudioApplication.RequestRecordPermissionWithCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVAudioApplication) RequestRecordPermission(ctx context.Context) error {
	done := make(chan error, 1)
	a.RequestRecordPermissionWithCompletionHandler(func(err error) {
		done <- err
	})
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}
