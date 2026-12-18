// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTSysmonTapRecordDecoder] class.
var (
	_DTSysmonTapRecordDecoderClass     DTSysmonTapRecordDecoderClass
	_DTSysmonTapRecordDecoderClassOnce sync.Once
)

func getDTSysmonTapRecordDecoderClass() DTSysmonTapRecordDecoderClass {
	_DTSysmonTapRecordDecoderClassOnce.Do(func() {
		_DTSysmonTapRecordDecoderClass = DTSysmonTapRecordDecoderClass{class: objc.GetClass("DTSysmonTapRecordDecoder")}
	})
	return _DTSysmonTapRecordDecoderClass
}

// GetDTSysmonTapRecordDecoderClass returns the class object for DTSysmonTapRecordDecoder.
func GetDTSysmonTapRecordDecoderClass() DTSysmonTapRecordDecoderClass {
	return getDTSysmonTapRecordDecoderClass()
}

type DTSysmonTapRecordDecoderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTSysmonTapRecordDecoderClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTSysmonTapRecordDecoderClass) Alloc() DTSysmonTapRecordDecoder {
	rv := objc.SendIfResponds[DTSysmonTapRecordDecoder](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTSysmonTapRecordDecoder.EnumerateRecordsFromSampleBlock]
type DTSysmonTapRecordDecoder struct {
	objectivec.Object
}

// DTSysmonTapRecordDecoderFromID constructs a [DTSysmonTapRecordDecoder] from an objc.ID.
func DTSysmonTapRecordDecoderFromID(id objc.ID) DTSysmonTapRecordDecoder {
	return DTSysmonTapRecordDecoder{objectivec.Object{ID: id}}
}

// Ensure DTSysmonTapRecordDecoder implements IDTSysmonTapRecordDecoder.
var _ IDTSysmonTapRecordDecoder = DTSysmonTapRecordDecoder{}

// An interface definition for the [DTSysmonTapRecordDecoder] class.
//
// # Methods
//
//   - [IDTSysmonTapRecordDecoder.EnumerateRecordsFromSampleBlock]
type IDTSysmonTapRecordDecoder interface {
	objectivec.IObject

	// Topic: Methods

	EnumerateRecordsFromSampleBlock(sample objectivec.IObject, block VoidHandler) uint64
}

// Init initializes the instance.
func (d DTSysmonTapRecordDecoder) Init() DTSysmonTapRecordDecoder {
	rv := objc.SendIfResponds[DTSysmonTapRecordDecoder](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTSysmonTapRecordDecoder) Autorelease() DTSysmonTapRecordDecoder {
	rv := objc.SendIfResponds[DTSysmonTapRecordDecoder](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTSysmonTapRecordDecoder creates a new DTSysmonTapRecordDecoder instance.
func NewDTSysmonTapRecordDecoder() DTSysmonTapRecordDecoder {
	class := getDTSysmonTapRecordDecoderClass()
	rv := objc.SendIfResponds[DTSysmonTapRecordDecoder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTSysmonTapRecordDecoder) EnumerateRecordsFromSampleBlock(sample objectivec.IObject, block VoidHandler) uint64 {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("enumerateRecordsFromSample:block:"), sample, _block1)
	return rv
}

// EnumerateRecordsFromSampleBlockSync is a synchronous wrapper around [DTSysmonTapRecordDecoder.EnumerateRecordsFromSampleBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTSysmonTapRecordDecoder) EnumerateRecordsFromSampleBlockSync(ctx context.Context, sample objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateRecordsFromSampleBlock(sample, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
