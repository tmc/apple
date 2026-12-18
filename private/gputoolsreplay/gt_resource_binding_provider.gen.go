// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTResourceBindingProvider] class.
var (
	_GTResourceBindingProviderClass     GTResourceBindingProviderClass
	_GTResourceBindingProviderClassOnce sync.Once
)

func getGTResourceBindingProviderClass() GTResourceBindingProviderClass {
	_GTResourceBindingProviderClassOnce.Do(func() {
		_GTResourceBindingProviderClass = GTResourceBindingProviderClass{class: objc.GetClass("GTResourceBindingProvider")}
	})
	return _GTResourceBindingProviderClass
}

// GetGTResourceBindingProviderClass returns the class object for GTResourceBindingProvider.
func GetGTResourceBindingProviderClass() GTResourceBindingProviderClass {
	return getGTResourceBindingProviderClass()
}

type GTResourceBindingProviderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTResourceBindingProviderClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTResourceBindingProviderClass) Alloc() GTResourceBindingProvider {
	rv := objc.SendIfResponds[GTResourceBindingProvider](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTResourceBindingProvider._commandBufferRefForIndex]
//   - [GTResourceBindingProvider._commandQueueRefForCommandBuffer]
//   - [GTResourceBindingProvider._createBindingsArray]
//   - [GTResourceBindingProvider._createDirectBindingsArray]
//   - [GTResourceBindingProvider._isDeferredStoreAction]
//   - [GTResourceBindingProvider._loadIndirectCommandFunc]
//   - [GTResourceBindingProvider._processBindingsForEncoderRange]
//   - [GTResourceBindingProvider._processBindingsForFunctionIndexSubCommandIndexDirectBindingsOnly]
//   - [GTResourceBindingProvider._processCommandBufferResidencySetBindingsEndIndex]
//   - [GTResourceBindingProvider._processCommandQueueResidencySetBindingsEndIndex]
//   - [GTResourceBindingProvider._processIndirectCommandSubCommandIndexBindings]
//   - [GTResourceBindingProvider._processNonEncoderBindingsDirectBindingsOnly]
//   - [GTResourceBindingProvider._residencySetBindings]
//   - [GTResourceBindingProvider._updateParallelEncoderForRange]
//   - [GTResourceBindingProvider.BindingsForEncoderRange]
//   - [GTResourceBindingProvider.BindingsForFunctionIndexSubCommandIndex]
//   - [GTResourceBindingProvider.DataSource]
//   - [GTResourceBindingProvider.DirectBindingsForFunctionIndexSubCommandIndex]
//   - [GTResourceBindingProvider.InitWithDataSource]
type GTResourceBindingProvider struct {
	objectivec.Object
}

// GTResourceBindingProviderFromID constructs a [GTResourceBindingProvider] from an objc.ID.
func GTResourceBindingProviderFromID(id objc.ID) GTResourceBindingProvider {
	return GTResourceBindingProvider{objectivec.Object{ID: id}}
}

// Ensure GTResourceBindingProvider implements IGTResourceBindingProvider.
var _ IGTResourceBindingProvider = GTResourceBindingProvider{}

// An interface definition for the [GTResourceBindingProvider] class.
//
// # Methods
//
//   - [IGTResourceBindingProvider._commandBufferRefForIndex]
//   - [IGTResourceBindingProvider._commandQueueRefForCommandBuffer]
//   - [IGTResourceBindingProvider._createBindingsArray]
//   - [IGTResourceBindingProvider._createDirectBindingsArray]
//   - [IGTResourceBindingProvider._isDeferredStoreAction]
//   - [IGTResourceBindingProvider._loadIndirectCommandFunc]
//   - [IGTResourceBindingProvider._processBindingsForEncoderRange]
//   - [IGTResourceBindingProvider._processBindingsForFunctionIndexSubCommandIndexDirectBindingsOnly]
//   - [IGTResourceBindingProvider._processCommandBufferResidencySetBindingsEndIndex]
//   - [IGTResourceBindingProvider._processCommandQueueResidencySetBindingsEndIndex]
//   - [IGTResourceBindingProvider._processIndirectCommandSubCommandIndexBindings]
//   - [IGTResourceBindingProvider._processNonEncoderBindingsDirectBindingsOnly]
//   - [IGTResourceBindingProvider._residencySetBindings]
//   - [IGTResourceBindingProvider._updateParallelEncoderForRange]
//   - [IGTResourceBindingProvider.BindingsForEncoderRange]
//   - [IGTResourceBindingProvider.BindingsForFunctionIndexSubCommandIndex]
//   - [IGTResourceBindingProvider.DataSource]
//   - [IGTResourceBindingProvider.DirectBindingsForFunctionIndexSubCommandIndex]
//   - [IGTResourceBindingProvider.InitWithDataSource]
type IGTResourceBindingProvider interface {
	objectivec.IObject

	// Topic: Methods

	_commandBufferRefForIndex(index int32) uint64
	_commandQueueRefForCommandBuffer(buffer uint64) uint64
	_createBindingsArray() *AprArrayHeader
	_createDirectBindingsArray() *AprArrayHeader
	_isDeferredStoreAction(action *GTMTLRenderPassDescriptor) bool
	_loadIndirectCommandFunc(command *IndirectCommand, func_ *GTTraceFunc)
	_processBindingsForEncoderRange(range_ foundation.NSRange)
	_processBindingsForFunctionIndexSubCommandIndexDirectBindingsOnly(index uint64, index2 int64, only bool)
	_processCommandBufferResidencySetBindingsEndIndex(bindings uint64, index uint64)
	_processCommandQueueResidencySetBindingsEndIndex(bindings uint64, index uint64)
	_processIndirectCommandSubCommandIndexBindings(command *IndirectCommand, index int64, bindings AprHashTRef)
	_processNonEncoderBindingsDirectBindingsOnly(bindings uint64, only bool)
	_residencySetBindings(bindings int32)
	_updateParallelEncoderForRange(range_ foundation.NSRange)
	BindingsForEncoderRange(range_ foundation.NSRange) *AprArrayHeader
	BindingsForFunctionIndexSubCommandIndex(index uint64, index2 int64) *AprArrayHeader
	DataSource() objectivec.IObject
	DirectBindingsForFunctionIndexSubCommandIndex(index uint64, index2 int64) *AprArrayHeader
	InitWithDataSource(source *GTMTLReplayDataSource) GTResourceBindingProvider
}

// Init initializes the instance.
func (g GTResourceBindingProvider) Init() GTResourceBindingProvider {
	rv := objc.SendIfResponds[GTResourceBindingProvider](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTResourceBindingProvider) Autorelease() GTResourceBindingProvider {
	rv := objc.SendIfResponds[GTResourceBindingProvider](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTResourceBindingProvider creates a new GTResourceBindingProvider instance.
func NewGTResourceBindingProvider() GTResourceBindingProvider {
	class := getGTResourceBindingProviderClass()
	rv := objc.SendIfResponds[GTResourceBindingProvider](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTResourceBindingProviderWithDataSource(source *GTMTLReplayDataSource) GTResourceBindingProvider {
	instance := getGTResourceBindingProviderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDataSource:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTResourceBindingProvider{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDataSource:"), unsafe.Pointer(source))
	return GTResourceBindingProviderFromID(rv)
}

func (g GTResourceBindingProvider) _commandBufferRefForIndex(index int32) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("_commandBufferRefForIndex:"), index)
	return rv
}

// CommandBufferRefForIndex is an exported wrapper for the private method _commandBufferRefForIndex.
func (g GTResourceBindingProvider) CommandBufferRefForIndex(index int32) (uint64, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_commandBufferRefForIndex:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_commandBufferRefForIndex:"}
		return 0, err
	}
	return g._commandBufferRefForIndex(index), nil
}

// CanCommandBufferRefForIndex reports whether the receiver responds to the private selector _commandBufferRefForIndex:.
func (g GTResourceBindingProvider) CanCommandBufferRefForIndex() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_commandBufferRefForIndex:"))
}
func (g GTResourceBindingProvider) _commandQueueRefForCommandBuffer(buffer uint64) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("_commandQueueRefForCommandBuffer:"), buffer)
	return rv
}

// CommandQueueRefForCommandBuffer is an exported wrapper for the private method _commandQueueRefForCommandBuffer.
func (g GTResourceBindingProvider) CommandQueueRefForCommandBuffer(buffer uint64) (uint64, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_commandQueueRefForCommandBuffer:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_commandQueueRefForCommandBuffer:"}
		return 0, err
	}
	return g._commandQueueRefForCommandBuffer(buffer), nil
}

