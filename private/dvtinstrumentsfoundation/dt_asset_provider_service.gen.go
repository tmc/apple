// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"context"
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTAssetProviderService] class.
var (
	_DTAssetProviderServiceClass     DTAssetProviderServiceClass
	_DTAssetProviderServiceClassOnce sync.Once
)

func getDTAssetProviderServiceClass() DTAssetProviderServiceClass {
	_DTAssetProviderServiceClassOnce.Do(func() {
		_DTAssetProviderServiceClass = DTAssetProviderServiceClass{class: objc.GetClass("DTAssetProviderService")}
	})
	return _DTAssetProviderServiceClass
}

// GetDTAssetProviderServiceClass returns the class object for DTAssetProviderService.
func GetDTAssetProviderServiceClass() DTAssetProviderServiceClass {
	return getDTAssetProviderServiceClass()
}

type DTAssetProviderServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTAssetProviderServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTAssetProviderServiceClass) Alloc() DTAssetProviderService {
	rv := objc.SendIfResponds[DTAssetProviderService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTAssetProviderService._bestChannelForRequestWithIdentifier]
//   - [DTAssetProviderService._completeResponseOnChannelWithIdentifier]
//   - [DTAssetProviderService._manifestDataForPlatformError]
//   - [DTAssetProviderService._requestedPathBelongsToWorkingDirectory]
//   - [DTAssetProviderService._serveDataUsingChannelForRequestIdentifierCheckForCancellationError]
//   - [DTAssetProviderService.AppPath]
//   - [DTAssetProviderService.SetAppPath]
//   - [DTAssetProviderService.BaAssetPackPaths]
//   - [DTAssetProviderService.SetBaAssetPackPaths]
//   - [DTAssetProviderService.BaLock]
//   - [DTAssetProviderService.SetBaLock]
//   - [DTAssetProviderService.BaManifestDataByPlatform]
//   - [DTAssetProviderService.SetBaManifestDataByPlatform]
//   - [DTAssetProviderService.BackgroundAssetsPath]
//   - [DTAssetProviderService.SetBackgroundAssetsPath]
//   - [DTAssetProviderService.BasicPassword]
//   - [DTAssetProviderService.SetBasicPassword]
//   - [DTAssetProviderService.BasicUser]
//   - [DTAssetProviderService.SetBasicUser]
//   - [DTAssetProviderService.ConcurrentRequestQueue]
//   - [DTAssetProviderService.SetConcurrentRequestQueue]
//   - [DTAssetProviderService.Connection]
//   - [DTAssetProviderService.SetConnection]
//   - [DTAssetProviderService.HandleBAAssetPackRequestIdentifier]
//   - [DTAssetProviderService.HandleBAManifestRequestWithURLIdentifier]
//   - [DTAssetProviderService.HasCancelledRequestWithIdentifierOnChannel]
//   - [DTAssetProviderService.MessageReceived]
//   - [DTAssetProviderService.RegisterManifestForApplicationAtPathOnPort]
//   - [DTAssetProviderService.ServeDataForRequestIdentifier]
//   - [DTAssetProviderService.ServeDataFromFileForRequestIdentifier]
//   - [DTAssetProviderService.ServeDataFromFileHandleForRequestIdentifier]
//   - [DTAssetProviderService.ServeDataFromZippedDirectoryForRequestIdentifier]
//   - [DTAssetProviderService.ServeDataWithResultFromZippedDirectoryForRequestIdentifier]
//   - [DTAssetProviderService.ServerPort]
//   - [DTAssetProviderService.SetServerPort]
//   - [DTAssetProviderService.StartServerOnDeviceWithCompletion]
//   - [DTAssetProviderService.StartServingAssetsForAppWithPathWithCompletion]
//   - [DTAssetProviderService.WorkingDirectory]
//   - [DTAssetProviderService.SetWorkingDirectory]
//   - [DTAssetProviderService.InitWithChannel]
type DTAssetProviderService struct {
	DTXService
}

// DTAssetProviderServiceFromID constructs a [DTAssetProviderService] from an objc.ID.
func DTAssetProviderServiceFromID(id objc.ID) DTAssetProviderService {
	return DTAssetProviderService{DTXService: DTXServiceFromID(id)}
}

// Ensure DTAssetProviderService implements IDTAssetProviderService.
var _ IDTAssetProviderService = DTAssetProviderService{}

// An interface definition for the [DTAssetProviderService] class.
//
// # Methods
//
//   - [IDTAssetProviderService._bestChannelForRequestWithIdentifier]
//   - [IDTAssetProviderService._completeResponseOnChannelWithIdentifier]
//   - [IDTAssetProviderService._manifestDataForPlatformError]
//   - [IDTAssetProviderService._requestedPathBelongsToWorkingDirectory]
//   - [IDTAssetProviderService._serveDataUsingChannelForRequestIdentifierCheckForCancellationError]
//   - [IDTAssetProviderService.AppPath]
//   - [IDTAssetProviderService.SetAppPath]
//   - [IDTAssetProviderService.BaAssetPackPaths]
//   - [IDTAssetProviderService.SetBaAssetPackPaths]
//   - [IDTAssetProviderService.BaLock]
//   - [IDTAssetProviderService.SetBaLock]
//   - [IDTAssetProviderService.BaManifestDataByPlatform]
//   - [IDTAssetProviderService.SetBaManifestDataByPlatform]
//   - [IDTAssetProviderService.BackgroundAssetsPath]
//   - [IDTAssetProviderService.SetBackgroundAssetsPath]
//   - [IDTAssetProviderService.BasicPassword]
//   - [IDTAssetProviderService.SetBasicPassword]
//   - [IDTAssetProviderService.BasicUser]
//   - [IDTAssetProviderService.SetBasicUser]
//   - [IDTAssetProviderService.ConcurrentRequestQueue]
//   - [IDTAssetProviderService.SetConcurrentRequestQueue]
//   - [IDTAssetProviderService.Connection]
//   - [IDTAssetProviderService.SetConnection]
//   - [IDTAssetProviderService.HandleBAAssetPackRequestIdentifier]
//   - [IDTAssetProviderService.HandleBAManifestRequestWithURLIdentifier]
//   - [IDTAssetProviderService.HasCancelledRequestWithIdentifierOnChannel]
//   - [IDTAssetProviderService.MessageReceived]
//   - [IDTAssetProviderService.RegisterManifestForApplicationAtPathOnPort]
//   - [IDTAssetProviderService.ServeDataForRequestIdentifier]
//   - [IDTAssetProviderService.ServeDataFromFileForRequestIdentifier]
//   - [IDTAssetProviderService.ServeDataFromFileHandleForRequestIdentifier]
//   - [IDTAssetProviderService.ServeDataFromZippedDirectoryForRequestIdentifier]
//   - [IDTAssetProviderService.ServeDataWithResultFromZippedDirectoryForRequestIdentifier]
//   - [IDTAssetProviderService.ServerPort]
//   - [IDTAssetProviderService.SetServerPort]
//   - [IDTAssetProviderService.StartServerOnDeviceWithCompletion]
//   - [IDTAssetProviderService.StartServingAssetsForAppWithPathWithCompletion]
//   - [IDTAssetProviderService.WorkingDirectory]
//   - [IDTAssetProviderService.SetWorkingDirectory]
//   - [IDTAssetProviderService.InitWithChannel]
type IDTAssetProviderService interface {
	IDTXService

	// Topic: Methods

	_bestChannelForRequestWithIdentifier(identifier objectivec.IObject) objectivec.IObject
	_completeResponseOnChannelWithIdentifier(channel objectivec.IObject, identifier objectivec.IObject)
	_manifestDataForPlatformError(platform objectivec.IObject) (objectivec.IObject, error)
	_requestedPathBelongsToWorkingDirectory(path objectivec.IObject, directory objectivec.IObject) bool
	_serveDataUsingChannelForRequestIdentifierCheckForCancellationError(data objectivec.IObject, channel objectivec.IObject, identifier objectivec.IObject, cancellation bool) (bool, error)
	AppPath() string
	SetAppPath(value string)
	BaAssetPackPaths() foundation.INSDictionary
	SetBaAssetPackPaths(value foundation.INSDictionary)
	BaLock() OSUnfairLockS
	SetBaLock(value OSUnfairLockS)
	BaManifestDataByPlatform() foundation.INSDictionary
	SetBaManifestDataByPlatform(value foundation.INSDictionary)
	BackgroundAssetsPath() string
	SetBackgroundAssetsPath(value string)
	BasicPassword() string
	SetBasicPassword(value string)
	BasicUser() string
	SetBasicUser(value string)
	ConcurrentRequestQueue() objectivec.Object
	SetConcurrentRequestQueue(value objectivec.Object)
	Connection() unsafe.Pointer
	SetConnection(value unsafe.Pointer)
	HandleBAAssetPackRequestIdentifier(request objectivec.IObject, identifier objectivec.IObject)
	HandleBAManifestRequestWithURLIdentifier(url foundation.NSURL, identifier objectivec.IObject)
	HasCancelledRequestWithIdentifierOnChannel(identifier objectivec.IObject, channel objectivec.IObject) bool
	MessageReceived(received objectivec.IObject)
	RegisterManifestForApplicationAtPathOnPort(path objectivec.IObject, port uint64)
	ServeDataForRequestIdentifier(data objectivec.IObject, identifier objectivec.IObject)
	ServeDataFromFileForRequestIdentifier(file objectivec.IObject, identifier objectivec.IObject)
	ServeDataFromFileHandleForRequestIdentifier(handle objectivec.IObject, identifier objectivec.IObject) bool
	ServeDataFromZippedDirectoryForRequestIdentifier(directory objectivec.IObject, identifier objectivec.IObject)
	ServeDataWithResultFromZippedDirectoryForRequestIdentifier(directory objectivec.IObject, identifier objectivec.IObject) bool
	ServerPort() uint64
	SetServerPort(value uint64)
	StartServerOnDeviceWithCompletion(completion VoidHandler)
	StartServingAssetsForAppWithPathWithCompletion(path objectivec.IObject, completion VoidHandler)
	WorkingDirectory() string
	SetWorkingDirectory(value string)
	InitWithChannel(channel objectivec.IObject) DTAssetProviderService
}

// Init initializes the instance.
func (d DTAssetProviderService) Init() DTAssetProviderService {
	rv := objc.SendIfResponds[DTAssetProviderService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTAssetProviderService) Autorelease() DTAssetProviderService {
	rv := objc.SendIfResponds[DTAssetProviderService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTAssetProviderService creates a new DTAssetProviderService instance.
func NewDTAssetProviderService() DTAssetProviderService {
	class := getDTAssetProviderServiceClass()
	rv := objc.SendIfResponds[DTAssetProviderService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTAssetProviderServiceWithChannel(channel objectivec.IObject) DTAssetProviderService {
	instance := getDTAssetProviderServiceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithChannel:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTAssetProviderService{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithChannel:"), channel)
	return DTAssetProviderServiceFromID(rv)
}

func (d DTAssetProviderService) _bestChannelForRequestWithIdentifier(identifier objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_bestChannelForRequestWithIdentifier:"), identifier)
	return objectivec.Object{ID: rv}
}

// BestChannelForRequestWithIdentifier is an exported wrapper for the private method _bestChannelForRequestWithIdentifier.
func (d DTAssetProviderService) BestChannelForRequestWithIdentifier(identifier objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_bestChannelForRequestWithIdentifier:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_bestChannelForRequestWithIdentifier:"}
		return nil, err
	}
	return d._bestChannelForRequestWithIdentifier(identifier), nil
}

// CanBestChannelForRequestWithIdentifier reports whether the receiver responds to the private selector _bestChannelForRequestWithIdentifier:.
func (d DTAssetProviderService) CanBestChannelForRequestWithIdentifier() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_bestChannelForRequestWithIdentifier:"))
}
func (d DTAssetProviderService) _completeResponseOnChannelWithIdentifier(channel objectivec.IObject, identifier objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_completeResponseOnChannel:withIdentifier:"), channel, identifier)
}

// CompleteResponseOnChannelWithIdentifier is an exported wrapper for the private method _completeResponseOnChannelWithIdentifier.
func (d DTAssetProviderService) CompleteResponseOnChannelWithIdentifier(channel objectivec.IObject, identifier objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_completeResponseOnChannel:withIdentifier:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_completeResponseOnChannel:withIdentifier:"}
		return err
	}
	d._completeResponseOnChannelWithIdentifier(channel, identifier)
	return nil
}

// CanCompleteResponseOnChannelWithIdentifier reports whether the receiver responds to the private selector _completeResponseOnChannel:withIdentifier:.
func (d DTAssetProviderService) CanCompleteResponseOnChannelWithIdentifier() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_completeResponseOnChannel:withIdentifier:"))
}
func (d DTAssetProviderService) _manifestDataForPlatformError(platform objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_manifestDataForPlatform:error:"), platform, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// ManifestDataForPlatformError is an exported wrapper for the private method _manifestDataForPlatformError.
func (d DTAssetProviderService) ManifestDataForPlatformError(platform objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_manifestDataForPlatform:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_manifestDataForPlatform:error:"}
		return nil, err
	}
	return d._manifestDataForPlatformError(platform)
}

// CanManifestDataForPlatformError reports whether the receiver responds to the private selector _manifestDataForPlatform:error:.
func (d DTAssetProviderService) CanManifestDataForPlatformError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_manifestDataForPlatform:error:"))
}
func (d DTAssetProviderService) _requestedPathBelongsToWorkingDirectory(path objectivec.IObject, directory objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_requestedPath:belongsToWorkingDirectory:"), path, directory)
	return rv
}

// RequestedPathBelongsToWorkingDirectory is an exported wrapper for the private method _requestedPathBelongsToWorkingDirectory.
func (d DTAssetProviderService) RequestedPathBelongsToWorkingDirectory(path objectivec.IObject, directory objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_requestedPath:belongsToWorkingDirectory:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_requestedPath:belongsToWorkingDirectory:"}
		return false, err
	}
	return d._requestedPathBelongsToWorkingDirectory(path, directory), nil
}

// CanRequestedPathBelongsToWorkingDirectory reports whether the receiver responds to the private selector _requestedPath:belongsToWorkingDirectory:.
func (d DTAssetProviderService) CanRequestedPathBelongsToWorkingDirectory() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_requestedPath:belongsToWorkingDirectory:"))
}
func (d DTAssetProviderService) _serveDataUsingChannelForRequestIdentifierCheckForCancellationError(data objectivec.IObject, channel objectivec.IObject, identifier objectivec.IObject, cancellation bool) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_serveData:usingChannel:forRequestIdentifier:checkForCancellation:error:"), data, channel, identifier, cancellation, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_serveData:usingChannel:forRequestIdentifier:checkForCancellation:error: returned NO with nil NSError")
	}
	return rv, nil

}

