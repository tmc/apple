// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTCPRemoteCache] class.
var (
	_DTCPRemoteCacheClass     DTCPRemoteCacheClass
	_DTCPRemoteCacheClassOnce sync.Once
)

func getDTCPRemoteCacheClass() DTCPRemoteCacheClass {
	_DTCPRemoteCacheClassOnce.Do(func() {
		_DTCPRemoteCacheClass = DTCPRemoteCacheClass{class: objc.GetClass("DTCPRemoteCache")}
	})
	return _DTCPRemoteCacheClass
}

// GetDTCPRemoteCacheClass returns the class object for DTCPRemoteCache.
func GetDTCPRemoteCacheClass() DTCPRemoteCacheClass {
	return getDTCPRemoteCacheClass()
}

type DTCPRemoteCacheClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTCPRemoteCacheClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTCPRemoteCacheClass) Alloc() DTCPRemoteCache {
	rv := objc.SendIfResponds[DTCPRemoteCache](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTCPRemoteCache._directoryForDevice]
//   - [DTCPRemoteCache._filePathForKindFileTypeDirectoryURL]
//   - [DTCPRemoteCache.AccessFileKindDeviceFileTypeBlock]
type DTCPRemoteCache struct {
	objectivec.Object
}

// DTCPRemoteCacheFromID constructs a [DTCPRemoteCache] from an objc.ID.
func DTCPRemoteCacheFromID(id objc.ID) DTCPRemoteCache {
	return DTCPRemoteCache{objectivec.Object{ID: id}}
}

// Ensure DTCPRemoteCache implements IDTCPRemoteCache.
var _ IDTCPRemoteCache = DTCPRemoteCache{}

// An interface definition for the [DTCPRemoteCache] class.
//
// # Methods
//
//   - [IDTCPRemoteCache._directoryForDevice]
//   - [IDTCPRemoteCache._filePathForKindFileTypeDirectoryURL]
//   - [IDTCPRemoteCache.AccessFileKindDeviceFileTypeBlock]
type IDTCPRemoteCache interface {
	objectivec.IObject

	// Topic: Methods

	_directoryForDevice(device objectivec.IObject) objectivec.IObject
	_filePathForKindFileTypeDirectoryURL(kind int64, type_ objectivec.IObject, url foundation.NSURL) objectivec.IObject
	AccessFileKindDeviceFileTypeBlock(kind int64, device objectivec.IObject, type_ objectivec.IObject, block VoidHandler) bool
}

// Init initializes the instance.
func (d DTCPRemoteCache) Init() DTCPRemoteCache {
	rv := objc.SendIfResponds[DTCPRemoteCache](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTCPRemoteCache) Autorelease() DTCPRemoteCache {
	rv := objc.SendIfResponds[DTCPRemoteCache](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTCPRemoteCache creates a new DTCPRemoteCache instance.
func NewDTCPRemoteCache() DTCPRemoteCache {
	class := getDTCPRemoteCacheClass()
	rv := objc.SendIfResponds[DTCPRemoteCache](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTCPRemoteCache) _directoryForDevice(device objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_directoryForDevice:"), device)
	return objectivec.Object{ID: rv}
}

// DirectoryForDevice is an exported wrapper for the private method _directoryForDevice.
func (d DTCPRemoteCache) DirectoryForDevice(device objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_directoryForDevice:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_directoryForDevice:"}
		return nil, err
	}
	return d._directoryForDevice(device), nil
}

// CanDirectoryForDevice reports whether the receiver responds to the private selector _directoryForDevice:.
func (d DTCPRemoteCache) CanDirectoryForDevice() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_directoryForDevice:"))
}
func (d DTCPRemoteCache) _filePathForKindFileTypeDirectoryURL(kind int64, type_ objectivec.IObject, url foundation.NSURL) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_filePathForKind:fileType:directoryURL:"), kind, type_, url)
	return objectivec.Object{ID: rv}
}

// FilePathForKindFileTypeDirectoryURL is an exported wrapper for the private method _filePathForKindFileTypeDirectoryURL.
func (d DTCPRemoteCache) FilePathForKindFileTypeDirectoryURL(kind int64, type_ objectivec.IObject, url foundation.NSURL) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_filePathForKind:fileType:directoryURL:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_filePathForKind:fileType:directoryURL:"}
		return nil, err
	}
	return d._filePathForKindFileTypeDirectoryURL(kind, type_, url), nil
}

// CanFilePathForKindFileTypeDirectoryURL reports whether the receiver responds to the private selector _filePathForKind:fileType:directoryURL:.
func (d DTCPRemoteCache) CanFilePathForKindFileTypeDirectoryURL() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_filePathForKind:fileType:directoryURL:"))
}
func (d DTCPRemoteCache) AccessFileKindDeviceFileTypeBlock(kind int64, device objectivec.IObject, type_ objectivec.IObject, block VoidHandler) bool {
	_block3, _cleanup3 := NewVoidBlock(block)
	defer _cleanup3()
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("accessFileKind:device:fileType:block:"), kind, device, type_, _block3)
	return rv
}

func (_DTCPRemoteCacheClass DTCPRemoteCacheClass) KindToString(string_ int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTCPRemoteCacheClass.class), objc.Sel("kindToString:"), string_)
	return objectivec.Object{ID: rv}
}
func (_DTCPRemoteCacheClass DTCPRemoteCacheClass) SharedDTCPRemoteCache() DTCPRemoteCache {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTCPRemoteCacheClass.class), objc.Sel("sharedDTCPRemoteCache"))
	return DTCPRemoteCacheFromID(rv)
}

// AccessFileKindDeviceFileTypeBlockSync is a synchronous wrapper around [DTCPRemoteCache.AccessFileKindDeviceFileTypeBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTCPRemoteCache) AccessFileKindDeviceFileTypeBlockSync(ctx context.Context, kind int64, device objectivec.IObject, type_ objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	d.AccessFileKindDeviceFileTypeBlock(kind, device, type_, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
