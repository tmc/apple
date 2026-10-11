// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DVTInstrumentsFoundationModelWriter] class.
var (
	_DVTInstrumentsFoundationModelWriterClass     DVTInstrumentsFoundationModelWriterClass
	_DVTInstrumentsFoundationModelWriterClassOnce sync.Once
)

func getDVTInstrumentsFoundationModelWriterClass() DVTInstrumentsFoundationModelWriterClass {
	_DVTInstrumentsFoundationModelWriterClassOnce.Do(func() {
		_DVTInstrumentsFoundationModelWriterClass = DVTInstrumentsFoundationModelWriterClass{class: objc.GetClass("DVTInstrumentsFoundation.ModelWriter")}
	})
	return _DVTInstrumentsFoundationModelWriterClass
}

// GetDVTInstrumentsFoundationModelWriterClass returns the class object for DVTInstrumentsFoundation.ModelWriter.
func GetDVTInstrumentsFoundationModelWriterClass() DVTInstrumentsFoundationModelWriterClass {
	return getDVTInstrumentsFoundationModelWriterClass()
}

type DVTInstrumentsFoundationModelWriterClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DVTInstrumentsFoundationModelWriterClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DVTInstrumentsFoundationModelWriterClass) Alloc() DVTInstrumentsFoundationModelWriter {
	rv := objc.SendIfResponds[DVTInstrumentsFoundationModelWriter](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DVTInstrumentsFoundationModelWriter struct {
	objectivec.Object
}

// DVTInstrumentsFoundationModelWriterFromID constructs a [DVTInstrumentsFoundationModelWriter] from an objc.ID.
func DVTInstrumentsFoundationModelWriterFromID(id objc.ID) DVTInstrumentsFoundationModelWriter {
	return DVTInstrumentsFoundationModelWriter{objectivec.Object{ID: id}}
}

// Ensure DVTInstrumentsFoundationModelWriter implements IDVTInstrumentsFoundationModelWriter.
var _ IDVTInstrumentsFoundationModelWriter = DVTInstrumentsFoundationModelWriter{}

// An interface definition for the [DVTInstrumentsFoundationModelWriter] class.
type IDVTInstrumentsFoundationModelWriter interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DVTInstrumentsFoundationModelWriter) Autorelease() DVTInstrumentsFoundationModelWriter {
	rv := objc.SendIfResponds[DVTInstrumentsFoundationModelWriter](d.ID, objc.Sel("autorelease"))
	return rv
}
