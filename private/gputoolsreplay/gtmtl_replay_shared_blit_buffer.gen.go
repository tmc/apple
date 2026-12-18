// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLReplaySharedBlitBuffer] class.
var (
	_GTMTLReplaySharedBlitBufferClass     GTMTLReplaySharedBlitBufferClass
	_GTMTLReplaySharedBlitBufferClassOnce sync.Once
)

func getGTMTLReplaySharedBlitBufferClass() GTMTLReplaySharedBlitBufferClass {
	_GTMTLReplaySharedBlitBufferClassOnce.Do(func() {
		_GTMTLReplaySharedBlitBufferClass = GTMTLReplaySharedBlitBufferClass{class: objc.GetClass("GTMTLReplaySharedBlitBuffer")}
	})
	return _GTMTLReplaySharedBlitBufferClass
}

// GetGTMTLReplaySharedBlitBufferClass returns the class object for GTMTLReplaySharedBlitBuffer.
func GetGTMTLReplaySharedBlitBufferClass() GTMTLReplaySharedBlitBufferClass {
	return getGTMTLReplaySharedBlitBufferClass()
}

type GTMTLReplaySharedBlitBufferClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLReplaySharedBlitBufferClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLReplaySharedBlitBufferClass) Alloc() GTMTLReplaySharedBlitBuffer {
	rv := objc.SendIfResponds[GTMTLReplaySharedBlitBuffer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLReplaySharedBlitBuffer._commitCommandBufferWithLogSyncController]
//   - [GTMTLReplaySharedBlitBuffer.AccelerationStructureCommandEncoder]
//   - [GTMTLReplaySharedBlitBuffer.BlitCommandEncoder]
//   - [GTMTLReplaySharedBlitBuffer.BufferWithLengthAlignment]
//   - [GTMTLReplaySharedBlitBuffer.ClearCommandBuffer]
//   - [GTMTLReplaySharedBlitBuffer.CommandBuffer]
//   - [GTMTLReplaySharedBlitBuffer.CommitCommandBuffer]
//   - [GTMTLReplaySharedBlitBuffer.CommitCommandBufferAndWait]
//   - [GTMTLReplaySharedBlitBuffer.CommitCommandBufferAndWaitWithLog]
//   - [GTMTLReplaySharedBlitBuffer.CommitCommandBufferWithExternalSync]
//   - [GTMTLReplaySharedBlitBuffer.CommitCommandBufferWithLog]
//   - [GTMTLReplaySharedBlitBuffer.ReleaseBuffer]
//   - [GTMTLReplaySharedBlitBuffer.RenderCommandEncoderWithDescriptor]
//   - [GTMTLReplaySharedBlitBuffer.ResourcePool]
//   - [GTMTLReplaySharedBlitBuffer.InitWithCommandQueueResourcePoolController]
type GTMTLReplaySharedBlitBuffer struct {
	objectivec.Object
}

// GTMTLReplaySharedBlitBufferFromID constructs a [GTMTLReplaySharedBlitBuffer] from an objc.ID.
func GTMTLReplaySharedBlitBufferFromID(id objc.ID) GTMTLReplaySharedBlitBuffer {
	return GTMTLReplaySharedBlitBuffer{objectivec.Object{ID: id}}
}

// Ensure GTMTLReplaySharedBlitBuffer implements IGTMTLReplaySharedBlitBuffer.
var _ IGTMTLReplaySharedBlitBuffer = GTMTLReplaySharedBlitBuffer{}

// An interface definition for the [GTMTLReplaySharedBlitBuffer] class.
//
// # Methods
//
//   - [IGTMTLReplaySharedBlitBuffer._commitCommandBufferWithLogSyncController]
//   - [IGTMTLReplaySharedBlitBuffer.AccelerationStructureCommandEncoder]
//   - [IGTMTLReplaySharedBlitBuffer.BlitCommandEncoder]
//   - [IGTMTLReplaySharedBlitBuffer.BufferWithLengthAlignment]
//   - [IGTMTLReplaySharedBlitBuffer.ClearCommandBuffer]
//   - [IGTMTLReplaySharedBlitBuffer.CommandBuffer]
//   - [IGTMTLReplaySharedBlitBuffer.CommitCommandBuffer]
//   - [IGTMTLReplaySharedBlitBuffer.CommitCommandBufferAndWait]
//   - [IGTMTLReplaySharedBlitBuffer.CommitCommandBufferAndWaitWithLog]
//   - [IGTMTLReplaySharedBlitBuffer.CommitCommandBufferWithExternalSync]
//   - [IGTMTLReplaySharedBlitBuffer.CommitCommandBufferWithLog]
//   - [IGTMTLReplaySharedBlitBuffer.ReleaseBuffer]
//   - [IGTMTLReplaySharedBlitBuffer.RenderCommandEncoderWithDescriptor]
//   - [IGTMTLReplaySharedBlitBuffer.ResourcePool]
//   - [IGTMTLReplaySharedBlitBuffer.InitWithCommandQueueResourcePoolController]
type IGTMTLReplaySharedBlitBuffer interface {
	objectivec.IObject

	// Topic: Methods

	_commitCommandBufferWithLogSyncController(log objectivec.IObject, sync GTMTLCoreSyncRef, controller *GTMTLReplayController) bool
	AccelerationStructureCommandEncoder() objectivec.IObject
	BlitCommandEncoder() objectivec.IObject
	BufferWithLengthAlignment(length uint64, alignment uint64) objectivec.IObject
	ClearCommandBuffer()
	CommandBuffer() objectivec.IObject
	CommitCommandBuffer() bool
	CommitCommandBufferAndWait() objectivec.IObject
	CommitCommandBufferAndWaitWithLog(log objectivec.IObject) objectivec.IObject
	CommitCommandBufferWithExternalSync(sync GTMTLCoreSyncRef) bool
	CommitCommandBufferWithLog(log objectivec.IObject) bool
	ReleaseBuffer()
	RenderCommandEncoderWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	ResourcePool() objectivec.IObject
	InitWithCommandQueueResourcePoolController(queue objectivec.IObject, pool objectivec.IObject, controller *GTMTLReplayController) GTMTLReplaySharedBlitBuffer
}

// Init initializes the instance.
func (g GTMTLReplaySharedBlitBuffer) Init() GTMTLReplaySharedBlitBuffer {
	rv := objc.SendIfResponds[GTMTLReplaySharedBlitBuffer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLReplaySharedBlitBuffer) Autorelease() GTMTLReplaySharedBlitBuffer {
	rv := objc.SendIfResponds[GTMTLReplaySharedBlitBuffer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLReplaySharedBlitBuffer creates a new GTMTLReplaySharedBlitBuffer instance.
func NewGTMTLReplaySharedBlitBuffer() GTMTLReplaySharedBlitBuffer {
	class := getGTMTLReplaySharedBlitBufferClass()
	rv := objc.SendIfResponds[GTMTLReplaySharedBlitBuffer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMTLReplaySharedBlitBufferWithCommandQueueResourcePoolController(queue objectivec.IObject, pool objectivec.IObject, controller *GTMTLReplayController) GTMTLReplaySharedBlitBuffer {
	instance := getGTMTLReplaySharedBlitBufferClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCommandQueue:resourcePool:controller:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLReplaySharedBlitBuffer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommandQueue:resourcePool:controller:"), queue, pool, unsafe.Pointer(controller))
	return GTMTLReplaySharedBlitBufferFromID(rv)
}

func (g GTMTLReplaySharedBlitBuffer) _commitCommandBufferWithLogSyncController(log objectivec.IObject, sync GTMTLCoreSyncRef, controller *GTMTLReplayController) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("_commitCommandBufferWithLog:sync:controller:"), log, sync, unsafe.Pointer(controller))
	return rv
}

// CommitCommandBufferWithLogSyncController is an exported wrapper for the private method _commitCommandBufferWithLogSyncController.
func (g GTMTLReplaySharedBlitBuffer) CommitCommandBufferWithLogSyncController(log objectivec.IObject, sync GTMTLCoreSyncRef, controller *GTMTLReplayController) (bool, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_commitCommandBufferWithLog:sync:controller:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_commitCommandBufferWithLog:sync:controller:"}
		return false, err
	}
	return g._commitCommandBufferWithLogSyncController(log, sync, controller), nil
}

// CanCommitCommandBufferWithLogSyncController reports whether the receiver responds to the private selector _commitCommandBufferWithLog:sync:controller:.
func (g GTMTLReplaySharedBlitBuffer) CanCommitCommandBufferWithLogSyncController() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_commitCommandBufferWithLog:sync:controller:"))
}
func (g GTMTLReplaySharedBlitBuffer) AccelerationStructureCommandEncoder() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("accelerationStructureCommandEncoder"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplaySharedBlitBuffer) BlitCommandEncoder() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("blitCommandEncoder"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplaySharedBlitBuffer) BufferWithLengthAlignment(length uint64, alignment uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("bufferWithLength:alignment:"), length, alignment)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplaySharedBlitBuffer) ClearCommandBuffer() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("clearCommandBuffer"))
}
func (g GTMTLReplaySharedBlitBuffer) CommandBuffer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("commandBuffer"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplaySharedBlitBuffer) CommitCommandBuffer() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("commitCommandBuffer"))
	return rv
}
func (g GTMTLReplaySharedBlitBuffer) CommitCommandBufferAndWait() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("commitCommandBufferAndWait"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplaySharedBlitBuffer) CommitCommandBufferAndWaitWithLog(log objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("commitCommandBufferAndWaitWithLog:"), log)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplaySharedBlitBuffer) CommitCommandBufferWithExternalSync(sync GTMTLCoreSyncRef) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("commitCommandBufferWithExternalSync:"), sync)
	return rv
}
func (g GTMTLReplaySharedBlitBuffer) CommitCommandBufferWithLog(log objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("commitCommandBufferWithLog:"), log)
	return rv
}
func (g GTMTLReplaySharedBlitBuffer) ReleaseBuffer() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("releaseBuffer"))
}
func (g GTMTLReplaySharedBlitBuffer) RenderCommandEncoderWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("renderCommandEncoderWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplaySharedBlitBuffer) ResourcePool() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("resourcePool"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplaySharedBlitBuffer) InitWithCommandQueueResourcePoolController(queue objectivec.IObject, pool objectivec.IObject, controller *GTMTLReplayController) GTMTLReplaySharedBlitBuffer {
	rv := objc.SendIfResponds[GTMTLReplaySharedBlitBuffer](g.ID, objc.Sel("initWithCommandQueue:resourcePool:controller:"), queue, pool, unsafe.Pointer(controller))
	return rv
}
