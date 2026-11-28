// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTFileTransferRecord] class.
var (
	_DTFileTransferRecordClass     DTFileTransferRecordClass
	_DTFileTransferRecordClassOnce sync.Once
)

func getDTFileTransferRecordClass() DTFileTransferRecordClass {
	_DTFileTransferRecordClassOnce.Do(func() {
		_DTFileTransferRecordClass = DTFileTransferRecordClass{class: objc.GetClass("DTFileTransferRecord")}
	})
	return _DTFileTransferRecordClass
}

// GetDTFileTransferRecordClass returns the class object for DTFileTransferRecord.
func GetDTFileTransferRecordClass() DTFileTransferRecordClass {
	return getDTFileTransferRecordClass()
}

type DTFileTransferRecordClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTFileTransferRecordClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTFileTransferRecordClass) Alloc() DTFileTransferRecord {
	rv := objc.SendIfResponds[DTFileTransferRecord](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTFileTransferRecord.CloseFileTransfer]
//   - [DTFileTransferRecord.DestinationDirectoryURLToRemoveOnDealloc]
//   - [DTFileTransferRecord.SetDestinationDirectoryURLToRemoveOnDealloc]
//   - [DTFileTransferRecord.DestinationURL]
//   - [DTFileTransferRecord.SetDestinationURL]
//   - [DTFileTransferRecord.IsTransferOpen]
//   - [DTFileTransferRecord.WriteHandle]
//   - [DTFileTransferRecord.SetWriteHandle]
type DTFileTransferRecord struct {
	objectivec.Object
}

// DTFileTransferRecordFromID constructs a [DTFileTransferRecord] from an objc.ID.
func DTFileTransferRecordFromID(id objc.ID) DTFileTransferRecord {
	return DTFileTransferRecord{objectivec.Object{ID: id}}
}

// Ensure DTFileTransferRecord implements IDTFileTransferRecord.
var _ IDTFileTransferRecord = DTFileTransferRecord{}

// An interface definition for the [DTFileTransferRecord] class.
//
// # Methods
//
//   - [IDTFileTransferRecord.CloseFileTransfer]
//   - [IDTFileTransferRecord.DestinationDirectoryURLToRemoveOnDealloc]
//   - [IDTFileTransferRecord.SetDestinationDirectoryURLToRemoveOnDealloc]
//   - [IDTFileTransferRecord.DestinationURL]
//   - [IDTFileTransferRecord.SetDestinationURL]
//   - [IDTFileTransferRecord.IsTransferOpen]
//   - [IDTFileTransferRecord.WriteHandle]
//   - [IDTFileTransferRecord.SetWriteHandle]
type IDTFileTransferRecord interface {
	objectivec.IObject

	// Topic: Methods

	CloseFileTransfer()
	DestinationDirectoryURLToRemoveOnDealloc() foundation.NSURL
	SetDestinationDirectoryURLToRemoveOnDealloc(value foundation.NSURL)
	DestinationURL() foundation.NSURL
	SetDestinationURL(value foundation.NSURL)
	IsTransferOpen() bool
	WriteHandle() foundation.FileHandle
	SetWriteHandle(value foundation.FileHandle)
}

// Init initializes the instance.
func (d DTFileTransferRecord) Init() DTFileTransferRecord {
	rv := objc.SendIfResponds[DTFileTransferRecord](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTFileTransferRecord) Autorelease() DTFileTransferRecord {
	rv := objc.SendIfResponds[DTFileTransferRecord](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTFileTransferRecord creates a new DTFileTransferRecord instance.
func NewDTFileTransferRecord() DTFileTransferRecord {
	class := getDTFileTransferRecordClass()
	rv := objc.SendIfResponds[DTFileTransferRecord](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTFileTransferRecord) CloseFileTransfer() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("closeFileTransfer"))
}

func (d DTFileTransferRecord) DestinationDirectoryURLToRemoveOnDealloc() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("destinationDirectoryURLToRemoveOnDealloc"))
	return foundation.NSURLFromID(objc.ID(rv))
}
func (d DTFileTransferRecord) SetDestinationDirectoryURLToRemoveOnDealloc(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDestinationDirectoryURLToRemoveOnDealloc:"), value)
}
func (d DTFileTransferRecord) DestinationURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("destinationURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}
func (d DTFileTransferRecord) SetDestinationURL(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDestinationURL:"), value)
}
func (d DTFileTransferRecord) IsTransferOpen() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isTransferOpen"))
	return rv
}
func (d DTFileTransferRecord) WriteHandle() foundation.FileHandle {
	rv := objc.SendIfResponds[foundation.NSFileHandle](d.ID, objc.Sel("writeHandle"))
	return foundation.FileHandle(rv)
}
func (d DTFileTransferRecord) SetWriteHandle(value foundation.FileHandle) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setWriteHandle:"), value)
}