// ServeDataUsingChannelForRequestIdentifierCheckForCancellationError is an exported wrapper for the private method _serveDataUsingChannelForRequestIdentifierCheckForCancellationError.
func (d DTAssetProviderService) ServeDataUsingChannelForRequestIdentifierCheckForCancellationError(data objectivec.IObject, channel objectivec.IObject, identifier objectivec.IObject, cancellation bool) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_serveData:usingChannel:forRequestIdentifier:checkForCancellation:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_serveData:usingChannel:forRequestIdentifier:checkForCancellation:error:"}
		return false, err
	}
	return d._serveDataUsingChannelForRequestIdentifierCheckForCancellationError(data, channel, identifier, cancellation)
}

// CanServeDataUsingChannelForRequestIdentifierCheckForCancellationError reports whether the receiver responds to the private selector _serveData:usingChannel:forRequestIdentifier:checkForCancellation:error:.
func (d DTAssetProviderService) CanServeDataUsingChannelForRequestIdentifierCheckForCancellationError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_serveData:usingChannel:forRequestIdentifier:checkForCancellation:error:"))
}
func (d DTAssetProviderService) HandleBAAssetPackRequestIdentifier(request objectivec.IObject, identifier objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("handleBAAssetPackRequest:identifier:"), request, identifier)
}
func (d DTAssetProviderService) HandleBAManifestRequestWithURLIdentifier(url foundation.NSURL, identifier objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("handleBAManifestRequestWithURL:identifier:"), url, identifier)
}
func (d DTAssetProviderService) HasCancelledRequestWithIdentifierOnChannel(identifier objectivec.IObject, channel objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasCancelledRequestWithIdentifier:onChannel:"), identifier, channel)
	return rv
}
func (d DTAssetProviderService) MessageReceived(received objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("messageReceived:"), received)
}
func (d DTAssetProviderService) RegisterManifestForApplicationAtPathOnPort(path objectivec.IObject, port uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("registerManifestForApplicationAtPath:onPort:"), path, port)
}
func (d DTAssetProviderService) ServeDataForRequestIdentifier(data objectivec.IObject, identifier objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("serveData:forRequestIdentifier:"), data, identifier)
}
func (d DTAssetProviderService) ServeDataFromFileForRequestIdentifier(file objectivec.IObject, identifier objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("serveDataFromFile:forRequestIdentifier:"), file, identifier)
}
func (d DTAssetProviderService) ServeDataFromFileHandleForRequestIdentifier(handle objectivec.IObject, identifier objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("serveDataFromFileHandle:forRequestIdentifier:"), handle, identifier)
	return rv
}
func (d DTAssetProviderService) ServeDataFromZippedDirectoryForRequestIdentifier(directory objectivec.IObject, identifier objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("serveDataFromZippedDirectory:forRequestIdentifier:"), directory, identifier)
}
func (d DTAssetProviderService) ServeDataWithResultFromZippedDirectoryForRequestIdentifier(directory objectivec.IObject, identifier objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("serveDataWithResultFromZippedDirectory:forRequestIdentifier:"), directory, identifier)
	return rv
}
func (d DTAssetProviderService) StartServerOnDeviceWithCompletion(completion VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(completion)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("startServerOnDeviceWithCompletion:"), _block0)
}
func (d DTAssetProviderService) StartServingAssetsForAppWithPathWithCompletion(path objectivec.IObject, completion VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(completion)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("startServingAssetsForAppWithPath:withCompletion:"), path, _block1)
}
func (d DTAssetProviderService) InitWithChannel(channel objectivec.IObject) DTAssetProviderService {
	rv := objc.SendIfResponds[DTAssetProviderService](d.ID, objc.Sel("initWithChannel:"), channel)
	return rv
}

