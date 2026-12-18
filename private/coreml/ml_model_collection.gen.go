// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLModelCollection] class.
var (
	_MLModelCollectionClass     MLModelCollectionClass
	_MLModelCollectionClassOnce sync.Once
)

func getMLModelCollectionClass() MLModelCollectionClass {
	_MLModelCollectionClassOnce.Do(func() {
		_MLModelCollectionClass = MLModelCollectionClass{class: objc.GetClass("MLModelCollection")}
	})
	return _MLModelCollectionClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLModelCollectionClass returns the class object for MLModelCollection.
func GetMLModelCollectionClass() MLModelCollectionClass {
	return getMLModelCollectionClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLModelCollectionClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLModelCollectionClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLModelCollectionClass) Alloc() MLModelCollection {
	rv := objc.SendIfResponds[MLModelCollection](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLModelCollection._downloadOptions]
//   - [MLModelCollection._downloadWithProgress]
//   - [MLModelCollection._endAccess]
//   - [MLModelCollection._handleTrialUpdateForNamespaceName]
//   - [MLModelCollection._populateEntries]
//   - [MLModelCollection._register]
//   - [MLModelCollection._registerForUpdates]
//   - [MLModelCollection._setDeploymentID]
//   - [MLModelCollection.DeploymentID]
//   - [MLModelCollection.SetDeploymentID]
//   - [MLModelCollection.Entries]
//   - [MLModelCollection.SetEntries]
//   - [MLModelCollection.Identifier]
//   - [MLModelCollection.NamespaceName]
//   - [MLModelCollection.TrialClient]
//   - [MLModelCollection.InitWithIdentifier]
type MLModelCollection struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelCollectionFromID constructs a [MLModelCollection] from an objc.ID.
func MLModelCollectionFromID(id objc.ID) MLModelCollection {
	return MLModelCollection{objectivec.Object{ID: id}}
}

// Ensure MLModelCollection implements IMLModelCollection.
var _ IMLModelCollection = MLModelCollection{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLModelCollection] class.
//
// # Methods
//
//   - [IMLModelCollection._downloadOptions]
//   - [IMLModelCollection._downloadWithProgress]
//   - [IMLModelCollection._endAccess]
//   - [IMLModelCollection._handleTrialUpdateForNamespaceName]
//   - [IMLModelCollection._populateEntries]
//   - [IMLModelCollection._register]
//   - [IMLModelCollection._registerForUpdates]
//   - [IMLModelCollection._setDeploymentID]
//   - [IMLModelCollection.DeploymentID]
//   - [IMLModelCollection.SetDeploymentID]
//   - [IMLModelCollection.Entries]
//   - [IMLModelCollection.SetEntries]
//   - [IMLModelCollection.Identifier]
//   - [IMLModelCollection.NamespaceName]
//   - [IMLModelCollection.TrialClient]
//   - [IMLModelCollection.InitWithIdentifier]
type IMLModelCollection interface {
	objectivec.IObject

	// Topic: Methods

	_downloadOptions() objectivec.IObject
	_downloadWithProgress(progress VoidHandler) bool
	_endAccess() bool
	_handleTrialUpdateForNamespaceName(name objectivec.IObject)
	_populateEntries()
	_register() bool
	_registerForUpdates()
	_setDeploymentID()
	DeploymentID() string
	SetDeploymentID(value string)
	Entries() foundation.INSDictionary
	SetEntries(value foundation.INSDictionary)
	Identifier() string
	NamespaceName() string
	TrialClient() unsafe.Pointer
	InitWithIdentifier(identifier objectivec.IObject) MLModelCollection
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLModelCollection) Init() MLModelCollection {
	rv := objc.SendIfResponds[MLModelCollection](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLModelCollection) Autorelease() MLModelCollection {
	rv := objc.SendIfResponds[MLModelCollection](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLModelCollection creates a new MLModelCollection instance.
func NewMLModelCollection() MLModelCollection {
	class := getMLModelCollectionClass()
	rv := objc.SendIfResponds[MLModelCollection](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLModelCollectionWithIdentifier(identifier objectivec.IObject) MLModelCollection {
	instance := getMLModelCollectionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithIdentifier:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLModelCollection{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithIdentifier:"), identifier)
	return MLModelCollectionFromID(rv)
}

func (m MLModelCollection) _downloadOptions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("_downloadOptions"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// DownloadOptions is an exported wrapper for the private method _downloadOptions.
func (m MLModelCollection) DownloadOptions() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_downloadOptions")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_downloadOptions"}
		return nil, err
	}
	return m._downloadOptions(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanDownloadOptions reports whether the receiver responds to the private selector _downloadOptions.
func (m MLModelCollection) CanDownloadOptions() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_downloadOptions"))
}
func (m MLModelCollection) _downloadWithProgress(progress VoidHandler) bool {
	_block0, _cleanup0 := NewVoidBlock(progress)
	defer _cleanup0()
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("_downloadWithProgress:"), _block0)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// DownloadWithProgress is an exported wrapper for the private method _downloadWithProgress.
func (m MLModelCollection) DownloadWithProgress(progress VoidHandler) (bool, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_downloadWithProgress:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_downloadWithProgress:"}
		return false, err
	}
	return m._downloadWithProgress(progress), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanDownloadWithProgress reports whether the receiver responds to the private selector _downloadWithProgress:.
func (m MLModelCollection) CanDownloadWithProgress() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_downloadWithProgress:"))
}
func (m MLModelCollection) _endAccess() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("_endAccess"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// EndAccess is an exported wrapper for the private method _endAccess.
func (m MLModelCollection) EndAccess() (bool, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_endAccess")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_endAccess"}
		return false, err
	}
	return m._endAccess(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanEndAccess reports whether the receiver responds to the private selector _endAccess.
func (m MLModelCollection) CanEndAccess() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_endAccess"))
}
func (m MLModelCollection) _handleTrialUpdateForNamespaceName(name objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("_handleTrialUpdateForNamespaceName:"), name)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// HandleTrialUpdateForNamespaceName is an exported wrapper for the private method _handleTrialUpdateForNamespaceName.
func (m MLModelCollection) HandleTrialUpdateForNamespaceName(name objectivec.IObject) error {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_handleTrialUpdateForNamespaceName:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleTrialUpdateForNamespaceName:"}
		return err
	}
	m._handleTrialUpdateForNamespaceName(name)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanHandleTrialUpdateForNamespaceName reports whether the receiver responds to the private selector _handleTrialUpdateForNamespaceName:.
func (m MLModelCollection) CanHandleTrialUpdateForNamespaceName() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_handleTrialUpdateForNamespaceName:"))
}
func (m MLModelCollection) _populateEntries() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("_populateEntries"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PopulateEntries is an exported wrapper for the private method _populateEntries.
func (m MLModelCollection) PopulateEntries() error {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_populateEntries")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_populateEntries"}
		return err
	}
	m._populateEntries()
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanPopulateEntries reports whether the receiver responds to the private selector _populateEntries.
func (m MLModelCollection) CanPopulateEntries() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_populateEntries"))
}
func (m MLModelCollection) _register() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("_register"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Register is an exported wrapper for the private method _register.
func (m MLModelCollection) Register() (bool, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_register")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_register"}
		return false, err
	}
	return m._register(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanRegister reports whether the receiver responds to the private selector _register.
func (m MLModelCollection) CanRegister() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_register"))
}
func (m MLModelCollection) _registerForUpdates() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("_registerForUpdates"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// RegisterForUpdates is an exported wrapper for the private method _registerForUpdates.
func (m MLModelCollection) RegisterForUpdates() error {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_registerForUpdates")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_registerForUpdates"}
		return err
	}
	m._registerForUpdates()
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanRegisterForUpdates reports whether the receiver responds to the private selector _registerForUpdates.
func (m MLModelCollection) CanRegisterForUpdates() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_registerForUpdates"))
}
func (m MLModelCollection) _setDeploymentID() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("_setDeploymentID"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelCollection) InitWithIdentifier(identifier objectivec.IObject) MLModelCollection {
	rv := objc.SendIfResponds[MLModelCollection](m.ID, objc.Sel("initWithIdentifier:"), identifier)
	return rv
}

func (_MLModelCollectionClass MLModelCollectionClass) _namespaceNameFromCollectionIdentifier(identifier objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelCollectionClass.class), objc.Sel("_namespaceNameFromCollectionIdentifier:"), identifier)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NamespaceNameFromCollectionIdentifier is an exported wrapper for the private method _namespaceNameFromCollectionIdentifier.
func (_MLModelCollectionClass MLModelCollectionClass) NamespaceNameFromCollectionIdentifier(identifier objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_MLModelCollectionClass.class), objc.Sel("_namespaceNameFromCollectionIdentifier:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_namespaceNameFromCollectionIdentifier:"}
		return nil, err
	}
	return _MLModelCollectionClass._namespaceNameFromCollectionIdentifier(identifier), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanNamespaceNameFromCollectionIdentifier reports whether the receiver responds to the private selector _namespaceNameFromCollectionIdentifier:.
func (_MLModelCollectionClass MLModelCollectionClass) CanNamespaceNameFromCollectionIdentifier() bool {
	return objc.RespondsToSelector(objc.ID(_MLModelCollectionClass.class), objc.Sel("_namespaceNameFromCollectionIdentifier:"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelCollectionClass MLModelCollectionClass) BeginAccessingModelCollectionWithIdentifierCompletionHandler(identifier objectivec.IObject, handler ErrorHandler) objectivec.IObject {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelCollectionClass.class), objc.Sel("beginAccessingModelCollectionWithIdentifier:completionHandler:"), identifier, _block1)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelCollectionClass MLModelCollectionClass) EndAccessingModelCollectionWithIdentifierCompletionHandler(identifier objectivec.IObject, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](objc.ID(_MLModelCollectionClass.class), objc.Sel("endAccessingModelCollectionWithIdentifier:completionHandler:"), identifier, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelCollectionClass MLModelCollectionClass) GetTrialClientClass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](objc.ID(_MLModelCollectionClass.class), objc.Sel("getTrialClientClass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelCollectionClass MLModelCollectionClass) GetTrialDownloadOptionsClass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](objc.ID(_MLModelCollectionClass.class), objc.Sel("getTrialDownloadOptionsClass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelCollectionClass MLModelCollectionClass) GetTrialExperimentIdentifiersClass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](objc.ID(_MLModelCollectionClass.class), objc.Sel("getTrialExperimentIdentifiersClass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelCollectionClass MLModelCollectionClass) GetTrialFactorClass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](objc.ID(_MLModelCollectionClass.class), objc.Sel("getTrialFactorClass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelCollectionClass MLModelCollectionClass) GetTrialFactorLevelClass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](objc.ID(_MLModelCollectionClass.class), objc.Sel("getTrialFactorLevelClass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelCollectionClass MLModelCollectionClass) GetTrialFileClass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](objc.ID(_MLModelCollectionClass.class), objc.Sel("getTrialFileClass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelCollectionClass MLModelCollectionClass) GetTrialLevelClass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](objc.ID(_MLModelCollectionClass.class), objc.Sel("getTrialLevelClass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelCollection) DeploymentID() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("deploymentID"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelCollection) SetDeploymentID(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setDeploymentID:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelCollection) Entries() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("entries"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelCollection) SetEntries(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setEntries:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelCollection) Identifier() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("identifier"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelCollection) NamespaceName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("namespaceName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelCollection) TrialClient() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("trialClient"))
	return rv
}

// _downloadWithProgressSync is a synchronous wrapper around [MLModelCollection._downloadWithProgress].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLModelCollection) _downloadWithProgressSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	m._downloadWithProgress(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SPI: undocumented; may change or disappear between OS releases.
//
// BeginAccessingModelCollectionWithIdentifier is a synchronous wrapper around [MLModelCollection.BeginAccessingModelCollectionWithIdentifierCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (mc MLModelCollectionClass) BeginAccessingModelCollectionWithIdentifier(ctx context.Context, identifier objectivec.IObject) (objectivec.IObject, error) {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	rv := mc.BeginAccessingModelCollectionWithIdentifierCompletionHandler(identifier, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return rv, _err
	}
	return rv, *_errp
}

// SPI: undocumented; may change or disappear between OS releases.
//
// EndAccessingModelCollectionWithIdentifier is a synchronous wrapper around [MLModelCollection.EndAccessingModelCollectionWithIdentifierCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (mc MLModelCollectionClass) EndAccessingModelCollectionWithIdentifier(ctx context.Context, identifier objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	mc.EndAccessingModelCollectionWithIdentifierCompletionHandler(identifier, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}
