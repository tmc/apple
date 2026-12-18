// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTKPKperfAggregator] class.
var (
	_DTKPKperfAggregatorClass     DTKPKperfAggregatorClass
	_DTKPKperfAggregatorClassOnce sync.Once
)

func getDTKPKperfAggregatorClass() DTKPKperfAggregatorClass {
	_DTKPKperfAggregatorClassOnce.Do(func() {
		_DTKPKperfAggregatorClass = DTKPKperfAggregatorClass{class: objc.GetClass("DTKPKperfAggregator")}
	})
	return _DTKPKperfAggregatorClass
}

// GetDTKPKperfAggregatorClass returns the class object for DTKPKperfAggregator.
func GetDTKPKperfAggregatorClass() DTKPKperfAggregatorClass {
	return getDTKPKperfAggregatorClass()
}

type DTKPKperfAggregatorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTKPKperfAggregatorClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTKPKperfAggregatorClass) Alloc() DTKPKperfAggregator {
	rv := objc.SendIfResponds[DTKPKperfAggregator](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTKPKperfAggregator._flushDataFromKernelMoreError]
//   - [DTKPKperfAggregator._getKernelBufferLockedError]
//   - [DTKPKperfAggregator._getKperfKernelBufferLockedError]
//   - [DTKPKperfAggregator._kdebugReadWithMoreLockedError]
//   - [DTKPKperfAggregator._kernelCallbackError]
//   - [DTKPKperfAggregator._kernelCallbackImpl]
//   - [DTKPKperfAggregator._kernelCallbackInit]
//   - [DTKPKperfAggregator._kernelCallbackNotifyCallblock]
//   - [DTKPKperfAggregator._kernelCallbackStart]
//   - [DTKPKperfAggregator._kernelCallbackStop]
//   - [DTKPKperfAggregator._ktraceTeardown]
//   - [DTKPKperfAggregator._releaseKernelResources]
//   - [DTKPKperfAggregator._reportCallbackStats]
//   - [DTKPKperfAggregator._reportStats]
//   - [DTKPKperfAggregator._reportTimeStats]
//   - [DTKPKperfAggregator._resetStats]
//   - [DTKPKperfAggregator.Pause]
//   - [DTKPKperfAggregator.Resume]
//   - [DTKPKperfAggregator.SetCallback]
//   - [DTKPKperfAggregator.Start]
//   - [DTKPKperfAggregator.Stop]
//   - [DTKPKperfAggregator.SwapOutCurrentDatastream]
//   - [DTKPKperfAggregator.InitWithConfig]
//   - [DTKPKperfAggregator.DebugDescription]
//   - [DTKPKperfAggregator.Description]
//   - [DTKPKperfAggregator.Hash]
//   - [DTKPKperfAggregator.Superclass]
type DTKPKperfAggregator struct {
	objectivec.Object
}

// DTKPKperfAggregatorFromID constructs a [DTKPKperfAggregator] from an objc.ID.
func DTKPKperfAggregatorFromID(id objc.ID) DTKPKperfAggregator {
	return DTKPKperfAggregator{objectivec.Object{ID: id}}
}

// Ensure DTKPKperfAggregator implements IDTKPKperfAggregator.
var _ IDTKPKperfAggregator = DTKPKperfAggregator{}

// An interface definition for the [DTKPKperfAggregator] class.
//
// # Methods
//
//   - [IDTKPKperfAggregator._flushDataFromKernelMoreError]
//   - [IDTKPKperfAggregator._getKernelBufferLockedError]
//   - [IDTKPKperfAggregator._getKperfKernelBufferLockedError]
//   - [IDTKPKperfAggregator._kdebugReadWithMoreLockedError]
//   - [IDTKPKperfAggregator._kernelCallbackError]
//   - [IDTKPKperfAggregator._kernelCallbackImpl]
//   - [IDTKPKperfAggregator._kernelCallbackInit]
//   - [IDTKPKperfAggregator._kernelCallbackNotifyCallblock]
//   - [IDTKPKperfAggregator._kernelCallbackStart]
//   - [IDTKPKperfAggregator._kernelCallbackStop]
//   - [IDTKPKperfAggregator._ktraceTeardown]
//   - [IDTKPKperfAggregator._releaseKernelResources]
//   - [IDTKPKperfAggregator._reportCallbackStats]
//   - [IDTKPKperfAggregator._reportStats]
//   - [IDTKPKperfAggregator._reportTimeStats]
//   - [IDTKPKperfAggregator._resetStats]
//   - [IDTKPKperfAggregator.Pause]
//   - [IDTKPKperfAggregator.Resume]
//   - [IDTKPKperfAggregator.SetCallback]
//   - [IDTKPKperfAggregator.Start]
//   - [IDTKPKperfAggregator.Stop]
//   - [IDTKPKperfAggregator.SwapOutCurrentDatastream]
//   - [IDTKPKperfAggregator.InitWithConfig]
//   - [IDTKPKperfAggregator.DebugDescription]
//   - [IDTKPKperfAggregator.Description]
//   - [IDTKPKperfAggregator.Hash]
//   - [IDTKPKperfAggregator.Superclass]
type IDTKPKperfAggregator interface {
	objectivec.IObject

	// Topic: Methods

	_flushDataFromKernelMoreError(kernel uint32, more *bool) (int32, error)
	_getKernelBufferLockedError(locked *bool) (objectivec.IObject, error)
	_getKperfKernelBufferLockedError(locked *bool) (objectivec.IObject, error)
	_kdebugReadWithMoreLockedError(locked *bool) (objectivec.IObject, error)
	_kernelCallbackError()
	_kernelCallbackImpl() uint32
	_kernelCallbackInit() objectivec.IObject
	_kernelCallbackNotifyCallblock(callblock uint32)
	_kernelCallbackStart() objectivec.IObject
	_kernelCallbackStop()
	_ktraceTeardown(teardown *objc.ID) bool
	_releaseKernelResources()
	_reportCallbackStats()
	_reportStats()
	_reportTimeStats()
	_resetStats()
	Pause() objectivec.IObject
	Resume() objectivec.IObject
	SetCallback(callback VoidHandler)
	Start() objectivec.IObject
	Stop() objectivec.IObject
	SwapOutCurrentDatastream(datastream *objc.ID) objectivec.IObject
	InitWithConfig(config objectivec.IObject) DTKPKperfAggregator
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTKPKperfAggregator) Init() DTKPKperfAggregator {
	rv := objc.SendIfResponds[DTKPKperfAggregator](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTKPKperfAggregator) Autorelease() DTKPKperfAggregator {
	rv := objc.SendIfResponds[DTKPKperfAggregator](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTKPKperfAggregator creates a new DTKPKperfAggregator instance.
func NewDTKPKperfAggregator() DTKPKperfAggregator {
	class := getDTKPKperfAggregatorClass()
	rv := objc.SendIfResponds[DTKPKperfAggregator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTKPKperfAggregatorWithConfig(config objectivec.IObject) DTKPKperfAggregator {
	instance := getDTKPKperfAggregatorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfig:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTKPKperfAggregator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfig:"), config)
	return DTKPKperfAggregatorFromID(rv)
}

func (d DTKPKperfAggregator) _flushDataFromKernelMoreError(kernel uint32, more *bool) (int32, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("_flushDataFromKernel:more:error:"), kernel, more, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}

// FlushDataFromKernelMoreError is an exported wrapper for the private method _flushDataFromKernelMoreError.
func (d DTKPKperfAggregator) FlushDataFromKernelMoreError(kernel uint32, more *bool) (int32, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_flushDataFromKernel:more:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_flushDataFromKernel:more:error:"}
		return 0, err
	}
	return d._flushDataFromKernelMoreError(kernel, more)
}

// CanFlushDataFromKernelMoreError reports whether the receiver responds to the private selector _flushDataFromKernel:more:error:.
func (d DTKPKperfAggregator) CanFlushDataFromKernelMoreError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_flushDataFromKernel:more:error:"))
}
func (d DTKPKperfAggregator) _getKernelBufferLockedError(locked *bool) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_getKernelBufferLocked:error:"), locked, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// GetKernelBufferLockedError is an exported wrapper for the private method _getKernelBufferLockedError.
func (d DTKPKperfAggregator) GetKernelBufferLockedError(locked *bool) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_getKernelBufferLocked:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_getKernelBufferLocked:error:"}
		return nil, err
	}
	return d._getKernelBufferLockedError(locked)
}

// CanGetKernelBufferLockedError reports whether the receiver responds to the private selector _getKernelBufferLocked:error:.
func (d DTKPKperfAggregator) CanGetKernelBufferLockedError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_getKernelBufferLocked:error:"))
}
func (d DTKPKperfAggregator) _getKperfKernelBufferLockedError(locked *bool) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_getKperfKernelBufferLocked:error:"), locked, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// GetKperfKernelBufferLockedError is an exported wrapper for the private method _getKperfKernelBufferLockedError.
func (d DTKPKperfAggregator) GetKperfKernelBufferLockedError(locked *bool) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_getKperfKernelBufferLocked:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_getKperfKernelBufferLocked:error:"}
		return nil, err
	}
	return d._getKperfKernelBufferLockedError(locked)
}