func (_DTAssetProviderServiceClass DTAssetProviderServiceClass) AssetManifestPathForApplication(application objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTAssetProviderServiceClass.class), objc.Sel("assetManifestPathForApplication:"), application)
	return objectivec.Object{ID: rv}
}
func (_DTAssetProviderServiceClass DTAssetProviderServiceClass) AssetProviderWithConnectionWorkingDirectoryCompletion(connection objectivec.IObject, directory objectivec.IObject, completion VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(completion)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](objc.ID(_DTAssetProviderServiceClass.class), objc.Sel("assetProviderWithConnection:workingDirectory:completion:"), connection, directory, _block2)
}
func (_DTAssetProviderServiceClass DTAssetProviderServiceClass) BeginProvidingAssetsForLocalApplicationConnectionCompletion(application objectivec.IObject, connection objectivec.IObject, completion VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(completion)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](objc.ID(_DTAssetProviderServiceClass.class), objc.Sel("beginProvidingAssetsForLocalApplication:connection:completion:"), application, connection, _block2)
}
func (_DTAssetProviderServiceClass DTAssetProviderServiceClass) BeginProvidingAssetsForRemoteApplicationWorkingDirectoryConnectionCompletion(application objectivec.IObject, directory objectivec.IObject, connection objectivec.IObject, completion VoidHandler) {
	_block3, _cleanup3 := NewVoidBlock(completion)
	defer _cleanup3()
	objc.SendIfResponds[struct{}](objc.ID(_DTAssetProviderServiceClass.class), objc.Sel("beginProvidingAssetsForRemoteApplication:workingDirectory:connection:completion:"), application, directory, connection, _block3)
}
func (_DTAssetProviderServiceClass DTAssetProviderServiceClass) BeginProvidingBackgroundAssetsForApplicationAssetsPathConnectionCompletion(application objectivec.IObject, path objectivec.IObject, connection objectivec.IObject, completion VoidHandler) {
	_block3, _cleanup3 := NewVoidBlock(completion)
	defer _cleanup3()
	objc.SendIfResponds[struct{}](objc.ID(_DTAssetProviderServiceClass.class), objc.Sel("beginProvidingBackgroundAssetsForApplication:assetsPath:connection:completion:"), application, path, connection, _block3)
}
func (_DTAssetProviderServiceClass DTAssetProviderServiceClass) ClearBackgroundAssetsOverrideOnConnection(connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DTAssetProviderServiceClass.class), objc.Sel("clearBackgroundAssetsOverrideOnConnection:"), connection)
}
func (_DTAssetProviderServiceClass DTAssetProviderServiceClass) ShouldStartAssetServerForApplication(application objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DTAssetProviderServiceClass.class), objc.Sel("shouldStartAssetServerForApplication:"), application)
	return rv
}

