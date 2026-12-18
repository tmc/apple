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

// The class instance for the [DTStoreKitService] class.
var (
	_DTStoreKitServiceClass     DTStoreKitServiceClass
	_DTStoreKitServiceClassOnce sync.Once
)

func getDTStoreKitServiceClass() DTStoreKitServiceClass {
	_DTStoreKitServiceClassOnce.Do(func() {
		_DTStoreKitServiceClass = DTStoreKitServiceClass{class: objc.GetClass("DTStoreKitService")}
	})
	return _DTStoreKitServiceClass
}

// GetDTStoreKitServiceClass returns the class object for DTStoreKitService.
func GetDTStoreKitServiceClass() DTStoreKitServiceClass {
	return getDTStoreKitServiceClass()
}

type DTStoreKitServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTStoreKitServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTStoreKitServiceClass) Alloc() DTStoreKitService {
	rv := objc.SendIfResponds[DTStoreKitService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTStoreKitService._descriptionForServiceCommand]
//   - [DTStoreKitService._disconnectServiceConnection]
//   - [DTStoreKitService._handleBuyProductMessageForBundleIDError]
//   - [DTStoreKitService._handleChangeAutoRenewStatusMessageForBundleIDError]
//   - [DTStoreKitService._handleCompleteAskToBuyTransactionMessageForBundleIDError]
//   - [DTStoreKitService._handleDeleteAllTransactionsMessageForBundleIDError]
//   - [DTStoreKitService._handleDiscoverAppsMessageError]
//   - [DTStoreKitService._handleFetchTransactionsMessageForBundleIDError]
//   - [DTStoreKitService._handleGetConfigurationMessageForBundleIDError]
//   - [DTStoreKitService._handleObserveTransactionsMessageForBundleIDError]
//   - [DTStoreKitService._handleRemoveConfigurationMessageForBundleIDError]
//   - [DTStoreKitService._handleSendPurchaseIntentMessageForBundleIDError]
//   - [DTStoreKitService._handleSyncConfigurationAssetMessageForBundleIDError]
//   - [DTStoreKitService._handleSyncConfigurationMessageForBundleIDError]
//   - [DTStoreKitService._handleUpdateTransactionMessageForBundleIDError]
//   - [DTStoreKitService._processMessageError]
//   - [DTStoreKitService._sendGenericSuccessResponseForMessage]
//   - [DTStoreKitService._synchronousRemoteObjectProxy]
//   - [DTStoreKitService.MessageReceived]
//   - [DTStoreKitService.ReceiveEventOfTypeEventDataIdentifier]
//   - [DTStoreKitService.TransactionDeletedForBundleID]
//   - [DTStoreKitService.TransactionUpdatedForBundleID]
//   - [DTStoreKitService.InitWithChannel]
//   - [DTStoreKitService.DebugDescription]
//   - [DTStoreKitService.Description]
//   - [DTStoreKitService.Hash]
//   - [DTStoreKitService.Superclass]
type DTStoreKitService struct {
	objectivec.Object
}

// DTStoreKitServiceFromID constructs a [DTStoreKitService] from an objc.ID.
func DTStoreKitServiceFromID(id objc.ID) DTStoreKitService {
	return DTStoreKitService{objectivec.Object{ID: id}}
}

// NOTE: DTStoreKitService embeds objectivec.Object because the parent type is
// unavailable, but IDTStoreKitService embeds IDTXService, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [DTStoreKitService] class.
//
// # Methods
//
//   - [IDTStoreKitService._descriptionForServiceCommand]
//   - [IDTStoreKitService._disconnectServiceConnection]
//   - [IDTStoreKitService._handleBuyProductMessageForBundleIDError]
//   - [IDTStoreKitService._handleChangeAutoRenewStatusMessageForBundleIDError]
//   - [IDTStoreKitService._handleCompleteAskToBuyTransactionMessageForBundleIDError]
//   - [IDTStoreKitService._handleDeleteAllTransactionsMessageForBundleIDError]
//   - [IDTStoreKitService._handleDiscoverAppsMessageError]
//   - [IDTStoreKitService._handleFetchTransactionsMessageForBundleIDError]
//   - [IDTStoreKitService._handleGetConfigurationMessageForBundleIDError]
//   - [IDTStoreKitService._handleObserveTransactionsMessageForBundleIDError]
//   - [IDTStoreKitService._handleRemoveConfigurationMessageForBundleIDError]
//   - [IDTStoreKitService._handleSendPurchaseIntentMessageForBundleIDError]
//   - [IDTStoreKitService._handleSyncConfigurationAssetMessageForBundleIDError]
//   - [IDTStoreKitService._handleSyncConfigurationMessageForBundleIDError]
//   - [IDTStoreKitService._handleUpdateTransactionMessageForBundleIDError]
//   - [IDTStoreKitService._processMessageError]
//   - [IDTStoreKitService._sendGenericSuccessResponseForMessage]
//   - [IDTStoreKitService._synchronousRemoteObjectProxy]
//   - [IDTStoreKitService.MessageReceived]
//   - [IDTStoreKitService.ReceiveEventOfTypeEventDataIdentifier]
//   - [IDTStoreKitService.TransactionDeletedForBundleID]
//   - [IDTStoreKitService.TransactionUpdatedForBundleID]
//   - [IDTStoreKitService.InitWithChannel]
//   - [IDTStoreKitService.DebugDescription]
//   - [IDTStoreKitService.Description]
//   - [IDTStoreKitService.Hash]
//   - [IDTStoreKitService.Superclass]
type IDTStoreKitService interface {
	IDTXService

	// Topic: Methods

	_descriptionForServiceCommand(command uint64) objectivec.IObject
	_disconnectServiceConnection()
	_handleBuyProductMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error)
	_handleChangeAutoRenewStatusMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error)
	_handleCompleteAskToBuyTransactionMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error)
	_handleDeleteAllTransactionsMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error)
	_handleDiscoverAppsMessageError(message objectivec.IObject) (bool, error)
	_handleFetchTransactionsMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error)
	_handleGetConfigurationMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error)
	_handleObserveTransactionsMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error)
	_handleRemoveConfigurationMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error)
	_handleSendPurchaseIntentMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error)
	_handleSyncConfigurationAssetMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error)
	_handleSyncConfigurationMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error)
	_handleUpdateTransactionMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error)
	_processMessageError(message objectivec.IObject) (bool, error)
	_sendGenericSuccessResponseForMessage(message objectivec.IObject)
	_synchronousRemoteObjectProxy(proxy *objc.ID) objectivec.IObject
	MessageReceived(received objectivec.IObject)
	ReceiveEventOfTypeEventDataIdentifier(type_ int64, data objectivec.IObject, identifier objectivec.IObject)
	TransactionDeletedForBundleID(deleted uint64, id objectivec.IObject)
	TransactionUpdatedForBundleID(updated objectivec.IObject, id objectivec.IObject)
	InitWithChannel(channel objectivec.IObject) DTStoreKitService
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTStoreKitService) Init() DTStoreKitService {
	rv := objc.SendIfResponds[DTStoreKitService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTStoreKitService) Autorelease() DTStoreKitService {
	rv := objc.SendIfResponds[DTStoreKitService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTStoreKitService creates a new DTStoreKitService instance.
func NewDTStoreKitService() DTStoreKitService {
	class := getDTStoreKitServiceClass()
	rv := objc.SendIfResponds[DTStoreKitService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTStoreKitServiceWithChannel(channel objectivec.IObject) DTStoreKitService {
	instance := getDTStoreKitServiceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithChannel:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTStoreKitService{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithChannel:"), channel)
	return DTStoreKitServiceFromID(rv)
}

func (d DTStoreKitService) _descriptionForServiceCommand(command uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_descriptionForServiceCommand:"), command)
	return objectivec.Object{ID: rv}
}

// DescriptionForServiceCommand is an exported wrapper for the private method _descriptionForServiceCommand.
func (d DTStoreKitService) DescriptionForServiceCommand(command uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_descriptionForServiceCommand:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_descriptionForServiceCommand:"}
		return nil, err
	}
	return d._descriptionForServiceCommand(command), nil
}

// CanDescriptionForServiceCommand reports whether the receiver responds to the private selector _descriptionForServiceCommand:.
func (d DTStoreKitService) CanDescriptionForServiceCommand() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_descriptionForServiceCommand:"))
}
func (d DTStoreKitService) _disconnectServiceConnection() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_disconnectServiceConnection"))
}

// DisconnectServiceConnection is an exported wrapper for the private method _disconnectServiceConnection.
func (d DTStoreKitService) DisconnectServiceConnection() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_disconnectServiceConnection")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_disconnectServiceConnection"}
		return err
	}
	d._disconnectServiceConnection()
	return nil
}

