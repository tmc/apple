// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
)

// The class instance for the [VMUTaskStackLogReader] class.
var (
	_VMUTaskStackLogReaderClass     VMUTaskStackLogReaderClass
	_VMUTaskStackLogReaderClassOnce sync.Once
)

func getVMUTaskStackLogReaderClass() VMUTaskStackLogReaderClass {
	_VMUTaskStackLogReaderClassOnce.Do(func() {
		_VMUTaskStackLogReaderClass = VMUTaskStackLogReaderClass{class: objc.GetClass("VMUTaskStackLogReader")}
	})
	return _VMUTaskStackLogReaderClass
}

// GetVMUTaskStackLogReaderClass returns the class object for VMUTaskStackLogReader.
func GetVMUTaskStackLogReaderClass() VMUTaskStackLogReaderClass {
	return getVMUTaskStackLogReaderClass()
}

type VMUTaskStackLogReaderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUTaskStackLogReaderClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUTaskStackLogReaderClass) Alloc() VMUTaskStackLogReader {
	rv := objc.SendIfResponds[VMUTaskStackLogReader](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUTaskStackLogReader.LiteMSLPayloadforMallocAddressSize]
//   - [VMUTaskStackLogReader.Dealloc]
//   - [VMUTaskStackLogReader.LiteMSLPayloadforVMregionAddress]
//   - [VMUTaskStackLogReader.InitWithTaskSymbolicator]
//   - [VMUTaskStackLogReader.InitWithTask]
//   - [VMUTaskStackLogReader.Scanner]
//   - [VMUTaskStackLogReader.SetScanner]
type VMUTaskStackLogReader struct {
	VMUStackLogReaderBase
}

// VMUTaskStackLogReaderFromID constructs a [VMUTaskStackLogReader] from an objc.ID.
func VMUTaskStackLogReaderFromID(id objc.ID) VMUTaskStackLogReader {
	return VMUTaskStackLogReader{VMUStackLogReaderBase: VMUStackLogReaderBaseFromID(id)}
}

// Ensure VMUTaskStackLogReader implements IVMUTaskStackLogReader.
var _ IVMUTaskStackLogReader = VMUTaskStackLogReader{}

// An interface definition for the [VMUTaskStackLogReader] class.
//
// # Methods
//
//   - [IVMUTaskStackLogReader.LiteMSLPayloadforMallocAddressSize]
//   - [IVMUTaskStackLogReader.Dealloc]
//   - [IVMUTaskStackLogReader.LiteMSLPayloadforVMregionAddress]
//   - [IVMUTaskStackLogReader.InitWithTaskSymbolicator]
//   - [IVMUTaskStackLogReader.InitWithTask]
//   - [IVMUTaskStackLogReader.Scanner]
//   - [IVMUTaskStackLogReader.SetScanner]
type IVMUTaskStackLogReader interface {
	IVMUStackLogReaderBase

	// Topic: Methods

	LiteMSLPayloadforMallocAddressSize(address uint64, size uint64) unsafe.Pointer
	Dealloc()
	LiteMSLPayloadforVMregionAddress(address uint64) unsafe.Pointer
	InitWithTaskSymbolicator(task uint32, symbolicator unsafe.Pointer) VMUTaskStackLogReader
	InitWithTask(task uint32) VMUTaskStackLogReader
	Scanner() IVMUTaskMemoryScanner
	SetScanner(value IVMUTaskMemoryScanner)
}

// Init initializes the instance.
func (v VMUTaskStackLogReader) Init() VMUTaskStackLogReader {
	rv := objc.SendIfResponds[VMUTaskStackLogReader](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUTaskStackLogReader) Autorelease() VMUTaskStackLogReader {
	rv := objc.SendIfResponds[VMUTaskStackLogReader](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUTaskStackLogReader creates a new VMUTaskStackLogReader instance.
func NewVMUTaskStackLogReader() VMUTaskStackLogReader {
	class := getVMUTaskStackLogReaderClass()
	rv := objc.SendIfResponds[VMUTaskStackLogReader](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUTaskStackLogReaderWithTask(task uint32) VMUTaskStackLogReader {
	instance := getVMUTaskStackLogReaderClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:"), task)
	return VMUTaskStackLogReaderFromID(rv)
}

func NewVMUTaskStackLogReaderWithTaskSymbolicator(task uint32, symbolicator unsafe.Pointer) VMUTaskStackLogReader {
	instance := getVMUTaskStackLogReaderClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:symbolicator:"), task, symbolicator)
	return VMUTaskStackLogReaderFromID(rv)
}

func (v VMUTaskStackLogReader) LiteMSLPayloadforMallocAddressSize(address uint64, size uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("liteMSLPayloadforMallocAddress:size:"), address, size)
	return rv
}
func (v VMUTaskStackLogReader) Dealloc() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("dealloc"))
}
func (v VMUTaskStackLogReader) LiteMSLPayloadforVMregionAddress(address uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("liteMSLPayloadforVMregionAddress:"), address)
	return rv
}
func (v VMUTaskStackLogReader) InitWithTaskSymbolicator(task uint32, symbolicator unsafe.Pointer) VMUTaskStackLogReader {
	rv := objc.SendIfResponds[VMUTaskStackLogReader](v.ID, objc.Sel("initWithTask:symbolicator:"), task, symbolicator)
	return rv
}
func (v VMUTaskStackLogReader) InitWithTask(task uint32) VMUTaskStackLogReader {
	rv := objc.SendIfResponds[VMUTaskStackLogReader](v.ID, objc.Sel("initWithTask:"), task)
	return rv
}

func (v VMUTaskStackLogReader) Scanner() IVMUTaskMemoryScanner {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("scanner"))
	return VMUTaskMemoryScannerFromID(objc.ID(rv))
}
func (v VMUTaskStackLogReader) SetScanner(value IVMUTaskMemoryScanner) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setScanner:"), value)
}
