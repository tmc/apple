// Code generated from Apple documentation for ktrace. DO NOT EDIT.

package ktrace

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/kernel"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [KtraceLoggingDataSource] class.
var (
	_KtraceLoggingDataSourceClass     KtraceLoggingDataSourceClass
	_KtraceLoggingDataSourceClassOnce sync.Once
)

func getKtraceLoggingDataSourceClass() KtraceLoggingDataSourceClass {
	_KtraceLoggingDataSourceClassOnce.Do(func() {
		_KtraceLoggingDataSourceClass = KtraceLoggingDataSourceClass{class: objc.GetClass("KtraceLoggingDataSource")}
	})
	return _KtraceLoggingDataSourceClass
}

// GetKtraceLoggingDataSourceClass returns the class object for KtraceLoggingDataSource.
func GetKtraceLoggingDataSourceClass() KtraceLoggingDataSourceClass {
	return getKtraceLoggingDataSourceClass()
}

type KtraceLoggingDataSourceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (kc KtraceLoggingDataSourceClass) Class() objc.Class {
	return kc.class
}

// Alloc allocates memory for a new instance of the class.
func (kc KtraceLoggingDataSourceClass) Alloc() KtraceLoggingDataSource {
	rv := objc.SendIfResponds[KtraceLoggingDataSource](objc.ID(kc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [KtraceLoggingDataSource.Dealloc]
//   - [KtraceLoggingDataSource.MetadataChunk]
//   - [KtraceLoggingDataSource.NextEventDataChunk]
//   - [KtraceLoggingDataSource.InitWithKtraceFile]
//   - [KtraceLoggingDataSource._ktfile]
//   - [KtraceLoggingDataSource.Set_ktfile]
//   - [KtraceLoggingDataSource._metadata]
//   - [KtraceLoggingDataSource.Set_metadata]
//   - [KtraceLoggingDataSource._nextChunk]
//   - [KtraceLoggingDataSource.Set_nextChunk]
//   - [KtraceLoggingDataSource._skipFirst]
//   - [KtraceLoggingDataSource.Set_skipFirst]
type KtraceLoggingDataSource struct {
	objectivec.Object
}

// KtraceLoggingDataSourceFromID constructs a [KtraceLoggingDataSource] from an objc.ID.
func KtraceLoggingDataSourceFromID(id objc.ID) KtraceLoggingDataSource {
	return KtraceLoggingDataSource{objectivec.Object{ID: id}}
}

// Ensure KtraceLoggingDataSource implements IKtraceLoggingDataSource.
var _ IKtraceLoggingDataSource = KtraceLoggingDataSource{}

// An interface definition for the [KtraceLoggingDataSource] class.
//
// # Methods
//
//   - [IKtraceLoggingDataSource.Dealloc]
//   - [IKtraceLoggingDataSource.MetadataChunk]
//   - [IKtraceLoggingDataSource.NextEventDataChunk]
//   - [IKtraceLoggingDataSource.InitWithKtraceFile]
//   - [IKtraceLoggingDataSource._ktfile]
//   - [IKtraceLoggingDataSource.Set_ktfile]
//   - [IKtraceLoggingDataSource._metadata]
//   - [IKtraceLoggingDataSource.Set_metadata]
//   - [IKtraceLoggingDataSource._nextChunk]
//   - [IKtraceLoggingDataSource.Set_nextChunk]
//   - [IKtraceLoggingDataSource._skipFirst]
//   - [IKtraceLoggingDataSource.Set_skipFirst]
type IKtraceLoggingDataSource interface {
	objectivec.IObject

	// Topic: Methods

	Dealloc()
	MetadataChunk() objectivec.IObject
	NextEventDataChunk() objectivec.IObject
	InitWithKtraceFile(file *kernel.ID) KtraceLoggingDataSource
	_ktfile() string
	Set_ktfile(value string)
	_metadata() foundation.NSData
	Set_metadata(value foundation.NSData)
	_nextChunk() unsafe.Pointer
	Set_nextChunk(value unsafe.Pointer)
	_skipFirst() bool
	Set_skipFirst(value bool)
}

// Init initializes the instance.
func (k KtraceLoggingDataSource) Init() KtraceLoggingDataSource {
	rv := objc.SendIfResponds[KtraceLoggingDataSource](k.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (k KtraceLoggingDataSource) Autorelease() KtraceLoggingDataSource {
	rv := objc.SendIfResponds[KtraceLoggingDataSource](k.ID, objc.Sel("autorelease"))
	return rv
}

// NewKtraceLoggingDataSource creates a new KtraceLoggingDataSource instance.
func NewKtraceLoggingDataSource() KtraceLoggingDataSource {
	class := getKtraceLoggingDataSourceClass()
	rv := objc.SendIfResponds[KtraceLoggingDataSource](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewKtraceLoggingDataSourceWithKtraceFile(file *kernel.ID) KtraceLoggingDataSource {
	instance := getKtraceLoggingDataSourceClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithKtraceFile:"), unsafe.Pointer(file))
	return KtraceLoggingDataSourceFromID(rv)
}

func (k KtraceLoggingDataSource) Dealloc() {
	objc.SendIfResponds[objc.ID](k.ID, objc.Sel("dealloc"))
}
func (k KtraceLoggingDataSource) MetadataChunk() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](k.ID, objc.Sel("metadataChunk"))
	return objectivec.Object{ID: rv}
}
func (k KtraceLoggingDataSource) NextEventDataChunk() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](k.ID, objc.Sel("nextEventDataChunk"))
	return objectivec.Object{ID: rv}
}
func (k KtraceLoggingDataSource) InitWithKtraceFile(file *kernel.ID) KtraceLoggingDataSource {
	rv := objc.SendIfResponds[KtraceLoggingDataSource](k.ID, objc.Sel("initWithKtraceFile:"), unsafe.Pointer(file))
	return rv
}

func (k KtraceLoggingDataSource) _ktfile() string {
	rv := objc.SendIfResponds[*byte](k.ID, objc.Sel("_ktfile"))
	return objc.GoString(rv)
}

// CanKtfile reports whether the receiver responds to the private selector _ktfile.
func (k KtraceLoggingDataSource) CanKtfile() bool {
	return objc.RespondsToSelector(k.ID, objc.Sel("_ktfile"))
}

// Ktfile is an exported wrapper for the private property _ktfile.
func (k KtraceLoggingDataSource) Ktfile() (string, error) {
	if !objc.RespondsToSelector(k.ID, objc.Sel("_ktfile")) {
		return "", &objc.UnrecognizedSelectorError{Selector: "_ktfile"}
	}
	return k._ktfile(), nil
}
func (k KtraceLoggingDataSource) Set_ktfile(value string) {
	objc.SendIfResponds[struct{}](k.ID, objc.Sel("set_ktfile:"), objc.String(value))
}
func (k KtraceLoggingDataSource) _metadata() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](k.ID, objc.Sel("_metadata"))
	return foundation.NSDataFromID(objc.ID(rv))
}

// CanMetadata reports whether the receiver responds to the private selector _metadata.
func (k KtraceLoggingDataSource) CanMetadata() bool {
	return objc.RespondsToSelector(k.ID, objc.Sel("_metadata"))
}

// Metadata is an exported wrapper for the private property _metadata.
func (k KtraceLoggingDataSource) Metadata() (foundation.NSData, error) {
	if !objc.RespondsToSelector(k.ID, objc.Sel("_metadata")) {
		return foundation.NSData{}, &objc.UnrecognizedSelectorError{Selector: "_metadata"}
	}
	return k._metadata(), nil
}
func (k KtraceLoggingDataSource) Set_metadata(value foundation.NSData) {
	objc.SendIfResponds[struct{}](k.ID, objc.Sel("set_metadata:"), value)
}
func (k KtraceLoggingDataSource) _nextChunk() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](k.ID, objc.Sel("_nextChunk"))
	return rv
}