// CanDisconnectServiceConnection reports whether the receiver responds to the private selector _disconnectServiceConnection.
func (d DTStoreKitService) CanDisconnectServiceConnection() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_disconnectServiceConnection"))
}
func (d DTStoreKitService) _handleBuyProductMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_handleBuyProductMessage:forBundleID:error:"), message, id, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_handleBuyProductMessage:forBundleID:error: returned NO with nil NSError")
	}
	return rv, nil

}

// HandleBuyProductMessageForBundleIDError is an exported wrapper for the private method _handleBuyProductMessageForBundleIDError.
func (d DTStoreKitService) HandleBuyProductMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_handleBuyProductMessage:forBundleID:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleBuyProductMessage:forBundleID:error:"}
		return false, err
	}
	return d._handleBuyProductMessageForBundleIDError(message, id)
}

// CanHandleBuyProductMessageForBundleIDError reports whether the receiver responds to the private selector _handleBuyProductMessage:forBundleID:error:.
func (d DTStoreKitService) CanHandleBuyProductMessageForBundleIDError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_handleBuyProductMessage:forBundleID:error:"))
}
func (d DTStoreKitService) _handleChangeAutoRenewStatusMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_handleChangeAutoRenewStatusMessage:forBundleID:error:"), message, id, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_handleChangeAutoRenewStatusMessage:forBundleID:error: returned NO with nil NSError")
	}
	return rv, nil

}

