// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTKPKDebugCodeSet] class.
var (
	_DTKPKDebugCodeSetClass     DTKPKDebugCodeSetClass
	_DTKPKDebugCodeSetClassOnce sync.Once
)

func getDTKPKDebugCodeSetClass() DTKPKDebugCodeSetClass {
	_DTKPKDebugCodeSetClassOnce.Do(func() {
		_DTKPKDebugCodeSetClass = DTKPKDebugCodeSetClass{class: objc.GetClass("DTKPKDebugCodeSet")}
	})
	return _DTKPKDebugCodeSetClass
}

// GetDTKPKDebugCodeSetClass returns the class object for DTKPKDebugCodeSet.
func GetDTKPKDebugCodeSetClass() DTKPKDebugCodeSetClass {
	return getDTKPKDebugCodeSetClass()
}

type DTKPKDebugCodeSetClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTKPKDebugCodeSetClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTKPKDebugCodeSetClass) Alloc() DTKPKDebugCodeSet {
	rv := objc.SendIfResponds[DTKPKDebugCodeSet](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTKPKDebugCodeSet.AddClass]
//   - [DTKPKDebugCodeSet.AddClassSubclassID]
//   - [DTKPKDebugCodeSet.AddClassSubclassIDCode]
//   - [DTKPKDebugCodeSet.AddCodeSet]
//   - [DTKPKDebugCodeSet.AddCodes]
//   - [DTKPKDebugCodeSet.ContainsClass]
//   - [DTKPKDebugCodeSet.ContainsClassSubclassID]
//   - [DTKPKDebugCodeSet.ConvertLegacyCodes]
//   - [DTKPKDebugCodeSet.CreateFilterMask]
//   - [DTKPKDebugCodeSet.CreateKperfFilter]
//   - [DTKPKDebugCodeSet.KdebugCodes]
//   - [DTKPKDebugCodeSet.LegacyXML]
//   - [DTKPKDebugCodeSet.InitWithCodes]
//   - [DTKPKDebugCodeSet.InitWithLegacyCodes]
type DTKPKDebugCodeSet struct {
	objectivec.Object
}

// DTKPKDebugCodeSetFromID constructs a [DTKPKDebugCodeSet] from an objc.ID.
func DTKPKDebugCodeSetFromID(id objc.ID) DTKPKDebugCodeSet {
	return DTKPKDebugCodeSet{objectivec.Object{ID: id}}
}

// Ensure DTKPKDebugCodeSet implements IDTKPKDebugCodeSet.
var _ IDTKPKDebugCodeSet = DTKPKDebugCodeSet{}

// An interface definition for the [DTKPKDebugCodeSet] class.
//
// # Methods
//
//   - [IDTKPKDebugCodeSet.AddClass]
//   - [IDTKPKDebugCodeSet.AddClassSubclassID]
//   - [IDTKPKDebugCodeSet.AddClassSubclassIDCode]
//   - [IDTKPKDebugCodeSet.AddCodeSet]
//   - [IDTKPKDebugCodeSet.AddCodes]
//   - [IDTKPKDebugCodeSet.ContainsClass]
//   - [IDTKPKDebugCodeSet.ContainsClassSubclassID]
//   - [IDTKPKDebugCodeSet.ConvertLegacyCodes]
//   - [IDTKPKDebugCodeSet.CreateFilterMask]
//   - [IDTKPKDebugCodeSet.CreateKperfFilter]
//   - [IDTKPKDebugCodeSet.KdebugCodes]
//   - [IDTKPKDebugCodeSet.LegacyXML]
//   - [IDTKPKDebugCodeSet.InitWithCodes]
//   - [IDTKPKDebugCodeSet.InitWithLegacyCodes]
type IDTKPKDebugCodeSet interface {
	objectivec.IObject

	// Topic: Methods

	AddClass(class uint32)
	AddClassSubclassID(class uint32, id uint32)
	AddClassSubclassIDCode(class uint32, id uint32, code uint32)
	AddCodeSet(set objectivec.IObject)
	AddCodes(codes objectivec.IObject)
	ContainsClass(class uint32) bool
	ContainsClassSubclassID(class uint32, id uint32) bool
	ConvertLegacyCodes()
	CreateFilterMask(mask bool) string
	CreateKperfFilter() KperfKdebugFilterRef
	KdebugCodes() foundation.INSSet
	LegacyXML() objectivec.IObject
	InitWithCodes(codes objectivec.IObject) DTKPKDebugCodeSet
	InitWithLegacyCodes(codes objectivec.IObject) DTKPKDebugCodeSet
}

// Init initializes the instance.
func (d DTKPKDebugCodeSet) Init() DTKPKDebugCodeSet {
	rv := objc.SendIfResponds[DTKPKDebugCodeSet](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTKPKDebugCodeSet) Autorelease() DTKPKDebugCodeSet {
	rv := objc.SendIfResponds[DTKPKDebugCodeSet](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTKPKDebugCodeSet creates a new DTKPKDebugCodeSet instance.
func NewDTKPKDebugCodeSet() DTKPKDebugCodeSet {
	class := getDTKPKDebugCodeSetClass()
	rv := objc.SendIfResponds[DTKPKDebugCodeSet](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTKPKDebugCodeSetWithCodes(codes objectivec.IObject) DTKPKDebugCodeSet {
	instance := getDTKPKDebugCodeSetClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCodes:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTKPKDebugCodeSet{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCodes:"), codes)
	return DTKPKDebugCodeSetFromID(rv)
}

func NewDTKPKDebugCodeSetWithLegacyCodes(codes objectivec.IObject) DTKPKDebugCodeSet {
	instance := getDTKPKDebugCodeSetClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithLegacyCodes:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTKPKDebugCodeSet{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithLegacyCodes:"), codes)
	return DTKPKDebugCodeSetFromID(rv)
}

func (d DTKPKDebugCodeSet) AddClass(class uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addClass:"), class)
}
func (d DTKPKDebugCodeSet) AddClassSubclassID(class uint32, id uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addClass:subclassID:"), class, id)
}
func (d DTKPKDebugCodeSet) AddClassSubclassIDCode(class uint32, id uint32, code uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addClass:subclassID:code:"), class, id, code)
}
func (d DTKPKDebugCodeSet) AddCodeSet(set objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addCodeSet:"), set)
}
func (d DTKPKDebugCodeSet) AddCodes(codes objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addCodes:"), codes)
}
func (d DTKPKDebugCodeSet) ContainsClass(class uint32) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("containsClass:"), class)
	return rv
}
func (d DTKPKDebugCodeSet) ContainsClassSubclassID(class uint32, id uint32) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("containsClass:subclassID:"), class, id)
	return rv
}
func (d DTKPKDebugCodeSet) ConvertLegacyCodes() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("convertLegacyCodes"))
}
func (d DTKPKDebugCodeSet) CreateFilterMask(mask bool) string {
	rv := objc.SendIfResponds[*byte](d.ID, objc.Sel("createFilterMask:"), mask)
	return objc.GoString(rv)
}
func (d DTKPKDebugCodeSet) CreateKperfFilter() KperfKdebugFilterRef {
	rv := objc.SendIfResponds[KperfKdebugFilterRef](d.ID, objc.Sel("createKperfFilter"))
	return KperfKdebugFilterRef(rv)
}
func (d DTKPKDebugCodeSet) LegacyXML() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("legacyXML"))
	return objectivec.Object{ID: rv}
}
func (d DTKPKDebugCodeSet) InitWithCodes(codes objectivec.IObject) DTKPKDebugCodeSet {
	rv := objc.SendIfResponds[DTKPKDebugCodeSet](d.ID, objc.Sel("initWithCodes:"), codes)
	return rv
}
func (d DTKPKDebugCodeSet) InitWithLegacyCodes(codes objectivec.IObject) DTKPKDebugCodeSet {
	rv := objc.SendIfResponds[DTKPKDebugCodeSet](d.ID, objc.Sel("initWithLegacyCodes:"), codes)
	return rv
}

func (_DTKPKDebugCodeSetClass DTKPKDebugCodeSetClass) ReleaseFilterMask(mask string) {
	objc.SendIfResponds[struct{}](objc.ID(_DTKPKDebugCodeSetClass.class), objc.Sel("releaseFilterMask:"), unsafe.Pointer(unsafe.StringData(mask+"\x00")))
}
func (_DTKPKDebugCodeSetClass DTKPKDebugCodeSetClass) ReleaseKperfFilter(filter KperfKdebugFilterRef) {
	objc.SendIfResponds[struct{}](objc.ID(_DTKPKDebugCodeSetClass.class), objc.Sel("releaseKperfFilter:"), filter)
}

func (d DTKPKDebugCodeSet) KdebugCodes() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("kdebugCodes"))
	return foundation.NSSetFromID(objc.ID(rv))
}
