// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUProcList] class.
var (
	_VMUProcListClass     VMUProcListClass
	_VMUProcListClassOnce sync.Once
)

func getVMUProcListClass() VMUProcListClass {
	_VMUProcListClassOnce.Do(func() {
		_VMUProcListClass = VMUProcListClass{class: objc.GetClass("VMUProcList")}
	})
	return _VMUProcListClass
}

// GetVMUProcListClass returns the class object for VMUProcList.
func GetVMUProcListClass() VMUProcListClass {
	return getVMUProcListClass()
}

type VMUProcListClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUProcListClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUProcListClass) Alloc() VMUProcList {
	rv := objc.SendIfResponds[VMUProcList](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUProcList._populateFromSystem]
//   - [VMUProcList.AddProcInfo]
//   - [VMUProcList.AllNames]
//   - [VMUProcList.AllPIDs]
//   - [VMUProcList.AllPathNames]
//   - [VMUProcList.AllProcInfos]
//   - [VMUProcList.Count]
//   - [VMUProcList.NewestProcInfo]
//   - [VMUProcList.NewestProcInfoWithName]
//   - [VMUProcList.ProcInfoWithPID]
//   - [VMUProcList.RemoveProcInfo]
//   - [VMUProcList.SetProcInfos]
//   - [VMUProcList.Update]
//   - [VMUProcList.UpdateFromSystem]
type VMUProcList struct {
	objectivec.Object
}

// VMUProcListFromID constructs a [VMUProcList] from an objc.ID.
func VMUProcListFromID(id objc.ID) VMUProcList {
	return VMUProcList{objectivec.Object{ID: id}}
}

// Ensure VMUProcList implements IVMUProcList.
var _ IVMUProcList = VMUProcList{}

// An interface definition for the [VMUProcList] class.
//
// # Methods
//
//   - [IVMUProcList._populateFromSystem]
//   - [IVMUProcList.AddProcInfo]
//   - [IVMUProcList.AllNames]
//   - [IVMUProcList.AllPIDs]
//   - [IVMUProcList.AllPathNames]
//   - [IVMUProcList.AllProcInfos]
//   - [IVMUProcList.Count]
//   - [IVMUProcList.NewestProcInfo]
//   - [IVMUProcList.NewestProcInfoWithName]
//   - [IVMUProcList.ProcInfoWithPID]
//   - [IVMUProcList.RemoveProcInfo]
//   - [IVMUProcList.SetProcInfos]
//   - [IVMUProcList.Update]
//   - [IVMUProcList.UpdateFromSystem]
type IVMUProcList interface {
	objectivec.IObject

	// Topic: Methods

	_populateFromSystem()
	AddProcInfo(info objectivec.IObject)
	AllNames() objectivec.IObject
	AllPIDs() objectivec.IObject
	AllPathNames() objectivec.IObject
	AllProcInfos() objectivec.IObject
	Count() uint64
	NewestProcInfo() objectivec.IObject
	NewestProcInfoWithName(name objectivec.IObject) objectivec.IObject
	ProcInfoWithPID(pid int32) objectivec.IObject
	RemoveProcInfo(info objectivec.IObject)
	SetProcInfos(infos objectivec.IObject)
	Update() bool
	UpdateFromSystem() bool
}

// Init initializes the instance.
func (v VMUProcList) Init() VMUProcList {
	rv := objc.SendIfResponds[VMUProcList](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUProcList) Autorelease() VMUProcList {
	rv := objc.SendIfResponds[VMUProcList](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUProcList creates a new VMUProcList instance.
func NewVMUProcList() VMUProcList {
	class := getVMUProcListClass()
	rv := objc.SendIfResponds[VMUProcList](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VMUProcList) _populateFromSystem() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_populateFromSystem"))
}

// PopulateFromSystem is an exported wrapper for the private method _populateFromSystem.
func (v VMUProcList) PopulateFromSystem() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_populateFromSystem")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_populateFromSystem"}
		return err
	}
	v._populateFromSystem()
	return nil
}

// CanPopulateFromSystem reports whether the receiver responds to the private selector _populateFromSystem.
func (v VMUProcList) CanPopulateFromSystem() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_populateFromSystem"))
}
func (v VMUProcList) AddProcInfo(info objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("addProcInfo:"), info)
}
func (v VMUProcList) AllNames() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("allNames"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcList) AllPIDs() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("allPIDs"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcList) AllPathNames() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("allPathNames"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcList) AllProcInfos() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("allProcInfos"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcList) Count() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("count"))
	return rv
}
func (v VMUProcList) NewestProcInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("newestProcInfo"))
	return objectivec.Object{ID: rv}
}
func (v VMUProcList) NewestProcInfoWithName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("newestProcInfoWithName:"), name)
	return objectivec.Object{ID: rv}
}
func (v VMUProcList) ProcInfoWithPID(pid int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("procInfoWithPID:"), pid)
	return objectivec.Object{ID: rv}
}
func (v VMUProcList) RemoveProcInfo(info objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("removeProcInfo:"), info)
}
func (v VMUProcList) SetProcInfos(infos objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setProcInfos:"), infos)
}
func (v VMUProcList) Update() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("update"))
	return rv
}
func (v VMUProcList) UpdateFromSystem() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("updateFromSystem"))
	return rv
}