// HandleChangeAutoRenewStatusMessageForBundleIDError is an exported wrapper for the private method _handleChangeAutoRenewStatusMessageForBundleIDError.
func (d DTStoreKitService) HandleChangeAutoRenewStatusMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_handleChangeAutoRenewStatusMessage:forBundleID:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleChangeAutoRenewStatusMessage:forBundleID:error:"}
		return false, err
	}
	return d._handleChangeAutoRenewStatusMessageForBundleIDError(message, id)
}

// CanHandleChangeAutoRenewStatusMessageForBundleIDError reports whether the receiver responds to the private selector _handleChangeAutoRenewStatusMessage:forBundleID:error:.
func (d DTStoreKitService) CanHandleChangeAutoRenewStatusMessageForBundleIDError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_handleChangeAutoRenewStatusMessage:forBundleID:error:"))
}
func (d DTStoreKitService) _handleCompleteAskToBuyTransactionMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_handleCompleteAskToBuyTransactionMessage:forBundleID:error:"), message, id, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_handleCompleteAskToBuyTransactionMessage:forBundleID:error: returned NO with nil NSError")
	}
	return rv, nil

}

// HandleCompleteAskToBuyTransactionMessageForBundleIDError is an exported wrapper for the private method _handleCompleteAskToBuyTransactionMessageForBundleIDError.
func (d DTStoreKitService) HandleCompleteAskToBuyTransactionMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_handleCompleteAskToBuyTransactionMessage:forBundleID:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleCompleteAskToBuyTransactionMessage:forBundleID:error:"}
		return false, err
	}
	return d._handleCompleteAskToBuyTransactionMessageForBundleIDError(message, id)
}

// CanHandleCompleteAskToBuyTransactionMessageForBundleIDError reports whether the receiver responds to the private selector _handleCompleteAskToBuyTransactionMessage:forBundleID:error:.
func (d DTStoreKitService) CanHandleCompleteAskToBuyTransactionMessageForBundleIDError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_handleCompleteAskToBuyTransactionMessage:forBundleID:error:"))
}
func (d DTStoreKitService) _handleDeleteAllTransactionsMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_handleDeleteAllTransactionsMessage:forBundleID:error:"), message, id, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_handleDeleteAllTransactionsMessage:forBundleID:error: returned NO with nil NSError")
	}
	return rv, nil

}

