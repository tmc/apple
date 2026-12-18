// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTCoreMLModelWriter] class.
var (
	_DTCoreMLModelWriterClass     DTCoreMLModelWriterClass
	_DTCoreMLModelWriterClassOnce sync.Once
)

func getDTCoreMLModelWriterClass() DTCoreMLModelWriterClass {
	_DTCoreMLModelWriterClassOnce.Do(func() {
		_DTCoreMLModelWriterClass = DTCoreMLModelWriterClass{class: objc.GetClass("_TtCO24DVTInstrumentsFoundation8DTCoreML11ModelWriter")}
	})
	return _DTCoreMLModelWriterClass
}

// GetDTCoreMLModelWriterClass returns the class object for _TtCO24DVTInstrumentsFoundation8DTCoreML11ModelWriter.
func GetDTCoreMLModelWriterClass() DTCoreMLModelWriterClass {
	return getDTCoreMLModelWriterClass()
}

type DTCoreMLModelWriterClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTCoreMLModelWriterClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTCoreMLModelWriterClass) Alloc() DTCoreMLModelWriter {
	rv := objc.SendIfResponds[DTCoreMLModelWriter](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DTCoreMLModelWriter struct {
	objectivec.Object
}

// DTCoreMLModelWriterFromID constructs a [DTCoreMLModelWriter] from an objc.ID.
func DTCoreMLModelWriterFromID(id objc.ID) DTCoreMLModelWriter {
	return DTCoreMLModelWriter{objectivec.Object{ID: id}}
}

// Ensure DTCoreMLModelWriter implements IDTCoreMLModelWriter.
var _ IDTCoreMLModelWriter = DTCoreMLModelWriter{}

// An interface definition for the [DTCoreMLModelWriter] class.
type IDTCoreMLModelWriter interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTCoreMLModelWriter) Autorelease() DTCoreMLModelWriter {
	rv := objc.SendIfResponds[DTCoreMLModelWriter](d.ID, objc.Sel("autorelease"))
	return rv
}
