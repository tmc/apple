// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTBulkDataTransferOptions] class.
var (
	_GTBulkDataTransferOptionsClass     GTBulkDataTransferOptionsClass
	_GTBulkDataTransferOptionsClassOnce sync.Once
)

func getGTBulkDataTransferOptionsClass() GTBulkDataTransferOptionsClass {
	_GTBulkDataTransferOptionsClassOnce.Do(func() {
		_GTBulkDataTransferOptionsClass = GTBulkDataTransferOptionsClass{class: objc.GetClass("GTBulkDataTransferOptions")}
	})
	return _GTBulkDataTransferOptionsClass
}

// GetGTBulkDataTransferOptionsClass returns the class object for GTBulkDataTransferOptions.
func GetGTBulkDataTransferOptionsClass() GTBulkDataTransferOptionsClass {
	return getGTBulkDataTransferOptionsClass()
}

type GTBulkDataTransferOptionsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTBulkDataTransferOptionsClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTBulkDataTransferOptionsClass) Alloc() GTBulkDataTransferOptions {
	rv := objc.SendIfResponds[GTBulkDataTransferOptions](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTBulkDataTransferOptions.ChunkSize]
//   - [GTBulkDataTransferOptions.SetChunkSize]
//   - [GTBulkDataTransferOptions.CompressionAlgorithm]
//   - [GTBulkDataTransferOptions.SetCompressionAlgorithm]
//   - [GTBulkDataTransferOptions.EncodeWithCoder]
//   - [GTBulkDataTransferOptions.InitWithCoder]
type GTBulkDataTransferOptions struct {
	objectivec.Object
}

// GTBulkDataTransferOptionsFromID constructs a [GTBulkDataTransferOptions] from an objc.ID.
func GTBulkDataTransferOptionsFromID(id objc.ID) GTBulkDataTransferOptions {
	return GTBulkDataTransferOptions{objectivec.Object{ID: id}}
}

// Ensure GTBulkDataTransferOptions implements IGTBulkDataTransferOptions.
var _ IGTBulkDataTransferOptions = GTBulkDataTransferOptions{}

// An interface definition for the [GTBulkDataTransferOptions] class.
//
// # Methods
//
//   - [IGTBulkDataTransferOptions.ChunkSize]
//   - [IGTBulkDataTransferOptions.SetChunkSize]
//   - [IGTBulkDataTransferOptions.CompressionAlgorithm]
//   - [IGTBulkDataTransferOptions.SetCompressionAlgorithm]
//   - [IGTBulkDataTransferOptions.EncodeWithCoder]
//   - [IGTBulkDataTransferOptions.InitWithCoder]
type IGTBulkDataTransferOptions interface {
	objectivec.IObject

	// Topic: Methods

	ChunkSize() uint64
	SetChunkSize(value uint64)
	CompressionAlgorithm() int64
	SetCompressionAlgorithm(value int64)
	EncodeWithCoder(coder foundation.INSCoder)
	InitWithCoder(coder foundation.INSCoder) GTBulkDataTransferOptions
}

// Init initializes the instance.
func (g GTBulkDataTransferOptions) Init() GTBulkDataTransferOptions {
	rv := objc.SendIfResponds[GTBulkDataTransferOptions](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTBulkDataTransferOptions) Autorelease() GTBulkDataTransferOptions {
	rv := objc.SendIfResponds[GTBulkDataTransferOptions](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTBulkDataTransferOptions creates a new GTBulkDataTransferOptions instance.
func NewGTBulkDataTransferOptions() GTBulkDataTransferOptions {
	class := getGTBulkDataTransferOptionsClass()
	rv := objc.SendIfResponds[GTBulkDataTransferOptions](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTBulkDataTransferOptionsWithCoder(coder objectivec.IObject) GTBulkDataTransferOptions {
	instance := getGTBulkDataTransferOptionsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTBulkDataTransferOptions{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTBulkDataTransferOptionsFromID(rv)
}

func (g GTBulkDataTransferOptions) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTBulkDataTransferOptions) InitWithCoder(coder foundation.INSCoder) GTBulkDataTransferOptions {
	rv := objc.SendIfResponds[GTBulkDataTransferOptions](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTBulkDataTransferOptionsClass GTBulkDataTransferOptionsClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTBulkDataTransferOptionsClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTBulkDataTransferOptions) ChunkSize() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("chunkSize"))
	return rv
}
func (g GTBulkDataTransferOptions) SetChunkSize(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setChunkSize:"), value)
}
func (g GTBulkDataTransferOptions) CompressionAlgorithm() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("compressionAlgorithm"))
	return rv
}
func (g GTBulkDataTransferOptions) SetCompressionAlgorithm(value int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCompressionAlgorithm:"), value)
}