// HandleDeleteAllTransactionsMessageForBundleIDError is an exported wrapper for the private method _handleDeleteAllTransactionsMessageForBundleIDError.
func (d DTStoreKitService) HandleDeleteAllTransactionsMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_handleDeleteAllTransactionsMessage:forBundleID:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleDeleteAllTransactionsMessage:forBundleID:error:"}
		return false, err
	}
	return d._handleDeleteAllTransactionsMessageForBundleIDError(message, id)
}

// CanHandleDeleteAllTransactionsMessageForBundleIDError reports whether the receiver responds to the private selector _handleDeleteAllTransactionsMessage:forBundleID:error:.
func (d DTStoreKitService) CanHandleDeleteAllTransactionsMessageForBundleIDError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_handleDeleteAllTransactionsMessage:forBundleID:error:"))
}
func (d DTStoreKitService) _handleDiscoverAppsMessageError(message objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_handleDiscoverAppsMessage:error:"), message, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_handleDiscoverAppsMessage:error: returned NO with nil NSError")
	}
	return rv, nil

}

// HandleDiscoverAppsMessageError is an exported wrapper for the private method _handleDiscoverAppsMessageError.
func (d DTStoreKitService) HandleDiscoverAppsMessageError(message objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_handleDiscoverAppsMessage:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleDiscoverAppsMessage:error:"}
		return false, err
	}
	return d._handleDiscoverAppsMessageError(message)
}

// CanHandleDiscoverAppsMessageError reports whether the receiver responds to the private selector _handleDiscoverAppsMessage:error:.
func (d DTStoreKitService) CanHandleDiscoverAppsMessageError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_handleDiscoverAppsMessage:error:"))
}
func (d DTStoreKitService) _handleFetchTransactionsMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_handleFetchTransactionsMessage:forBundleID:error:"), message, id, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_handleFetchTransactionsMessage:forBundleID:error: returned NO with nil NSError")
	}
	return rv, nil

}

// HandleFetchTransactionsMessageForBundleIDError is an exported wrapper for the private method _handleFetchTransactionsMessageForBundleIDError.
func (d DTStoreKitService) HandleFetchTransactionsMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_handleFetchTransactionsMessage:forBundleID:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleFetchTransactionsMessage:forBundleID:error:"}
		return false, err
	}
	return d._handleFetchTransactionsMessageForBundleIDError(message, id)
}

// CanHandleFetchTransactionsMessageForBundleIDError reports whether the receiver responds to the private selector _handleFetchTransactionsMessage:forBundleID:error:.
func (d DTStoreKitService) CanHandleFetchTransactionsMessageForBundleIDError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_handleFetchTransactionsMessage:forBundleID:error:"))
}
func (d DTStoreKitService) _handleGetConfigurationMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_handleGetConfigurationMessage:forBundleID:error:"), message, id, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_handleGetConfigurationMessage:forBundleID:error: returned NO with nil NSError")
	}
	return rv, nil

}

// HandleGetConfigurationMessageForBundleIDError is an exported wrapper for the private method _handleGetConfigurationMessageForBundleIDError.
func (d DTStoreKitService) HandleGetConfigurationMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_handleGetConfigurationMessage:forBundleID:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleGetConfigurationMessage:forBundleID:error:"}
		return false, err
	}
	return d._handleGetConfigurationMessageForBundleIDError(message, id)
}

// CanHandleGetConfigurationMessageForBundleIDError reports whether the receiver responds to the private selector _handleGetConfigurationMessage:forBundleID:error:.
func (d DTStoreKitService) CanHandleGetConfigurationMessageForBundleIDError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_handleGetConfigurationMessage:forBundleID:error:"))
}
func (d DTStoreKitService) _handleObserveTransactionsMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_handleObserveTransactionsMessage:forBundleID:error:"), message, id, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_handleObserveTransactionsMessage:forBundleID:error: returned NO with nil NSError")
	}
	return rv, nil

}

// HandleObserveTransactionsMessageForBundleIDError is an exported wrapper for the private method _handleObserveTransactionsMessageForBundleIDError.
func (d DTStoreKitService) HandleObserveTransactionsMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_handleObserveTransactionsMessage:forBundleID:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleObserveTransactionsMessage:forBundleID:error:"}
		return false, err
	}
	return d._handleObserveTransactionsMessageForBundleIDError(message, id)
}

