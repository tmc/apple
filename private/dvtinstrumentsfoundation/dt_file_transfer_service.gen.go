// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTFileTransferService] class.
var (
	_DTFileTransferServiceClass     DTFileTransferServiceClass
	_DTFileTransferServiceClassOnce sync.Once
)

func getDTFileTransferServiceClass() DTFileTransferServiceClass {
	_DTFileTransferServiceClassOnce.Do(func() {
		_DTFileTransferServiceClass = DTFileTransferServiceClass{class: objc.GetClass("DTFileTransferService")}
	})
	return _DTFileTransferServiceClass
}

// GetDTFileTransferServiceClass returns the class object for DTFileTransferService.
func GetDTFileTransferServiceClass() DTFileTransferServiceClass {
	return getDTFileTransferServiceClass()
}

type DTFileTransferServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTFileTransferServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTFileTransferServiceClass) Alloc() DTFileTransferService {
	rv := objc.SendIfResponds[DTFileTransferService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTFileTransferService._beginTransferOfFileNamedOutError]
//   - [DTFileTransferService._fileTransferIsValidForApplication]
//   - [DTFileTransferService._moveFileTransferInDataContainerOfApplicationBundleIdentifierWithError]
//   - [DTFileTransferService._moveFileTransferToDebugInboxOfApplicationWithBundleIdentifierOutError]
//   - [DTFileTransferService._unarchivePackageIfNecessary]
//   - [DTFileTransferService.OpenFileInDocumentDebugInboxForApplicationWithBundleIdentifierWithAnnotation]
//   - [DTFileTransferService.TransferDataIntoAppContainerForBundleIdentifierFilename]
//   - [DTFileTransferService.TransferFileToDebugInboxOfApplicationWithBundleIdentifierDestinationFilename]
//   - [DTFileTransferService.InitWithChannel]
//   - [DTFileTransferService.DebugDescription]
//   - [DTFileTransferService.Description]
//   - [DTFileTransferService.Hash]
//   - [DTFileTransferService.Superclass]
type DTFileTransferService struct {
	objectivec.Object
}

// DTFileTransferServiceFromID constructs a [DTFileTransferService] from an objc.ID.
func DTFileTransferServiceFromID(id objc.ID) DTFileTransferService {
	return DTFileTransferService{objectivec.Object{ID: id}}
}

// NOTE: DTFileTransferService embeds objectivec.Object because the parent type is
// unavailable, but IDTFileTransferService embeds IDTXService, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [DTFileTransferService] class.
//
// # Methods
//
//   - [IDTFileTransferService._beginTransferOfFileNamedOutError]
//   - [IDTFileTransferService._fileTransferIsValidForApplication]
//   - [IDTFileTransferService._moveFileTransferInDataContainerOfApplicationBundleIdentifierWithError]
//   - [IDTFileTransferService._moveFileTransferToDebugInboxOfApplicationWithBundleIdentifierOutError]
//   - [IDTFileTransferService._unarchivePackageIfNecessary]
//   - [IDTFileTransferService.OpenFileInDocumentDebugInboxForApplicationWithBundleIdentifierWithAnnotation]
//   - [IDTFileTransferService.TransferDataIntoAppContainerForBundleIdentifierFilename]
//   - [IDTFileTransferService.TransferFileToDebugInboxOfApplicationWithBundleIdentifierDestinationFilename]
//   - [IDTFileTransferService.InitWithChannel]
//   - [IDTFileTransferService.DebugDescription]
//   - [IDTFileTransferService.Description]
//   - [IDTFileTransferService.Hash]
//   - [IDTFileTransferService.Superclass]
type IDTFileTransferService interface {
	IDTXService

	// Topic: Methods

	_beginTransferOfFileNamedOutError(named objectivec.IObject) (objectivec.IObject, error)
	_fileTransferIsValidForApplication(transfer objectivec.IObject, application objectivec.IObject) bool
	_moveFileTransferInDataContainerOfApplicationBundleIdentifierWithError(transfer objectivec.IObject, identifier objectivec.IObject) (objectivec.IObject, error)
	_moveFileTransferToDebugInboxOfApplicationWithBundleIdentifierOutError(transfer objectivec.IObject, identifier objectivec.IObject) (objectivec.IObject, error)
	_unarchivePackageIfNecessary(necessary objectivec.IObject) bool
	OpenFileInDocumentDebugInboxForApplicationWithBundleIdentifierWithAnnotation(inbox objectivec.IObject, identifier objectivec.IObject, annotation objectivec.IObject) objectivec.IObject
	TransferDataIntoAppContainerForBundleIdentifierFilename(data objectivec.IObject, identifier objectivec.IObject, filename objectivec.IObject) objectivec.IObject
	TransferFileToDebugInboxOfApplicationWithBundleIdentifierDestinationFilename(file objectivec.IObject, identifier objectivec.IObject, filename objectivec.IObject) objectivec.IObject
	InitWithChannel(channel objectivec.IObject) DTFileTransferService
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTFileTransferService) Init() DTFileTransferService {
	rv := objc.SendIfResponds[DTFileTransferService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTFileTransferService) Autorelease() DTFileTransferService {
	rv := objc.SendIfResponds[DTFileTransferService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTFileTransferService creates a new DTFileTransferService instance.
func NewDTFileTransferService() DTFileTransferService {
	class := getDTFileTransferServiceClass()
	rv := objc.SendIfResponds[DTFileTransferService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTFileTransferServiceWithChannel(channel objectivec.IObject) DTFileTransferService {
	instance := getDTFileTransferServiceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithChannel:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTFileTransferService{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithChannel:"), channel)
	return DTFileTransferServiceFromID(rv)
}

func (d DTFileTransferService) _beginTransferOfFileNamedOutError(named objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_beginTransferOfFileNamed:outError:"), named, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// BeginTransferOfFileNamedOutError is an exported wrapper for the private method _beginTransferOfFileNamedOutError.
func (d DTFileTransferService) BeginTransferOfFileNamedOutError(named objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_beginTransferOfFileNamed:outError:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_beginTransferOfFileNamed:outError:"}
		return nil, err
	}
	return d._beginTransferOfFileNamedOutError(named)
}

// CanBeginTransferOfFileNamedOutError reports whether the receiver responds to the private selector _beginTransferOfFileNamed:outError:.
func (d DTFileTransferService) CanBeginTransferOfFileNamedOutError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_beginTransferOfFileNamed:outError:"))
}
func (d DTFileTransferService) _fileTransferIsValidForApplication(transfer objectivec.IObject, application objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_fileTransfer:isValidForApplication:"), transfer, application)
	return rv
}

// FileTransferIsValidForApplication is an exported wrapper for the private method _fileTransferIsValidForApplication.
func (d DTFileTransferService) FileTransferIsValidForApplication(transfer objectivec.IObject, application objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_fileTransfer:isValidForApplication:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_fileTransfer:isValidForApplication:"}
		return false, err
	}
	return d._fileTransferIsValidForApplication(transfer, application), nil
}

// CanFileTransferIsValidForApplication reports whether the receiver responds to the private selector _fileTransfer:isValidForApplication:.
func (d DTFileTransferService) CanFileTransferIsValidForApplication() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_fileTransfer:isValidForApplication:"))
}
func (d DTFileTransferService) _moveFileTransferInDataContainerOfApplicationBundleIdentifierWithError(transfer objectivec.IObject, identifier objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_moveFileTransfer:inDataContainerOfApplicationBundleIdentifier:withError:"), transfer, identifier, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// MoveFileTransferInDataContainerOfApplicationBundleIdentifierWithError is an exported wrapper for the private method _moveFileTransferInDataContainerOfApplicationBundleIdentifierWithError.
func (d DTFileTransferService) MoveFileTransferInDataContainerOfApplicationBundleIdentifierWithError(transfer objectivec.IObject, identifier objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_moveFileTransfer:inDataContainerOfApplicationBundleIdentifier:withError:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_moveFileTransfer:inDataContainerOfApplicationBundleIdentifier:withError:"}
		return nil, err
	}
	return d._moveFileTransferInDataContainerOfApplicationBundleIdentifierWithError(transfer, identifier)
}

// CanMoveFileTransferInDataContainerOfApplicationBundleIdentifierWithError reports whether the receiver responds to the private selector _moveFileTransfer:inDataContainerOfApplicationBundleIdentifier:withError:.
func (d DTFileTransferService) CanMoveFileTransferInDataContainerOfApplicationBundleIdentifierWithError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_moveFileTransfer:inDataContainerOfApplicationBundleIdentifier:withError:"))
}
func (d DTFileTransferService) _moveFileTransferToDebugInboxOfApplicationWithBundleIdentifierOutError(transfer objectivec.IObject, identifier objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_moveFileTransfer:toDebugInboxOfApplicationWithBundleIdentifier:outError:"), transfer, identifier, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// MoveFileTransferToDebugInboxOfApplicationWithBundleIdentifierOutError is an exported wrapper for the private method _moveFileTransferToDebugInboxOfApplicationWithBundleIdentifierOutError.
func (d DTFileTransferService) MoveFileTransferToDebugInboxOfApplicationWithBundleIdentifierOutError(transfer objectivec.IObject, identifier objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_moveFileTransfer:toDebugInboxOfApplicationWithBundleIdentifier:outError:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_moveFileTransfer:toDebugInboxOfApplicationWithBundleIdentifier:outError:"}
		return nil, err
	}
	return d._moveFileTransferToDebugInboxOfApplicationWithBundleIdentifierOutError(transfer, identifier)
}

// CanMoveFileTransferToDebugInboxOfApplicationWithBundleIdentifierOutError reports whether the receiver responds to the private selector _moveFileTransfer:toDebugInboxOfApplicationWithBundleIdentifier:outError:.
func (d DTFileTransferService) CanMoveFileTransferToDebugInboxOfApplicationWithBundleIdentifierOutError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_moveFileTransfer:toDebugInboxOfApplicationWithBundleIdentifier:outError:"))
}
func (d DTFileTransferService) _unarchivePackageIfNecessary(necessary objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_unarchivePackageIfNecessary:"), necessary)
	return rv
}

// UnarchivePackageIfNecessary is an exported wrapper for the private method _unarchivePackageIfNecessary.
func (d DTFileTransferService) UnarchivePackageIfNecessary(necessary objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_unarchivePackageIfNecessary:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_unarchivePackageIfNecessary:"}
		return false, err
	}
	return d._unarchivePackageIfNecessary(necessary), nil
}

// CanUnarchivePackageIfNecessary reports whether the receiver responds to the private selector _unarchivePackageIfNecessary:.
func (d DTFileTransferService) CanUnarchivePackageIfNecessary() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_unarchivePackageIfNecessary:"))
}
func (d DTFileTransferService) OpenFileInDocumentDebugInboxForApplicationWithBundleIdentifierWithAnnotation(inbox objectivec.IObject, identifier objectivec.IObject, annotation objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("openFileInDocumentDebugInbox:forApplicationWithBundleIdentifier:withAnnotation:"), inbox, identifier, annotation)
	return objectivec.Object{ID: rv}
}
func (d DTFileTransferService) TransferDataIntoAppContainerForBundleIdentifierFilename(data objectivec.IObject, identifier objectivec.IObject, filename objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("transferData:intoAppContainerForBundleIdentifier:filename:"), data, identifier, filename)
	return objectivec.Object{ID: rv}
}
func (d DTFileTransferService) TransferFileToDebugInboxOfApplicationWithBundleIdentifierDestinationFilename(file objectivec.IObject, identifier objectivec.IObject, filename objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("transferFile:toDebugInboxOfApplicationWithBundleIdentifier:destinationFilename:"), file, identifier, filename)
	return objectivec.Object{ID: rv}
}
func (d DTFileTransferService) InitWithChannel(channel objectivec.IObject) DTFileTransferService {
	rv := objc.SendIfResponds[DTFileTransferService](d.ID, objc.Sel("initWithChannel:"), channel)
	return rv
}

func (_DTFileTransferServiceClass DTFileTransferServiceClass) RegisterCapabilities(capabilities objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DTFileTransferServiceClass.class), objc.Sel("registerCapabilities:"), capabilities)
}

func (d DTFileTransferService) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTFileTransferService) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTFileTransferService) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTFileTransferService) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