// CanCommandQueueRefForCommandBuffer reports whether the receiver responds to the private selector _commandQueueRefForCommandBuffer:.
func (g GTResourceBindingProvider) CanCommandQueueRefForCommandBuffer() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_commandQueueRefForCommandBuffer:"))
}
func (g GTResourceBindingProvider) _createBindingsArray() *AprArrayHeader {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("_createBindingsArray"))
	return (*AprArrayHeader)(rv)
}

// CreateBindingsArray is an exported wrapper for the private method _createBindingsArray.
func (g GTResourceBindingProvider) CreateBindingsArray() (*AprArrayHeader, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_createBindingsArray")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_createBindingsArray"}
		return nil, err
	}
	return g._createBindingsArray(), nil
}

// CanCreateBindingsArray reports whether the receiver responds to the private selector _createBindingsArray.
func (g GTResourceBindingProvider) CanCreateBindingsArray() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_createBindingsArray"))
}
func (g GTResourceBindingProvider) _createDirectBindingsArray() *AprArrayHeader {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("_createDirectBindingsArray"))
	return (*AprArrayHeader)(rv)
}

// CreateDirectBindingsArray is an exported wrapper for the private method _createDirectBindingsArray.
func (g GTResourceBindingProvider) CreateDirectBindingsArray() (*AprArrayHeader, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_createDirectBindingsArray")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_createDirectBindingsArray"}
		return nil, err
	}
	return g._createDirectBindingsArray(), nil
}

