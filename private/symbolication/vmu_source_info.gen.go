// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUSourceInfo] class.
var (
	_VMUSourceInfoClass     VMUSourceInfoClass
	_VMUSourceInfoClassOnce sync.Once
)

func getVMUSourceInfoClass() VMUSourceInfoClass {
	_VMUSourceInfoClassOnce.Do(func() {
		_VMUSourceInfoClass = VMUSourceInfoClass{class: objc.GetClass("VMUSourceInfo")}
	})
	return _VMUSourceInfoClass
}

// GetVMUSourceInfoClass returns the class object for VMUSourceInfo.
func GetVMUSourceInfoClass() VMUSourceInfoClass {
	return getVMUSourceInfoClass()
}

type VMUSourceInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUSourceInfoClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUSourceInfoClass) Alloc() VMUSourceInfo {
	rv := objc.SendIfResponds[VMUSourceInfo](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUSourceInfo.FileName]
//   - [VMUSourceInfo.LineNumber]
//   - [VMUSourceInfo.Path]
//   - [VMUSourceInfo.InitWithSymbolicatorAddress]
type VMUSourceInfo struct {
	objectivec.Object
}

// VMUSourceInfoFromID constructs a [VMUSourceInfo] from an objc.ID.
func VMUSourceInfoFromID(id objc.ID) VMUSourceInfo {
	return VMUSourceInfo{objectivec.Object{ID: id}}
}

// Ensure VMUSourceInfo implements IVMUSourceInfo.
var _ IVMUSourceInfo = VMUSourceInfo{}

// An interface definition for the [VMUSourceInfo] class.
//
// # Methods
//
//   - [IVMUSourceInfo.FileName]
//   - [IVMUSourceInfo.LineNumber]
//   - [IVMUSourceInfo.Path]
//   - [IVMUSourceInfo.InitWithSymbolicatorAddress]
type IVMUSourceInfo interface {
	objectivec.IObject

	// Topic: Methods

	FileName() objectivec.IObject
	LineNumber() uint32
	Path() objectivec.IObject
	InitWithSymbolicatorAddress(symbolicator CSTypeRef, address uint64) VMUSourceInfo
}

// Init initializes the instance.
func (v VMUSourceInfo) Init() VMUSourceInfo {
	rv := objc.SendIfResponds[VMUSourceInfo](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUSourceInfo) Autorelease() VMUSourceInfo {
	rv := objc.SendIfResponds[VMUSourceInfo](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUSourceInfo creates a new VMUSourceInfo instance.
func NewVMUSourceInfo() VMUSourceInfo {
	class := getVMUSourceInfoClass()
	rv := objc.SendIfResponds[VMUSourceInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUSourceInfoWithSymbolicatorAddress(symbolicator CSTypeRef, address uint64) VMUSourceInfo {
	instance := getVMUSourceInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSymbolicator:address:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUSourceInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSymbolicator:address:"), symbolicator, address)
	return VMUSourceInfoFromID(rv)
}

func (v VMUSourceInfo) FileName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("fileName"))
	return objectivec.Object{ID: rv}
}
func (v VMUSourceInfo) LineNumber() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("lineNumber"))
	return rv
}
func (v VMUSourceInfo) Path() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("path"))
	return objectivec.Object{ID: rv}
}
func (v VMUSourceInfo) InitWithSymbolicatorAddress(symbolicator CSTypeRef, address uint64) VMUSourceInfo {
	rv := objc.SendIfResponds[VMUSourceInfo](v.ID, objc.Sel("initWithSymbolicator:address:"), symbolicator, address)
	return rv
}
