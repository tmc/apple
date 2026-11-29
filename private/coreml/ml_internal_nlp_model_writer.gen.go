// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLInternalNLPModelWriter] class.
var (
	_MLInternalNLPModelWriterClass     MLInternalNLPModelWriterClass
	_MLInternalNLPModelWriterClassOnce sync.Once
)

func getMLInternalNLPModelWriterClass() MLInternalNLPModelWriterClass {
	_MLInternalNLPModelWriterClassOnce.Do(func() {
		_MLInternalNLPModelWriterClass = MLInternalNLPModelWriterClass{class: objc.GetClass("_MLInternalNLPModelWriter")}
	})
	return _MLInternalNLPModelWriterClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLInternalNLPModelWriterClass returns the class object for _MLInternalNLPModelWriter.
func GetMLInternalNLPModelWriterClass() MLInternalNLPModelWriterClass {
	return getMLInternalNLPModelWriterClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLInternalNLPModelWriterClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLInternalNLPModelWriterClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLInternalNLPModelWriterClass) Alloc() MLInternalNLPModelWriter {
	rv := objc.SendIfResponds[MLInternalNLPModelWriter](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type MLInternalNLPModelWriter struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLInternalNLPModelWriterFromID constructs a [MLInternalNLPModelWriter] from an objc.ID.
func MLInternalNLPModelWriterFromID(id objc.ID) MLInternalNLPModelWriter {
	return MLInternalNLPModelWriter{objectivec.Object{ID: id}}
}

// Ensure MLInternalNLPModelWriter implements IMLInternalNLPModelWriter.
var _ IMLInternalNLPModelWriter = MLInternalNLPModelWriter{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLInternalNLPModelWriter] class.
type IMLInternalNLPModelWriter interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLInternalNLPModelWriter) Init() MLInternalNLPModelWriter {
	rv := objc.SendIfResponds[MLInternalNLPModelWriter](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLInternalNLPModelWriter) Autorelease() MLInternalNLPModelWriter {
	rv := objc.SendIfResponds[MLInternalNLPModelWriter](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLInternalNLPModelWriter creates a new MLInternalNLPModelWriter instance.
func NewMLInternalNLPModelWriter() MLInternalNLPModelWriter {
	class := getMLInternalNLPModelWriterClass()
	rv := objc.SendIfResponds[MLInternalNLPModelWriter](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLInternalNLPModelWriterClass MLInternalNLPModelWriterClass) SaveCustomSentenceClassifierModelToURLModelDataStringInputNameClassnameNSError(url foundation.NSURL, data objectivec.IObject, name objectivec.IObject, classname objectivec.IObject, sError *objc.ID) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLInternalNLPModelWriterClass.class), objc.Sel("saveCustomSentenceClassifierModelToURL:modelData:stringInputName:classname:NSError:"), url, data, name, classname, unsafe.Pointer(sError))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLInternalNLPModelWriterClass MLInternalNLPModelWriterClass) SaveCustomSentenceModelToURLModelDataStringInputNameClassnameNSError(url foundation.NSURL, data objectivec.IObject, name objectivec.IObject, classname objectivec.IObject, sError *objc.ID) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLInternalNLPModelWriterClass.class), objc.Sel("saveCustomSentenceModelToURL:modelData:stringInputName:classname:NSError:"), url, data, name, classname, unsafe.Pointer(sError))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLInternalNLPModelWriterClass MLInternalNLPModelWriterClass) SaveCustomSequenceModelToURLModelDataStringInputNameClassnameNSError(url foundation.NSURL, data objectivec.IObject, name objectivec.IObject, classname objectivec.IObject, sError *objc.ID) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLInternalNLPModelWriterClass.class), objc.Sel("saveCustomSequenceModelToURL:modelData:stringInputName:classname:NSError:"), url, data, name, classname, unsafe.Pointer(sError))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLInternalNLPModelWriterClass MLInternalNLPModelWriterClass) SaveCustomWordTaggingModelToURLModelDataStringInputNameClassnameNSError(url foundation.NSURL, data objectivec.IObject, name objectivec.IObject, classname objectivec.IObject, sError *objc.ID) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLInternalNLPModelWriterClass.class), objc.Sel("saveCustomWordTaggingModelToURL:modelData:stringInputName:classname:NSError:"), url, data, name, classname, unsafe.Pointer(sError))
	return rv
}