// CanCreateDirectBindingsArray reports whether the receiver responds to the private selector _createDirectBindingsArray.
func (g GTResourceBindingProvider) CanCreateDirectBindingsArray() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_createDirectBindingsArray"))
}
func (g GTResourceBindingProvider) _isDeferredStoreAction(action *GTMTLRenderPassDescriptor) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("_isDeferredStoreAction:"), unsafe.Pointer(action))
	return rv
}

// IsDeferredStoreAction is an exported wrapper for the private method _isDeferredStoreAction.
func (g GTResourceBindingProvider) IsDeferredStoreAction(action *GTMTLRenderPassDescriptor) (bool, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_isDeferredStoreAction:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_isDeferredStoreAction:"}
		return false, err
	}
	return g._isDeferredStoreAction(action), nil
}

// CanIsDeferredStoreAction reports whether the receiver responds to the private selector _isDeferredStoreAction:.
func (g GTResourceBindingProvider) CanIsDeferredStoreAction() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_isDeferredStoreAction:"))
}
func (g GTResourceBindingProvider) _loadIndirectCommandFunc(command *IndirectCommand, func_ *GTTraceFunc) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_loadIndirectCommand:func:"), unsafe.Pointer(command), unsafe.Pointer(func_))
}

// LoadIndirectCommandFunc is an exported wrapper for the private method _loadIndirectCommandFunc.
func (g GTResourceBindingProvider) LoadIndirectCommandFunc(command *IndirectCommand, func_ *GTTraceFunc) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_loadIndirectCommand:func:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_loadIndirectCommand:func:"}
		return err
	}
	g._loadIndirectCommandFunc(command, func_)
	return nil
}

// CanLoadIndirectCommandFunc reports whether the receiver responds to the private selector _loadIndirectCommand:func:.
func (g GTResourceBindingProvider) CanLoadIndirectCommandFunc() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_loadIndirectCommand:func:"))
}
func (g GTResourceBindingProvider) _processBindingsForEncoderRange(range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_processBindingsForEncoderRange:"), range_)
}

// ProcessBindingsForEncoderRange is an exported wrapper for the private method _processBindingsForEncoderRange.
func (g GTResourceBindingProvider) ProcessBindingsForEncoderRange(range_ foundation.NSRange) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_processBindingsForEncoderRange:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processBindingsForEncoderRange:"}
		return err
	}
	g._processBindingsForEncoderRange(range_)
	return nil
}

