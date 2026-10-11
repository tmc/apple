// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/kernel"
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
//   - [GTResourceBindingProvider.Dealloc]
//   - [GTResourceBindingProvider._updateParallelEncoderForRange]
//   - [GTResourceBindingProvider._commandBufferRefForIndex]
//   - [GTResourceBindingProvider._commandQueueRefForCommandBuffer]
//   - [GTResourceBindingProvider._createBindingsArray]
//   - [GTResourceBindingProvider._createDirectBindingsArray]
//   - [GTResourceBindingProvider._isDeferredStoreAction]
//   - [GTResourceBindingProvider._loadIndirectCommandFunc]
//   - [GTResourceBindingProvider._processBindingsForEncoderRange]
//   - [GTResourceBindingProvider._processBindingsForFunctionIndexSubCommandIndex]
//   - [GTResourceBindingProvider._processCommandBufferResidencySetBindingsEndIndex]
//   - [GTResourceBindingProvider._processCommandQueueResidencySetBindingsEndIndex]
//   - [GTResourceBindingProvider._processIndirectCommandSubCommandIndexBindings]
//   - [GTResourceBindingProvider._processNonEncoderBindings]
//   - [GTResourceBindingProvider._residencySetBindings]
//   - [GTResourceBindingProvider.BindingsForEncoderRange]
//   - [GTResourceBindingProvider.BindingsForFunctionIndexSubCommandIndex]
//   - [GTResourceBindingProvider.DirectBindingsForFunctionIndexSubCommandIndex]
//   - [GTResourceBindingProvider.InitWithDataSource]
//   - [GTResourceBindingProvider.DataSource]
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
//   - [IGTResourceBindingProvider.Dealloc]
//   - [IGTResourceBindingProvider._updateParallelEncoderForRange]
//   - [IGTResourceBindingProvider._commandBufferRefForIndex]
//   - [IGTResourceBindingProvider._commandQueueRefForCommandBuffer]
//   - [IGTResourceBindingProvider._createBindingsArray]
//   - [IGTResourceBindingProvider._createDirectBindingsArray]
//   - [IGTResourceBindingProvider._isDeferredStoreAction]
//   - [IGTResourceBindingProvider._loadIndirectCommandFunc]
//   - [IGTResourceBindingProvider._processBindingsForEncoderRange]
//   - [IGTResourceBindingProvider._processBindingsForFunctionIndexSubCommandIndex]
//   - [IGTResourceBindingProvider._processCommandBufferResidencySetBindingsEndIndex]
//   - [IGTResourceBindingProvider._processCommandQueueResidencySetBindingsEndIndex]
//   - [IGTResourceBindingProvider._processIndirectCommandSubCommandIndexBindings]
//   - [IGTResourceBindingProvider._processNonEncoderBindings]
//   - [IGTResourceBindingProvider._residencySetBindings]
//   - [IGTResourceBindingProvider.BindingsForEncoderRange]
//   - [IGTResourceBindingProvider.BindingsForFunctionIndexSubCommandIndex]
//   - [IGTResourceBindingProvider.DirectBindingsForFunctionIndexSubCommandIndex]
//   - [IGTResourceBindingProvider.InitWithDataSource]
//   - [IGTResourceBindingProvider.DataSource]
type IGTResourceBindingProvider interface {
	objectivec.IObject

	// Topic: Methods

	Dealloc()
	_updateParallelEncoderForRange(range_ unsafe.Pointer)
	_commandBufferRefForIndex(index int) uint64
	_commandQueueRefForCommandBuffer(buffer uint64) uint64
	_createBindingsArray() string
	_createDirectBindingsArray() string
	_isDeferredStoreAction(action *uintptr) bool
	_loadIndirectCommandFunc(command *kernel.ID, func_ *uintptr)
	_processBindingsForEncoderRange(range_ unsafe.Pointer)
	_processBindingsForFunctionIndexSubCommandIndex(index uint64, index2 int64)
	_processCommandBufferResidencySetBindingsEndIndex(bindings uint64, index uint64)
	_processCommandQueueResidencySetBindingsEndIndex(bindings uint64, index uint64)
	_processIndirectCommandSubCommandIndexBindings(command *kernel.ID, index int64, bindings unsafe.Pointer)
	_processNonEncoderBindings(bindings uint64)
	_residencySetBindings(bindings int)
	BindingsForEncoderRange(range_ unsafe.Pointer) string
	BindingsForFunctionIndexSubCommandIndex(index uint64, index2 int64) string
	DirectBindingsForFunctionIndexSubCommandIndex(index uint64, index2 int64) string
	InitWithDataSource(source *kernel.ID) GTResourceBindingProvider
	DataSource() string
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

func NewGTResourceBindingProviderWithDataSource(source *kernel.ID) GTResourceBindingProvider {
	instance := getGTResourceBindingProviderClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDataSource:"), unsafe.Pointer(source))
	return GTResourceBindingProviderFromID(rv)
}

func (g GTResourceBindingProvider) Dealloc() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("dealloc"))
}
func (g GTResourceBindingProvider) _updateParallelEncoderForRange(range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_updateParallelEncoderForRange:"), range_)
}

