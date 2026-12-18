// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"context"
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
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
//   - [DTAssetProviderService._requestedPathBelongsToWorkingDirectory]
//   - [DTAssetProviderService._serveDataUsingChannelForRequestIdentifierCheckForCancellationError]
//   - [DTAssetProviderService.ConcurrentRequestQueue]
//   - [DTAssetProviderService.SetConcurrentRequestQueue]
//   - [DTAssetProviderService.Connection]
//   - [DTAssetProviderService.SetConnection]
//   - [DTAssetProviderService.HasCancelledRequestWithIdentifierOnChannel]
//   - [DTAssetProviderService.MessageReceived]
//   - [DTAssetProviderService.RegisterManifestForApplicationAtPathOnPort]
//   - [DTAssetProviderService.ServeDataFromFileForRequestIdentifier]
//   - [DTAssetProviderService.ServeDataFromFileHandleForRequestIdentifier]
//   - [DTAssetProviderService.ServeDataFromZippedDirectoryForRequestIdentifier]
//   - [DTAssetProviderService.ServeDataWithResultFromZippedDirectoryForRequestIdentifier]
//   - [DTAssetProviderService.StartServerOnDeviceWithCompletion]
//   - [DTAssetProviderService.StartServingAssetsForAppWithPathWithCompletion]
//   - [DTAssetProviderService.WorkingDirectory]
//   - [DTAssetProviderService.SetWorkingDirectory]
//   - [DTAssetProviderService.InitWithChannel]
type DTAssetProviderService struct {
	objectivec.Object
}

// DTAssetProviderServiceFromID constructs a [DTAssetProviderService] from an objc.ID.
func DTAssetProviderServiceFromID(id objc.ID) DTAssetProviderService {
	return DTAssetProviderService{objectivec.Object{ID: id}}
}

