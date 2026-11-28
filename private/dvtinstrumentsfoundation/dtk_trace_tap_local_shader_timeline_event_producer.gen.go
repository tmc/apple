// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTKTraceTapLocalShaderTimelineEventProducer] class.
var (
	_DTKTraceTapLocalShaderTimelineEventProducerClass     DTKTraceTapLocalShaderTimelineEventProducerClass
	_DTKTraceTapLocalShaderTimelineEventProducerClassOnce sync.Once
)

func getDTKTraceTapLocalShaderTimelineEventProducerClass() DTKTraceTapLocalShaderTimelineEventProducerClass {
	_DTKTraceTapLocalShaderTimelineEventProducerClassOnce.Do(func() {
		_DTKTraceTapLocalShaderTimelineEventProducerClass = DTKTraceTapLocalShaderTimelineEventProducerClass{class: objc.GetClass("DTKTraceTapLocalShaderTimelineEventProducer")}
	})
	return _DTKTraceTapLocalShaderTimelineEventProducerClass
}

// GetDTKTraceTapLocalShaderTimelineEventProducerClass returns the class object for DTKTraceTapLocalShaderTimelineEventProducer.
func GetDTKTraceTapLocalShaderTimelineEventProducerClass() DTKTraceTapLocalShaderTimelineEventProducerClass {
	return getDTKTraceTapLocalShaderTimelineEventProducerClass()
}

type DTKTraceTapLocalShaderTimelineEventProducerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTKTraceTapLocalShaderTimelineEventProducerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTKTraceTapLocalShaderTimelineEventProducerClass) Alloc() DTKTraceTapLocalShaderTimelineEventProducer {
	rv := objc.SendIfResponds[DTKTraceTapLocalShaderTimelineEventProducer](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTKTraceTapLocalShaderTimelineEventProducer._notifyShaderBinaryInfo]
//   - [DTKTraceTapLocalShaderTimelineEventProducer.Pause]
//   - [DTKTraceTapLocalShaderTimelineEventProducer.Start]
//   - [DTKTraceTapLocalShaderTimelineEventProducer.Stop]
//   - [DTKTraceTapLocalShaderTimelineEventProducer.Unpause]
type DTKTraceTapLocalShaderTimelineEventProducer struct {
	objectivec.Object
}

// DTKTraceTapLocalShaderTimelineEventProducerFromID constructs a [DTKTraceTapLocalShaderTimelineEventProducer] from an objc.ID.
func DTKTraceTapLocalShaderTimelineEventProducerFromID(id objc.ID) DTKTraceTapLocalShaderTimelineEventProducer {
	return DTKTraceTapLocalShaderTimelineEventProducer{objectivec.Object{ID: id}}
}

// Ensure DTKTraceTapLocalShaderTimelineEventProducer implements IDTKTraceTapLocalShaderTimelineEventProducer.
var _ IDTKTraceTapLocalShaderTimelineEventProducer = DTKTraceTapLocalShaderTimelineEventProducer{}

// An interface definition for the [DTKTraceTapLocalShaderTimelineEventProducer] class.
//
// # Methods
//
//   - [IDTKTraceTapLocalShaderTimelineEventProducer._notifyShaderBinaryInfo]
//   - [IDTKTraceTapLocalShaderTimelineEventProducer.Pause]
//   - [IDTKTraceTapLocalShaderTimelineEventProducer.Start]
//   - [IDTKTraceTapLocalShaderTimelineEventProducer.Stop]
//   - [IDTKTraceTapLocalShaderTimelineEventProducer.Unpause]
type IDTKTraceTapLocalShaderTimelineEventProducer interface {
	objectivec.IObject

	// Topic: Methods

	_notifyShaderBinaryInfo()
	Pause()
	Start()
	Stop()
	Unpause()
}

// Init initializes the instance.
func (d DTKTraceTapLocalShaderTimelineEventProducer) Init() DTKTraceTapLocalShaderTimelineEventProducer {
	rv := objc.SendIfResponds[DTKTraceTapLocalShaderTimelineEventProducer](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTKTraceTapLocalShaderTimelineEventProducer) Autorelease() DTKTraceTapLocalShaderTimelineEventProducer {
	rv := objc.SendIfResponds[DTKTraceTapLocalShaderTimelineEventProducer](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTKTraceTapLocalShaderTimelineEventProducer creates a new DTKTraceTapLocalShaderTimelineEventProducer instance.
func NewDTKTraceTapLocalShaderTimelineEventProducer() DTKTraceTapLocalShaderTimelineEventProducer {
	class := getDTKTraceTapLocalShaderTimelineEventProducerClass()
	rv := objc.SendIfResponds[DTKTraceTapLocalShaderTimelineEventProducer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTKTraceTapLocalShaderTimelineEventProducer) _notifyShaderBinaryInfo() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_notifyShaderBinaryInfo"))
}

// NotifyShaderBinaryInfo is an exported wrapper for the private method _notifyShaderBinaryInfo.
func (d DTKTraceTapLocalShaderTimelineEventProducer) NotifyShaderBinaryInfo() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_notifyShaderBinaryInfo")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_notifyShaderBinaryInfo"}
		return err
	}
	d._notifyShaderBinaryInfo()
	return nil
}

// CanNotifyShaderBinaryInfo reports whether the receiver responds to the private selector _notifyShaderBinaryInfo.
func (d DTKTraceTapLocalShaderTimelineEventProducer) CanNotifyShaderBinaryInfo() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_notifyShaderBinaryInfo"))
}
func (d DTKTraceTapLocalShaderTimelineEventProducer) Pause() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("pause"))
}
func (d DTKTraceTapLocalShaderTimelineEventProducer) Start() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("start"))
}
func (d DTKTraceTapLocalShaderTimelineEventProducer) Stop() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("stop"))
}
func (d DTKTraceTapLocalShaderTimelineEventProducer) Unpause() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("unpause"))
}

func (_DTKTraceTapLocalShaderTimelineEventProducerClass DTKTraceTapLocalShaderTimelineEventProducerClass) SupportsConfig(config objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DTKTraceTapLocalShaderTimelineEventProducerClass.class), objc.Sel("supportsConfig:"), config)
	return rv
}