// UpdateParallelEncoderForRange is an exported wrapper for the private method _updateParallelEncoderForRange.
func (g GTResourceBindingProvider) UpdateParallelEncoderForRange(range_ unsafe.Pointer) error {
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
func (g GTResourceBindingProvider) _commandBufferRefForIndex(index int) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("_commandBufferRefForIndex:"), index)
	return rv
}

// CommandBufferRefForIndex is an exported wrapper for the private method _commandBufferRefForIndex.
func (g GTResourceBindingProvider) CommandBufferRefForIndex(index int) (uint64, error) {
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
func (g GTResourceBindingProvider) _createBindingsArray() string {
	rv := objc.SendIfResponds[*byte](g.ID, objc.Sel("_createBindingsArray"))
	return objc.GoString(rv)
}

// CreateBindingsArray is an exported wrapper for the private method _createBindingsArray.
func (g GTResourceBindingProvider) CreateBindingsArray() (string, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_createBindingsArray")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_createBindingsArray"}
		return "", err
	}
	return g._createBindingsArray(), nil
}

// CanCreateBindingsArray reports whether the receiver responds to the private selector _createBindingsArray.
func (g GTResourceBindingProvider) CanCreateBindingsArray() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_createBindingsArray"))
}
func (g GTResourceBindingProvider) _createDirectBindingsArray() string {
	rv := objc.SendIfResponds[*byte](g.ID, objc.Sel("_createDirectBindingsArray"))
	return objc.GoString(rv)
}

// CreateDirectBindingsArray is an exported wrapper for the private method _createDirectBindingsArray.
func (g GTResourceBindingProvider) CreateDirectBindingsArray() (string, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_createDirectBindingsArray")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_createDirectBindingsArray"}
		return "", err
	}
	return g._createDirectBindingsArray(), nil
}

// CanCreateDirectBindingsArray reports whether the receiver responds to the private selector _createDirectBindingsArray.
func (g GTResourceBindingProvider) CanCreateDirectBindingsArray() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_createDirectBindingsArray"))
}
func (g GTResourceBindingProvider) _isDeferredStoreAction(action *uintptr) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("_isDeferredStoreAction:"), action)
	return rv
}

// IsDeferredStoreAction is an exported wrapper for the private method _isDeferredStoreAction.
func (g GTResourceBindingProvider) IsDeferredStoreAction(action *uintptr) (bool, error) {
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
func (g GTResourceBindingProvider) _loadIndirectCommandFunc(command *kernel.ID, func_ *uintptr) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_loadIndirectCommand:func:"), unsafe.Pointer(command), func_)
}

// LoadIndirectCommandFunc is an exported wrapper for the private method _loadIndirectCommandFunc.
func (g GTResourceBindingProvider) LoadIndirectCommandFunc(command *kernel.ID, func_ *uintptr) error {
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
func (g GTResourceBindingProvider) _processBindingsForEncoderRange(range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_processBindingsForEncoderRange:"), range_)
}

// ProcessBindingsForEncoderRange is an exported wrapper for the private method _processBindingsForEncoderRange.
func (g GTResourceBindingProvider) ProcessBindingsForEncoderRange(range_ unsafe.Pointer) error {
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
func (g GTResourceBindingProvider) _processBindingsForFunctionIndexSubCommandIndex(index uint64, index2 int64) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_processBindingsForFunctionIndex:subCommandIndex:"), index, index2)
}

// ProcessBindingsForFunctionIndexSubCommandIndex is an exported wrapper for the private method _processBindingsForFunctionIndexSubCommandIndex.
func (g GTResourceBindingProvider) ProcessBindingsForFunctionIndexSubCommandIndex(index uint64, index2 int64) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_processBindingsForFunctionIndex:subCommandIndex:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processBindingsForFunctionIndex:subCommandIndex:"}
		return err
	}
	g._processBindingsForFunctionIndexSubCommandIndex(index, index2)
	return nil
}