// CanHandleObserveTransactionsMessageForBundleIDError reports whether the receiver responds to the private selector _handleObserveTransactionsMessage:forBundleID:error:.
func (d DTStoreKitService) CanHandleObserveTransactionsMessageForBundleIDError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_handleObserveTransactionsMessage:forBundleID:error:"))
}
func (d DTStoreKitService) _handleRemoveConfigurationMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_handleRemoveConfigurationMessage:forBundleID:error:"), message, id, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_handleRemoveConfigurationMessage:forBundleID:error: returned NO with nil NSError")
	}
	return rv, nil

}

// HandleRemoveConfigurationMessageForBundleIDError is an exported wrapper for the private method _handleRemoveConfigurationMessageForBundleIDError.
func (d DTStoreKitService) HandleRemoveConfigurationMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_handleRemoveConfigurationMessage:forBundleID:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleRemoveConfigurationMessage:forBundleID:error:"}
		return false, err
	}
	return d._handleRemoveConfigurationMessageForBundleIDError(message, id)
}

// CanHandleRemoveConfigurationMessageForBundleIDError reports whether the receiver responds to the private selector _handleRemoveConfigurationMessage:forBundleID:error:.
func (d DTStoreKitService) CanHandleRemoveConfigurationMessageForBundleIDError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_handleRemoveConfigurationMessage:forBundleID:error:"))
}
func (d DTStoreKitService) _handleSendPurchaseIntentMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_handleSendPurchaseIntentMessage:forBundleID:error:"), message, id, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_handleSendPurchaseIntentMessage:forBundleID:error: returned NO with nil NSError")
	}
	return rv, nil

}

// HandleSendPurchaseIntentMessageForBundleIDError is an exported wrapper for the private method _handleSendPurchaseIntentMessageForBundleIDError.
func (d DTStoreKitService) HandleSendPurchaseIntentMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_handleSendPurchaseIntentMessage:forBundleID:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleSendPurchaseIntentMessage:forBundleID:error:"}
		return false, err
	}
	return d._handleSendPurchaseIntentMessageForBundleIDError(message, id)
}

// CanHandleSendPurchaseIntentMessageForBundleIDError reports whether the receiver responds to the private selector _handleSendPurchaseIntentMessage:forBundleID:error:.
func (d DTStoreKitService) CanHandleSendPurchaseIntentMessageForBundleIDError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_handleSendPurchaseIntentMessage:forBundleID:error:"))
}
func (d DTStoreKitService) _handleSyncConfigurationAssetMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_handleSyncConfigurationAssetMessage:forBundleID:error:"), message, id, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_handleSyncConfigurationAssetMessage:forBundleID:error: returned NO with nil NSError")
	}
	return rv, nil

}

// HandleSyncConfigurationAssetMessageForBundleIDError is an exported wrapper for the private method _handleSyncConfigurationAssetMessageForBundleIDError.
func (d DTStoreKitService) HandleSyncConfigurationAssetMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_handleSyncConfigurationAssetMessage:forBundleID:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleSyncConfigurationAssetMessage:forBundleID:error:"}
		return false, err
	}
	return d._handleSyncConfigurationAssetMessageForBundleIDError(message, id)
}

// CanHandleSyncConfigurationAssetMessageForBundleIDError reports whether the receiver responds to the private selector _handleSyncConfigurationAssetMessage:forBundleID:error:.
func (d DTStoreKitService) CanHandleSyncConfigurationAssetMessageForBundleIDError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_handleSyncConfigurationAssetMessage:forBundleID:error:"))
}
func (d DTStoreKitService) _handleSyncConfigurationMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_handleSyncConfigurationMessage:forBundleID:error:"), message, id, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_handleSyncConfigurationMessage:forBundleID:error: returned NO with nil NSError")
	}
	return rv, nil

}

// HandleSyncConfigurationMessageForBundleIDError is an exported wrapper for the private method _handleSyncConfigurationMessageForBundleIDError.
func (d DTStoreKitService) HandleSyncConfigurationMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_handleSyncConfigurationMessage:forBundleID:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleSyncConfigurationMessage:forBundleID:error:"}
		return false, err
	}
	return d._handleSyncConfigurationMessageForBundleIDError(message, id)
}