// CanProcessBindingsForEncoderRange reports whether the receiver responds to the private selector _processBindingsForEncoderRange:.
func (g GTResourceBindingProvider) CanProcessBindingsForEncoderRange() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_processBindingsForEncoderRange:"))
}
func (g GTResourceBindingProvider) _processBindingsForFunctionIndexSubCommandIndexDirectBindingsOnly(index uint64, index2 int64, only bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_processBindingsForFunctionIndex:subCommandIndex:directBindingsOnly:"), index, index2, only)
}

// ProcessBindingsForFunctionIndexSubCommandIndexDirectBindingsOnly is an exported wrapper for the private method _processBindingsForFunctionIndexSubCommandIndexDirectBindingsOnly.
func (g GTResourceBindingProvider) ProcessBindingsForFunctionIndexSubCommandIndexDirectBindingsOnly(index uint64, index2 int64, only bool) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_processBindingsForFunctionIndex:subCommandIndex:directBindingsOnly:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processBindingsForFunctionIndex:subCommandIndex:directBindingsOnly:"}
		return err
	}
	g._processBindingsForFunctionIndexSubCommandIndexDirectBindingsOnly(index, index2, only)
	return nil
}

// CanProcessBindingsForFunctionIndexSubCommandIndexDirectBindingsOnly reports whether the receiver responds to the private selector _processBindingsForFunctionIndex:subCommandIndex:directBindingsOnly:.
func (g GTResourceBindingProvider) CanProcessBindingsForFunctionIndexSubCommandIndexDirectBindingsOnly() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_processBindingsForFunctionIndex:subCommandIndex:directBindingsOnly:"))
}
func (g GTResourceBindingProvider) _processCommandBufferResidencySetBindingsEndIndex(bindings uint64, index uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_processCommandBufferResidencySetBindings:endIndex:"), bindings, index)
}

// ProcessCommandBufferResidencySetBindingsEndIndex is an exported wrapper for the private method _processCommandBufferResidencySetBindingsEndIndex.
func (g GTResourceBindingProvider) ProcessCommandBufferResidencySetBindingsEndIndex(bindings uint64, index uint64) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_processCommandBufferResidencySetBindings:endIndex:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processCommandBufferResidencySetBindings:endIndex:"}
		return err
	}
	g._processCommandBufferResidencySetBindingsEndIndex(bindings, index)
	return nil
}

// CanProcessCommandBufferResidencySetBindingsEndIndex reports whether the receiver responds to the private selector _processCommandBufferResidencySetBindings:endIndex:.
func (g GTResourceBindingProvider) CanProcessCommandBufferResidencySetBindingsEndIndex() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_processCommandBufferResidencySetBindings:endIndex:"))
}
func (g GTResourceBindingProvider) _processCommandQueueResidencySetBindingsEndIndex(bindings uint64, index uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_processCommandQueueResidencySetBindings:endIndex:"), bindings, index)
}

// ProcessCommandQueueResidencySetBindingsEndIndex is an exported wrapper for the private method _processCommandQueueResidencySetBindingsEndIndex.
func (g GTResourceBindingProvider) ProcessCommandQueueResidencySetBindingsEndIndex(bindings uint64, index uint64) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_processCommandQueueResidencySetBindings:endIndex:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processCommandQueueResidencySetBindings:endIndex:"}
		return err
	}
	g._processCommandQueueResidencySetBindingsEndIndex(bindings, index)
	return nil
}

// CanProcessCommandQueueResidencySetBindingsEndIndex reports whether the receiver responds to the private selector _processCommandQueueResidencySetBindings:endIndex:.
func (g GTResourceBindingProvider) CanProcessCommandQueueResidencySetBindingsEndIndex() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_processCommandQueueResidencySetBindings:endIndex:"))
}
func (g GTResourceBindingProvider) _processIndirectCommandSubCommandIndexBindings(command *IndirectCommand, index int64, bindings AprHashTRef) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_processIndirectCommand:subCommandIndex:bindings:"), unsafe.Pointer(command), index, bindings)
}

