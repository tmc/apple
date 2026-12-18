// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUArchitecture] class.
var (
	_VMUArchitectureClass     VMUArchitectureClass
	_VMUArchitectureClassOnce sync.Once
)

func getVMUArchitectureClass() VMUArchitectureClass {
	_VMUArchitectureClassOnce.Do(func() {
		_VMUArchitectureClass = VMUArchitectureClass{class: objc.GetClass("VMUArchitecture")}
	})
	return _VMUArchitectureClass
}

// GetVMUArchitectureClass returns the class object for VMUArchitecture.
func GetVMUArchitectureClass() VMUArchitectureClass {
	return getVMUArchitectureClass()
}

type VMUArchitectureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUArchitectureClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUArchitectureClass) Alloc() VMUArchitecture {
	rv := objc.SendIfResponds[VMUArchitecture](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUArchitecture.CpuSubtype]
//   - [VMUArchitecture.CpuType]
//   - [VMUArchitecture.EncodeWithCoder]
//   - [VMUArchitecture.Is32Bit]
//   - [VMUArchitecture.Is64Bit]
//   - [VMUArchitecture.IsBigEndian]
//   - [VMUArchitecture.IsEqualToArchitecture]
//   - [VMUArchitecture.IsLittleEndian]
//   - [VMUArchitecture.MatchesArchitecture]
//   - [VMUArchitecture.InitWithCoder]
//   - [VMUArchitecture.InitWithCpuTypeCpuSubtype]
type VMUArchitecture struct {
	objectivec.Object
}

// VMUArchitectureFromID constructs a [VMUArchitecture] from an objc.ID.
func VMUArchitectureFromID(id objc.ID) VMUArchitecture {
	return VMUArchitecture{objectivec.Object{ID: id}}
}

// Ensure VMUArchitecture implements IVMUArchitecture.
var _ IVMUArchitecture = VMUArchitecture{}

// An interface definition for the [VMUArchitecture] class.
//
// # Methods
//
//   - [IVMUArchitecture.CpuSubtype]
//   - [IVMUArchitecture.CpuType]
//   - [IVMUArchitecture.EncodeWithCoder]
//   - [IVMUArchitecture.Is32Bit]
//   - [IVMUArchitecture.Is64Bit]
//   - [IVMUArchitecture.IsBigEndian]
//   - [IVMUArchitecture.IsEqualToArchitecture]
//   - [IVMUArchitecture.IsLittleEndian]
//   - [IVMUArchitecture.MatchesArchitecture]
//   - [IVMUArchitecture.InitWithCoder]
//   - [IVMUArchitecture.InitWithCpuTypeCpuSubtype]
type IVMUArchitecture interface {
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
	InitWithCoder(coder foundation.INSCoder) VMUArchitecture
	InitWithCpuTypeCpuSubtype(type_ int32, subtype int32) VMUArchitecture
}

// Init initializes the instance.
func (v VMUArchitecture) Init() VMUArchitecture {
	rv := objc.SendIfResponds[VMUArchitecture](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUArchitecture) Autorelease() VMUArchitecture {
	rv := objc.SendIfResponds[VMUArchitecture](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUArchitecture creates a new VMUArchitecture instance.
func NewVMUArchitecture() VMUArchitecture {
	class := getVMUArchitectureClass()
	rv := objc.SendIfResponds[VMUArchitecture](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUArchitectureWithCoder(coder objectivec.IObject) VMUArchitecture {
	instance := getVMUArchitectureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUArchitecture{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return VMUArchitectureFromID(rv)
}

func NewVMUArchitectureWithCpuTypeCpuSubtype(type_ int32, subtype int32) VMUArchitecture {
	instance := getVMUArchitectureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCpuType:cpuSubtype:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUArchitecture{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCpuType:cpuSubtype:"), type_, subtype)
	return VMUArchitectureFromID(rv)
}

func (v VMUArchitecture) CpuSubtype() int32 {
	rv := objc.SendIfResponds[int32](v.ID, objc.Sel("cpuSubtype"))
	return rv
}
func (v VMUArchitecture) CpuType() int32 {
	rv := objc.SendIfResponds[int32](v.ID, objc.Sel("cpuType"))
	return rv
}
func (v VMUArchitecture) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (v VMUArchitecture) Is32Bit() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("is32Bit"))
	return rv
}
func (v VMUArchitecture) Is64Bit() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("is64Bit"))
	return rv
}
func (v VMUArchitecture) IsBigEndian() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isBigEndian"))
	return rv
}
func (v VMUArchitecture) IsEqualToArchitecture(architecture objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isEqualToArchitecture:"), architecture)
	return rv
}
func (v VMUArchitecture) IsLittleEndian() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isLittleEndian"))
	return rv
}
func (v VMUArchitecture) MatchesArchitecture(architecture objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("matchesArchitecture:"), architecture)
	return rv
}
func (v VMUArchitecture) InitWithCoder(coder foundation.INSCoder) VMUArchitecture {
	rv := objc.SendIfResponds[VMUArchitecture](v.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (v VMUArchitecture) InitWithCpuTypeCpuSubtype(type_ int32, subtype int32) VMUArchitecture {
	rv := objc.SendIfResponds[VMUArchitecture](v.ID, objc.Sel("initWithCpuType:cpuSubtype:"), type_, subtype)
	return rv
}

func (_VMUArchitectureClass VMUArchitectureClass) AnyArchitecture() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUArchitectureClass.class), objc.Sel("anyArchitecture"))
	return objectivec.Object{ID: rv}
}
func (_VMUArchitectureClass VMUArchitectureClass) ArchitectureWithCpuTypeCpuSubtype(type_ int32, subtype int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUArchitectureClass.class), objc.Sel("architectureWithCpuType:cpuSubtype:"), type_, subtype)
	return objectivec.Object{ID: rv}
}
func (_VMUArchitectureClass VMUArchitectureClass) ArmArchitecture() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUArchitectureClass.class), objc.Sel("armArchitecture"))
	return objectivec.Object{ID: rv}
}
func (_VMUArchitectureClass VMUArchitectureClass) CurrentArchitecture() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUArchitectureClass.class), objc.Sel("currentArchitecture"))
	return objectivec.Object{ID: rv}
}
func (_VMUArchitectureClass VMUArchitectureClass) I386Architecture() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUArchitectureClass.class), objc.Sel("i386Architecture"))
	return objectivec.Object{ID: rv}
}
func (_VMUArchitectureClass VMUArchitectureClass) Ppc32Architecture() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUArchitectureClass.class), objc.Sel("ppc32Architecture"))
	return objectivec.Object{ID: rv}
}
func (_VMUArchitectureClass VMUArchitectureClass) Ppc64Architecture() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUArchitectureClass.class), objc.Sel("ppc64Architecture"))
	return objectivec.Object{ID: rv}
}
func (_VMUArchitectureClass VMUArchitectureClass) PpcArchitecture() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUArchitectureClass.class), objc.Sel("ppcArchitecture"))
	return objectivec.Object{ID: rv}
}
func (_VMUArchitectureClass VMUArchitectureClass) X86_32Architecture() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUArchitectureClass.class), objc.Sel("x86_32Architecture"))
	return objectivec.Object{ID: rv}
}
func (_VMUArchitectureClass VMUArchitectureClass) X86_64Architecture() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUArchitectureClass.class), objc.Sel("x86_64Architecture"))
	return objectivec.Object{ID: rv}
}
