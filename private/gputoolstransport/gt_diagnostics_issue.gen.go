// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDiagnosticsIssue] class.
var (
	_GTDiagnosticsIssueClass     GTDiagnosticsIssueClass
	_GTDiagnosticsIssueClassOnce sync.Once
)

func getGTDiagnosticsIssueClass() GTDiagnosticsIssueClass {
	_GTDiagnosticsIssueClassOnce.Do(func() {
		_GTDiagnosticsIssueClass = GTDiagnosticsIssueClass{class: objc.GetClass("GTDiagnosticsIssue")}
	})
	return _GTDiagnosticsIssueClass
}

// GetGTDiagnosticsIssueClass returns the class object for GTDiagnosticsIssue.
func GetGTDiagnosticsIssueClass() GTDiagnosticsIssueClass {
	return getGTDiagnosticsIssueClass()
}

type GTDiagnosticsIssueClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDiagnosticsIssueClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDiagnosticsIssueClass) Alloc() GTDiagnosticsIssue {
	rv := objc.SendIfResponds[GTDiagnosticsIssue](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDiagnosticsIssue.Callstack]
//   - [GTDiagnosticsIssue.SetCallstack]
//   - [GTDiagnosticsIssue.CpuCallstackData]
//   - [GTDiagnosticsIssue.SetCpuCallstackData]
//   - [GTDiagnosticsIssue.CpuCallstackFramesNum]
//   - [GTDiagnosticsIssue.SetCpuCallstackFramesNum]
//   - [GTDiagnosticsIssue.EncodeWithCoder]
//   - [GTDiagnosticsIssue.IsDefaultLibrary]
//   - [GTDiagnosticsIssue.SetIsDefaultLibrary]
//   - [GTDiagnosticsIssue.LibraryHash]
//   - [GTDiagnosticsIssue.SetLibraryHash]
//   - [GTDiagnosticsIssue.LibraryOfflineSource]
//   - [GTDiagnosticsIssue.SetLibraryOfflineSource]
//   - [GTDiagnosticsIssue.LibraryOnlineSource]
//   - [GTDiagnosticsIssue.SetLibraryOnlineSource]
//   - [GTDiagnosticsIssue.MetalFunctionFile]
//   - [GTDiagnosticsIssue.SetMetalFunctionFile]
//   - [GTDiagnosticsIssue.MetalFunctionName]
//   - [GTDiagnosticsIssue.SetMetalFunctionName]
//   - [GTDiagnosticsIssue.MetalLogMessage]
//   - [GTDiagnosticsIssue.SetMetalLogMessage]
//   - [GTDiagnosticsIssue.ResourceAllocationCallstackData]
//   - [GTDiagnosticsIssue.SetResourceAllocationCallstackData]
//   - [GTDiagnosticsIssue.ResourceAllocationCallstackFramesNum]
//   - [GTDiagnosticsIssue.SetResourceAllocationCallstackFramesNum]
//   - [GTDiagnosticsIssue.InitWithCoder]
type GTDiagnosticsIssue struct {
	objectivec.Object
}

// GTDiagnosticsIssueFromID constructs a [GTDiagnosticsIssue] from an objc.ID.
func GTDiagnosticsIssueFromID(id objc.ID) GTDiagnosticsIssue {
	return GTDiagnosticsIssue{objectivec.Object{ID: id}}
}

// Ensure GTDiagnosticsIssue implements IGTDiagnosticsIssue.
var _ IGTDiagnosticsIssue = GTDiagnosticsIssue{}

// An interface definition for the [GTDiagnosticsIssue] class.
//
// # Methods
//
//   - [IGTDiagnosticsIssue.Callstack]
//   - [IGTDiagnosticsIssue.SetCallstack]
//   - [IGTDiagnosticsIssue.CpuCallstackData]
//   - [IGTDiagnosticsIssue.SetCpuCallstackData]
//   - [IGTDiagnosticsIssue.CpuCallstackFramesNum]
//   - [IGTDiagnosticsIssue.SetCpuCallstackFramesNum]
//   - [IGTDiagnosticsIssue.EncodeWithCoder]
//   - [IGTDiagnosticsIssue.IsDefaultLibrary]
//   - [IGTDiagnosticsIssue.SetIsDefaultLibrary]
//   - [IGTDiagnosticsIssue.LibraryHash]
//   - [IGTDiagnosticsIssue.SetLibraryHash]
//   - [IGTDiagnosticsIssue.LibraryOfflineSource]
//   - [IGTDiagnosticsIssue.SetLibraryOfflineSource]
//   - [IGTDiagnosticsIssue.LibraryOnlineSource]
//   - [IGTDiagnosticsIssue.SetLibraryOnlineSource]
//   - [IGTDiagnosticsIssue.MetalFunctionFile]
//   - [IGTDiagnosticsIssue.SetMetalFunctionFile]
//   - [IGTDiagnosticsIssue.MetalFunctionName]
//   - [IGTDiagnosticsIssue.SetMetalFunctionName]
//   - [IGTDiagnosticsIssue.MetalLogMessage]
//   - [IGTDiagnosticsIssue.SetMetalLogMessage]
//   - [IGTDiagnosticsIssue.ResourceAllocationCallstackData]
//   - [IGTDiagnosticsIssue.SetResourceAllocationCallstackData]
//   - [IGTDiagnosticsIssue.ResourceAllocationCallstackFramesNum]
//   - [IGTDiagnosticsIssue.SetResourceAllocationCallstackFramesNum]
//   - [IGTDiagnosticsIssue.InitWithCoder]
type IGTDiagnosticsIssue interface {
	objectivec.IObject

	// Topic: Methods

	Callstack() foundation.INSArray
	SetCallstack(value foundation.INSArray)
	CpuCallstackData() foundation.NSData
	SetCpuCallstackData(value foundation.NSData)
	CpuCallstackFramesNum() uint32
	SetCpuCallstackFramesNum(value uint32)
	EncodeWithCoder(coder foundation.INSCoder)
	IsDefaultLibrary() bool
	SetIsDefaultLibrary(value bool)
	LibraryHash() string
	SetLibraryHash(value string)
	LibraryOfflineSource() foundation.NSData
	SetLibraryOfflineSource(value foundation.NSData)
	LibraryOnlineSource() string
	SetLibraryOnlineSource(value string)
	MetalFunctionFile() foundation.NSURL
	SetMetalFunctionFile(value foundation.NSURL)
	MetalFunctionName() string
	SetMetalFunctionName(value string)
	MetalLogMessage() string
	SetMetalLogMessage(value string)
	ResourceAllocationCallstackData() foundation.NSData
	SetResourceAllocationCallstackData(value foundation.NSData)
	ResourceAllocationCallstackFramesNum() uint32
	SetResourceAllocationCallstackFramesNum(value uint32)
	InitWithCoder(coder foundation.INSCoder) GTDiagnosticsIssue
}

// Init initializes the instance.
func (g GTDiagnosticsIssue) Init() GTDiagnosticsIssue {
	rv := objc.SendIfResponds[GTDiagnosticsIssue](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDiagnosticsIssue) Autorelease() GTDiagnosticsIssue {
	rv := objc.SendIfResponds[GTDiagnosticsIssue](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDiagnosticsIssue creates a new GTDiagnosticsIssue instance.
func NewGTDiagnosticsIssue() GTDiagnosticsIssue {
	class := getGTDiagnosticsIssueClass()
	rv := objc.SendIfResponds[GTDiagnosticsIssue](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDiagnosticsIssueWithCoder(coder objectivec.IObject) GTDiagnosticsIssue {
	instance := getGTDiagnosticsIssueClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDiagnosticsIssue{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDiagnosticsIssueFromID(rv)
}

func (g GTDiagnosticsIssue) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTDiagnosticsIssue) InitWithCoder(coder foundation.INSCoder) GTDiagnosticsIssue {
	rv := objc.SendIfResponds[GTDiagnosticsIssue](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTDiagnosticsIssueClass GTDiagnosticsIssueClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTDiagnosticsIssueClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTDiagnosticsIssue) Callstack() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("callstack"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTDiagnosticsIssue) SetCallstack(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCallstack:"), value)
}
func (g GTDiagnosticsIssue) CpuCallstackData() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("cpuCallstackData"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GTDiagnosticsIssue) SetCpuCallstackData(value foundation.NSData) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCpuCallstackData:"), value)
}
func (g GTDiagnosticsIssue) CpuCallstackFramesNum() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("cpuCallstackFramesNum"))
	return rv
}
func (g GTDiagnosticsIssue) SetCpuCallstackFramesNum(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCpuCallstackFramesNum:"), value)
}
func (g GTDiagnosticsIssue) IsDefaultLibrary() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("isDefaultLibrary"))
	return rv
}
func (g GTDiagnosticsIssue) SetIsDefaultLibrary(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIsDefaultLibrary:"), value)
}
func (g GTDiagnosticsIssue) LibraryHash() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("libraryHash"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDiagnosticsIssue) SetLibraryHash(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setLibraryHash:"), objc.String(value))
}
func (g GTDiagnosticsIssue) LibraryOfflineSource() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("libraryOfflineSource"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GTDiagnosticsIssue) SetLibraryOfflineSource(value foundation.NSData) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setLibraryOfflineSource:"), value)
}
func (g GTDiagnosticsIssue) LibraryOnlineSource() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("libraryOnlineSource"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDiagnosticsIssue) SetLibraryOnlineSource(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setLibraryOnlineSource:"), objc.String(value))
}
func (g GTDiagnosticsIssue) MetalFunctionFile() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("metalFunctionFile"))
	return foundation.NSURLFromID(objc.ID(rv))
}
func (g GTDiagnosticsIssue) SetMetalFunctionFile(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMetalFunctionFile:"), value)
}
func (g GTDiagnosticsIssue) MetalFunctionName() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("metalFunctionName"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDiagnosticsIssue) SetMetalFunctionName(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMetalFunctionName:"), objc.String(value))
}
func (g GTDiagnosticsIssue) MetalLogMessage() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("metalLogMessage"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDiagnosticsIssue) SetMetalLogMessage(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMetalLogMessage:"), objc.String(value))
}
func (g GTDiagnosticsIssue) ResourceAllocationCallstackData() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("resourceAllocationCallstackData"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GTDiagnosticsIssue) SetResourceAllocationCallstackData(value foundation.NSData) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setResourceAllocationCallstackData:"), value)
}
func (g GTDiagnosticsIssue) ResourceAllocationCallstackFramesNum() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("resourceAllocationCallstackFramesNum"))
	return rv
}
func (g GTDiagnosticsIssue) SetResourceAllocationCallstackFramesNum(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setResourceAllocationCallstackFramesNum:"), value)
}