// CanGetKperfKernelBufferLockedError reports whether the receiver responds to the private selector _getKperfKernelBufferLocked:error:.
func (d DTKPKperfAggregator) CanGetKperfKernelBufferLockedError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_getKperfKernelBufferLocked:error:"))
}
func (d DTKPKperfAggregator) _kdebugReadWithMoreLockedError(locked *bool) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_kdebugReadWithMoreLocked:error:"), locked, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// KdebugReadWithMoreLockedError is an exported wrapper for the private method _kdebugReadWithMoreLockedError.
func (d DTKPKperfAggregator) KdebugReadWithMoreLockedError(locked *bool) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_kdebugReadWithMoreLocked:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_kdebugReadWithMoreLocked:error:"}
		return nil, err
	}
	return d._kdebugReadWithMoreLockedError(locked)
}

// CanKdebugReadWithMoreLockedError reports whether the receiver responds to the private selector _kdebugReadWithMoreLocked:error:.
func (d DTKPKperfAggregator) CanKdebugReadWithMoreLockedError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_kdebugReadWithMoreLocked:error:"))
}
func (d DTKPKperfAggregator) _kernelCallbackError() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_kernelCallbackError"))
}

// KernelCallbackError is an exported wrapper for the private method _kernelCallbackError.
func (d DTKPKperfAggregator) KernelCallbackError() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_kernelCallbackError")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_kernelCallbackError"}
		return err
	}
	d._kernelCallbackError()
	return nil
}