// CanHandleSyncConfigurationMessageForBundleIDError reports whether the receiver responds to the private selector _handleSyncConfigurationMessage:forBundleID:error:.
func (d DTStoreKitService) CanHandleSyncConfigurationMessageForBundleIDError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_handleSyncConfigurationMessage:forBundleID:error:"))
}
func (d DTStoreKitService) _handleUpdateTransactionMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_handleUpdateTransactionMessage:forBundleID:error:"), message, id, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_handleUpdateTransactionMessage:forBundleID:error: returned NO with nil NSError")
	}
	return rv, nil

}

// HandleUpdateTransactionMessageForBundleIDError is an exported wrapper for the private method _handleUpdateTransactionMessageForBundleIDError.
func (d DTStoreKitService) HandleUpdateTransactionMessageForBundleIDError(message objectivec.IObject, id objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_handleUpdateTransactionMessage:forBundleID:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleUpdateTransactionMessage:forBundleID:error:"}
		return false, err
	}
	return d._handleUpdateTransactionMessageForBundleIDError(message, id)
}

// CanHandleUpdateTransactionMessageForBundleIDError reports whether the receiver responds to the private selector _handleUpdateTransactionMessage:forBundleID:error:.
func (d DTStoreKitService) CanHandleUpdateTransactionMessageForBundleIDError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_handleUpdateTransactionMessage:forBundleID:error:"))
}
func (d DTStoreKitService) _processMessageError(message objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_processMessage:error:"), message, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_processMessage:error: returned NO with nil NSError")
	}
	return rv, nil

}

// ProcessMessageError is an exported wrapper for the private method _processMessageError.
func (d DTStoreKitService) ProcessMessageError(message objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_processMessage:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processMessage:error:"}
		return false, err
	}
	return d._processMessageError(message)
}

// CanProcessMessageError reports whether the receiver responds to the private selector _processMessage:error:.
func (d DTStoreKitService) CanProcessMessageError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_processMessage:error:"))
}
func (d DTStoreKitService) _sendGenericSuccessResponseForMessage(message objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_sendGenericSuccessResponseForMessage:"), message)
}

// SendGenericSuccessResponseForMessage is an exported wrapper for the private method _sendGenericSuccessResponseForMessage.
func (d DTStoreKitService) SendGenericSuccessResponseForMessage(message objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_sendGenericSuccessResponseForMessage:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_sendGenericSuccessResponseForMessage:"}
		return err
	}
	d._sendGenericSuccessResponseForMessage(message)
	return nil
}

// CanSendGenericSuccessResponseForMessage reports whether the receiver responds to the private selector _sendGenericSuccessResponseForMessage:.
func (d DTStoreKitService) CanSendGenericSuccessResponseForMessage() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_sendGenericSuccessResponseForMessage:"))
}
func (d DTStoreKitService) _synchronousRemoteObjectProxy(proxy *objc.ID) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_synchronousRemoteObjectProxy:"), unsafe.Pointer(proxy))
	return objectivec.Object{ID: rv}
}

// SynchronousRemoteObjectProxy is an exported wrapper for the private method _synchronousRemoteObjectProxy.
func (d DTStoreKitService) SynchronousRemoteObjectProxy(proxy *objc.ID) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_synchronousRemoteObjectProxy:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_synchronousRemoteObjectProxy:"}
		return nil, err
	}
	return d._synchronousRemoteObjectProxy(proxy), nil
}

// CanSynchronousRemoteObjectProxy reports whether the receiver responds to the private selector _synchronousRemoteObjectProxy:.
func (d DTStoreKitService) CanSynchronousRemoteObjectProxy() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_synchronousRemoteObjectProxy:"))
}
func (d DTStoreKitService) MessageReceived(received objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("messageReceived:"), received)
}
func (d DTStoreKitService) ReceiveEventOfTypeEventDataIdentifier(type_ int64, data objectivec.IObject, identifier objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("receiveEventOfType:eventData:identifier:"), type_, data, identifier)
}
func (d DTStoreKitService) TransactionDeletedForBundleID(deleted uint64, id objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("transactionDeleted:forBundleID:"), deleted, id)
}
func (d DTStoreKitService) TransactionUpdatedForBundleID(updated objectivec.IObject, id objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("transactionUpdated:forBundleID:"), updated, id)
}
func (d DTStoreKitService) InitWithChannel(channel objectivec.IObject) DTStoreKitService {
	rv := objc.SendIfResponds[DTStoreKitService](d.ID, objc.Sel("initWithChannel:"), channel)
	return rv
}

