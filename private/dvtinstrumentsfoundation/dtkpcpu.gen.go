// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTKPCPU] class.
var (
	_DTKPCPUClass     DTKPCPUClass
	_DTKPCPUClassOnce sync.Once
)

func getDTKPCPUClass() DTKPCPUClass {
	_DTKPCPUClassOnce.Do(func() {
		_DTKPCPUClass = DTKPCPUClass{class: objc.GetClass("DTKPCPU")}
	})
	return _DTKPCPUClass
}

// GetDTKPCPUClass returns the class object for DTKPCPU.
func GetDTKPCPUClass() DTKPCPUClass {
	return getDTKPCPUClass()
}

type DTKPCPUClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTKPCPUClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTKPCPUClass) Alloc() DTKPCPU {
	rv := objc.SendIfResponds[DTKPCPU](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTKPCPU._fixupAlias]
//   - [DTKPCPU.AllAliasAndNameStrings]
//   - [DTKPCPU.EventFromName]
//   - [DTKPCPU.EventFromNameOrAlias]
//   - [DTKPCPU.Events]
//   - [DTKPCPU.SetEvents]
//   - [DTKPCPU.KpepDB]
//   - [DTKPCPU.MnemonicToAliasMapping]
//   - [DTKPCPU.Name]
//   - [DTKPCPU.InitWithNameDatabase]
type DTKPCPU struct {
	objectivec.Object
}

// DTKPCPUFromID constructs a [DTKPCPU] from an objc.ID.
func DTKPCPUFromID(id objc.ID) DTKPCPU {
	return DTKPCPU{objectivec.Object{ID: id}}
}

// Ensure DTKPCPU implements IDTKPCPU.
var _ IDTKPCPU = DTKPCPU{}

// An interface definition for the [DTKPCPU] class.
//
// # Methods
//
//   - [IDTKPCPU._fixupAlias]
//   - [IDTKPCPU.AllAliasAndNameStrings]
//   - [IDTKPCPU.EventFromName]
//   - [IDTKPCPU.EventFromNameOrAlias]
//   - [IDTKPCPU.Events]
//   - [IDTKPCPU.SetEvents]
//   - [IDTKPCPU.KpepDB]
//   - [IDTKPCPU.MnemonicToAliasMapping]
//   - [IDTKPCPU.Name]
//   - [IDTKPCPU.InitWithNameDatabase]
type IDTKPCPU interface {
	objectivec.IObject

	// Topic: Methods

	_fixupAlias(alias objectivec.IObject) objectivec.IObject
	AllAliasAndNameStrings() objectivec.IObject
	EventFromName(name objectivec.IObject) objectivec.IObject
	EventFromNameOrAlias(alias objectivec.IObject) objectivec.IObject
	Events() foundation.INSArray
	SetEvents(value foundation.INSArray)
	KpepDB() KpepDbRef
	MnemonicToAliasMapping() objectivec.IObject
	Name() string
	InitWithNameDatabase(name objectivec.IObject, database KpepDbRef) DTKPCPU
}

// Init initializes the instance.
func (d DTKPCPU) Init() DTKPCPU {
	rv := objc.SendIfResponds[DTKPCPU](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTKPCPU) Autorelease() DTKPCPU {
	rv := objc.SendIfResponds[DTKPCPU](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTKPCPU creates a new DTKPCPU instance.
func NewDTKPCPU() DTKPCPU {
	class := getDTKPCPUClass()
	rv := objc.SendIfResponds[DTKPCPU](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTKPCPUWithNameDatabase(name objectivec.IObject, database KpepDbRef) DTKPCPU {
	instance := getDTKPCPUClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:database:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTKPCPU{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:database:"), name, database)
	return DTKPCPUFromID(rv)
}

func (d DTKPCPU) _fixupAlias(alias objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_fixupAlias:"), alias)
	return objectivec.Object{ID: rv}
}

// FixupAlias is an exported wrapper for the private method _fixupAlias.
func (d DTKPCPU) FixupAlias(alias objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_fixupAlias:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_fixupAlias:"}
		return nil, err
	}
	return d._fixupAlias(alias), nil
}

// CanFixupAlias reports whether the receiver responds to the private selector _fixupAlias:.
func (d DTKPCPU) CanFixupAlias() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_fixupAlias:"))
}
func (d DTKPCPU) AllAliasAndNameStrings() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("allAliasAndNameStrings"))
	return objectivec.Object{ID: rv}
}
func (d DTKPCPU) EventFromName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("eventFromName:"), name)
	return objectivec.Object{ID: rv}
}
func (d DTKPCPU) EventFromNameOrAlias(alias objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("eventFromNameOrAlias:"), alias)
	return objectivec.Object{ID: rv}
}
func (d DTKPCPU) KpepDB() KpepDbRef {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("kpepDB"))
	return KpepDbRef(rv)
}
func (d DTKPCPU) MnemonicToAliasMapping() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("mnemonicToAliasMapping"))
	return objectivec.Object{ID: rv}
}
func (d DTKPCPU) InitWithNameDatabase(name objectivec.IObject, database KpepDbRef) DTKPCPU {
	rv := objc.SendIfResponds[DTKPCPU](d.ID, objc.Sel("initWithName:database:"), name, database)
	return rv
}

func (_DTKPCPUClass DTKPCPUClass) CpuNamedFromSerializedDataError(named objectivec.IObject, data objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTKPCPUClass.class), objc.Sel("cpuNamed:fromSerializedData:error:"), named, data, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (_DTKPCPUClass DTKPCPUClass) LocalCPU(cpu *objc.ID) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTKPCPUClass.class), objc.Sel("localCPU:"), unsafe.Pointer(cpu))
	return objectivec.Object{ID: rv}
}

func (d DTKPCPU) Events() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("events"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DTKPCPU) SetEvents(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEvents:"), value)
}
func (d DTKPCPU) Name() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
