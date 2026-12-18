// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/dispatch"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	publicapi "github.com/tmc/apple/virtualization"
)

// The class instance for the [VZTemporaryRAMStorageDeviceAttachment] class.
var (
	_VZTemporaryRAMStorageDeviceAttachmentClass     VZTemporaryRAMStorageDeviceAttachmentClass
	_VZTemporaryRAMStorageDeviceAttachmentClassOnce sync.Once
)

func getVZTemporaryRAMStorageDeviceAttachmentClass() VZTemporaryRAMStorageDeviceAttachmentClass {
	_VZTemporaryRAMStorageDeviceAttachmentClassOnce.Do(func() {
		_VZTemporaryRAMStorageDeviceAttachmentClass = VZTemporaryRAMStorageDeviceAttachmentClass{class: objc.GetClass("_VZTemporaryRAMStorageDeviceAttachment")}
	})
	return _VZTemporaryRAMStorageDeviceAttachmentClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZTemporaryRAMStorageDeviceAttachmentClass returns the class object for _VZTemporaryRAMStorageDeviceAttachment.
func GetVZTemporaryRAMStorageDeviceAttachmentClass() VZTemporaryRAMStorageDeviceAttachmentClass {
	return getVZTemporaryRAMStorageDeviceAttachmentClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZTemporaryRAMStorageDeviceAttachmentClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZTemporaryRAMStorageDeviceAttachmentClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZTemporaryRAMStorageDeviceAttachmentClass) Alloc() VZTemporaryRAMStorageDeviceAttachment {
	rv := objc.SendIfResponds[VZTemporaryRAMStorageDeviceAttachment](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZTemporaryRAMStorageDeviceAttachment.URL]
//   - [VZTemporaryRAMStorageDeviceAttachment._getAttachmentWithQueueCompletionHandler]
//   - [VZTemporaryRAMStorageDeviceAttachment.InitWithURLReadOnlyError]
//   - [VZTemporaryRAMStorageDeviceAttachment.IsReadOnly]
type VZTemporaryRAMStorageDeviceAttachment struct {
	publicapi.VZStorageDeviceAttachment
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZTemporaryRAMStorageDeviceAttachmentFromID constructs a [VZTemporaryRAMStorageDeviceAttachment] from an objc.ID.
func VZTemporaryRAMStorageDeviceAttachmentFromID(id objc.ID) VZTemporaryRAMStorageDeviceAttachment {
	return VZTemporaryRAMStorageDeviceAttachment{VZStorageDeviceAttachment: publicapi.VZStorageDeviceAttachmentFromID(id)}
}

// Ensure VZTemporaryRAMStorageDeviceAttachment implements IVZTemporaryRAMStorageDeviceAttachment.
var _ IVZTemporaryRAMStorageDeviceAttachment = VZTemporaryRAMStorageDeviceAttachment{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZTemporaryRAMStorageDeviceAttachment] class.
//
// # Methods
//
//   - [IVZTemporaryRAMStorageDeviceAttachment.URL]
//   - [IVZTemporaryRAMStorageDeviceAttachment._getAttachmentWithQueueCompletionHandler]
//   - [IVZTemporaryRAMStorageDeviceAttachment.InitWithURLReadOnlyError]
//   - [IVZTemporaryRAMStorageDeviceAttachment.IsReadOnly]
type IVZTemporaryRAMStorageDeviceAttachment interface {
	publicapi.IVZStorageDeviceAttachment

	// Topic: Methods

	URL() foundation.NSURL
	_getAttachmentWithQueueCompletionHandler(queue dispatch.Queue, handler ErrorHandler)
	InitWithURLReadOnlyError(url foundation.NSURL, only bool) (VZTemporaryRAMStorageDeviceAttachment, error)
	IsReadOnly() bool
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZTemporaryRAMStorageDeviceAttachment) Init() VZTemporaryRAMStorageDeviceAttachment {
	rv := objc.SendIfResponds[VZTemporaryRAMStorageDeviceAttachment](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZTemporaryRAMStorageDeviceAttachment) Autorelease() VZTemporaryRAMStorageDeviceAttachment {
	rv := objc.SendIfResponds[VZTemporaryRAMStorageDeviceAttachment](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZTemporaryRAMStorageDeviceAttachment creates a new VZTemporaryRAMStorageDeviceAttachment instance.
func NewVZTemporaryRAMStorageDeviceAttachment() VZTemporaryRAMStorageDeviceAttachment {
	class := getVZTemporaryRAMStorageDeviceAttachmentClass()
	rv := objc.SendIfResponds[VZTemporaryRAMStorageDeviceAttachment](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZTemporaryRAMStorageDeviceAttachmentWithURLReadOnlyError(url foundation.NSURL, only bool) (VZTemporaryRAMStorageDeviceAttachment, error) {
	var errorPtr objc.ID
	instance := getVZTemporaryRAMStorageDeviceAttachmentClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithURL:readOnly:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZTemporaryRAMStorageDeviceAttachment{}, &objc.UnrecognizedSelectorError{Selector: "initWithURL:readOnly:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithURL:readOnly:error:"), url, only, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return VZTemporaryRAMStorageDeviceAttachment{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VZTemporaryRAMStorageDeviceAttachment{}, objc.ErrInitFailed
	}
	return VZTemporaryRAMStorageDeviceAttachmentFromID(rv), nil
}

func (v VZTemporaryRAMStorageDeviceAttachment) _getAttachmentWithQueueCompletionHandler(queue dispatch.Queue, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_getAttachmentWithQueue:completionHandler:"), uintptr(queue.Handle()), _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAttachmentWithQueueCompletionHandler is an exported wrapper for the private method _getAttachmentWithQueueCompletionHandler.
func (v VZTemporaryRAMStorageDeviceAttachment) GetAttachmentWithQueueCompletionHandler(queue dispatch.Queue, handler ErrorHandler) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_getAttachmentWithQueue:completionHandler:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_getAttachmentWithQueue:completionHandler:"}
		return err
	}
	v._getAttachmentWithQueueCompletionHandler(queue, handler)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanGetAttachmentWithQueueCompletionHandler reports whether the receiver responds to the private selector _getAttachmentWithQueue:completionHandler:.
func (v VZTemporaryRAMStorageDeviceAttachment) CanGetAttachmentWithQueueCompletionHandler() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_getAttachmentWithQueue:completionHandler:"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZTemporaryRAMStorageDeviceAttachment) InitWithURLReadOnlyError(url foundation.NSURL, only bool) (VZTemporaryRAMStorageDeviceAttachment, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("initWithURL:readOnly:error:"), url, only, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return *new(VZTemporaryRAMStorageDeviceAttachment), foundation.NSErrorFrom(errorPtr)
	}
	return VZTemporaryRAMStorageDeviceAttachmentFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZTemporaryRAMStorageDeviceAttachment) URL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("URL"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZTemporaryRAMStorageDeviceAttachment) IsReadOnly() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isReadOnly"))
	return rv
}

// _getAttachmentWithQueue is a synchronous wrapper around [VZTemporaryRAMStorageDeviceAttachment._getAttachmentWithQueueCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (v VZTemporaryRAMStorageDeviceAttachment) _getAttachmentWithQueue(ctx context.Context, queue dispatch.Queue) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	v._getAttachmentWithQueueCompletionHandler(queue, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}
