// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUArchitecture] class.
var (
	_DvtVMUArchitectureClass     DvtVMUArchitectureClass
	_DvtVMUArchitectureClassOnce sync.Once
)

func getDvtVMUArchitectureClass() DvtVMUArchitectureClass {
	_DvtVMUArchitectureClassOnce.Do(func() {
		_DvtVMUArchitectureClass = DvtVMUArchitectureClass{class: objc.GetClass("DVT_VMUArchitecture")}
	})
	return _DvtVMUArchitectureClass
}

// GetDvtVMUArchitectureClass returns the class object for DVT_VMUArchitecture.
func GetDvtVMUArchitectureClass() DvtVMUArchitectureClass {
	return getDvtVMUArchitectureClass()
}

type DvtVMUArchitectureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUArchitectureClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUArchitectureClass) Alloc() DvtVMUArchitecture {
	rv := objc.SendIfResponds[DvtVMUArchitecture](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUArchitecture.CpuSubtype]
//   - [DvtVMUArchitecture.CpuType]
//   - [DvtVMUArchitecture.EncodeWithCoder]
//   - [DvtVMUArchitecture.Is32Bit]
//   - [DvtVMUArchitecture.Is64Bit]
//   - [DvtVMUArchitecture.IsBigEndian]
//   - [DvtVMUArchitecture.IsEqualToArchitecture]
//   - [DvtVMUArchitecture.IsLittleEndian]
//   - [DvtVMUArchitecture.MatchesArchitecture]
//   - [DvtVMUArchitecture.InitWithCoder]
//   - [DvtVMUArchitecture.InitWithCpuTypeCpuSubtype]
type DvtVMUArchitecture struct {
	objectivec.Object
}

// DvtVMUArchitectureFromID constructs a [DvtVMUArchitecture] from an objc.ID.
func DvtVMUArchitectureFromID(id objc.ID) DvtVMUArchitecture {
	return DvtVMUArchitecture{objectivec.Object{ID: id}}
}

// DVT_VMUArchitectureFromID is an alias for [DvtVMUArchitectureFromID] for cross-framework compatibility.
func DVT_VMUArchitectureFromID(id objc.ID) DvtVMUArchitecture { return DvtVMUArchitectureFromID(id) }

// Ensure DvtVMUArchitecture implements IDvtVMUArchitecture.
var _ IDvtVMUArchitecture = DvtVMUArchitecture{}

// An interface definition for the [DvtVMUArchitecture] class.
//
// # Methods
//
//   - [IDvtVMUArchitecture.CpuSubtype]
//   - [IDvtVMUArchitecture.CpuType]
//   - [IDvtVMUArchitecture.EncodeWithCoder]
//   - [IDvtVMUArchitecture.Is32Bit]
//   - [IDvtVMUArchitecture.Is64Bit]
//   - [IDvtVMUArchitecture.IsBigEndian]
//   - [IDvtVMUArchitecture.IsEqualToArchitecture]
//   - [IDvtVMUArchitecture.IsLittleEndian]
//   - [IDvtVMUArchitecture.MatchesArchitecture]
//   - [IDvtVMUArchitecture.InitWithCoder]
//   - [IDvtVMUArchitecture.InitWithCpuTypeCpuSubtype]
type IDvtVMUArchitecture interface {
	objectivec.IObject

	// Topic: Methods

	CpuSubtype() int32
	CpuType() int32
	EncodeWithCoder(coder foundation.INSCoder)
	Is32Bit() bool
	Is64Bit() bool
	IsBigEndian() bool
	IsEqualToArchitecture(architecture objectivec.IObject) bool
	IsLittleEndian() bool
	MatchesArchitecture(architecture objectivec.IObject) bool
	InitWithCoder(coder foundation.INSCoder) DvtVMUArchitecture
	InitWithCpuTypeCpuSubtype(type_ int32, subtype int32) DvtVMUArchitecture
}

// Init initializes the instance.
func (d DvtVMUArchitecture) Init() DvtVMUArchitecture {
	rv := objc.SendIfResponds[DvtVMUArchitecture](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUArchitecture) Autorelease() DvtVMUArchitecture {
	rv := objc.SendIfResponds[DvtVMUArchitecture](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUArchitecture creates a new DvtVMUArchitecture instance.
func NewDvtVMUArchitecture() DvtVMUArchitecture {
	class := getDvtVMUArchitectureClass()
	rv := objc.SendIfResponds[DvtVMUArchitecture](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUArchitectureWithCoder(coder objectivec.IObject) DvtVMUArchitecture {
	instance := getDvtVMUArchitectureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUArchitecture{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DvtVMUArchitectureFromID(rv)
}

func NewDvtVMUArchitectureWithCpuTypeCpuSubtype(type_ int32, subtype int32) DvtVMUArchitecture {
	instance := getDvtVMUArchitectureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCpuType:cpuSubtype:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUArchitecture{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCpuType:cpuSubtype:"), type_, subtype)
	return DvtVMUArchitectureFromID(rv)
}

func (d DvtVMUArchitecture) CpuSubtype() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("cpuSubtype"))
	return rv
}
func (d DvtVMUArchitecture) CpuType() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("cpuType"))
	return rv
}
func (d DvtVMUArchitecture) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DvtVMUArchitecture) Is32Bit() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("is32Bit"))
	return rv
}
func (d DvtVMUArchitecture) Is64Bit() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("is64Bit"))
	return rv
}
func (d DvtVMUArchitecture) IsBigEndian() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isBigEndian"))
	return rv
}
func (d DvtVMUArchitecture) IsEqualToArchitecture(architecture objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isEqualToArchitecture:"), architecture)
	return rv
}
func (d DvtVMUArchitecture) IsLittleEndian() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isLittleEndian"))
	return rv
}
func (d DvtVMUArchitecture) MatchesArchitecture(architecture objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("matchesArchitecture:"), architecture)
	return rv
}
func (d DvtVMUArchitecture) InitWithCoder(coder foundation.INSCoder) DvtVMUArchitecture {
	rv := objc.SendIfResponds[DvtVMUArchitecture](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (d DvtVMUArchitecture) InitWithCpuTypeCpuSubtype(type_ int32, subtype int32) DvtVMUArchitecture {
	rv := objc.SendIfResponds[DvtVMUArchitecture](d.ID, objc.Sel("initWithCpuType:cpuSubtype:"), type_, subtype)
	return rv
}

func (_DvtVMUArchitectureClass DvtVMUArchitectureClass) AnyArchitecture() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUArchitectureClass.class), objc.Sel("anyArchitecture"))
	return objectivec.Object{ID: rv}
}
func (_DvtVMUArchitectureClass DvtVMUArchitectureClass) ArchitectureWithCpuTypeCpuSubtype(type_ int32, subtype int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUArchitectureClass.class), objc.Sel("architectureWithCpuType:cpuSubtype:"), type_, subtype)
	return objectivec.Object{ID: rv}
}
func (_DvtVMUArchitectureClass DvtVMUArchitectureClass) ArmArchitecture() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUArchitectureClass.class), objc.Sel("armArchitecture"))
	return objectivec.Object{ID: rv}
}
func (_DvtVMUArchitectureClass DvtVMUArchitectureClass) CurrentArchitecture() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUArchitectureClass.class), objc.Sel("currentArchitecture"))
	return objectivec.Object{ID: rv}
}
func (_DvtVMUArchitectureClass DvtVMUArchitectureClass) I386Architecture() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUArchitectureClass.class), objc.Sel("i386Architecture"))
	return objectivec.Object{ID: rv}
}
func (_DvtVMUArchitectureClass DvtVMUArchitectureClass) Ppc32Architecture() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUArchitectureClass.class), objc.Sel("ppc32Architecture"))
	return objectivec.Object{ID: rv}
}
func (_DvtVMUArchitectureClass DvtVMUArchitectureClass) Ppc64Architecture() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUArchitectureClass.class), objc.Sel("ppc64Architecture"))
	return objectivec.Object{ID: rv}
}
func (_DvtVMUArchitectureClass DvtVMUArchitectureClass) PpcArchitecture() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUArchitectureClass.class), objc.Sel("ppcArchitecture"))
	return objectivec.Object{ID: rv}
}
func (_DvtVMUArchitectureClass DvtVMUArchitectureClass) X86_32Architecture() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUArchitectureClass.class), objc.Sel("x86_32Architecture"))
	return objectivec.Object{ID: rv}
}
func (_DvtVMUArchitectureClass DvtVMUArchitectureClass) X86_64Architecture() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUArchitectureClass.class), objc.Sel("x86_64Architecture"))
	return objectivec.Object{ID: rv}
}
