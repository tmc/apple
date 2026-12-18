// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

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
//   - [VMUTaskStackLogReader.NodesInUniquingTable]
//   - [VMUTaskStackLogReader.Scanner]
//   - [VMUTaskStackLogReader.SetScanner]
//   - [VMUTaskStackLogReader.InitWithTask]
//   - [VMUTaskStackLogReader.InitWithTaskSymbolicator]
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
//   - [IVMUTaskStackLogReader.NodesInUniquingTable]
//   - [IVMUTaskStackLogReader.Scanner]
//   - [IVMUTaskStackLogReader.SetScanner]
//   - [IVMUTaskStackLogReader.InitWithTask]
//   - [IVMUTaskStackLogReader.InitWithTaskSymbolicator]
type IVMUTaskStackLogReader interface {
	IVMUStackLogReaderBase

	// Topic: Methods

	NodesInUniquingTable() uint64
	Scanner() IVMUTaskMemoryScanner
	SetScanner(value IVMUTaskMemoryScanner)
	InitWithTask(task uint32) VMUTaskStackLogReader
	InitWithTaskSymbolicator(task uint32, symbolicator CSTypeRef) VMUTaskStackLogReader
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
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUTaskStackLogReader{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:"), task)
	return VMUTaskStackLogReaderFromID(rv)
}

func NewVMUTaskStackLogReaderWithTaskSymbolicator(task uint32, symbolicator CSTypeRef) VMUTaskStackLogReader {
	instance := getVMUTaskStackLogReaderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:symbolicator:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUTaskStackLogReader{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:symbolicator:"), task, symbolicator)
	return VMUTaskStackLogReaderFromID(rv)
}

func (v VMUTaskStackLogReader) InitWithTask(task uint32) VMUTaskStackLogReader {
	rv := objc.SendIfResponds[VMUTaskStackLogReader](v.ID, objc.Sel("initWithTask:"), task)
	return rv
}
func (v VMUTaskStackLogReader) InitWithTaskSymbolicator(task uint32, symbolicator CSTypeRef) VMUTaskStackLogReader {
	rv := objc.SendIfResponds[VMUTaskStackLogReader](v.ID, objc.Sel("initWithTask:symbolicator:"), task, symbolicator)
	return rv
}

func (v VMUTaskStackLogReader) NodesInUniquingTable() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("nodesInUniquingTable"))
	return rv
}
func (v VMUTaskStackLogReader) Scanner() IVMUTaskMemoryScanner {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("scanner"))
	return VMUTaskMemoryScannerFromID(objc.ID(rv))
}
func (v VMUTaskStackLogReader) SetScanner(value IVMUTaskMemoryScanner) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setScanner:"), value)
}
