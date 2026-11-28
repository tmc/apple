// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUProcList] class.
var (
	_DvtVMUProcListClass     DvtVMUProcListClass
	_DvtVMUProcListClassOnce sync.Once
)

func getDvtVMUProcListClass() DvtVMUProcListClass {
	_DvtVMUProcListClassOnce.Do(func() {
		_DvtVMUProcListClass = DvtVMUProcListClass{class: objc.GetClass("DVT_VMUProcList")}
	})
	return _DvtVMUProcListClass
}

// GetDvtVMUProcListClass returns the class object for DVT_VMUProcList.
func GetDvtVMUProcListClass() DvtVMUProcListClass {
	return getDvtVMUProcListClass()
}

type DvtVMUProcListClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUProcListClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUProcListClass) Alloc() DvtVMUProcList {
	rv := objc.SendIfResponds[DvtVMUProcList](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUProcList._populateFromSystem]
//   - [DvtVMUProcList.AddProcInfo]
//   - [DvtVMUProcList.AllNames]
//   - [DvtVMUProcList.AllPIDs]
//   - [DvtVMUProcList.AllPathNames]
//   - [DvtVMUProcList.AllProcInfos]
//   - [DvtVMUProcList.Count]
//   - [DvtVMUProcList.NewestProcInfo]
//   - [DvtVMUProcList.NewestProcInfoWithName]
//   - [DvtVMUProcList.ProcInfoWithPID]
//   - [DvtVMUProcList.RemoveProcInfo]
//   - [DvtVMUProcList.SetProcInfos]
//   - [DvtVMUProcList.Update]
//   - [DvtVMUProcList.UpdateFromSystem]
type DvtVMUProcList struct {
	objectivec.Object
}

// DvtVMUProcListFromID constructs a [DvtVMUProcList] from an objc.ID.
func DvtVMUProcListFromID(id objc.ID) DvtVMUProcList {
	return DvtVMUProcList{objectivec.Object{ID: id}}
}

// DVT_VMUProcListFromID is an alias for [DvtVMUProcListFromID] for cross-framework compatibility.
func DVT_VMUProcListFromID(id objc.ID) DvtVMUProcList { return DvtVMUProcListFromID(id) }

// Ensure DvtVMUProcList implements IDvtVMUProcList.
var _ IDvtVMUProcList = DvtVMUProcList{}

// An interface definition for the [DvtVMUProcList] class.
//
// # Methods
//
//   - [IDvtVMUProcList._populateFromSystem]
//   - [IDvtVMUProcList.AddProcInfo]
//   - [IDvtVMUProcList.AllNames]
//   - [IDvtVMUProcList.AllPIDs]
//   - [IDvtVMUProcList.AllPathNames]
//   - [IDvtVMUProcList.AllProcInfos]
//   - [IDvtVMUProcList.Count]
//   - [IDvtVMUProcList.NewestProcInfo]
//   - [IDvtVMUProcList.NewestProcInfoWithName]
//   - [IDvtVMUProcList.ProcInfoWithPID]
//   - [IDvtVMUProcList.RemoveProcInfo]
//   - [IDvtVMUProcList.SetProcInfos]
//   - [IDvtVMUProcList.Update]
//   - [IDvtVMUProcList.UpdateFromSystem]
type IDvtVMUProcList interface {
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
func (d DvtVMUProcList) Init() DvtVMUProcList {
	rv := objc.SendIfResponds[DvtVMUProcList](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUProcList) Autorelease() DvtVMUProcList {
	rv := objc.SendIfResponds[DvtVMUProcList](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUProcList creates a new DvtVMUProcList instance.
func NewDvtVMUProcList() DvtVMUProcList {
	class := getDvtVMUProcListClass()
	rv := objc.SendIfResponds[DvtVMUProcList](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DvtVMUProcList) _populateFromSystem() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_populateFromSystem"))
}

// PopulateFromSystem is an exported wrapper for the private method _populateFromSystem.
func (d DvtVMUProcList) PopulateFromSystem() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_populateFromSystem")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_populateFromSystem"}
		return err
	}
	d._populateFromSystem()
	return nil
}

// CanPopulateFromSystem reports whether the receiver responds to the private selector _populateFromSystem.
func (d DvtVMUProcList) CanPopulateFromSystem() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_populateFromSystem"))
}
func (d DvtVMUProcList) AddProcInfo(info objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addProcInfo:"), info)
}
func (d DvtVMUProcList) AllNames() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("allNames"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcList) AllPIDs() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("allPIDs"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcList) AllPathNames() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("allPathNames"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcList) AllProcInfos() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("allProcInfos"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcList) Count() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("count"))
	return rv
}
func (d DvtVMUProcList) NewestProcInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("newestProcInfo"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcList) NewestProcInfoWithName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("newestProcInfoWithName:"), name)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcList) ProcInfoWithPID(pid int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("procInfoWithPID:"), pid)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUProcList) RemoveProcInfo(info objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("removeProcInfo:"), info)
}
func (d DvtVMUProcList) SetProcInfos(infos objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setProcInfos:"), infos)
}
func (d DvtVMUProcList) Update() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("update"))
	return rv
}
func (d DvtVMUProcList) UpdateFromSystem() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("updateFromSystem"))
	return rv
}
