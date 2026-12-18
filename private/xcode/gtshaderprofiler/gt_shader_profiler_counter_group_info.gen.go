// Code generated from Apple documentation for gtshaderprofiler. DO NOT EDIT.

package gtshaderprofiler

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTShaderProfilerCounterGroupInfo] class.
var (
	_GTShaderProfilerCounterGroupInfoClass     GTShaderProfilerCounterGroupInfoClass
	_GTShaderProfilerCounterGroupInfoClassOnce sync.Once
)

func getGTShaderProfilerCounterGroupInfoClass() GTShaderProfilerCounterGroupInfoClass {
	_GTShaderProfilerCounterGroupInfoClassOnce.Do(func() {
		_GTShaderProfilerCounterGroupInfoClass = GTShaderProfilerCounterGroupInfoClass{class: objc.GetClass("GTShaderProfilerCounterGroupInfo")}
	})
	return _GTShaderProfilerCounterGroupInfoClass
}

// GetGTShaderProfilerCounterGroupInfoClass returns the class object for GTShaderProfilerCounterGroupInfo.
func GetGTShaderProfilerCounterGroupInfoClass() GTShaderProfilerCounterGroupInfoClass {
	return getGTShaderProfilerCounterGroupInfoClass()
}

type GTShaderProfilerCounterGroupInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTShaderProfilerCounterGroupInfoClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTShaderProfilerCounterGroupInfoClass) Alloc() GTShaderProfilerCounterGroupInfo {
	rv := objc.SendIfResponds[GTShaderProfilerCounterGroupInfo](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTShaderProfilerCounterGroupInfo.BasisCondition]
//   - [GTShaderProfilerCounterGroupInfo.BasisCounter]
//   - [GTShaderProfilerCounterGroupInfo.Counters]
//   - [GTShaderProfilerCounterGroupInfo.DisplayStyle]
//   - [GTShaderProfilerCounterGroupInfo.MaskInCompute]
//   - [GTShaderProfilerCounterGroupInfo.Name]
//   - [GTShaderProfilerCounterGroupInfo.ResourceLink]
//   - [GTShaderProfilerCounterGroupInfo.SumCounterIndex]
//   - [GTShaderProfilerCounterGroupInfo.ValueRange]
//   - [GTShaderProfilerCounterGroupInfo.InitWithSpecParent]
//   - [GTShaderProfilerCounterGroupInfo.Description]
type GTShaderProfilerCounterGroupInfo struct {
	objectivec.Object
}

// GTShaderProfilerCounterGroupInfoFromID constructs a [GTShaderProfilerCounterGroupInfo] from an objc.ID.
func GTShaderProfilerCounterGroupInfoFromID(id objc.ID) GTShaderProfilerCounterGroupInfo {
	return GTShaderProfilerCounterGroupInfo{objectivec.Object{ID: id}}
}

// Ensure GTShaderProfilerCounterGroupInfo implements IGTShaderProfilerCounterGroupInfo.
var _ IGTShaderProfilerCounterGroupInfo = GTShaderProfilerCounterGroupInfo{}

// An interface definition for the [GTShaderProfilerCounterGroupInfo] class.
//
// # Methods
//
//   - [IGTShaderProfilerCounterGroupInfo.BasisCondition]
//   - [IGTShaderProfilerCounterGroupInfo.BasisCounter]
//   - [IGTShaderProfilerCounterGroupInfo.Counters]
//   - [IGTShaderProfilerCounterGroupInfo.DisplayStyle]
//   - [IGTShaderProfilerCounterGroupInfo.MaskInCompute]
//   - [IGTShaderProfilerCounterGroupInfo.Name]
//   - [IGTShaderProfilerCounterGroupInfo.ResourceLink]
//   - [IGTShaderProfilerCounterGroupInfo.SumCounterIndex]
//   - [IGTShaderProfilerCounterGroupInfo.ValueRange]
//   - [IGTShaderProfilerCounterGroupInfo.InitWithSpecParent]
//   - [IGTShaderProfilerCounterGroupInfo.Description]
type IGTShaderProfilerCounterGroupInfo interface {
	objectivec.IObject

	// Topic: Methods

	BasisCondition() int32
	BasisCounter() string
	Counters() foundation.INSArray
	DisplayStyle() uint64
	MaskInCompute() bool
	Name() string
	ResourceLink() uint64
	SumCounterIndex() uint64
	ValueRange() foundation.Range
	InitWithSpecParent(spec objectivec.IObject, parent objectivec.IObject) GTShaderProfilerCounterGroupInfo
	Description() string
}

// Init initializes the instance.
func (g GTShaderProfilerCounterGroupInfo) Init() GTShaderProfilerCounterGroupInfo {
	rv := objc.SendIfResponds[GTShaderProfilerCounterGroupInfo](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTShaderProfilerCounterGroupInfo) Autorelease() GTShaderProfilerCounterGroupInfo {
	rv := objc.SendIfResponds[GTShaderProfilerCounterGroupInfo](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTShaderProfilerCounterGroupInfo creates a new GTShaderProfilerCounterGroupInfo instance.
func NewGTShaderProfilerCounterGroupInfo() GTShaderProfilerCounterGroupInfo {
	class := getGTShaderProfilerCounterGroupInfoClass()
	rv := objc.SendIfResponds[GTShaderProfilerCounterGroupInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTShaderProfilerCounterGroupInfoWithSpecParent(spec objectivec.IObject, parent objectivec.IObject) GTShaderProfilerCounterGroupInfo {
	instance := getGTShaderProfilerCounterGroupInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSpec:parent:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTShaderProfilerCounterGroupInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSpec:parent:"), spec, parent)
	return GTShaderProfilerCounterGroupInfoFromID(rv)
}

func (g GTShaderProfilerCounterGroupInfo) InitWithSpecParent(spec objectivec.IObject, parent objectivec.IObject) GTShaderProfilerCounterGroupInfo {
	rv := objc.SendIfResponds[GTShaderProfilerCounterGroupInfo](g.ID, objc.Sel("initWithSpec:parent:"), spec, parent)
	return rv
}

func (_GTShaderProfilerCounterGroupInfoClass GTShaderProfilerCounterGroupInfoClass) StringToResourceLink(link objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_GTShaderProfilerCounterGroupInfoClass.class), objc.Sel("stringToResourceLink:"), link)
	return rv
}

func (g GTShaderProfilerCounterGroupInfo) BasisCondition() int32 {
	rv := objc.SendIfResponds[int32](g.ID, objc.Sel("basisCondition"))
	return rv
}
func (g GTShaderProfilerCounterGroupInfo) BasisCounter() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("basisCounter"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTShaderProfilerCounterGroupInfo) Counters() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("counters"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTShaderProfilerCounterGroupInfo) Description() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTShaderProfilerCounterGroupInfo) DisplayStyle() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("displayStyle"))
	return rv
}
func (g GTShaderProfilerCounterGroupInfo) MaskInCompute() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("maskInCompute"))
	return rv
}
func (g GTShaderProfilerCounterGroupInfo) Name() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTShaderProfilerCounterGroupInfo) ResourceLink() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("resourceLink"))
	return rv
}
func (g GTShaderProfilerCounterGroupInfo) SumCounterIndex() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("sumCounterIndex"))
	return rv
}
func (g GTShaderProfilerCounterGroupInfo) ValueRange() foundation.Range {
	rv := objc.SendIfResponds[foundation.NSRange](g.ID, objc.Sel("valueRange"))
	return foundation.Range(rv)
}
