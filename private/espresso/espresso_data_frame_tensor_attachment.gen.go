// Code generated from Apple documentation for espresso. DO NOT EDIT.

package espresso

import (
	"sync"

	"github.com/tmc/apple/corevideo"
	"github.com/tmc/apple/objc"
)

// The class instance for the [EspressoDataFrameTensorAttachment] class.
var (
	_EspressoDataFrameTensorAttachmentClass     EspressoDataFrameTensorAttachmentClass
	_EspressoDataFrameTensorAttachmentClassOnce sync.Once
)

func getEspressoDataFrameTensorAttachmentClass() EspressoDataFrameTensorAttachmentClass {
	_EspressoDataFrameTensorAttachmentClassOnce.Do(func() {
		_EspressoDataFrameTensorAttachmentClass = EspressoDataFrameTensorAttachmentClass{class: objc.GetClass("EspressoDataFrameTensorAttachment")}
	})
	return _EspressoDataFrameTensorAttachmentClass
}

// GetEspressoDataFrameTensorAttachmentClass returns the class object for EspressoDataFrameTensorAttachment.
func GetEspressoDataFrameTensorAttachmentClass() EspressoDataFrameTensorAttachmentClass {
	return getEspressoDataFrameTensorAttachmentClass()
}

type EspressoDataFrameTensorAttachmentClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ec EspressoDataFrameTensorAttachmentClass) Class() objc.Class {
	return ec.class
}

// Alloc allocates memory for a new instance of the class.
func (ec EspressoDataFrameTensorAttachmentClass) Alloc() EspressoDataFrameTensorAttachment {
	rv := objc.SendIfResponds[EspressoDataFrameTensorAttachment](objc.ID(ec.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [EspressoDataFrameTensorAttachment.CopyAsEspressoBuffer]
type EspressoDataFrameTensorAttachment struct {
	EspressoDataFrameAttachment
}

// EspressoDataFrameTensorAttachmentFromID constructs a [EspressoDataFrameTensorAttachment] from an objc.ID.
func EspressoDataFrameTensorAttachmentFromID(id objc.ID) EspressoDataFrameTensorAttachment {
	return EspressoDataFrameTensorAttachment{EspressoDataFrameAttachment: EspressoDataFrameAttachmentFromID(id)}
}

// Ensure EspressoDataFrameTensorAttachment implements IEspressoDataFrameTensorAttachment.
var _ IEspressoDataFrameTensorAttachment = EspressoDataFrameTensorAttachment{}

// An interface definition for the [EspressoDataFrameTensorAttachment] class.
//
// # Methods
//
//   - [IEspressoDataFrameTensorAttachment.CopyAsEspressoBuffer]
type IEspressoDataFrameTensorAttachment interface {
	IEspressoDataFrameAttachment

	// Topic: Methods

	CopyAsEspressoBuffer() EspressoBuffer
}

// Init initializes the instance.
func (e EspressoDataFrameTensorAttachment) Init() EspressoDataFrameTensorAttachment {
	rv := objc.SendIfResponds[EspressoDataFrameTensorAttachment](e.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (e EspressoDataFrameTensorAttachment) Autorelease() EspressoDataFrameTensorAttachment {
	rv := objc.SendIfResponds[EspressoDataFrameTensorAttachment](e.ID, objc.Sel("autorelease"))
	return rv
}

// NewEspressoDataFrameTensorAttachment creates a new EspressoDataFrameTensorAttachment instance.
func NewEspressoDataFrameTensorAttachment() EspressoDataFrameTensorAttachment {
	class := getEspressoDataFrameTensorAttachmentClass()
	rv := objc.SendIfResponds[EspressoDataFrameTensorAttachment](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (e EspressoDataFrameTensorAttachment) CopyAsEspressoBuffer() EspressoBuffer {
	rv := objc.SendIfResponds[EspressoBuffer](e.ID, objc.Sel("copyAsEspressoBuffer"))
	return EspressoBuffer(rv)
}

func (_EspressoDataFrameTensorAttachmentClass EspressoDataFrameTensorAttachmentClass) CopyFromCVPixelBuffer(buffer corevideo.CVImageBufferRef) EspressoBuffer {
	rv := objc.SendIfResponds[EspressoBuffer](objc.ID(_EspressoDataFrameTensorAttachmentClass.class), objc.Sel("copyFromCVPixelBuffer:"), buffer)
	return EspressoBuffer(rv)
}