// CanNextChunk reports whether the receiver responds to the private selector _nextChunk.
func (k KtraceLoggingDataSource) CanNextChunk() bool {
	return objc.RespondsToSelector(k.ID, objc.Sel("_nextChunk"))
}

// NextChunk is an exported wrapper for the private property _nextChunk.
func (k KtraceLoggingDataSource) NextChunk() (unsafe.Pointer, error) {
	if !objc.RespondsToSelector(k.ID, objc.Sel("_nextChunk")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_nextChunk"}
	}
	return k._nextChunk(), nil
}
func (k KtraceLoggingDataSource) Set_nextChunk(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](k.ID, objc.Sel("set_nextChunk:"), value)
}
func (k KtraceLoggingDataSource) _skipFirst() bool {
	rv := objc.SendIfResponds[bool](k.ID, objc.Sel("_skipFirst"))
	return rv
}

// CanSkipFirst reports whether the receiver responds to the private selector _skipFirst.
func (k KtraceLoggingDataSource) CanSkipFirst() bool {
	return objc.RespondsToSelector(k.ID, objc.Sel("_skipFirst"))
}

// SkipFirst is an exported wrapper for the private property _skipFirst.
func (k KtraceLoggingDataSource) SkipFirst() (bool, error) {
	if !objc.RespondsToSelector(k.ID, objc.Sel("_skipFirst")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_skipFirst"}
	}
	return k._skipFirst(), nil
}
func (k KtraceLoggingDataSource) Set_skipFirst(value bool) {
	objc.SendIfResponds[struct{}](k.ID, objc.Sel("set_skipFirst:"), value)
}