// NOTE: DTAssetProviderService embeds objectivec.Object because the parent type is
// unavailable, but IDTAssetProviderService embeds IDTXService, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [DTAssetProviderService] class.
//
// # Methods
//
//   - [IDTAssetProviderService._bestChannelForRequestWithIdentifier]
//   - [IDTAssetProviderService._completeResponseOnChannelWithIdentifier]
//   - [IDTAssetProviderService._requestedPathBelongsToWorkingDirectory]
//   - [IDTAssetProviderService._serveDataUsingChannelForRequestIdentifierCheckForCancellationError]
//   - [IDTAssetProviderService.ConcurrentRequestQueue]
//   - [IDTAssetProviderService.SetConcurrentRequestQueue]
//   - [IDTAssetProviderService.Connection]
//   - [IDTAssetProviderService.SetConnection]
//   - [IDTAssetProviderService.HasCancelledRequestWithIdentifierOnChannel]
//   - [IDTAssetProviderService.MessageReceived]
//   - [IDTAssetProviderService.RegisterManifestForApplicationAtPathOnPort]
//   - [IDTAssetProviderService.ServeDataFromFileForRequestIdentifier]
//   - [IDTAssetProviderService.ServeDataFromFileHandleForRequestIdentifier]
//   - [IDTAssetProviderService.ServeDataFromZippedDirectoryForRequestIdentifier]
//   - [IDTAssetProviderService.ServeDataWithResultFromZippedDirectoryForRequestIdentifier]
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
	_requestedPathBelongsToWorkingDirectory(path objectivec.IObject, directory objectivec.IObject) bool
	_serveDataUsingChannelForRequestIdentifierCheckForCancellationError(data objectivec.IObject, channel objectivec.IObject, identifier objectivec.IObject, cancellation bool) (bool, error)
	ConcurrentRequestQueue() objectivec.Object
	SetConcurrentRequestQueue(value objectivec.Object)
	Connection() unsafe.Pointer
	SetConnection(value unsafe.Pointer)
	HasCancelledRequestWithIdentifierOnChannel(identifier objectivec.IObject, channel objectivec.IObject) bool
	MessageReceived(received objectivec.IObject)
	RegisterManifestForApplicationAtPathOnPort(path objectivec.IObject, port uint64)
	ServeDataFromFileForRequestIdentifier(file objectivec.IObject, identifier objectivec.IObject)
	ServeDataFromFileHandleForRequestIdentifier(handle objectivec.IObject, identifier objectivec.IObject) bool
	ServeDataFromZippedDirectoryForRequestIdentifier(directory objectivec.IObject, identifier objectivec.IObject)
	ServeDataWithResultFromZippedDirectoryForRequestIdentifier(directory objectivec.IObject, identifier objectivec.IObject) bool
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
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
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
	_block0, _ := NewVoidBlock(completion)
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("startServerOnDeviceWithCompletion:"), _block0)
}
func (d DTAssetProviderService) StartServingAssetsForAppWithPathWithCompletion(path objectivec.IObject, completion VoidHandler) {
	_block1, _ := NewVoidBlock(completion)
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
	_block2, _ := NewVoidBlock(completion)
	objc.SendIfResponds[struct{}](objc.ID(_DTAssetProviderServiceClass.class), objc.Sel("assetProviderWithConnection:workingDirectory:completion:"), connection, directory, _block2)
}
func (_DTAssetProviderServiceClass DTAssetProviderServiceClass) BeginProvidingAssetsForApplicationOnChannelCompletion(application objectivec.IObject, channel objectivec.IObject, completion VoidHandler) {
	_block2, _ := NewVoidBlock(completion)
	objc.SendIfResponds[struct{}](objc.ID(_DTAssetProviderServiceClass.class), objc.Sel("beginProvidingAssetsForApplication:onChannel:completion:"), application, channel, _block2)
}
func (_DTAssetProviderServiceClass DTAssetProviderServiceClass) BeginProvidingAssetsForLocalApplicationConnectionCompletion(application objectivec.IObject, connection objectivec.IObject, completion VoidHandler) {
	_block2, _ := NewVoidBlock(completion)
	objc.SendIfResponds[struct{}](objc.ID(_DTAssetProviderServiceClass.class), objc.Sel("beginProvidingAssetsForLocalApplication:connection:completion:"), application, connection, _block2)
}
func (_DTAssetProviderServiceClass DTAssetProviderServiceClass) BeginProvidingAssetsForRemoteApplicationWorkingDirectoryConnectionCompletion(application objectivec.IObject, directory objectivec.IObject, connection objectivec.IObject, completion VoidHandler) {
	_block3, _ := NewVoidBlock(completion)
	objc.SendIfResponds[struct{}](objc.ID(_DTAssetProviderServiceClass.class), objc.Sel("beginProvidingAssetsForRemoteApplication:workingDirectory:connection:completion:"), application, directory, connection, _block3)
}
func (_DTAssetProviderServiceClass DTAssetProviderServiceClass) ShouldStartAssetServerForApplication(application objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DTAssetProviderServiceClass.class), objc.Sel("shouldStartAssetServerForApplication:"), application)
	return rv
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
	done := make(chan struct{}, 1)
	d.StartServerOnDeviceWithCompletion(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// StartServingAssetsForAppWithPath is a synchronous wrapper around [DTAssetProviderService.StartServingAssetsForAppWithPathWithCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTAssetProviderService) StartServingAssetsForAppWithPath(ctx context.Context, path objectivec.IObject) error {
	done := make(chan struct{}, 1)
	d.StartServingAssetsForAppWithPathWithCompletion(path, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// AssetProviderWithConnectionWorkingDirectoryCompletionSync is a synchronous wrapper around [DTAssetProviderService.AssetProviderWithConnectionWorkingDirectoryCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (dc DTAssetProviderServiceClass) AssetProviderWithConnectionWorkingDirectoryCompletionSync(ctx context.Context, connection objectivec.IObject, directory objectivec.IObject) error {
	done := make(chan struct{}, 1)
	dc.AssetProviderWithConnectionWorkingDirectoryCompletion(connection, directory, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// BeginProvidingAssetsForApplicationOnChannelCompletionSync is a synchronous wrapper around [DTAssetProviderService.BeginProvidingAssetsForApplicationOnChannelCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (dc DTAssetProviderServiceClass) BeginProvidingAssetsForApplicationOnChannelCompletionSync(ctx context.Context, application objectivec.IObject, channel objectivec.IObject) error {
	done := make(chan struct{}, 1)
	dc.BeginProvidingAssetsForApplicationOnChannelCompletion(application, channel, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// BeginProvidingAssetsForLocalApplicationConnectionCompletionSync is a synchronous wrapper around [DTAssetProviderService.BeginProvidingAssetsForLocalApplicationConnectionCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (dc DTAssetProviderServiceClass) BeginProvidingAssetsForLocalApplicationConnectionCompletionSync(ctx context.Context, application objectivec.IObject, connection objectivec.IObject) error {
	done := make(chan struct{}, 1)
	dc.BeginProvidingAssetsForLocalApplicationConnectionCompletion(application, connection, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// BeginProvidingAssetsForRemoteApplicationWorkingDirectoryConnectionCompletionSync is a synchronous wrapper around [DTAssetProviderService.BeginProvidingAssetsForRemoteApplicationWorkingDirectoryConnectionCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (dc DTAssetProviderServiceClass) BeginProvidingAssetsForRemoteApplicationWorkingDirectoryConnectionCompletionSync(ctx context.Context, application objectivec.IObject, directory objectivec.IObject, connection objectivec.IObject) error {
	done := make(chan struct{}, 1)
	dc.BeginProvidingAssetsForRemoteApplicationWorkingDirectoryConnectionCompletion(application, directory, connection, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
