// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTKTraceTapLocalVFSTracePathsProducer] class.
var (
	_DTKTraceTapLocalVFSTracePathsProducerClass     DTKTraceTapLocalVFSTracePathsProducerClass
	_DTKTraceTapLocalVFSTracePathsProducerClassOnce sync.Once
)

func getDTKTraceTapLocalVFSTracePathsProducerClass() DTKTraceTapLocalVFSTracePathsProducerClass {
	_DTKTraceTapLocalVFSTracePathsProducerClassOnce.Do(func() {
		_DTKTraceTapLocalVFSTracePathsProducerClass = DTKTraceTapLocalVFSTracePathsProducerClass{class: objc.GetClass("DTKTraceTapLocalVFSTracePathsProducer")}
	})
	return _DTKTraceTapLocalVFSTracePathsProducerClass
}

// GetDTKTraceTapLocalVFSTracePathsProducerClass returns the class object for DTKTraceTapLocalVFSTracePathsProducer.
func GetDTKTraceTapLocalVFSTracePathsProducerClass() DTKTraceTapLocalVFSTracePathsProducerClass {
	return getDTKTraceTapLocalVFSTracePathsProducerClass()
}

type DTKTraceTapLocalVFSTracePathsProducerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTKTraceTapLocalVFSTracePathsProducerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTKTraceTapLocalVFSTracePathsProducerClass) Alloc() DTKTraceTapLocalVFSTracePathsProducer {
	rv := objc.SendIfResponds[DTKTraceTapLocalVFSTracePathsProducer](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTKTraceTapLocalVFSTracePathsProducer._emitVFSDump]
//   - [DTKTraceTapLocalVFSTracePathsProducer.Pause]
//   - [DTKTraceTapLocalVFSTracePathsProducer.Start]
//   - [DTKTraceTapLocalVFSTracePathsProducer.Stop]
//   - [DTKTraceTapLocalVFSTracePathsProducer.Unpause]
type DTKTraceTapLocalVFSTracePathsProducer struct {
	objectivec.Object
}

// DTKTraceTapLocalVFSTracePathsProducerFromID constructs a [DTKTraceTapLocalVFSTracePathsProducer] from an objc.ID.
func DTKTraceTapLocalVFSTracePathsProducerFromID(id objc.ID) DTKTraceTapLocalVFSTracePathsProducer {
	return DTKTraceTapLocalVFSTracePathsProducer{objectivec.Object{ID: id}}
}

// Ensure DTKTraceTapLocalVFSTracePathsProducer implements IDTKTraceTapLocalVFSTracePathsProducer.
var _ IDTKTraceTapLocalVFSTracePathsProducer = DTKTraceTapLocalVFSTracePathsProducer{}

// An interface definition for the [DTKTraceTapLocalVFSTracePathsProducer] class.
//
// # Methods
//
//   - [IDTKTraceTapLocalVFSTracePathsProducer._emitVFSDump]
//   - [IDTKTraceTapLocalVFSTracePathsProducer.Pause]
//   - [IDTKTraceTapLocalVFSTracePathsProducer.Start]
//   - [IDTKTraceTapLocalVFSTracePathsProducer.Stop]
//   - [IDTKTraceTapLocalVFSTracePathsProducer.Unpause]
type IDTKTraceTapLocalVFSTracePathsProducer interface {
	objectivec.IObject

	// Topic: Methods

	_emitVFSDump()
	Pause()
	Start()
	Stop()
	Unpause()
}

// Init initializes the instance.
func (d DTKTraceTapLocalVFSTracePathsProducer) Init() DTKTraceTapLocalVFSTracePathsProducer {
	rv := objc.SendIfResponds[DTKTraceTapLocalVFSTracePathsProducer](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTKTraceTapLocalVFSTracePathsProducer) Autorelease() DTKTraceTapLocalVFSTracePathsProducer {
	rv := objc.SendIfResponds[DTKTraceTapLocalVFSTracePathsProducer](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTKTraceTapLocalVFSTracePathsProducer creates a new DTKTraceTapLocalVFSTracePathsProducer instance.
func NewDTKTraceTapLocalVFSTracePathsProducer() DTKTraceTapLocalVFSTracePathsProducer {
	class := getDTKTraceTapLocalVFSTracePathsProducerClass()
	rv := objc.SendIfResponds[DTKTraceTapLocalVFSTracePathsProducer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTKTraceTapLocalVFSTracePathsProducer) _emitVFSDump() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_emitVFSDump"))
}

// EmitVFSDump is an exported wrapper for the private method _emitVFSDump.
func (d DTKTraceTapLocalVFSTracePathsProducer) EmitVFSDump() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_emitVFSDump")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_emitVFSDump"}
		return err
	}
	d._emitVFSDump()
	return nil
}

// CanEmitVFSDump reports whether the receiver responds to the private selector _emitVFSDump.
func (d DTKTraceTapLocalVFSTracePathsProducer) CanEmitVFSDump() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_emitVFSDump"))
}
func (d DTKTraceTapLocalVFSTracePathsProducer) Pause() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("pause"))
}
func (d DTKTraceTapLocalVFSTracePathsProducer) Start() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("start"))
}
func (d DTKTraceTapLocalVFSTracePathsProducer) Stop() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("stop"))
}
func (d DTKTraceTapLocalVFSTracePathsProducer) Unpause() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("unpause"))
}

func (_DTKTraceTapLocalVFSTracePathsProducerClass DTKTraceTapLocalVFSTracePathsProducerClass) SupportsConfig(config objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DTKTraceTapLocalVFSTracePathsProducerClass.class), objc.Sel("supportsConfig:"), config)
	return rv
}
