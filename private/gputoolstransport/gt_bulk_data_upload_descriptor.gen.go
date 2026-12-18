// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTBulkDataUploadDescriptor] class.
var (
	_GTBulkDataUploadDescriptorClass     GTBulkDataUploadDescriptorClass
	_GTBulkDataUploadDescriptorClassOnce sync.Once
)

func getGTBulkDataUploadDescriptorClass() GTBulkDataUploadDescriptorClass {
	_GTBulkDataUploadDescriptorClassOnce.Do(func() {
		_GTBulkDataUploadDescriptorClass = GTBulkDataUploadDescriptorClass{class: objc.GetClass("GTBulkDataUploadDescriptor")}
	})
	return _GTBulkDataUploadDescriptorClass
}

// GetGTBulkDataUploadDescriptorClass returns the class object for GTBulkDataUploadDescriptor.
func GetGTBulkDataUploadDescriptorClass() GTBulkDataUploadDescriptorClass {
	return getGTBulkDataUploadDescriptorClass()
}

type GTBulkDataUploadDescriptorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTBulkDataUploadDescriptorClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTBulkDataUploadDescriptorClass) Alloc() GTBulkDataUploadDescriptor {
	rv := objc.SendIfResponds[GTBulkDataUploadDescriptor](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTBulkDataUploadDescriptor.CompressionAlgorithm]
//   - [GTBulkDataUploadDescriptor.SetCompressionAlgorithm]
//   - [GTBulkDataUploadDescriptor.EncodeWithCoder]
//   - [GTBulkDataUploadDescriptor.SizeHint]
//   - [GTBulkDataUploadDescriptor.SetSizeHint]
//   - [GTBulkDataUploadDescriptor.InitWithCoder]
type GTBulkDataUploadDescriptor struct {
	objectivec.Object
}

// GTBulkDataUploadDescriptorFromID constructs a [GTBulkDataUploadDescriptor] from an objc.ID.
func GTBulkDataUploadDescriptorFromID(id objc.ID) GTBulkDataUploadDescriptor {
	return GTBulkDataUploadDescriptor{objectivec.Object{ID: id}}
}

// Ensure GTBulkDataUploadDescriptor implements IGTBulkDataUploadDescriptor.
var _ IGTBulkDataUploadDescriptor = GTBulkDataUploadDescriptor{}

// An interface definition for the [GTBulkDataUploadDescriptor] class.
//
// # Methods
//
//   - [IGTBulkDataUploadDescriptor.CompressionAlgorithm]
//   - [IGTBulkDataUploadDescriptor.SetCompressionAlgorithm]
//   - [IGTBulkDataUploadDescriptor.EncodeWithCoder]
//   - [IGTBulkDataUploadDescriptor.SizeHint]
//   - [IGTBulkDataUploadDescriptor.SetSizeHint]
//   - [IGTBulkDataUploadDescriptor.InitWithCoder]
type IGTBulkDataUploadDescriptor interface {
	objectivec.IObject

	// Topic: Methods

	CompressionAlgorithm() int64
	SetCompressionAlgorithm(value int64)
	EncodeWithCoder(coder foundation.INSCoder)
	SizeHint() uint64
	SetSizeHint(value uint64)
	InitWithCoder(coder foundation.INSCoder) GTBulkDataUploadDescriptor
}

// Init initializes the instance.
func (g GTBulkDataUploadDescriptor) Init() GTBulkDataUploadDescriptor {
	rv := objc.SendIfResponds[GTBulkDataUploadDescriptor](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTBulkDataUploadDescriptor) Autorelease() GTBulkDataUploadDescriptor {
	rv := objc.SendIfResponds[GTBulkDataUploadDescriptor](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTBulkDataUploadDescriptor creates a new GTBulkDataUploadDescriptor instance.
func NewGTBulkDataUploadDescriptor() GTBulkDataUploadDescriptor {
	class := getGTBulkDataUploadDescriptorClass()
	rv := objc.SendIfResponds[GTBulkDataUploadDescriptor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTBulkDataUploadDescriptorWithCoder(coder objectivec.IObject) GTBulkDataUploadDescriptor {
	instance := getGTBulkDataUploadDescriptorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTBulkDataUploadDescriptor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTBulkDataUploadDescriptorFromID(rv)
}

func (g GTBulkDataUploadDescriptor) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTBulkDataUploadDescriptor) InitWithCoder(coder foundation.INSCoder) GTBulkDataUploadDescriptor {
	rv := objc.SendIfResponds[GTBulkDataUploadDescriptor](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTBulkDataUploadDescriptorClass GTBulkDataUploadDescriptorClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTBulkDataUploadDescriptorClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTBulkDataUploadDescriptor) CompressionAlgorithm() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("compressionAlgorithm"))
	return rv
}
func (g GTBulkDataUploadDescriptor) SetCompressionAlgorithm(value int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCompressionAlgorithm:"), value)
}
func (g GTBulkDataUploadDescriptor) SizeHint() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("sizeHint"))
	return rv
}
func (g GTBulkDataUploadDescriptor) SetSizeHint(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSizeHint:"), value)
}
