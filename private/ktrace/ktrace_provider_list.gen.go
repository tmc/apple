// Code generated from Apple documentation for ktrace. DO NOT EDIT.

package ktrace

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [KtraceProviderList] class.
var (
	_KtraceProviderListClass     KtraceProviderListClass
	_KtraceProviderListClassOnce sync.Once
)

func getKtraceProviderListClass() KtraceProviderListClass {
	_KtraceProviderListClassOnce.Do(func() {
		_KtraceProviderListClass = KtraceProviderListClass{class: objc.GetClass("ktrace.ProviderList")}
	})
	return _KtraceProviderListClass
}

// GetKtraceProviderListClass returns the class object for ktrace.ProviderList.
func GetKtraceProviderListClass() KtraceProviderListClass {
	return getKtraceProviderListClass()
}

type KtraceProviderListClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (kc KtraceProviderListClass) Class() objc.Class {
	return kc.class
}

// Alloc allocates memory for a new instance of the class.
func (kc KtraceProviderListClass) Alloc() KtraceProviderList {
	rv := objc.SendIfResponds[KtraceProviderList](objc.ID(kc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [KtraceProviderList.ConfigurePostprocessingWithSession]
//   - [KtraceProviderList.ConfigureWithSession]
//   - [KtraceProviderList.ContainsWithName]
//   - [KtraceProviderList.DidEndTracingWithFile]
//   - [KtraceProviderList.DidStartTracingWithFile]
//   - [KtraceProviderList.PostprocessingCompleteWithFile]
//   - [KtraceProviderList.ShouldStartTracingWithConfigurationError]
//   - [KtraceProviderList.ShouldTargetWithProcessError]
//   - [KtraceProviderList.WillEndTracingWithFile]
//   - [KtraceProviderList.WillFinishWithCatalogFile]
//   - [KtraceProviderList.WillStartTracingWithFile]
//   - [KtraceProviderList.InitWithMachine]
type KtraceProviderList struct {
	objectivec.Object
}

// KtraceProviderListFromID constructs a [KtraceProviderList] from an objc.ID.
func KtraceProviderListFromID(id objc.ID) KtraceProviderList {
	return KtraceProviderList{objectivec.Object{ID: id}}
}

// Ensure KtraceProviderList implements IKtraceProviderList.
var _ IKtraceProviderList = KtraceProviderList{}

// An interface definition for the [KtraceProviderList] class.
//
// # Methods
//
//   - [IKtraceProviderList.ConfigurePostprocessingWithSession]
//   - [IKtraceProviderList.ConfigureWithSession]
//   - [IKtraceProviderList.ContainsWithName]
//   - [IKtraceProviderList.DidEndTracingWithFile]
//   - [IKtraceProviderList.DidStartTracingWithFile]
//   - [IKtraceProviderList.PostprocessingCompleteWithFile]
//   - [IKtraceProviderList.ShouldStartTracingWithConfigurationError]
//   - [IKtraceProviderList.ShouldTargetWithProcessError]
//   - [IKtraceProviderList.WillEndTracingWithFile]
//   - [IKtraceProviderList.WillFinishWithCatalogFile]
//   - [IKtraceProviderList.WillStartTracingWithFile]
//   - [IKtraceProviderList.InitWithMachine]
type IKtraceProviderList interface {
	objectivec.IObject

	// Topic: Methods

	ConfigurePostprocessingWithSession(session unsafe.Pointer)
	ConfigureWithSession(session unsafe.Pointer)
	ContainsWithName(name objectivec.IObject) bool
	DidEndTracingWithFile(file unsafe.Pointer)
	DidStartTracingWithFile(file unsafe.Pointer)
	PostprocessingCompleteWithFile(file unsafe.Pointer)
	ShouldStartTracingWithConfigurationError(configuration *KtraceConfig) (bool, error)
	ShouldTargetWithProcessError(process *KtraceTargetProcess) (bool, error)
	WillEndTracingWithFile(file unsafe.Pointer)
	WillFinishWithCatalogFile(catalog unsafe.Pointer, file unsafe.Pointer)
	WillStartTracingWithFile(file unsafe.Pointer)
	InitWithMachine(machine *KtraceMachine) KtraceProviderList
}

// Init initializes the instance.
func (k KtraceProviderList) Init() KtraceProviderList {
	rv := objc.SendIfResponds[KtraceProviderList](k.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (k KtraceProviderList) Autorelease() KtraceProviderList {
	rv := objc.SendIfResponds[KtraceProviderList](k.ID, objc.Sel("autorelease"))
	return rv
}

// NewKtraceProviderList creates a new KtraceProviderList instance.
func NewKtraceProviderList() KtraceProviderList {
	class := getKtraceProviderListClass()
	rv := objc.SendIfResponds[KtraceProviderList](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewKtraceProviderListWithMachine(machine *KtraceMachine) KtraceProviderList {
	instance := getKtraceProviderListClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithMachine:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return KtraceProviderList{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMachine:"), unsafe.Pointer(machine))
	return KtraceProviderListFromID(rv)
}

func (k KtraceProviderList) ConfigurePostprocessingWithSession(session unsafe.Pointer) {
	objc.SendIfResponds[struct{}](k.ID, objc.Sel("configurePostprocessingWithSession:"), session)
}
func (k KtraceProviderList) ConfigureWithSession(session unsafe.Pointer) {
	objc.SendIfResponds[struct{}](k.ID, objc.Sel("configureWithSession:"), session)
}
func (k KtraceProviderList) ContainsWithName(name objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](k.ID, objc.Sel("containsWithName:"), name)
	return rv
}
func (k KtraceProviderList) DidEndTracingWithFile(file unsafe.Pointer) {
	objc.SendIfResponds[struct{}](k.ID, objc.Sel("didEndTracingWithFile:"), file)
}
func (k KtraceProviderList) DidStartTracingWithFile(file unsafe.Pointer) {
	objc.SendIfResponds[struct{}](k.ID, objc.Sel("didStartTracingWithFile:"), file)
}
func (k KtraceProviderList) PostprocessingCompleteWithFile(file unsafe.Pointer) {
	objc.SendIfResponds[struct{}](k.ID, objc.Sel("postprocessingCompleteWithFile:"), file)
}
func (k KtraceProviderList) ShouldStartTracingWithConfigurationError(configuration *KtraceConfig) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](k.ID, objc.Sel("shouldStartTracingWithConfiguration:error:"), unsafe.Pointer(configuration), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("shouldStartTracingWithConfiguration:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (k KtraceProviderList) ShouldTargetWithProcessError(process *KtraceTargetProcess) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](k.ID, objc.Sel("shouldTargetWithProcess:error:"), unsafe.Pointer(process), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("shouldTargetWithProcess:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (k KtraceProviderList) WillEndTracingWithFile(file unsafe.Pointer) {
	objc.SendIfResponds[struct{}](k.ID, objc.Sel("willEndTracingWithFile:"), file)
}
func (k KtraceProviderList) WillFinishWithCatalogFile(catalog unsafe.Pointer, file unsafe.Pointer) {
	objc.SendIfResponds[struct{}](k.ID, objc.Sel("willFinishWithCatalog:file:"), catalog, file)
}
func (k KtraceProviderList) WillStartTracingWithFile(file unsafe.Pointer) {
	objc.SendIfResponds[struct{}](k.ID, objc.Sel("willStartTracingWithFile:"), file)
}
func (k KtraceProviderList) InitWithMachine(machine *KtraceMachine) KtraceProviderList {
	rv := objc.SendIfResponds[KtraceProviderList](k.ID, objc.Sel("initWithMachine:"), unsafe.Pointer(machine))
	return rv
}
