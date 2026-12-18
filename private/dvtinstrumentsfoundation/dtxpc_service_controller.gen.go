// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTXPCServiceController] class.
var (
	_DTXPCServiceControllerClass     DTXPCServiceControllerClass
	_DTXPCServiceControllerClassOnce sync.Once
)

func getDTXPCServiceControllerClass() DTXPCServiceControllerClass {
	_DTXPCServiceControllerClassOnce.Do(func() {
		_DTXPCServiceControllerClass = DTXPCServiceControllerClass{class: objc.GetClass("DTXPCServiceController")}
	})
	return _DTXPCServiceControllerClass
}

// GetDTXPCServiceControllerClass returns the class object for DTXPCServiceController.
func GetDTXPCServiceControllerClass() DTXPCServiceControllerClass {
	return getDTXPCServiceControllerClass()
}

type DTXPCServiceControllerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTXPCServiceControllerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTXPCServiceControllerClass) Alloc() DTXPCServiceController {
	rv := objc.SendIfResponds[DTXPCServiceController](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTXPCServiceController._configureInstanceIdentifierServicePidEnvironmentArgumentsOptions]
//   - [DTXPCServiceController._matchRemove]
//   - [DTXPCServiceController._registryModifyIdentifierParentClientBlock]
//   - [DTXPCServiceController.RegisterClientForXPCServiceEnvironmentArgumentsOptionsHandler]
//   - [DTXPCServiceController.ReleaseAssertionsMadeByClient]
//   - [DTXPCServiceController.RequestDebugLaunchOfDaemonWithSpecifierProgramPathEnvironmentArgumentsOptionsHandler]
//   - [DTXPCServiceController.UnregisterClientWithIdentifierParent]
type DTXPCServiceController struct {
	objectivec.Object
}

// DTXPCServiceControllerFromID constructs a [DTXPCServiceController] from an objc.ID.
func DTXPCServiceControllerFromID(id objc.ID) DTXPCServiceController {
	return DTXPCServiceController{objectivec.Object{ID: id}}
}

// Ensure DTXPCServiceController implements IDTXPCServiceController.
var _ IDTXPCServiceController = DTXPCServiceController{}

// An interface definition for the [DTXPCServiceController] class.
//
// # Methods
//
//   - [IDTXPCServiceController._configureInstanceIdentifierServicePidEnvironmentArgumentsOptions]
//   - [IDTXPCServiceController._matchRemove]
//   - [IDTXPCServiceController._registryModifyIdentifierParentClientBlock]
//   - [IDTXPCServiceController.RegisterClientForXPCServiceEnvironmentArgumentsOptionsHandler]
//   - [IDTXPCServiceController.ReleaseAssertionsMadeByClient]
//   - [IDTXPCServiceController.RequestDebugLaunchOfDaemonWithSpecifierProgramPathEnvironmentArgumentsOptionsHandler]
//   - [IDTXPCServiceController.UnregisterClientWithIdentifierParent]
type IDTXPCServiceController interface {
	objectivec.IObject

	// Topic: Methods

	_configureInstanceIdentifierServicePidEnvironmentArgumentsOptions(instance objectivec.IObject, identifier objectivec.IObject, pid int32, environment objectivec.IObject, arguments objectivec.IObject, options objectivec.IObject) int32
	_matchRemove(remove VoidHandler)
	_registryModifyIdentifierParentClientBlock(modify bool, identifier objectivec.IObject, parent int32, client objectivec.IObject, block VoidHandler)
	RegisterClientForXPCServiceEnvironmentArgumentsOptionsHandler(client objectivec.IObject, xPCService objectivec.IObject, environment objectivec.IObject, arguments objectivec.IObject, options objectivec.IObject, handler VoidHandler)
	ReleaseAssertionsMadeByClient(client objectivec.IObject)
	RequestDebugLaunchOfDaemonWithSpecifierProgramPathEnvironmentArgumentsOptionsHandler(specifier objectivec.IObject, path objectivec.IObject, environment objectivec.IObject, arguments objectivec.IObject, options objectivec.IObject, handler VoidHandler)
	UnregisterClientWithIdentifierParent(client objectivec.IObject, identifier objectivec.IObject, parent int32)
}

// Init initializes the instance.
func (d DTXPCServiceController) Init() DTXPCServiceController {
	rv := objc.SendIfResponds[DTXPCServiceController](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTXPCServiceController) Autorelease() DTXPCServiceController {
	rv := objc.SendIfResponds[DTXPCServiceController](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTXPCServiceController creates a new DTXPCServiceController instance.
func NewDTXPCServiceController() DTXPCServiceController {
	class := getDTXPCServiceControllerClass()
	rv := objc.SendIfResponds[DTXPCServiceController](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTXPCServiceController) _configureInstanceIdentifierServicePidEnvironmentArgumentsOptions(instance objectivec.IObject, identifier objectivec.IObject, pid int32, environment objectivec.IObject, arguments objectivec.IObject, options objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("_configureInstance:identifier:servicePid:environment:arguments:options:"), instance, identifier, pid, environment, arguments, options)
	return rv
}

// ConfigureInstanceIdentifierServicePidEnvironmentArgumentsOptions is an exported wrapper for the private method _configureInstanceIdentifierServicePidEnvironmentArgumentsOptions.
func (d DTXPCServiceController) ConfigureInstanceIdentifierServicePidEnvironmentArgumentsOptions(instance objectivec.IObject, identifier objectivec.IObject, pid int32, environment objectivec.IObject, arguments objectivec.IObject, options objectivec.IObject) (int32, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_configureInstance:identifier:servicePid:environment:arguments:options:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_configureInstance:identifier:servicePid:environment:arguments:options:"}
		return 0, err
	}
	return d._configureInstanceIdentifierServicePidEnvironmentArgumentsOptions(instance, identifier, pid, environment, arguments, options), nil
}

// CanConfigureInstanceIdentifierServicePidEnvironmentArgumentsOptions reports whether the receiver responds to the private selector _configureInstance:identifier:servicePid:environment:arguments:options:.
func (d DTXPCServiceController) CanConfigureInstanceIdentifierServicePidEnvironmentArgumentsOptions() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_configureInstance:identifier:servicePid:environment:arguments:options:"))
}
func (d DTXPCServiceController) _matchRemove(remove VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(remove)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_matchRemove:"), _block0)
}

// MatchRemove is an exported wrapper for the private method _matchRemove.
func (d DTXPCServiceController) MatchRemove(remove VoidHandler) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_matchRemove:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_matchRemove:"}
		return err
	}
	d._matchRemove(remove)
	return nil
}

