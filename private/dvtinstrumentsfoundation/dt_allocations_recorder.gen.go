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

// The class instance for the [DTAllocationsRecorder] class.
var (
	_DTAllocationsRecorderClass     DTAllocationsRecorderClass
	_DTAllocationsRecorderClassOnce sync.Once
)

func getDTAllocationsRecorderClass() DTAllocationsRecorderClass {
	_DTAllocationsRecorderClassOnce.Do(func() {
		_DTAllocationsRecorderClass = DTAllocationsRecorderClass{class: objc.GetClass("DTAllocationsRecorder")}
	})
	return _DTAllocationsRecorderClass
}

// GetDTAllocationsRecorderClass returns the class object for DTAllocationsRecorder.
func GetDTAllocationsRecorderClass() DTAllocationsRecorderClass {
	return getDTAllocationsRecorderClass()
}

type DTAllocationsRecorderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTAllocationsRecorderClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTAllocationsRecorderClass) Alloc() DTAllocationsRecorder {
	rv := objc.SendIfResponds[DTAllocationsRecorder](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTAllocationsRecorder._endAndTossResources]
//   - [DTAllocationsRecorder._processIncomingData]
//   - [DTAllocationsRecorder._setupSharedMemoryInTask]
//   - [DTAllocationsRecorder._startWithError]
//   - [DTAllocationsRecorder.AddKeyFrame]
//   - [DTAllocationsRecorder.Cancel]
//   - [DTAllocationsRecorder.CreateFullEventFromDeltaWithEvent]
//   - [DTAllocationsRecorder.EventCount]
//   - [DTAllocationsRecorder.ProcessBufferMessage]
//   - [DTAllocationsRecorder.ReadStackLogsUponAttach]
//   - [DTAllocationsRecorder.SetReadStackLogsUponAttach]
//   - [DTAllocationsRecorder.SetBufferHandler]
//   - [DTAllocationsRecorder.SetEventHandler]
//   - [DTAllocationsRecorder.SharedMemorySize]
//   - [DTAllocationsRecorder.SetSharedMemorySize]
//   - [DTAllocationsRecorder.StartAttachingToTaskRecordedEventsMaskErrorHandler]
//   - [DTAllocationsRecorder.StartForProcessingBuffersWithError]
//   - [DTAllocationsRecorder.Stop]
type DTAllocationsRecorder struct {
	objectivec.Object
}

// DTAllocationsRecorderFromID constructs a [DTAllocationsRecorder] from an objc.ID.
func DTAllocationsRecorderFromID(id objc.ID) DTAllocationsRecorder {
	return DTAllocationsRecorder{objectivec.Object{ID: id}}
}

// Ensure DTAllocationsRecorder implements IDTAllocationsRecorder.
var _ IDTAllocationsRecorder = DTAllocationsRecorder{}

// An interface definition for the [DTAllocationsRecorder] class.
//
// # Methods
//
//   - [IDTAllocationsRecorder._endAndTossResources]
//   - [IDTAllocationsRecorder._processIncomingData]
//   - [IDTAllocationsRecorder._setupSharedMemoryInTask]
//   - [IDTAllocationsRecorder._startWithError]
//   - [IDTAllocationsRecorder.AddKeyFrame]
//   - [IDTAllocationsRecorder.Cancel]
//   - [IDTAllocationsRecorder.CreateFullEventFromDeltaWithEvent]
//   - [IDTAllocationsRecorder.EventCount]
//   - [IDTAllocationsRecorder.ProcessBufferMessage]
//   - [IDTAllocationsRecorder.ReadStackLogsUponAttach]
//   - [IDTAllocationsRecorder.SetReadStackLogsUponAttach]
//   - [IDTAllocationsRecorder.SetBufferHandler]
//   - [IDTAllocationsRecorder.SetEventHandler]
//   - [IDTAllocationsRecorder.SharedMemorySize]
//   - [IDTAllocationsRecorder.SetSharedMemorySize]
//   - [IDTAllocationsRecorder.StartAttachingToTaskRecordedEventsMaskErrorHandler]
//   - [IDTAllocationsRecorder.StartForProcessingBuffersWithError]
//   - [IDTAllocationsRecorder.Stop]
type IDTAllocationsRecorder interface {
	objectivec.IObject

	// Topic: Methods

	_endAndTossResources(resources bool)
	_processIncomingData()
	_setupSharedMemoryInTask(task uint32) uint64
	_startWithError() (bool, error)
	AddKeyFrame(frame unsafe.Pointer)
	Cancel()
	CreateFullEventFromDeltaWithEvent(delta unsafe.Pointer, event unsafe.Pointer)
	EventCount() int32
	ProcessBufferMessage(message objectivec.IObject)
	ReadStackLogsUponAttach() bool
	SetReadStackLogsUponAttach(value bool)
	SetBufferHandler(handler VoidHandler)
	SetEventHandler(handler VoidHandler)
	SharedMemorySize() uint32
	SetSharedMemorySize(value uint32)
	StartAttachingToTaskRecordedEventsMaskErrorHandler(task uint32, mask uint32, handler VoidHandler)
	StartForProcessingBuffersWithError() (bool, error)
	Stop()
}

// Init initializes the instance.
func (d DTAllocationsRecorder) Init() DTAllocationsRecorder {
	rv := objc.SendIfResponds[DTAllocationsRecorder](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTAllocationsRecorder) Autorelease() DTAllocationsRecorder {
	rv := objc.SendIfResponds[DTAllocationsRecorder](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTAllocationsRecorder creates a new DTAllocationsRecorder instance.
func NewDTAllocationsRecorder() DTAllocationsRecorder {
	class := getDTAllocationsRecorderClass()
	rv := objc.SendIfResponds[DTAllocationsRecorder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTAllocationsRecorder) _endAndTossResources(resources bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_endAndTossResources:"), resources)
}

// EndAndTossResources is an exported wrapper for the private method _endAndTossResources.
func (d DTAllocationsRecorder) EndAndTossResources(resources bool) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_endAndTossResources:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_endAndTossResources:"}
		return err
	}
	d._endAndTossResources(resources)
	return nil
}

// CanEndAndTossResources reports whether the receiver responds to the private selector _endAndTossResources:.
func (d DTAllocationsRecorder) CanEndAndTossResources() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_endAndTossResources:"))
}
func (d DTAllocationsRecorder) _processIncomingData() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_processIncomingData"))
}

// ProcessIncomingData is an exported wrapper for the private method _processIncomingData.
func (d DTAllocationsRecorder) ProcessIncomingData() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_processIncomingData")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processIncomingData"}
		return err
	}
	d._processIncomingData()
	return nil
}