func (d DTAssetProviderService) AppPath() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("appPath"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTAssetProviderService) SetAppPath(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAppPath:"), objc.String(value))
}
func (d DTAssetProviderService) BaAssetPackPaths() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("baAssetPackPaths"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DTAssetProviderService) SetBaAssetPackPaths(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBaAssetPackPaths:"), value)
}
func (d DTAssetProviderService) BaLock() OSUnfairLockS {
	rv := objc.SendIfResponds[OSUnfairLockS](d.ID, objc.Sel("baLock"))
	return OSUnfairLockS(rv)
}
func (d DTAssetProviderService) SetBaLock(value OSUnfairLockS) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBaLock:"), value)
}
func (d DTAssetProviderService) BaManifestDataByPlatform() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("baManifestDataByPlatform"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DTAssetProviderService) SetBaManifestDataByPlatform(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBaManifestDataByPlatform:"), value)
}
func (d DTAssetProviderService) BackgroundAssetsPath() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("backgroundAssetsPath"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTAssetProviderService) SetBackgroundAssetsPath(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBackgroundAssetsPath:"), objc.String(value))
}
func (d DTAssetProviderService) BasicPassword() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("basicPassword"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTAssetProviderService) SetBasicPassword(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBasicPassword:"), objc.String(value))
}
func (d DTAssetProviderService) BasicUser() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("basicUser"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTAssetProviderService) SetBasicUser(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBasicUser:"), objc.String(value))
}
func (d DTAssetProviderService) ConcurrentRequestQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("concurrentRequestQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (d DTAssetProviderService) SetConcurrentRequestQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setConcurrentRequestQueue:"), value)
}
func (d DTAssetProviderService) Connection() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("connection"))
	return rv
}
func (d DTAssetProviderService) SetConnection(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setConnection:"), value)
}
func (d DTAssetProviderService) ServerPort() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("serverPort"))
	return rv
}
func (d DTAssetProviderService) SetServerPort(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setServerPort:"), value)
}
func (d DTAssetProviderService) WorkingDirectory() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("workingDirectory"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTAssetProviderService) SetWorkingDirectory(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setWorkingDirectory:"), objc.String(value))
}

