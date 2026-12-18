// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUBacktraceRecursionInfo] class.
var (
	_DvtVMUBacktraceRecursionInfoClass     DvtVMUBacktraceRecursionInfoClass
	_DvtVMUBacktraceRecursionInfoClassOnce sync.Once
)

func getDvtVMUBacktraceRecursionInfoClass() DvtVMUBacktraceRecursionInfoClass {
	_DvtVMUBacktraceRecursionInfoClassOnce.Do(func() {
		_DvtVMUBacktraceRecursionInfoClass = DvtVMUBacktraceRecursionInfoClass{class: objc.GetClass("DVT_VMUBacktraceRecursionInfo")}
	})
	return _DvtVMUBacktraceRecursionInfoClass
}

// GetDvtVMUBacktraceRecursionInfoClass returns the class object for DVT_VMUBacktraceRecursionInfo.
func GetDvtVMUBacktraceRecursionInfoClass() DvtVMUBacktraceRecursionInfoClass {
	return getDvtVMUBacktraceRecursionInfoClass()
}

type DvtVMUBacktraceRecursionInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUBacktraceRecursionInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUBacktraceRecursionInfoClass) Alloc() DvtVMUBacktraceRecursionInfo {
	rv := objc.SendIfResponds[DvtVMUBacktraceRecursionInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUBacktraceRecursionInfo.ColdestElided]
//   - [DvtVMUBacktraceRecursionInfo.SetColdestElided]
//   - [DvtVMUBacktraceRecursionInfo.Depth]
//   - [DvtVMUBacktraceRecursionInfo.SetDepth]
//   - [DvtVMUBacktraceRecursionInfo.Dictionary]
//   - [DvtVMUBacktraceRecursionInfo.HottestElided]
//   - [DvtVMUBacktraceRecursionInfo.SetHottestElided]
//   - [DvtVMUBacktraceRecursionInfo.KeyPC]
//   - [DvtVMUBacktraceRecursionInfo.SetKeyPC]
//   - [DvtVMUBacktraceRecursionInfo.InitWithDictionary]
type DvtVMUBacktraceRecursionInfo struct {
	objectivec.Object
}

// DvtVMUBacktraceRecursionInfoFromID constructs a [DvtVMUBacktraceRecursionInfo] from an objc.ID.
func DvtVMUBacktraceRecursionInfoFromID(id objc.ID) DvtVMUBacktraceRecursionInfo {
	return DvtVMUBacktraceRecursionInfo{objectivec.Object{ID: id}}
}

// DVT_VMUBacktraceRecursionInfoFromID is an alias for [DvtVMUBacktraceRecursionInfoFromID] for cross-framework compatibility.
func DVT_VMUBacktraceRecursionInfoFromID(id objc.ID) DvtVMUBacktraceRecursionInfo {
	return DvtVMUBacktraceRecursionInfoFromID(id)
}

// Ensure DvtVMUBacktraceRecursionInfo implements IDvtVMUBacktraceRecursionInfo.
var _ IDvtVMUBacktraceRecursionInfo = DvtVMUBacktraceRecursionInfo{}

// An interface definition for the [DvtVMUBacktraceRecursionInfo] class.
//
// # Methods
//
//   - [IDvtVMUBacktraceRecursionInfo.ColdestElided]
//   - [IDvtVMUBacktraceRecursionInfo.SetColdestElided]
//   - [IDvtVMUBacktraceRecursionInfo.Depth]
//   - [IDvtVMUBacktraceRecursionInfo.SetDepth]
//   - [IDvtVMUBacktraceRecursionInfo.Dictionary]
//   - [IDvtVMUBacktraceRecursionInfo.HottestElided]
//   - [IDvtVMUBacktraceRecursionInfo.SetHottestElided]
//   - [IDvtVMUBacktraceRecursionInfo.KeyPC]
//   - [IDvtVMUBacktraceRecursionInfo.SetKeyPC]
//   - [IDvtVMUBacktraceRecursionInfo.InitWithDictionary]
type IDvtVMUBacktraceRecursionInfo interface {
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
	InitWithDictionary(dictionary objectivec.IObject) DvtVMUBacktraceRecursionInfo
}

// Init initializes the instance.
func (d DvtVMUBacktraceRecursionInfo) Init() DvtVMUBacktraceRecursionInfo {
	rv := objc.SendIfResponds[DvtVMUBacktraceRecursionInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUBacktraceRecursionInfo) Autorelease() DvtVMUBacktraceRecursionInfo {
	rv := objc.SendIfResponds[DvtVMUBacktraceRecursionInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUBacktraceRecursionInfo creates a new DvtVMUBacktraceRecursionInfo instance.
func NewDvtVMUBacktraceRecursionInfo() DvtVMUBacktraceRecursionInfo {
	class := getDvtVMUBacktraceRecursionInfoClass()
	rv := objc.SendIfResponds[DvtVMUBacktraceRecursionInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUBacktraceRecursionInfoWithDictionary(dictionary objectivec.IObject) DvtVMUBacktraceRecursionInfo {
	instance := getDvtVMUBacktraceRecursionInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDictionary:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUBacktraceRecursionInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDictionary:"), dictionary)
	return DvtVMUBacktraceRecursionInfoFromID(rv)
}

func (d DvtVMUBacktraceRecursionInfo) Dictionary() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dictionary"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUBacktraceRecursionInfo) InitWithDictionary(dictionary objectivec.IObject) DvtVMUBacktraceRecursionInfo {
	rv := objc.SendIfResponds[DvtVMUBacktraceRecursionInfo](d.ID, objc.Sel("initWithDictionary:"), dictionary)
	return rv
}

func (d DvtVMUBacktraceRecursionInfo) ColdestElided() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("coldestElided"))
	return rv
}
func (d DvtVMUBacktraceRecursionInfo) SetColdestElided(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setColdestElided:"), value)
}
func (d DvtVMUBacktraceRecursionInfo) Depth() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("depth"))
	return rv
}
func (d DvtVMUBacktraceRecursionInfo) SetDepth(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDepth:"), value)
}
func (d DvtVMUBacktraceRecursionInfo) HottestElided() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("hottestElided"))
	return rv
}
func (d DvtVMUBacktraceRecursionInfo) SetHottestElided(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setHottestElided:"), value)
}
func (d DvtVMUBacktraceRecursionInfo) KeyPC() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("keyPC"))
	return rv
}
func (d DvtVMUBacktraceRecursionInfo) SetKeyPC(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setKeyPC:"), value)
}