// CanProcessIncomingData reports whether the receiver responds to the private selector _processIncomingData.
func (d DTAllocationsRecorder) CanProcessIncomingData() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_processIncomingData"))
}
func (d DTAllocationsRecorder) _setupSharedMemoryInTask(task uint32) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("_setupSharedMemoryInTask:"), task)
	return rv
}

// SetupSharedMemoryInTask is an exported wrapper for the private method _setupSharedMemoryInTask.
func (d DTAllocationsRecorder) SetupSharedMemoryInTask(task uint32) (uint64, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_setupSharedMemoryInTask:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setupSharedMemoryInTask:"}
		return 0, err
	}
	return d._setupSharedMemoryInTask(task), nil
}

// CanSetupSharedMemoryInTask reports whether the receiver responds to the private selector _setupSharedMemoryInTask:.
func (d DTAllocationsRecorder) CanSetupSharedMemoryInTask() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_setupSharedMemoryInTask:"))
}
func (d DTAllocationsRecorder) _startWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_startWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_startWithError: returned NO with nil NSError")
	}
	return rv, nil

}

// StartWithError is an exported wrapper for the private method _startWithError.
func (d DTAllocationsRecorder) StartWithError() (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_startWithError:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_startWithError:"}
		return false, err
	}
	return d._startWithError()
}

// CanStartWithError reports whether the receiver responds to the private selector _startWithError:.
func (d DTAllocationsRecorder) CanStartWithError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_startWithError:"))
}
func (d DTAllocationsRecorder) AddKeyFrame(frame unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addKeyFrame:"), frame)
}
func (d DTAllocationsRecorder) Cancel() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("cancel"))
}
func (d DTAllocationsRecorder) CreateFullEventFromDeltaWithEvent(delta unsafe.Pointer, event unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("createFullEventFromDelta:withEvent:"), delta, event)
}
func (d DTAllocationsRecorder) ProcessBufferMessage(message objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("processBufferMessage:"), message)
}
func (d DTAllocationsRecorder) SetBufferHandler(handler VoidHandler) {
	_block0, _ := NewVoidBlock(handler)
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBufferHandler:"), _block0)
}
func (d DTAllocationsRecorder) SetEventHandler(handler VoidHandler) {
	_block0, _ := NewVoidBlock(handler)
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEventHandler:"), _block0)
}
func (d DTAllocationsRecorder) StartAttachingToTaskRecordedEventsMaskErrorHandler(task uint32, mask uint32, handler VoidHandler) {
	_block2, _ := NewVoidBlock(handler)
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("startAttachingToTask:recordedEventsMask:errorHandler:"), task, mask, _block2)
}
func (d DTAllocationsRecorder) StartForProcessingBuffersWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("startForProcessingBuffersWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("startForProcessingBuffersWithError: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DTAllocationsRecorder) Stop() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("stop"))
}

