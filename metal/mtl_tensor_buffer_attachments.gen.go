// Code generated from Apple documentation for Metal. DO NOT EDIT.

package metal

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MTLTensorBufferAttachments] class.
var (
	_MTLTensorBufferAttachmentsClass     MTLTensorBufferAttachmentsClass
	_MTLTensorBufferAttachmentsClassOnce sync.Once
)

func getMTLTensorBufferAttachmentsClass() MTLTensorBufferAttachmentsClass {
	_MTLTensorBufferAttachmentsClassOnce.Do(func() {
		_MTLTensorBufferAttachmentsClass = MTLTensorBufferAttachmentsClass{class: objc.GetClass("MTLTensorBufferAttachments")}
	})
	return _MTLTensorBufferAttachmentsClass
}

// GetMTLTensorBufferAttachmentsClass returns the class object for MTLTensorBufferAttachments.
func GetMTLTensorBufferAttachmentsClass() MTLTensorBufferAttachmentsClass {
	return getMTLTensorBufferAttachmentsClass()
}

type MTLTensorBufferAttachmentsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MTLTensorBufferAttachmentsClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MTLTensorBufferAttachmentsClass) Alloc() MTLTensorBufferAttachments {
	rv := objc.Send[MTLTensorBufferAttachments](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// An object that associates each plane of a tensor with a buffer and byte
// offset for buffer-backed tensor creation.
//
// # Instance Methods
//
//   - [MTLTensorBufferAttachments.BufferForPlane]: Returns the buffer backing the given plane, or `nil` if none has been set.
//   - [MTLTensorBufferAttachments.OffsetForPlane]: Returns the byte offset into the buffer for the given plane.
//   - [MTLTensorBufferAttachments.Reset]: Empties the container of all its elements.
//   - [MTLTensorBufferAttachments.SetBufferOffsetForPlane]: Sets the buffer and byte offset to use as backing storage for the given plane.
//
// See: https://developer.apple.com/documentation/Metal/MTLTensorBufferAttachments
type MTLTensorBufferAttachments struct {
	objectivec.Object
}

// MTLTensorBufferAttachmentsFromID constructs a [MTLTensorBufferAttachments] from an objc.ID.
//
// An object that associates each plane of a tensor with a buffer and byte
// offset for buffer-backed tensor creation.
func MTLTensorBufferAttachmentsFromID(id objc.ID) MTLTensorBufferAttachments {
	return MTLTensorBufferAttachments{objectivec.Object{ID: id}}
}

// NOTE: MTLTensorBufferAttachments adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [MTLTensorBufferAttachments] class.
//
// # Instance Methods
//
//   - [IMTLTensorBufferAttachments.BufferForPlane]: Returns the buffer backing the given plane, or `nil` if none has been set.
//   - [IMTLTensorBufferAttachments.OffsetForPlane]: Returns the byte offset into the buffer for the given plane.
//   - [IMTLTensorBufferAttachments.Reset]: Empties the container of all its elements.
//   - [IMTLTensorBufferAttachments.SetBufferOffsetForPlane]: Sets the buffer and byte offset to use as backing storage for the given plane.
//
// See: https://developer.apple.com/documentation/Metal/MTLTensorBufferAttachments
type IMTLTensorBufferAttachments interface {
	objectivec.IObject

	// Topic: Instance Methods

	// Returns the buffer backing the given plane, or `nil` if none has been set.
	BufferForPlane(plane MTLTensorPlaneType) MTLBuffer
	// Returns the byte offset into the buffer for the given plane.
	OffsetForPlane(plane MTLTensorPlaneType) uint
	// Empties the container of all its elements.
	Reset()
	// Sets the buffer and byte offset to use as backing storage for the given plane.
	SetBufferOffsetForPlane(buffer MTLBuffer, offset uint, plane MTLTensorPlaneType)
}

// Init initializes the instance.
func (t MTLTensorBufferAttachments) Init() MTLTensorBufferAttachments {
	rv := objc.Send[MTLTensorBufferAttachments](t.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (t MTLTensorBufferAttachments) Autorelease() MTLTensorBufferAttachments {
	rv := objc.Send[MTLTensorBufferAttachments](t.ID, objc.Sel("autorelease"))
	return rv
}

// NewMTLTensorBufferAttachments creates a new MTLTensorBufferAttachments instance.
func NewMTLTensorBufferAttachments() MTLTensorBufferAttachments {
	class := getMTLTensorBufferAttachmentsClass()
	rv := objc.Send[MTLTensorBufferAttachments](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewMTLTensorBufferAttachments] instead.
//
//go:fix inline
func NewTensorBufferAttachments() MTLTensorBufferAttachments {
	return NewMTLTensorBufferAttachments()
}

// NewMTLTensorBufferAttachmentsChecked checks runtime availability before creating an instance.
// It returns an error matching objc.ErrUnrecognizedSelector when the class or selector is absent.
func NewMTLTensorBufferAttachmentsChecked() (MTLTensorBufferAttachments, error) {
	if getMTLTensorBufferAttachmentsClass().class == 0 {
		return MTLTensorBufferAttachments{}, &objc.UnrecognizedSelectorError{Selector: "new"}
	}
	if !objc.RespondsToSelector(objc.ID(getMTLTensorBufferAttachmentsClass().class), objc.Sel("new")) {
		return MTLTensorBufferAttachments{}, &objc.UnrecognizedSelectorError{Selector: "new"}
	}
	rv := objc.Send[objc.ID](objc.ID(getMTLTensorBufferAttachmentsClass().class), objc.Sel("new"))
	if rv == 0 {
		return MTLTensorBufferAttachments{}, objc.ErrInitFailed
	}
	return MTLTensorBufferAttachmentsFromID(rv), nil
}

// Returns the buffer backing the given plane, or `nil` if none has been set.
//
// plane: The plane type to look up.
//
// # Return Value
//
// The buffer for the given plane, or `nil`.
//
// See: https://developer.apple.com/documentation/Metal/MTLTensorBufferAttachments/buffer(for:)
func (t MTLTensorBufferAttachments) BufferForPlane(plane MTLTensorPlaneType) MTLBuffer {
	rv := objc.Send[objc.ID](t.ID, objc.Sel("bufferForPlane:"), plane)
	return MTLBufferObjectFromID(rv)
}

// BufferForPlaneChecked calls BufferForPlane if the receiver responds to bufferForPlane:.
// It returns an error matching objc.ErrUnrecognizedSelector when unavailable.
func (t MTLTensorBufferAttachments) BufferForPlaneChecked(plane MTLTensorPlaneType) (MTLBuffer, error) {
	if !objc.RespondsToSelector(t.ID, objc.Sel("bufferForPlane:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "bufferForPlane:"}
		return nil, err
	}
	return t.BufferForPlane(plane), nil
}

// Returns the byte offset into the buffer for the given plane.
//
// plane: The plane type to look up.
//
// # Return Value
//
// The byte offset for the given plane.
//
// See: https://developer.apple.com/documentation/Metal/MTLTensorBufferAttachments/offset(for:)
func (t MTLTensorBufferAttachments) OffsetForPlane(plane MTLTensorPlaneType) uint {
	rv := objc.Send[uint](t.ID, objc.Sel("offsetForPlane:"), plane)
	return rv
}

// OffsetForPlaneChecked calls OffsetForPlane if the receiver responds to offsetForPlane:.
// It returns an error matching objc.ErrUnrecognizedSelector when unavailable.
func (t MTLTensorBufferAttachments) OffsetForPlaneChecked(plane MTLTensorPlaneType) (uint, error) {
	if !objc.RespondsToSelector(t.ID, objc.Sel("offsetForPlane:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "offsetForPlane:"}
		return 0, err
	}
	return t.OffsetForPlane(plane), nil
}

// Empties the container of all its elements.
//
// See: https://developer.apple.com/documentation/Metal/MTLTensorBufferAttachments/reset()
func (t MTLTensorBufferAttachments) Reset() {
	objc.Send[struct{}](t.ID, objc.Sel("reset"))
}

// ResetChecked calls Reset if the receiver responds to reset.
// It returns an error matching objc.ErrUnrecognizedSelector when unavailable.
func (t MTLTensorBufferAttachments) ResetChecked() error {
	if !objc.RespondsToSelector(t.ID, objc.Sel("reset")) {
		err := &objc.UnrecognizedSelectorError{Selector: "reset"}
		return err
	}
	t.Reset()
	return nil
}

// Sets the buffer and byte offset to use as backing storage for the given
// plane.
//
// buffer: The buffer to back the plane.
//
// offset: The byte offset into the buffer.
//
// plane: The plane type to associate the buffer with.
//
// # Discussion
//
// The offset needs to be aligned to 128 bytes if the plane uses
// [MTLTensorDataTypeInt2], [MTLTensorDataTypeUInt2], [MTLTensorDataTypeInt4],
// [MTLTensorDataTypeUInt4], [MTLTensorDataTypeMetalFloat4E2M1],
// [MTLTensorDataTypeMetalFloat8E4M3], [MTLTensorDataTypeMetalFloat8E5M2], or
// [MTLTensorDataTypeMetalFloat8UE8M0], otherwise it needs to be aligned to
// the size of the plane’s data type in bytes.
//
// See: https://developer.apple.com/documentation/Metal/MTLTensorBufferAttachments/setBuffer(_:offset:for:)
func (t MTLTensorBufferAttachments) SetBufferOffsetForPlane(buffer MTLBuffer, offset uint, plane MTLTensorPlaneType) {
	objc.Send[struct{}](t.ID, objc.Sel("setBuffer:offset:forPlane:"), buffer, offset, plane)
}

// SetBufferOffsetForPlaneChecked calls SetBufferOffsetForPlane if the receiver responds to setBuffer:offset:forPlane:.
// It returns an error matching objc.ErrUnrecognizedSelector when unavailable.
func (t MTLTensorBufferAttachments) SetBufferOffsetForPlaneChecked(buffer MTLBuffer, offset uint, plane MTLTensorPlaneType) error {
	if !objc.RespondsToSelector(t.ID, objc.Sel("setBuffer:offset:forPlane:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "setBuffer:offset:forPlane:"}
		return err
	}
	t.SetBufferOffsetForPlane(buffer, offset, plane)
	return nil
}
