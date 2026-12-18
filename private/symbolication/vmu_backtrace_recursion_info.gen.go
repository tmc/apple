// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUBacktraceRecursionInfo] class.
var (
	_VMUBacktraceRecursionInfoClass     VMUBacktraceRecursionInfoClass
	_VMUBacktraceRecursionInfoClassOnce sync.Once
)

func getVMUBacktraceRecursionInfoClass() VMUBacktraceRecursionInfoClass {
	_VMUBacktraceRecursionInfoClassOnce.Do(func() {
		_VMUBacktraceRecursionInfoClass = VMUBacktraceRecursionInfoClass{class: objc.GetClass("VMUBacktraceRecursionInfo")}
	})
	return _VMUBacktraceRecursionInfoClass
}

// GetVMUBacktraceRecursionInfoClass returns the class object for VMUBacktraceRecursionInfo.
func GetVMUBacktraceRecursionInfoClass() VMUBacktraceRecursionInfoClass {
	return getVMUBacktraceRecursionInfoClass()
}

type VMUBacktraceRecursionInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUBacktraceRecursionInfoClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUBacktraceRecursionInfoClass) Alloc() VMUBacktraceRecursionInfo {
	rv := objc.SendIfResponds[VMUBacktraceRecursionInfo](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUBacktraceRecursionInfo.ColdestElided]
//   - [VMUBacktraceRecursionInfo.SetColdestElided]
//   - [VMUBacktraceRecursionInfo.Depth]
//   - [VMUBacktraceRecursionInfo.SetDepth]
//   - [VMUBacktraceRecursionInfo.Dictionary]
//   - [VMUBacktraceRecursionInfo.HottestElided]
//   - [VMUBacktraceRecursionInfo.SetHottestElided]
//   - [VMUBacktraceRecursionInfo.KeyPC]
//   - [VMUBacktraceRecursionInfo.SetKeyPC]
//   - [VMUBacktraceRecursionInfo.InitWithDictionary]
type VMUBacktraceRecursionInfo struct {
	objectivec.Object
}

// VMUBacktraceRecursionInfoFromID constructs a [VMUBacktraceRecursionInfo] from an objc.ID.
func VMUBacktraceRecursionInfoFromID(id objc.ID) VMUBacktraceRecursionInfo {
	return VMUBacktraceRecursionInfo{objectivec.Object{ID: id}}
}

// Ensure VMUBacktraceRecursionInfo implements IVMUBacktraceRecursionInfo.
var _ IVMUBacktraceRecursionInfo = VMUBacktraceRecursionInfo{}

// An interface definition for the [VMUBacktraceRecursionInfo] class.
//
// # Methods
//
//   - [IVMUBacktraceRecursionInfo.ColdestElided]
//   - [IVMUBacktraceRecursionInfo.SetColdestElided]
//   - [IVMUBacktraceRecursionInfo.Depth]
//   - [IVMUBacktraceRecursionInfo.SetDepth]
//   - [IVMUBacktraceRecursionInfo.Dictionary]
//   - [IVMUBacktraceRecursionInfo.HottestElided]
//   - [IVMUBacktraceRecursionInfo.SetHottestElided]
//   - [IVMUBacktraceRecursionInfo.KeyPC]
//   - [IVMUBacktraceRecursionInfo.SetKeyPC]
//   - [IVMUBacktraceRecursionInfo.InitWithDictionary]
type IVMUBacktraceRecursionInfo interface {
	objectivec.IObject

	// Topic: Methods

	ColdestElided() uint32
	SetColdestElided(value uint32)
	Depth() uint32
	SetDepth(value uint32)
	Dictionary() objectivec.IObject
	HottestElided() uint32
	SetHottestElided(value uint32)
	KeyPC() uint64
	SetKeyPC(value uint64)
	InitWithDictionary(dictionary objectivec.IObject) VMUBacktraceRecursionInfo
}

// Init initializes the instance.
func (v VMUBacktraceRecursionInfo) Init() VMUBacktraceRecursionInfo {
	rv := objc.SendIfResponds[VMUBacktraceRecursionInfo](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUBacktraceRecursionInfo) Autorelease() VMUBacktraceRecursionInfo {
	rv := objc.SendIfResponds[VMUBacktraceRecursionInfo](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUBacktraceRecursionInfo creates a new VMUBacktraceRecursionInfo instance.
func NewVMUBacktraceRecursionInfo() VMUBacktraceRecursionInfo {
	class := getVMUBacktraceRecursionInfoClass()
	rv := objc.SendIfResponds[VMUBacktraceRecursionInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUBacktraceRecursionInfoWithDictionary(dictionary objectivec.IObject) VMUBacktraceRecursionInfo {
	instance := getVMUBacktraceRecursionInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDictionary:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUBacktraceRecursionInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDictionary:"), dictionary)
	return VMUBacktraceRecursionInfoFromID(rv)
}

func (v VMUBacktraceRecursionInfo) Dictionary() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("dictionary"))
	return objectivec.Object{ID: rv}
}
func (v VMUBacktraceRecursionInfo) InitWithDictionary(dictionary objectivec.IObject) VMUBacktraceRecursionInfo {
	rv := objc.SendIfResponds[VMUBacktraceRecursionInfo](v.ID, objc.Sel("initWithDictionary:"), dictionary)
	return rv
}

func (v VMUBacktraceRecursionInfo) ColdestElided() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("coldestElided"))
	return rv
}
func (v VMUBacktraceRecursionInfo) SetColdestElided(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setColdestElided:"), value)
}
func (v VMUBacktraceRecursionInfo) Depth() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("depth"))
	return rv
}
func (v VMUBacktraceRecursionInfo) SetDepth(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDepth:"), value)
}
func (v VMUBacktraceRecursionInfo) HottestElided() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("hottestElided"))
	return rv
}
func (v VMUBacktraceRecursionInfo) SetHottestElided(value uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setHottestElided:"), value)
}
func (v VMUBacktraceRecursionInfo) KeyPC() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("keyPC"))
	return rv
}
func (v VMUBacktraceRecursionInfo) SetKeyPC(value uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setKeyPC:"), value)
}