// CanProcessBindingsForFunctionIndexSubCommandIndex reports whether the receiver responds to the private selector _processBindingsForFunctionIndex:subCommandIndex:.
func (g GTResourceBindingProvider) CanProcessBindingsForFunctionIndexSubCommandIndex() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_processBindingsForFunctionIndex:subCommandIndex:"))
}
func (g GTResourceBindingProvider) _processCommandBufferResidencySetBindingsEndIndex(bindings uint64, index uint64) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_processCommandBufferResidencySetBindings:endIndex:"), bindings, index)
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
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_processCommandQueueResidencySetBindings:endIndex:"), bindings, index)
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
func (g GTResourceBindingProvider) _processIndirectCommandSubCommandIndexBindings(command *kernel.ID, index int64, bindings unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_processIndirectCommand:subCommandIndex:bindings:"), unsafe.Pointer(command), index, bindings)
}

// ProcessIndirectCommandSubCommandIndexBindings is an exported wrapper for the private method _processIndirectCommandSubCommandIndexBindings.
func (g GTResourceBindingProvider) ProcessIndirectCommandSubCommandIndexBindings(command *kernel.ID, index int64, bindings unsafe.Pointer) error {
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
func (g GTResourceBindingProvider) _processNonEncoderBindings(bindings uint64) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_processNonEncoderBindings:"), bindings)
}

// ProcessNonEncoderBindings is an exported wrapper for the private method _processNonEncoderBindings.
func (g GTResourceBindingProvider) ProcessNonEncoderBindings(bindings uint64) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_processNonEncoderBindings:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processNonEncoderBindings:"}
		return err
	}
	g._processNonEncoderBindings(bindings)
	return nil
}

// CanProcessNonEncoderBindings reports whether the receiver responds to the private selector _processNonEncoderBindings:.
func (g GTResourceBindingProvider) CanProcessNonEncoderBindings() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_processNonEncoderBindings:"))
}
func (g GTResourceBindingProvider) _residencySetBindings(bindings int) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_residencySetBindings:"), bindings)
}

// ResidencySetBindings is an exported wrapper for the private method _residencySetBindings.
func (g GTResourceBindingProvider) ResidencySetBindings(bindings int) error {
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
func (g GTResourceBindingProvider) BindingsForEncoderRange(range_ unsafe.Pointer) string {
	rv := objc.SendIfResponds[*byte](g.ID, objc.Sel("bindingsForEncoderRange:"), range_)
	return objc.GoString(rv)
}
func (g GTResourceBindingProvider) BindingsForFunctionIndexSubCommandIndex(index uint64, index2 int64) string {
	rv := objc.SendIfResponds[*byte](g.ID, objc.Sel("bindingsForFunctionIndex:subCommandIndex:"), index, index2)
	return objc.GoString(rv)
}
func (g GTResourceBindingProvider) DirectBindingsForFunctionIndexSubCommandIndex(index uint64, index2 int64) string {
	rv := objc.SendIfResponds[*byte](g.ID, objc.Sel("directBindingsForFunctionIndex:subCommandIndex:"), index, index2)
	return objc.GoString(rv)
}
func (g GTResourceBindingProvider) InitWithDataSource(source *kernel.ID) GTResourceBindingProvider {
	rv := objc.SendIfResponds[GTResourceBindingProvider](g.ID, objc.Sel("initWithDataSource:"), unsafe.Pointer(source))
	return rv
}

func (g GTResourceBindingProvider) DataSource() string {
	rv := objc.SendIfResponds[*byte](g.ID, objc.Sel("dataSource"))
	return objc.GoString(rv)
}