// CanKernelCallbackError reports whether the receiver responds to the private selector _kernelCallbackError.
func (d DTKPKperfAggregator) CanKernelCallbackError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_kernelCallbackError"))
}
func (d DTKPKperfAggregator) _kernelCallbackImpl() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("_kernelCallbackImpl"))
	return rv
}

// KernelCallbackImpl is an exported wrapper for the private method _kernelCallbackImpl.
func (d DTKPKperfAggregator) KernelCallbackImpl() (uint32, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_kernelCallbackImpl")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_kernelCallbackImpl"}
		return 0, err
	}
	return d._kernelCallbackImpl(), nil
}

// CanKernelCallbackImpl reports whether the receiver responds to the private selector _kernelCallbackImpl.
func (d DTKPKperfAggregator) CanKernelCallbackImpl() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_kernelCallbackImpl"))
}
func (d DTKPKperfAggregator) _kernelCallbackInit() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_kernelCallbackInit"))
	return objectivec.Object{ID: rv}
}

// KernelCallbackInit is an exported wrapper for the private method _kernelCallbackInit.
func (d DTKPKperfAggregator) KernelCallbackInit() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_kernelCallbackInit")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_kernelCallbackInit"}
		return nil, err
	}
	return d._kernelCallbackInit(), nil
}

// CanKernelCallbackInit reports whether the receiver responds to the private selector _kernelCallbackInit.
func (d DTKPKperfAggregator) CanKernelCallbackInit() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_kernelCallbackInit"))
}
func (d DTKPKperfAggregator) _kernelCallbackNotifyCallblock(callblock uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_kernelCallbackNotifyCallblock:"), callblock)
}

// KernelCallbackNotifyCallblock is an exported wrapper for the private method _kernelCallbackNotifyCallblock.
func (d DTKPKperfAggregator) KernelCallbackNotifyCallblock(callblock uint32) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_kernelCallbackNotifyCallblock:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_kernelCallbackNotifyCallblock:"}
		return err
	}
	d._kernelCallbackNotifyCallblock(callblock)
	return nil
}

// CanKernelCallbackNotifyCallblock reports whether the receiver responds to the private selector _kernelCallbackNotifyCallblock:.
func (d DTKPKperfAggregator) CanKernelCallbackNotifyCallblock() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_kernelCallbackNotifyCallblock:"))
}
func (d DTKPKperfAggregator) _kernelCallbackStart() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_kernelCallbackStart"))
	return objectivec.Object{ID: rv}
}

// KernelCallbackStart is an exported wrapper for the private method _kernelCallbackStart.
func (d DTKPKperfAggregator) KernelCallbackStart() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_kernelCallbackStart")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_kernelCallbackStart"}
		return nil, err
	}
	return d._kernelCallbackStart(), nil
}

// CanKernelCallbackStart reports whether the receiver responds to the private selector _kernelCallbackStart.
func (d DTKPKperfAggregator) CanKernelCallbackStart() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_kernelCallbackStart"))
}
func (d DTKPKperfAggregator) _kernelCallbackStop() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_kernelCallbackStop"))
}

// KernelCallbackStop is an exported wrapper for the private method _kernelCallbackStop.
func (d DTKPKperfAggregator) KernelCallbackStop() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_kernelCallbackStop")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_kernelCallbackStop"}
		return err
	}
	d._kernelCallbackStop()
	return nil
}

