// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DvtVMUTaskStackLogReader] class.
var (
	_DvtVMUTaskStackLogReaderClass     DvtVMUTaskStackLogReaderClass
	_DvtVMUTaskStackLogReaderClassOnce sync.Once
)

func getDvtVMUTaskStackLogReaderClass() DvtVMUTaskStackLogReaderClass {
	_DvtVMUTaskStackLogReaderClassOnce.Do(func() {
		_DvtVMUTaskStackLogReaderClass = DvtVMUTaskStackLogReaderClass{class: objc.GetClass("DVT_VMUTaskStackLogReader")}
	})
	return _DvtVMUTaskStackLogReaderClass
}

// GetDvtVMUTaskStackLogReaderClass returns the class object for DVT_VMUTaskStackLogReader.
func GetDvtVMUTaskStackLogReaderClass() DvtVMUTaskStackLogReaderClass {
	return getDvtVMUTaskStackLogReaderClass()
}

type DvtVMUTaskStackLogReaderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUTaskStackLogReaderClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUTaskStackLogReaderClass) Alloc() DvtVMUTaskStackLogReader {
	rv := objc.SendIfResponds[DvtVMUTaskStackLogReader](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUTaskStackLogReader.Dealloc]
//   - [DvtVMUTaskStackLogReader.LiteMSLPayloadforMallocAddressSize]
//   - [DvtVMUTaskStackLogReader.LiteMSLPayloadforVMregionAddress]
//   - [DvtVMUTaskStackLogReader.InitWithTask]
//   - [DvtVMUTaskStackLogReader.InitWithTaskSymbolicator]
//   - [DvtVMUTaskStackLogReader.Scanner]
//   - [DvtVMUTaskStackLogReader.SetScanner]
type DvtVMUTaskStackLogReader struct {
	DvtVMUStackLogReaderBase
}

// DvtVMUTaskStackLogReaderFromID constructs a [DvtVMUTaskStackLogReader] from an objc.ID.
func DvtVMUTaskStackLogReaderFromID(id objc.ID) DvtVMUTaskStackLogReader {
	return DvtVMUTaskStackLogReader{DvtVMUStackLogReaderBase: DvtVMUStackLogReaderBaseFromID(id)}
}

// DVT_VMUTaskStackLogReaderFromID is an alias for [DvtVMUTaskStackLogReaderFromID] for cross-framework compatibility.
func DVT_VMUTaskStackLogReaderFromID(id objc.ID) DvtVMUTaskStackLogReader {
	return DvtVMUTaskStackLogReaderFromID(id)
}

// Ensure DvtVMUTaskStackLogReader implements IDvtVMUTaskStackLogReader.
var _ IDvtVMUTaskStackLogReader = DvtVMUTaskStackLogReader{}

// An interface definition for the [DvtVMUTaskStackLogReader] class.
//
// # Methods
//
//   - [IDvtVMUTaskStackLogReader.Dealloc]
//   - [IDvtVMUTaskStackLogReader.LiteMSLPayloadforMallocAddressSize]
//   - [IDvtVMUTaskStackLogReader.LiteMSLPayloadforVMregionAddress]
//   - [IDvtVMUTaskStackLogReader.InitWithTask]
//   - [IDvtVMUTaskStackLogReader.InitWithTaskSymbolicator]
//   - [IDvtVMUTaskStackLogReader.Scanner]
//   - [IDvtVMUTaskStackLogReader.SetScanner]
type IDvtVMUTaskStackLogReader interface {
	IDvtVMUStackLogReaderBase

	// Topic: Methods

	Dealloc()
	LiteMSLPayloadforMallocAddressSize(address uint64, size uint64) unsafe.Pointer
	LiteMSLPayloadforVMregionAddress(address uint64) unsafe.Pointer
	InitWithTask(task uint32) DvtVMUTaskStackLogReader
	InitWithTaskSymbolicator(task uint32, symbolicator unsafe.Pointer) DvtVMUTaskStackLogReader
	Scanner() IDvtVMUTaskMemoryScanner
	SetScanner(value IDvtVMUTaskMemoryScanner)
}

// Init initializes the instance.
func (d DvtVMUTaskStackLogReader) Init() DvtVMUTaskStackLogReader {
	rv := objc.SendIfResponds[DvtVMUTaskStackLogReader](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUTaskStackLogReader) Autorelease() DvtVMUTaskStackLogReader {
	rv := objc.SendIfResponds[DvtVMUTaskStackLogReader](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUTaskStackLogReader creates a new DvtVMUTaskStackLogReader instance.
func NewDvtVMUTaskStackLogReader() DvtVMUTaskStackLogReader {
	class := getDvtVMUTaskStackLogReaderClass()
	rv := objc.SendIfResponds[DvtVMUTaskStackLogReader](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVT_VMUTaskStackLogReaderWithTask(task uint32) DvtVMUTaskStackLogReader {
	instance := getDvtVMUTaskStackLogReaderClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:"), task)
	return DvtVMUTaskStackLogReaderFromID(rv)
}

func NewDVT_VMUTaskStackLogReaderWithTaskSymbolicator(task uint32, symbolicator unsafe.Pointer) DvtVMUTaskStackLogReader {
	instance := getDvtVMUTaskStackLogReaderClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:symbolicator:"), task, symbolicator)
	return DvtVMUTaskStackLogReaderFromID(rv)
}

func (d DvtVMUTaskStackLogReader) Dealloc() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dealloc"))
}
func (d DvtVMUTaskStackLogReader) LiteMSLPayloadforMallocAddressSize(address uint64, size uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("liteMSLPayloadforMallocAddress:size:"), address, size)
	return rv
}
func (d DvtVMUTaskStackLogReader) LiteMSLPayloadforVMregionAddress(address uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("liteMSLPayloadforVMregionAddress:"), address)
	return rv
}
func (d DvtVMUTaskStackLogReader) InitWithTask(task uint32) DvtVMUTaskStackLogReader {
	rv := objc.SendIfResponds[DvtVMUTaskStackLogReader](d.ID, objc.Sel("initWithTask:"), task)
	return rv
}
func (d DvtVMUTaskStackLogReader) InitWithTaskSymbolicator(task uint32, symbolicator unsafe.Pointer) DvtVMUTaskStackLogReader {
	rv := objc.SendIfResponds[DvtVMUTaskStackLogReader](d.ID, objc.Sel("initWithTask:symbolicator:"), task, symbolicator)
	return rv
}

func (d DvtVMUTaskStackLogReader) Scanner() IDvtVMUTaskMemoryScanner {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("scanner"))
	return DvtVMUTaskMemoryScannerFromID(objc.ID(rv))
}
func (d DvtVMUTaskStackLogReader) SetScanner(value IDvtVMUTaskMemoryScanner) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setScanner:"), value)
}
