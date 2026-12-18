// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTCoreAIModelWriter] class.
var (
	_DTCoreAIModelWriterClass     DTCoreAIModelWriterClass
	_DTCoreAIModelWriterClassOnce sync.Once
)

func getDTCoreAIModelWriterClass() DTCoreAIModelWriterClass {
	_DTCoreAIModelWriterClassOnce.Do(func() {
		_DTCoreAIModelWriterClass = DTCoreAIModelWriterClass{class: objc.GetClass("_TtCO24DVTInstrumentsFoundation8DTCoreAI11ModelWriter")}
	})
	return _DTCoreAIModelWriterClass
}

// GetDTCoreAIModelWriterClass returns the class object for _TtCO24DVTInstrumentsFoundation8DTCoreAI11ModelWriter.
func GetDTCoreAIModelWriterClass() DTCoreAIModelWriterClass {
	return getDTCoreAIModelWriterClass()
}

type DTCoreAIModelWriterClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTCoreAIModelWriterClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTCoreAIModelWriterClass) Alloc() DTCoreAIModelWriter {
	rv := objc.SendIfResponds[DTCoreAIModelWriter](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DTCoreAIModelWriter struct {
	objectivec.Object
}

// DTCoreAIModelWriterFromID constructs a [DTCoreAIModelWriter] from an objc.ID.
func DTCoreAIModelWriterFromID(id objc.ID) DTCoreAIModelWriter {
	return DTCoreAIModelWriter{objectivec.Object{ID: id}}
}

// Ensure DTCoreAIModelWriter implements IDTCoreAIModelWriter.
var _ IDTCoreAIModelWriter = DTCoreAIModelWriter{}

// An interface definition for the [DTCoreAIModelWriter] class.
type IDTCoreAIModelWriter interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTCoreAIModelWriter) Autorelease() DTCoreAIModelWriter {
	rv := objc.SendIfResponds[DTCoreAIModelWriter](d.ID, objc.Sel("autorelease"))
	return rv
}