// CanKernelCallbackStop reports whether the receiver responds to the private selector _kernelCallbackStop.
func (d DTKPKperfAggregator) CanKernelCallbackStop() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_kernelCallbackStop"))
}
func (d DTKPKperfAggregator) _ktraceTeardown(teardown *objc.ID) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_ktraceTeardown:"), unsafe.Pointer(teardown))
	return rv
}

// KtraceTeardown is an exported wrapper for the private method _ktraceTeardown.
func (d DTKPKperfAggregator) KtraceTeardown(teardown *objc.ID) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_ktraceTeardown:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_ktraceTeardown:"}
		return false, err
	}
	return d._ktraceTeardown(teardown), nil
}

// CanKtraceTeardown reports whether the receiver responds to the private selector _ktraceTeardown:.
func (d DTKPKperfAggregator) CanKtraceTeardown() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_ktraceTeardown:"))
}
func (d DTKPKperfAggregator) _releaseKernelResources() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_releaseKernelResources"))
}

// ReleaseKernelResources is an exported wrapper for the private method _releaseKernelResources.
func (d DTKPKperfAggregator) ReleaseKernelResources() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_releaseKernelResources")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_releaseKernelResources"}
		return err
	}
	d._releaseKernelResources()
	return nil
}

// CanReleaseKernelResources reports whether the receiver responds to the private selector _releaseKernelResources.
func (d DTKPKperfAggregator) CanReleaseKernelResources() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_releaseKernelResources"))
}
func (d DTKPKperfAggregator) _reportCallbackStats() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_reportCallbackStats"))
}

// ReportCallbackStats is an exported wrapper for the private method _reportCallbackStats.
func (d DTKPKperfAggregator) ReportCallbackStats() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_reportCallbackStats")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_reportCallbackStats"}
		return err
	}
	d._reportCallbackStats()
	return nil
}

// CanReportCallbackStats reports whether the receiver responds to the private selector _reportCallbackStats.
func (d DTKPKperfAggregator) CanReportCallbackStats() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_reportCallbackStats"))
}
func (d DTKPKperfAggregator) _reportStats() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_reportStats"))
}

// ReportStats is an exported wrapper for the private method _reportStats.
func (d DTKPKperfAggregator) ReportStats() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_reportStats")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_reportStats"}
		return err
	}
	d._reportStats()
	return nil
}

// CanReportStats reports whether the receiver responds to the private selector _reportStats.
func (d DTKPKperfAggregator) CanReportStats() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_reportStats"))
}
func (d DTKPKperfAggregator) _reportTimeStats() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_reportTimeStats"))
}

// ReportTimeStats is an exported wrapper for the private method _reportTimeStats.
func (d DTKPKperfAggregator) ReportTimeStats() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_reportTimeStats")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_reportTimeStats"}
		return err
	}
	d._reportTimeStats()
	return nil
}

// CanReportTimeStats reports whether the receiver responds to the private selector _reportTimeStats.
func (d DTKPKperfAggregator) CanReportTimeStats() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_reportTimeStats"))
}
func (d DTKPKperfAggregator) _resetStats() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_resetStats"))
}

// ResetStats is an exported wrapper for the private method _resetStats.
func (d DTKPKperfAggregator) ResetStats() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_resetStats")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_resetStats"}
		return err
	}
	d._resetStats()
	return nil
}

// CanResetStats reports whether the receiver responds to the private selector _resetStats.
func (d DTKPKperfAggregator) CanResetStats() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_resetStats"))
}
func (d DTKPKperfAggregator) Pause() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("pause"))
	return objectivec.Object{ID: rv}
}
func (d DTKPKperfAggregator) Resume() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("resume"))
	return objectivec.Object{ID: rv}
}

var _dtkpkperfaggregator_setcallback_p0_key byte

func (d DTKPKperfAggregator) SetCallback(callback VoidHandler) {
	_block0, _ := NewVoidBlock(callback)
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCallback:"), _block0)
}
func (d DTKPKperfAggregator) Start() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("start"))
	return objectivec.Object{ID: rv}
}
func (d DTKPKperfAggregator) Stop() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("stop"))
	return objectivec.Object{ID: rv}
}
func (d DTKPKperfAggregator) SwapOutCurrentDatastream(datastream *objc.ID) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("swapOutCurrentDatastream:"), unsafe.Pointer(datastream))
	return objectivec.Object{ID: rv}
}
func (d DTKPKperfAggregator) InitWithConfig(config objectivec.IObject) DTKPKperfAggregator {
	rv := objc.SendIfResponds[DTKPKperfAggregator](d.ID, objc.Sel("initWithConfig:"), config)
	return rv
}

func (d DTKPKperfAggregator) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTKPKperfAggregator) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTKPKperfAggregator) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTKPKperfAggregator) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}

// SetCallbackSync is a synchronous wrapper around [DTKPKperfAggregator.SetCallback].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTKPKperfAggregator) SetCallbackSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	d.SetCallback(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