// StartServerOnDevice is a synchronous wrapper around [DTAssetProviderService.StartServerOnDeviceWithCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTAssetProviderService) StartServerOnDevice(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.StartServerOnDeviceWithCompletion(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// StartServingAssetsForAppWithPath is a synchronous wrapper around [DTAssetProviderService.StartServingAssetsForAppWithPathWithCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTAssetProviderService) StartServingAssetsForAppWithPath(ctx context.Context, path objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	d.StartServingAssetsForAppWithPathWithCompletion(path, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// AssetProviderWithConnectionWorkingDirectoryCompletionSync is a synchronous wrapper around [DTAssetProviderService.AssetProviderWithConnectionWorkingDirectoryCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (dc DTAssetProviderServiceClass) AssetProviderWithConnectionWorkingDirectoryCompletionSync(ctx context.Context, connection objectivec.IObject, directory objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	dc.AssetProviderWithConnectionWorkingDirectoryCompletion(connection, directory, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// BeginProvidingAssetsForLocalApplicationConnectionCompletionSync is a synchronous wrapper around [DTAssetProviderService.BeginProvidingAssetsForLocalApplicationConnectionCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (dc DTAssetProviderServiceClass) BeginProvidingAssetsForLocalApplicationConnectionCompletionSync(ctx context.Context, application objectivec.IObject, connection objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	dc.BeginProvidingAssetsForLocalApplicationConnectionCompletion(application, connection, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// BeginProvidingAssetsForRemoteApplicationWorkingDirectoryConnectionCompletionSync is a synchronous wrapper around [DTAssetProviderService.BeginProvidingAssetsForRemoteApplicationWorkingDirectoryConnectionCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (dc DTAssetProviderServiceClass) BeginProvidingAssetsForRemoteApplicationWorkingDirectoryConnectionCompletionSync(ctx context.Context, application objectivec.IObject, directory objectivec.IObject, connection objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	dc.BeginProvidingAssetsForRemoteApplicationWorkingDirectoryConnectionCompletion(application, directory, connection, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// BeginProvidingBackgroundAssetsForApplicationAssetsPathConnectionCompletionSync is a synchronous wrapper around [DTAssetProviderService.BeginProvidingBackgroundAssetsForApplicationAssetsPathConnectionCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (dc DTAssetProviderServiceClass) BeginProvidingBackgroundAssetsForApplicationAssetsPathConnectionCompletionSync(ctx context.Context, application objectivec.IObject, path objectivec.IObject, connection objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	dc.BeginProvidingBackgroundAssetsForApplicationAssetsPathConnectionCompletion(application, path, connection, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