// ProcessIndirectCommandSubCommandIndexBindings is an exported wrapper for the private method _processIndirectCommandSubCommandIndexBindings.
func (g GTResourceBindingProvider) ProcessIndirectCommandSubCommandIndexBindings(command *IndirectCommand, index int64, bindings AprHashTRef) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_processIndirectCommand:subCommandIndex:bindings:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processIndirectCommand:subCommandIndex:bindings:"}
		return err
	}
	g._processIndirectCommandSubCommandIndexBindings(command, index, bindings)
	return nil
}

// CanProcessIndirectCommandSubCommandIndexBindings reports whether the receiver responds to the private selector _processIndirectCommand:subCommandIndex:bindings:.
func (g GTResourceBindingProvider) CanProcessIndirectCommandSubCommandIndexBindings() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_processIndirectCommand:subCommandIndex:bindings:"))
}
func (g GTResourceBindingProvider) _processNonEncoderBindingsDirectBindingsOnly(bindings uint64, only bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_processNonEncoderBindings:directBindingsOnly:"), bindings, only)
}

// ProcessNonEncoderBindingsDirectBindingsOnly is an exported wrapper for the private method _processNonEncoderBindingsDirectBindingsOnly.
func (g GTResourceBindingProvider) ProcessNonEncoderBindingsDirectBindingsOnly(bindings uint64, only bool) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_processNonEncoderBindings:directBindingsOnly:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processNonEncoderBindings:directBindingsOnly:"}
		return err
	}
	g._processNonEncoderBindingsDirectBindingsOnly(bindings, only)
	return nil
}

// CanProcessNonEncoderBindingsDirectBindingsOnly reports whether the receiver responds to the private selector _processNonEncoderBindings:directBindingsOnly:.
func (g GTResourceBindingProvider) CanProcessNonEncoderBindingsDirectBindingsOnly() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_processNonEncoderBindings:directBindingsOnly:"))
}
func (g GTResourceBindingProvider) _residencySetBindings(bindings int32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_residencySetBindings:"), bindings)
}

// ResidencySetBindings is an exported wrapper for the private method _residencySetBindings.
func (g GTResourceBindingProvider) ResidencySetBindings(bindings int32) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_residencySetBindings:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_residencySetBindings:"}
		return err
	}
	g._residencySetBindings(bindings)
	return nil
}

// CanResidencySetBindings reports whether the receiver responds to the private selector _residencySetBindings:.
func (g GTResourceBindingProvider) CanResidencySetBindings() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_residencySetBindings:"))
}
func (g GTResourceBindingProvider) _updateParallelEncoderForRange(range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_updateParallelEncoderForRange:"), range_)
}

// UpdateParallelEncoderForRange is an exported wrapper for the private method _updateParallelEncoderForRange.
func (g GTResourceBindingProvider) UpdateParallelEncoderForRange(range_ foundation.NSRange) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_updateParallelEncoderForRange:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_updateParallelEncoderForRange:"}
		return err
	}
	g._updateParallelEncoderForRange(range_)
	return nil
}

// CanUpdateParallelEncoderForRange reports whether the receiver responds to the private selector _updateParallelEncoderForRange:.
func (g GTResourceBindingProvider) CanUpdateParallelEncoderForRange() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_updateParallelEncoderForRange:"))
}
func (g GTResourceBindingProvider) BindingsForEncoderRange(range_ foundation.NSRange) *AprArrayHeader {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("bindingsForEncoderRange:"), range_)
	return (*AprArrayHeader)(rv)
}
func (g GTResourceBindingProvider) BindingsForFunctionIndexSubCommandIndex(index uint64, index2 int64) *AprArrayHeader {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("bindingsForFunctionIndex:subCommandIndex:"), index, index2)
	return (*AprArrayHeader)(rv)
}
func (g GTResourceBindingProvider) DirectBindingsForFunctionIndexSubCommandIndex(index uint64, index2 int64) *AprArrayHeader {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("directBindingsForFunctionIndex:subCommandIndex:"), index, index2)
	return (*AprArrayHeader)(rv)
}
func (g GTResourceBindingProvider) InitWithDataSource(source *GTMTLReplayDataSource) GTResourceBindingProvider {
	rv := objc.SendIfResponds[GTResourceBindingProvider](g.ID, objc.Sel("initWithDataSource:"), unsafe.Pointer(source))
	return rv
}

func (g GTResourceBindingProvider) DataSource() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("dataSource"))
	return objectivec.Object{ID: rv}
}