func (_DTAllocationsRecorderClass DTAllocationsRecorderClass) _libraryPath() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTAllocationsRecorderClass.class), objc.Sel("_libraryPath"))
	return objectivec.Object{ID: rv}
}

// LibraryPath is an exported wrapper for the private method _libraryPath.
func (_DTAllocationsRecorderClass DTAllocationsRecorderClass) LibraryPath() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_DTAllocationsRecorderClass.class), objc.Sel("_libraryPath")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_libraryPath"}
		return nil, err
	}
	return _DTAllocationsRecorderClass._libraryPath(), nil
}

// CanLibraryPath reports whether the receiver responds to the private selector _libraryPath.
func (_DTAllocationsRecorderClass DTAllocationsRecorderClass) CanLibraryPath() bool {
	return objc.RespondsToSelector(objc.ID(_DTAllocationsRecorderClass.class), objc.Sel("_libraryPath"))
}
func (_DTAllocationsRecorderClass DTAllocationsRecorderClass) AllEventsMask() uint32 {
	rv := objc.SendIfResponds[uint32](objc.ID(_DTAllocationsRecorderClass.class), objc.Sel("allEventsMask"))
	return rv
}
func (_DTAllocationsRecorderClass DTAllocationsRecorderClass) ConfigureLocalLaunchEnvironmentRecordedEventsMask(environment objectivec.IObject, mask uint32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DTAllocationsRecorderClass.class), objc.Sel("configureLocalLaunchEnvironment:recordedEventsMask:"), environment, mask)
	return rv
}
func (_DTAllocationsRecorderClass DTAllocationsRecorderClass) CppClassNamesMask() uint32 {
	rv := objc.SendIfResponds[uint32](objc.ID(_DTAllocationsRecorderClass.class), objc.Sel("cppClassNamesMask"))
	return rv
}
func (_DTAllocationsRecorderClass DTAllocationsRecorderClass) CurrentVersion() int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_DTAllocationsRecorderClass.class), objc.Sel("currentVersion"))
	return rv
}
func (_DTAllocationsRecorderClass DTAllocationsRecorderClass) MallocReallocFreeEventsMask() uint32 {
	rv := objc.SendIfResponds[uint32](objc.ID(_DTAllocationsRecorderClass.class), objc.Sel("mallocReallocFreeEventsMask"))
	return rv
}
func (_DTAllocationsRecorderClass DTAllocationsRecorderClass) RetainReleaseAutoEventsMask() uint32 {
	rv := objc.SendIfResponds[uint32](objc.ID(_DTAllocationsRecorderClass.class), objc.Sel("retainReleaseAutoEventsMask"))
	return rv
}
func (_DTAllocationsRecorderClass DTAllocationsRecorderClass) ServiceIdentifier() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTAllocationsRecorderClass.class), objc.Sel("serviceIdentifier"))
	return objectivec.Object{ID: rv}
}
func (_DTAllocationsRecorderClass DTAllocationsRecorderClass) VmEventsMask() uint32 {
	rv := objc.SendIfResponds[uint32](objc.ID(_DTAllocationsRecorderClass.class), objc.Sel("vmEventsMask"))
	return rv
}
func (_DTAllocationsRecorderClass DTAllocationsRecorderClass) ZombieEventsMask() uint32 {
	rv := objc.SendIfResponds[uint32](objc.ID(_DTAllocationsRecorderClass.class), objc.Sel("zombieEventsMask"))
	return rv
}

func (d DTAllocationsRecorder) EventCount() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("eventCount"))
	return rv
}
func (d DTAllocationsRecorder) ReadStackLogsUponAttach() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("readStackLogsUponAttach"))
	return rv
}
func (d DTAllocationsRecorder) SetReadStackLogsUponAttach(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setReadStackLogsUponAttach:"), value)
}
func (d DTAllocationsRecorder) SharedMemorySize() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("sharedMemorySize"))
	return rv
}
func (d DTAllocationsRecorder) SetSharedMemorySize(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSharedMemorySize:"), value)
}

// SetBufferHandlerSync is a synchronous wrapper around [DTAllocationsRecorder.SetBufferHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTAllocationsRecorder) SetBufferHandlerSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	d.SetBufferHandler(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SetEventHandlerSync is a synchronous wrapper around [DTAllocationsRecorder.SetEventHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTAllocationsRecorder) SetEventHandlerSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	d.SetEventHandler(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// StartAttachingToTaskRecordedEventsMaskErrorHandlerSync is a synchronous wrapper around [DTAllocationsRecorder.StartAttachingToTaskRecordedEventsMaskErrorHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTAllocationsRecorder) StartAttachingToTaskRecordedEventsMaskErrorHandlerSync(ctx context.Context, task uint32, mask uint32) error {
	done := make(chan struct{}, 1)
	d.StartAttachingToTaskRecordedEventsMaskErrorHandler(task, mask, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
