// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTCPUClusterInfo] class.
var (
	_DTCPUClusterInfoClass     DTCPUClusterInfoClass
	_DTCPUClusterInfoClassOnce sync.Once
)

func getDTCPUClusterInfoClass() DTCPUClusterInfoClass {
	_DTCPUClusterInfoClassOnce.Do(func() {
		_DTCPUClusterInfoClass = DTCPUClusterInfoClass{class: objc.GetClass("DTCPUClusterInfo")}
	})
	return _DTCPUClusterInfoClass
}

// GetDTCPUClusterInfoClass returns the class object for DTCPUClusterInfo.
func GetDTCPUClusterInfoClass() DTCPUClusterInfoClass {
	return getDTCPUClusterInfoClass()
}

type DTCPUClusterInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTCPUClusterInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTCPUClusterInfoClass) Alloc() DTCPUClusterInfo {
	rv := objc.SendIfResponds[DTCPUClusterInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTCPUClusterInfo._requiresPNameSwap]
//   - [DTCPUClusterInfo.AbbreviatedName]
//   - [DTCPUClusterInfo.ClusterFlags]
//   - [DTCPUClusterInfo.ClusterID]
//   - [DTCPUClusterInfo.CoreKind]
//   - [DTCPUClusterInfo.CpuFamily]
//   - [DTCPUClusterInfo.EncodeWithCoder]
//   - [DTCPUClusterInfo.IsEfficiencyCore]
//   - [DTCPUClusterInfo.IsMCore]
//   - [DTCPUClusterInfo.IsPerformanceCore]
//   - [DTCPUClusterInfo.Name]
//   - [DTCPUClusterInfo.InitWithClusterIDFlags]
//   - [DTCPUClusterInfo.InitWithClusterIDFlagsCoreKindCpuFamily]
//   - [DTCPUClusterInfo.InitWithCoder]
type DTCPUClusterInfo struct {
	objectivec.Object
}

// DTCPUClusterInfoFromID constructs a [DTCPUClusterInfo] from an objc.ID.
func DTCPUClusterInfoFromID(id objc.ID) DTCPUClusterInfo {
	return DTCPUClusterInfo{objectivec.Object{ID: id}}
}

// Ensure DTCPUClusterInfo implements IDTCPUClusterInfo.
var _ IDTCPUClusterInfo = DTCPUClusterInfo{}

// An interface definition for the [DTCPUClusterInfo] class.
//
// # Methods
//
//   - [IDTCPUClusterInfo._requiresPNameSwap]
//   - [IDTCPUClusterInfo.AbbreviatedName]
//   - [IDTCPUClusterInfo.ClusterFlags]
//   - [IDTCPUClusterInfo.ClusterID]
//   - [IDTCPUClusterInfo.CoreKind]
//   - [IDTCPUClusterInfo.CpuFamily]
//   - [IDTCPUClusterInfo.EncodeWithCoder]
//   - [IDTCPUClusterInfo.IsEfficiencyCore]
//   - [IDTCPUClusterInfo.IsMCore]
//   - [IDTCPUClusterInfo.IsPerformanceCore]
//   - [IDTCPUClusterInfo.Name]
//   - [IDTCPUClusterInfo.InitWithClusterIDFlags]
//   - [IDTCPUClusterInfo.InitWithClusterIDFlagsCoreKindCpuFamily]
//   - [IDTCPUClusterInfo.InitWithCoder]
type IDTCPUClusterInfo interface {
	objectivec.IObject

	// Topic: Methods

	_requiresPNameSwap() bool
	AbbreviatedName() string
	ClusterFlags() uint64
	ClusterID() uint64
	CoreKind() uint64
	CpuFamily() int32
	EncodeWithCoder(coder foundation.INSCoder)
	IsEfficiencyCore() bool
	IsMCore() bool
	IsPerformanceCore() bool
	Name() string
	InitWithClusterIDFlags(id uint64, flags uint64) DTCPUClusterInfo
	InitWithClusterIDFlagsCoreKindCpuFamily(id uint64, flags uint64, kind uint64, family int32) DTCPUClusterInfo
	InitWithCoder(coder foundation.INSCoder) DTCPUClusterInfo
}

// Init initializes the instance.
func (d DTCPUClusterInfo) Init() DTCPUClusterInfo {
	rv := objc.SendIfResponds[DTCPUClusterInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTCPUClusterInfo) Autorelease() DTCPUClusterInfo {
	rv := objc.SendIfResponds[DTCPUClusterInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTCPUClusterInfo creates a new DTCPUClusterInfo instance.
func NewDTCPUClusterInfo() DTCPUClusterInfo {
	class := getDTCPUClusterInfoClass()
	rv := objc.SendIfResponds[DTCPUClusterInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTCPUClusterInfoWithClusterIDFlags(id uint64, flags uint64) DTCPUClusterInfo {
	instance := getDTCPUClusterInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithClusterID:flags:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTCPUClusterInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithClusterID:flags:"), id, flags)
	return DTCPUClusterInfoFromID(rv)
}

func NewDTCPUClusterInfoWithClusterIDFlagsCoreKindCpuFamily(id uint64, flags uint64, kind uint64, family int32) DTCPUClusterInfo {
	instance := getDTCPUClusterInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithClusterID:flags:coreKind:cpuFamily:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTCPUClusterInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithClusterID:flags:coreKind:cpuFamily:"), id, flags, kind, family)
	return DTCPUClusterInfoFromID(rv)
}

func NewDTCPUClusterInfoWithCoder(coder objectivec.IObject) DTCPUClusterInfo {
	instance := getDTCPUClusterInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTCPUClusterInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DTCPUClusterInfoFromID(rv)
}

func (d DTCPUClusterInfo) _requiresPNameSwap() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_requiresPNameSwap"))
	return rv
}

// RequiresPNameSwap is an exported wrapper for the private method _requiresPNameSwap.
func (d DTCPUClusterInfo) RequiresPNameSwap() (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_requiresPNameSwap")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_requiresPNameSwap"}
		return false, err
	}
	return d._requiresPNameSwap(), nil
}

// CanRequiresPNameSwap reports whether the receiver responds to the private selector _requiresPNameSwap.
func (d DTCPUClusterInfo) CanRequiresPNameSwap() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_requiresPNameSwap"))
}
func (d DTCPUClusterInfo) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DTCPUClusterInfo) InitWithClusterIDFlags(id uint64, flags uint64) DTCPUClusterInfo {
	rv := objc.SendIfResponds[DTCPUClusterInfo](d.ID, objc.Sel("initWithClusterID:flags:"), id, flags)
	return rv
}
func (d DTCPUClusterInfo) InitWithClusterIDFlagsCoreKindCpuFamily(id uint64, flags uint64, kind uint64, family int32) DTCPUClusterInfo {
	rv := objc.SendIfResponds[DTCPUClusterInfo](d.ID, objc.Sel("initWithClusterID:flags:coreKind:cpuFamily:"), id, flags, kind, family)
	return rv
}
func (d DTCPUClusterInfo) InitWithCoder(coder foundation.INSCoder) DTCPUClusterInfo {
	rv := objc.SendIfResponds[DTCPUClusterInfo](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_DTCPUClusterInfoClass DTCPUClusterInfoClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DTCPUClusterInfoClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DTCPUClusterInfo) AbbreviatedName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("abbreviatedName"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTCPUClusterInfo) ClusterFlags() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("clusterFlags"))
	return rv
}
func (d DTCPUClusterInfo) ClusterID() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("clusterID"))
	return rv
}
func (d DTCPUClusterInfo) CoreKind() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("coreKind"))
	return rv
}
func (d DTCPUClusterInfo) CpuFamily() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("cpuFamily"))
	return rv
}
func (d DTCPUClusterInfo) IsEfficiencyCore() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isEfficiencyCore"))
	return rv
}
func (d DTCPUClusterInfo) IsMCore() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isMCore"))
	return rv
}
func (d DTCPUClusterInfo) IsPerformanceCore() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isPerformanceCore"))
	return rv
}
func (d DTCPUClusterInfo) Name() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
