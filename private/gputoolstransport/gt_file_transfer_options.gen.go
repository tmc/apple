// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTFileTransferOptions] class.
var (
	_GTFileTransferOptionsClass     GTFileTransferOptionsClass
	_GTFileTransferOptionsClassOnce sync.Once
)

func getGTFileTransferOptionsClass() GTFileTransferOptionsClass {
	_GTFileTransferOptionsClassOnce.Do(func() {
		_GTFileTransferOptionsClass = GTFileTransferOptionsClass{class: objc.GetClass("GTFileTransferOptions")}
	})
	return _GTFileTransferOptionsClass
}

// GetGTFileTransferOptionsClass returns the class object for GTFileTransferOptions.
func GetGTFileTransferOptionsClass() GTFileTransferOptionsClass {
	return getGTFileTransferOptionsClass()
}

type GTFileTransferOptionsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTFileTransferOptionsClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTFileTransferOptionsClass) Alloc() GTFileTransferOptions {
	rv := objc.SendIfResponds[GTFileTransferOptions](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTFileTransferOptions.ChunkSize]
//   - [GTFileTransferOptions.SetChunkSize]
//   - [GTFileTransferOptions.CompressionAlgorithm]
//   - [GTFileTransferOptions.SetCompressionAlgorithm]
//   - [GTFileTransferOptions.EncodeWithCoder]
//   - [GTFileTransferOptions.InitWithCoder]
type GTFileTransferOptions struct {
	objectivec.Object
}

// GTFileTransferOptionsFromID constructs a [GTFileTransferOptions] from an objc.ID.
func GTFileTransferOptionsFromID(id objc.ID) GTFileTransferOptions {
	return GTFileTransferOptions{objectivec.Object{ID: id}}
}

// Ensure GTFileTransferOptions implements IGTFileTransferOptions.
var _ IGTFileTransferOptions = GTFileTransferOptions{}

// An interface definition for the [GTFileTransferOptions] class.
//
// # Methods
//
//   - [IGTFileTransferOptions.ChunkSize]
//   - [IGTFileTransferOptions.SetChunkSize]
//   - [IGTFileTransferOptions.CompressionAlgorithm]
//   - [IGTFileTransferOptions.SetCompressionAlgorithm]
//   - [IGTFileTransferOptions.EncodeWithCoder]
//   - [IGTFileTransferOptions.InitWithCoder]
type IGTFileTransferOptions interface {
	objectivec.IObject

	// Topic: Methods

	ChunkSize() uint64
	SetChunkSize(value uint64)
	CompressionAlgorithm() int64
	SetCompressionAlgorithm(value int64)
	EncodeWithCoder(coder foundation.INSCoder)
	InitWithCoder(coder foundation.INSCoder) GTFileTransferOptions
}

// Init initializes the instance.
func (g GTFileTransferOptions) Init() GTFileTransferOptions {
	rv := objc.SendIfResponds[GTFileTransferOptions](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTFileTransferOptions) Autorelease() GTFileTransferOptions {
	rv := objc.SendIfResponds[GTFileTransferOptions](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTFileTransferOptions creates a new GTFileTransferOptions instance.
func NewGTFileTransferOptions() GTFileTransferOptions {
	class := getGTFileTransferOptionsClass()
	rv := objc.SendIfResponds[GTFileTransferOptions](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTFileTransferOptionsWithCoder(coder objectivec.IObject) GTFileTransferOptions {
	instance := getGTFileTransferOptionsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTFileTransferOptions{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTFileTransferOptionsFromID(rv)
}

func (g GTFileTransferOptions) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTFileTransferOptions) InitWithCoder(coder foundation.INSCoder) GTFileTransferOptions {
	rv := objc.SendIfResponds[GTFileTransferOptions](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTFileTransferOptionsClass GTFileTransferOptionsClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTFileTransferOptionsClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTFileTransferOptions) ChunkSize() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("chunkSize"))
	return rv
}
func (g GTFileTransferOptions) SetChunkSize(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setChunkSize:"), value)
}
func (g GTFileTransferOptions) CompressionAlgorithm() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("compressionAlgorithm"))
	return rv
}
func (g GTFileTransferOptions) SetCompressionAlgorithm(value int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCompressionAlgorithm:"), value)
}