// CanMatchRemove reports whether the receiver responds to the private selector _matchRemove:.
func (d DTXPCServiceController) CanMatchRemove() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_matchRemove:"))
}
func (d DTXPCServiceController) _registryModifyIdentifierParentClientBlock(modify bool, identifier objectivec.IObject, parent int32, client objectivec.IObject, block VoidHandler) {
	_block4, _cleanup4 := NewVoidBlock(block)
	defer _cleanup4()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_registryModify:identifier:parent:client:block:"), modify, identifier, parent, client, _block4)
}

// RegistryModifyIdentifierParentClientBlock is an exported wrapper for the private method _registryModifyIdentifierParentClientBlock.
func (d DTXPCServiceController) RegistryModifyIdentifierParentClientBlock(modify bool, identifier objectivec.IObject, parent int32, client objectivec.IObject, block VoidHandler) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_registryModify:identifier:parent:client:block:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_registryModify:identifier:parent:client:block:"}
		return err
	}
	d._registryModifyIdentifierParentClientBlock(modify, identifier, parent, client, block)
	return nil
}

// CanRegistryModifyIdentifierParentClientBlock reports whether the receiver responds to the private selector _registryModify:identifier:parent:client:block:.
func (d DTXPCServiceController) CanRegistryModifyIdentifierParentClientBlock() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_registryModify:identifier:parent:client:block:"))
}
func (d DTXPCServiceController) RegisterClientForXPCServiceEnvironmentArgumentsOptionsHandler(client objectivec.IObject, xPCService objectivec.IObject, environment objectivec.IObject, arguments objectivec.IObject, options objectivec.IObject, handler VoidHandler) {
	_block5, _cleanup5 := NewVoidBlock(handler)
	defer _cleanup5()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("registerClient:forXPCService:environment:arguments:options:handler:"), client, xPCService, environment, arguments, options, _block5)
}
func (d DTXPCServiceController) ReleaseAssertionsMadeByClient(client objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("releaseAssertionsMadeByClient:"), client)
}
func (d DTXPCServiceController) RequestDebugLaunchOfDaemonWithSpecifierProgramPathEnvironmentArgumentsOptionsHandler(specifier objectivec.IObject, path objectivec.IObject, environment objectivec.IObject, arguments objectivec.IObject, options objectivec.IObject, handler VoidHandler) {
	_block5, _cleanup5 := NewVoidBlock(handler)
	defer _cleanup5()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("requestDebugLaunchOfDaemonWithSpecifier:programPath:environment:arguments:options:handler:"), specifier, path, environment, arguments, options, _block5)
}
func (d DTXPCServiceController) UnregisterClientWithIdentifierParent(client objectivec.IObject, identifier objectivec.IObject, parent int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("unregisterClient:withIdentifier:parent:"), client, identifier, parent)
}