func (_DTStoreKitServiceClass DTStoreKitServiceClass) _commandRequiresBundleID(id uint64) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DTStoreKitServiceClass.class), objc.Sel("_commandRequiresBundleID:"), id)
	return rv
}

// CommandRequiresBundleID is an exported wrapper for the private method _commandRequiresBundleID.
func (_DTStoreKitServiceClass DTStoreKitServiceClass) CommandRequiresBundleID(id uint64) (bool, error) {
	if !objc.RespondsToSelector(objc.ID(_DTStoreKitServiceClass.class), objc.Sel("_commandRequiresBundleID:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_commandRequiresBundleID:"}
		return false, err
	}
	return _DTStoreKitServiceClass._commandRequiresBundleID(id), nil
}

// CanCommandRequiresBundleID reports whether the receiver responds to the private selector _commandRequiresBundleID:.
func (_DTStoreKitServiceClass DTStoreKitServiceClass) CanCommandRequiresBundleID() bool {
	return objc.RespondsToSelector(objc.ID(_DTStoreKitServiceClass.class), objc.Sel("_commandRequiresBundleID:"))
}
func (_DTStoreKitServiceClass DTStoreKitServiceClass) _dataUsingCompatibilityTimeRateFromCurrentVersion(from objectivec.IObject, version int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTStoreKitServiceClass.class), objc.Sel("_dataUsingCompatibilityTimeRateFrom:currentVersion:"), from, version)
	return objectivec.Object{ID: rv}
}

// DataUsingCompatibilityTimeRateFromCurrentVersion is an exported wrapper for the private method _dataUsingCompatibilityTimeRateFromCurrentVersion.
func (_DTStoreKitServiceClass DTStoreKitServiceClass) DataUsingCompatibilityTimeRateFromCurrentVersion(from objectivec.IObject, version int32) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_DTStoreKitServiceClass.class), objc.Sel("_dataUsingCompatibilityTimeRateFrom:currentVersion:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_dataUsingCompatibilityTimeRateFrom:currentVersion:"}
		return nil, err
	}
	return _DTStoreKitServiceClass._dataUsingCompatibilityTimeRateFromCurrentVersion(from, version), nil
}

// CanDataUsingCompatibilityTimeRateFromCurrentVersion reports whether the receiver responds to the private selector _dataUsingCompatibilityTimeRateFrom:currentVersion:.
func (_DTStoreKitServiceClass DTStoreKitServiceClass) CanDataUsingCompatibilityTimeRateFromCurrentVersion() bool {
	return objc.RespondsToSelector(objc.ID(_DTStoreKitServiceClass.class), objc.Sel("_dataUsingCompatibilityTimeRateFrom:currentVersion:"))
}
func (_DTStoreKitServiceClass DTStoreKitServiceClass) _sendMessageOnConnectionCompletion(message objectivec.IObject, connection objectivec.IObject, completion VoidHandler) {
	_block2, _ := NewVoidBlock(completion)
	objc.SendIfResponds[struct{}](objc.ID(_DTStoreKitServiceClass.class), objc.Sel("_sendMessage:onConnection:completion:"), message, connection, _block2)
}

// SendMessageOnConnectionCompletion is an exported wrapper for the private method _sendMessageOnConnectionCompletion.
func (_DTStoreKitServiceClass DTStoreKitServiceClass) SendMessageOnConnectionCompletion(message objectivec.IObject, connection objectivec.IObject, completion VoidHandler) error {
	if !objc.RespondsToSelector(objc.ID(_DTStoreKitServiceClass.class), objc.Sel("_sendMessage:onConnection:completion:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_sendMessage:onConnection:completion:"}
		return err
	}
	_DTStoreKitServiceClass._sendMessageOnConnectionCompletion(message, connection, completion)
	return nil
}

