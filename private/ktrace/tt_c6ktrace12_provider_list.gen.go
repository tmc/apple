// Code generated from Apple documentation for ktrace. DO NOT EDIT.

package ktrace

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/kernel"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [ProviderList] class.
var (
	_ProviderListClass     ProviderListClass
	_ProviderListClassOnce sync.Once
)

func getProviderListClass() ProviderListClass {
	_ProviderListClassOnce.Do(func() {
		_ProviderListClass = ProviderListClass{class: objc.GetClass("_TtC6ktrace12ProviderList")}
	})
	return _ProviderListClass
}

// GetProviderListClass returns the class object for _TtC6ktrace12ProviderList.
func GetProviderListClass() ProviderListClass {
	return getProviderListClass()
}

type ProviderListClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc ProviderListClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc ProviderListClass) Alloc() ProviderList {
	rv := objc.SendIfResponds[ProviderList](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [ProviderList.PostprocessingCompleteWithFile]
//   - [ProviderList.ConfigurePostprocessingWithSession]
//   - [ProviderList.ConfigureWithSession]
//   - [ProviderList.ContainsWithName]
//   - [ProviderList.DidEndTracingWithFile]
//   - [ProviderList.DidStartTracingWithFile]
//   - [ProviderList.ShouldStartTracingWithConfigurationError]
//   - [ProviderList.ShouldTargetWithProcessError]
//   - [ProviderList.WillEndTracingWithFile]
//   - [ProviderList.WillFinishWithCatalogFile]
//   - [ProviderList.WillStartTracingWithFile]
//   - [ProviderList.InitWithMachine]
type ProviderList struct {
	objectivec.Object
}

// ProviderListFromID constructs a [ProviderList] from an objc.ID.
func ProviderListFromID(id objc.ID) ProviderList {
	return ProviderList{objectivec.Object{ID: id}}
}

// Ensure ProviderList implements IProviderList.
var _ IProviderList = ProviderList{}

// An interface definition for the [ProviderList] class.
//
// # Methods
//
//   - [IProviderList.PostprocessingCompleteWithFile]
//   - [IProviderList.ConfigurePostprocessingWithSession]
//   - [IProviderList.ConfigureWithSession]
//   - [IProviderList.ContainsWithName]
//   - [IProviderList.DidEndTracingWithFile]
//   - [IProviderList.DidStartTracingWithFile]
//   - [IProviderList.ShouldStartTracingWithConfigurationError]
//   - [IProviderList.ShouldTargetWithProcessError]
//   - [IProviderList.WillEndTracingWithFile]
//   - [IProviderList.WillFinishWithCatalogFile]
//   - [IProviderList.WillStartTracingWithFile]
//   - [IProviderList.InitWithMachine]
type IProviderList interface {
	objectivec.IObject

	// Topic: Methods

	PostprocessingCompleteWithFile(file unsafe.Pointer)
	ConfigurePostprocessingWithSession(session unsafe.Pointer)
	ConfigureWithSession(session unsafe.Pointer)
	ContainsWithName(name objectivec.IObject) bool
	DidEndTracingWithFile(file unsafe.Pointer)
	DidStartTracingWithFile(file unsafe.Pointer)
	ShouldStartTracingWithConfigurationError(configuration *kernel.ID) (bool, error)
	ShouldTargetWithProcessError(process unsafe.Pointer) (bool, error)
	WillEndTracingWithFile(file unsafe.Pointer)
	WillFinishWithCatalogFile(catalog unsafe.Pointer, file unsafe.Pointer)
	WillStartTracingWithFile(file unsafe.Pointer)
	InitWithMachine(machine *kernel.ID) ProviderList
}

// Init initializes the instance.
func (p ProviderList) Init() ProviderList {
	rv := objc.SendIfResponds[ProviderList](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p ProviderList) Autorelease() ProviderList {
	rv := objc.SendIfResponds[ProviderList](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewProviderList creates a new ProviderList instance.
func NewProviderList() ProviderList {
	class := getProviderListClass()
	rv := objc.SendIfResponds[ProviderList](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC6ktrace12ProviderListWithMachine(machine *kernel.ID) ProviderList {
	instance := getProviderListClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMachine:"), unsafe.Pointer(machine))
	return ProviderListFromID(rv)
}

func (p ProviderList) PostprocessingCompleteWithFile(file unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("postprocessingCompleteWithFile:"), file)
}
func (p ProviderList) ConfigurePostprocessingWithSession(session unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("configurePostprocessingWithSession:"), session)
}
func (p ProviderList) ConfigureWithSession(session unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("configureWithSession:"), session)
}
func (p ProviderList) ContainsWithName(name objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("containsWithName:"), name)
	return rv
}
func (p ProviderList) DidEndTracingWithFile(file unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("didEndTracingWithFile:"), file)
}
func (p ProviderList) DidStartTracingWithFile(file unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("didStartTracingWithFile:"), file)
}
func (p ProviderList) ShouldStartTracingWithConfigurationError(configuration *kernel.ID) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](p.ID, objc.Sel("shouldStartTracingWithConfiguration:error:"), unsafe.Pointer(configuration), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("shouldStartTracingWithConfiguration:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (p ProviderList) ShouldTargetWithProcessError(process unsafe.Pointer) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](p.ID, objc.Sel("shouldTargetWithProcess:error:"), process, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("shouldTargetWithProcess:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (p ProviderList) WillEndTracingWithFile(file unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("willEndTracingWithFile:"), file)
}
func (p ProviderList) WillFinishWithCatalogFile(catalog unsafe.Pointer, file unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("willFinishWithCatalog:file:"), catalog, file)
}
func (p ProviderList) WillStartTracingWithFile(file unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("willStartTracingWithFile:"), file)
}
func (p ProviderList) InitWithMachine(machine *kernel.ID) ProviderList {
	rv := objc.SendIfResponds[ProviderList](p.ID, objc.Sel("initWithMachine:"), unsafe.Pointer(machine))
	return rv
}
