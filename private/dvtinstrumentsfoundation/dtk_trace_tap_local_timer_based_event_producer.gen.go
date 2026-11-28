// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTKTraceTapLocalTimerBasedEventProducer] class.
var (
	_DTKTraceTapLocalTimerBasedEventProducerClass     DTKTraceTapLocalTimerBasedEventProducerClass
	_DTKTraceTapLocalTimerBasedEventProducerClassOnce sync.Once
)

func getDTKTraceTapLocalTimerBasedEventProducerClass() DTKTraceTapLocalTimerBasedEventProducerClass {
	_DTKTraceTapLocalTimerBasedEventProducerClassOnce.Do(func() {
		_DTKTraceTapLocalTimerBasedEventProducerClass = DTKTraceTapLocalTimerBasedEventProducerClass{class: objc.GetClass("DTKTraceTapLocalTimerBasedEventProducer")}
	})
	return _DTKTraceTapLocalTimerBasedEventProducerClass
}

// GetDTKTraceTapLocalTimerBasedEventProducerClass returns the class object for DTKTraceTapLocalTimerBasedEventProducer.
func GetDTKTraceTapLocalTimerBasedEventProducerClass() DTKTraceTapLocalTimerBasedEventProducerClass {
	return getDTKTraceTapLocalTimerBasedEventProducerClass()
}

type DTKTraceTapLocalTimerBasedEventProducerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTKTraceTapLocalTimerBasedEventProducerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTKTraceTapLocalTimerBasedEventProducerClass) Alloc() DTKTraceTapLocalTimerBasedEventProducer {
	rv := objc.SendIfResponds[DTKTraceTapLocalTimerBasedEventProducer](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTKTraceTapLocalTimerBasedEventProducer._emitThermalStateCurrentState]
//   - [DTKTraceTapLocalTimerBasedEventProducer._processInfoThermalStateToCLTMPressureLevel]
//   - [DTKTraceTapLocalTimerBasedEventProducer.Pause]
//   - [DTKTraceTapLocalTimerBasedEventProducer.Start]
//   - [DTKTraceTapLocalTimerBasedEventProducer.Stop]
//   - [DTKTraceTapLocalTimerBasedEventProducer.Unpause]
type DTKTraceTapLocalTimerBasedEventProducer struct {
	objectivec.Object
}

// DTKTraceTapLocalTimerBasedEventProducerFromID constructs a [DTKTraceTapLocalTimerBasedEventProducer] from an objc.ID.
func DTKTraceTapLocalTimerBasedEventProducerFromID(id objc.ID) DTKTraceTapLocalTimerBasedEventProducer {
	return DTKTraceTapLocalTimerBasedEventProducer{objectivec.Object{ID: id}}
}

// Ensure DTKTraceTapLocalTimerBasedEventProducer implements IDTKTraceTapLocalTimerBasedEventProducer.
var _ IDTKTraceTapLocalTimerBasedEventProducer = DTKTraceTapLocalTimerBasedEventProducer{}

// An interface definition for the [DTKTraceTapLocalTimerBasedEventProducer] class.
//
// # Methods
//
//   - [IDTKTraceTapLocalTimerBasedEventProducer._emitThermalStateCurrentState]
//   - [IDTKTraceTapLocalTimerBasedEventProducer._processInfoThermalStateToCLTMPressureLevel]
//   - [IDTKTraceTapLocalTimerBasedEventProducer.Pause]
//   - [IDTKTraceTapLocalTimerBasedEventProducer.Start]
//   - [IDTKTraceTapLocalTimerBasedEventProducer.Stop]
//   - [IDTKTraceTapLocalTimerBasedEventProducer.Unpause]
type IDTKTraceTapLocalTimerBasedEventProducer interface {
	objectivec.IObject

	// Topic: Methods

	_emitThermalStateCurrentState(state int64, state2 int64)
	_processInfoThermalStateToCLTMPressureLevel(level int64) uint64
	Pause()
	Start()
	Stop()
	Unpause()
}

// Init initializes the instance.
func (d DTKTraceTapLocalTimerBasedEventProducer) Init() DTKTraceTapLocalTimerBasedEventProducer {
	rv := objc.SendIfResponds[DTKTraceTapLocalTimerBasedEventProducer](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTKTraceTapLocalTimerBasedEventProducer) Autorelease() DTKTraceTapLocalTimerBasedEventProducer {
	rv := objc.SendIfResponds[DTKTraceTapLocalTimerBasedEventProducer](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTKTraceTapLocalTimerBasedEventProducer creates a new DTKTraceTapLocalTimerBasedEventProducer instance.
func NewDTKTraceTapLocalTimerBasedEventProducer() DTKTraceTapLocalTimerBasedEventProducer {
	class := getDTKTraceTapLocalTimerBasedEventProducerClass()
	rv := objc.SendIfResponds[DTKTraceTapLocalTimerBasedEventProducer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTKTraceTapLocalTimerBasedEventProducer) _emitThermalStateCurrentState(state int64, state2 int64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_emitThermalState:currentState:"), state, state2)
}

// EmitThermalStateCurrentState is an exported wrapper for the private method _emitThermalStateCurrentState.
func (d DTKTraceTapLocalTimerBasedEventProducer) EmitThermalStateCurrentState(state int64, state2 int64) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_emitThermalState:currentState:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_emitThermalState:currentState:"}
		return err
	}
	d._emitThermalStateCurrentState(state, state2)
	return nil
}

// CanEmitThermalStateCurrentState reports whether the receiver responds to the private selector _emitThermalState:currentState:.
func (d DTKTraceTapLocalTimerBasedEventProducer) CanEmitThermalStateCurrentState() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_emitThermalState:currentState:"))
}
func (d DTKTraceTapLocalTimerBasedEventProducer) _processInfoThermalStateToCLTMPressureLevel(level int64) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("_processInfoThermalStateToCLTMPressureLevel:"), level)
	return rv
}

// ProcessInfoThermalStateToCLTMPressureLevel is an exported wrapper for the private method _processInfoThermalStateToCLTMPressureLevel.
func (d DTKTraceTapLocalTimerBasedEventProducer) ProcessInfoThermalStateToCLTMPressureLevel(level int64) (uint64, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_processInfoThermalStateToCLTMPressureLevel:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processInfoThermalStateToCLTMPressureLevel:"}
		return 0, err
	}
	return d._processInfoThermalStateToCLTMPressureLevel(level), nil
}

// CanProcessInfoThermalStateToCLTMPressureLevel reports whether the receiver responds to the private selector _processInfoThermalStateToCLTMPressureLevel:.
func (d DTKTraceTapLocalTimerBasedEventProducer) CanProcessInfoThermalStateToCLTMPressureLevel() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_processInfoThermalStateToCLTMPressureLevel:"))
}
func (d DTKTraceTapLocalTimerBasedEventProducer) Pause() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("pause"))
}
func (d DTKTraceTapLocalTimerBasedEventProducer) Start() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("start"))
}
func (d DTKTraceTapLocalTimerBasedEventProducer) Stop() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("stop"))
}
func (d DTKTraceTapLocalTimerBasedEventProducer) Unpause() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("unpause"))
}

func (_DTKTraceTapLocalTimerBasedEventProducerClass DTKTraceTapLocalTimerBasedEventProducerClass) SupportsConfig(config objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DTKTraceTapLocalTimerBasedEventProducerClass.class), objc.Sel("supportsConfig:"), config)
	return rv
}