// CanSendMessageOnConnectionCompletion reports whether the receiver responds to the private selector _sendMessage:onConnection:completion:.
func (_DTStoreKitServiceClass DTStoreKitServiceClass) CanSendMessageOnConnectionCompletion() bool {
	return objc.RespondsToSelector(objc.ID(_DTStoreKitServiceClass.class), objc.Sel("_sendMessage:onConnection:completion:"))
}
func (_DTStoreKitServiceClass DTStoreKitServiceClass) RegisterCapabilities(capabilities objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DTStoreKitServiceClass.class), objc.Sel("registerCapabilities:"), capabilities)
}
func (_DTStoreKitServiceClass DTStoreKitServiceClass) RemoveConfigurationDataForBundleIDConnectionCompletion(id objectivec.IObject, connection objectivec.IObject, completion VoidHandler) {
	_block2, _ := NewVoidBlock(completion)
	objc.SendIfResponds[struct{}](objc.ID(_DTStoreKitServiceClass.class), objc.Sel("removeConfigurationDataForBundleID:connection:completion:"), id, connection, _block2)
}
func (_DTStoreKitServiceClass DTStoreKitServiceClass) SyncConfigurationAssetDataFileNameForBundleIDConnectionCompletion(data objectivec.IObject, name objectivec.IObject, id objectivec.IObject, connection objectivec.IObject, completion VoidHandler) {
	_block4, _ := NewVoidBlock(completion)
	objc.SendIfResponds[struct{}](objc.ID(_DTStoreKitServiceClass.class), objc.Sel("syncConfigurationAssetData:fileName:forBundleID:connection:completion:"), data, name, id, connection, _block4)
}
func (_DTStoreKitServiceClass DTStoreKitServiceClass) SyncConfigurationDataForBundleIDConnectionCompletion(data objectivec.IObject, id objectivec.IObject, connection objectivec.IObject, completion VoidHandler) {
	_block3, _ := NewVoidBlock(completion)
	objc.SendIfResponds[struct{}](objc.ID(_DTStoreKitServiceClass.class), objc.Sel("syncConfigurationData:forBundleID:connection:completion:"), data, id, connection, _block3)
}

func (d DTStoreKitService) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTStoreKitService) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTStoreKitService) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTStoreKitService) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}

// _sendMessageOnConnectionCompletionSync is a synchronous wrapper around [DTStoreKitService._sendMessageOnConnectionCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (dc DTStoreKitServiceClass) _sendMessageOnConnectionCompletionSync(ctx context.Context, message objectivec.IObject, connection objectivec.IObject) error {
	done := make(chan struct{}, 1)
	dc._sendMessageOnConnectionCompletion(message, connection, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// RemoveConfigurationDataForBundleIDConnectionCompletionSync is a synchronous wrapper around [DTStoreKitService.RemoveConfigurationDataForBundleIDConnectionCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (dc DTStoreKitServiceClass) RemoveConfigurationDataForBundleIDConnectionCompletionSync(ctx context.Context, id objectivec.IObject, connection objectivec.IObject) error {
	done := make(chan struct{}, 1)
	dc.RemoveConfigurationDataForBundleIDConnectionCompletion(id, connection, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SyncConfigurationAssetDataFileNameForBundleIDConnectionCompletionSync is a synchronous wrapper around [DTStoreKitService.SyncConfigurationAssetDataFileNameForBundleIDConnectionCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (dc DTStoreKitServiceClass) SyncConfigurationAssetDataFileNameForBundleIDConnectionCompletionSync(ctx context.Context, data objectivec.IObject, name objectivec.IObject, id objectivec.IObject, connection objectivec.IObject) error {
	done := make(chan struct{}, 1)
	dc.SyncConfigurationAssetDataFileNameForBundleIDConnectionCompletion(data, name, id, connection, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SyncConfigurationDataForBundleIDConnectionCompletionSync is a synchronous wrapper around [DTStoreKitService.SyncConfigurationDataForBundleIDConnectionCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (dc DTStoreKitServiceClass) SyncConfigurationDataForBundleIDConnectionCompletionSync(ctx context.Context, data objectivec.IObject, id objectivec.IObject, connection objectivec.IObject) error {
	done := make(chan struct{}, 1)
	dc.SyncConfigurationDataForBundleIDConnectionCompletion(data, id, connection, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