func (_DTXPCServiceControllerClass DTXPCServiceControllerClass) SharedInstance() DTXPCServiceController {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTXPCServiceControllerClass.class), objc.Sel("sharedInstance"))
	return DTXPCServiceControllerFromID(rv)
}

// _matchRemoveSync is a synchronous wrapper around [DTXPCServiceController._matchRemove].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTXPCServiceController) _matchRemoveSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d._matchRemove(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// _registryModifyIdentifierParentClientBlockSync is a synchronous wrapper around [DTXPCServiceController._registryModifyIdentifierParentClientBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTXPCServiceController) _registryModifyIdentifierParentClientBlockSync(ctx context.Context, modify bool, identifier objectivec.IObject, parent int32, client objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	d._registryModifyIdentifierParentClientBlock(modify, identifier, parent, client, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// RegisterClientForXPCServiceEnvironmentArgumentsOptionsHandlerSync is a synchronous wrapper around [DTXPCServiceController.RegisterClientForXPCServiceEnvironmentArgumentsOptionsHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTXPCServiceController) RegisterClientForXPCServiceEnvironmentArgumentsOptionsHandlerSync(ctx context.Context, client objectivec.IObject, xPCService objectivec.IObject, environment objectivec.IObject, arguments objectivec.IObject, options objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	d.RegisterClientForXPCServiceEnvironmentArgumentsOptionsHandler(client, xPCService, environment, arguments, options, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// RequestDebugLaunchOfDaemonWithSpecifierProgramPathEnvironmentArgumentsOptionsHandlerSync is a synchronous wrapper around [DTXPCServiceController.RequestDebugLaunchOfDaemonWithSpecifierProgramPathEnvironmentArgumentsOptionsHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTXPCServiceController) RequestDebugLaunchOfDaemonWithSpecifierProgramPathEnvironmentArgumentsOptionsHandlerSync(ctx context.Context, specifier objectivec.IObject, path objectivec.IObject, environment objectivec.IObject, arguments objectivec.IObject, options objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	d.RequestDebugLaunchOfDaemonWithSpecifierProgramPathEnvironmentArgumentsOptionsHandler(specifier, path, environment, arguments, options, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
