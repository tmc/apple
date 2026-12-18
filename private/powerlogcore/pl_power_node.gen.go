// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLPowerNode] class.
var (
	_PLPowerNodeClass     PLPowerNodeClass
	_PLPowerNodeClassOnce sync.Once
)

func getPLPowerNodeClass() PLPowerNodeClass {
	_PLPowerNodeClassOnce.Do(func() {
		_PLPowerNodeClass = PLPowerNodeClass{class: objc.GetClass("PLPowerNode")}
	})
	return _PLPowerNodeClass
}

// GetPLPowerNodeClass returns the class object for PLPowerNode.
func GetPLPowerNodeClass() PLPowerNodeClass {
	return getPLPowerNodeClass()
}

type PLPowerNodeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLPowerNodeClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLPowerNodeClass) Alloc() PLPowerNode {
	rv := objc.SendIfResponds[PLPowerNode](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLPowerNode.BgAudioTime]
//   - [PLPowerNode.SetBgAudioTime]
//   - [PLPowerNode.BgEnergy]
//   - [PLPowerNode.SetBgEnergy]
//   - [PLPowerNode.BgLocationTime]
//   - [PLPowerNode.SetBgLocationTime]
//   - [PLPowerNode.BgTime]
//   - [PLPowerNode.SetBgTime]
//   - [PLPowerNode.Energy]
//   - [PLPowerNode.FgEnergy]
//   - [PLPowerNode.SetFgEnergy]
//   - [PLPowerNode.FgTime]
//   - [PLPowerNode.SetFgTime]
//   - [PLPowerNode.Name]
//   - [PLPowerNode.SetName]
//   - [PLPowerNode.RootNodeEnergyRows]
//   - [PLPowerNode.SetRootNodeEnergyRows]
//   - [PLPowerNode.Serialize]
//   - [PLPowerNode.Time]
//   - [PLPowerNode.InitWithNameWithFGEnergyWithBGEnergyWithFGTimeWithBGTimeWithBGAudioTimeWithBGLocationTimeWithRootNodeEnergyRows]
type PLPowerNode struct {
	objectivec.Object
}

// PLPowerNodeFromID constructs a [PLPowerNode] from an objc.ID.
func PLPowerNodeFromID(id objc.ID) PLPowerNode {
	return PLPowerNode{objectivec.Object{ID: id}}
}

// Ensure PLPowerNode implements IPLPowerNode.
var _ IPLPowerNode = PLPowerNode{}

// An interface definition for the [PLPowerNode] class.
//
// # Methods
//
//   - [IPLPowerNode.BgAudioTime]
//   - [IPLPowerNode.SetBgAudioTime]
//   - [IPLPowerNode.BgEnergy]
//   - [IPLPowerNode.SetBgEnergy]
//   - [IPLPowerNode.BgLocationTime]
//   - [IPLPowerNode.SetBgLocationTime]
//   - [IPLPowerNode.BgTime]
//   - [IPLPowerNode.SetBgTime]
//   - [IPLPowerNode.Energy]
//   - [IPLPowerNode.FgEnergy]
//   - [IPLPowerNode.SetFgEnergy]
//   - [IPLPowerNode.FgTime]
//   - [IPLPowerNode.SetFgTime]
//   - [IPLPowerNode.Name]
//   - [IPLPowerNode.SetName]
//   - [IPLPowerNode.RootNodeEnergyRows]
//   - [IPLPowerNode.SetRootNodeEnergyRows]
//   - [IPLPowerNode.Serialize]
//   - [IPLPowerNode.Time]
//   - [IPLPowerNode.InitWithNameWithFGEnergyWithBGEnergyWithFGTimeWithBGTimeWithBGAudioTimeWithBGLocationTimeWithRootNodeEnergyRows]
type IPLPowerNode interface {
	objectivec.IObject

	// Topic: Methods

	BgAudioTime() float64
	SetBgAudioTime(value float64)
	BgEnergy() float64
	SetBgEnergy(value float64)
	BgLocationTime() float64
	SetBgLocationTime(value float64)
	BgTime() float64
	SetBgTime(value float64)
	Energy() objectivec.IObject
	FgEnergy() float64
	SetFgEnergy(value float64)
	FgTime() float64
	SetFgTime(value float64)
	Name() string
	SetName(value string)
	RootNodeEnergyRows() foundation.INSArray
	SetRootNodeEnergyRows(value foundation.INSArray)
	Serialize() objectivec.IObject
	Time() objectivec.IObject
	InitWithNameWithFGEnergyWithBGEnergyWithFGTimeWithBGTimeWithBGAudioTimeWithBGLocationTimeWithRootNodeEnergyRows(name objectivec.IObject, fGEnergy float64, bGEnergy float64, fGTime float64, bGTime float64, time float64, time2 float64, rows objectivec.IObject) PLPowerNode
}

// Init initializes the instance.
func (p PLPowerNode) Init() PLPowerNode {
	rv := objc.SendIfResponds[PLPowerNode](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLPowerNode) Autorelease() PLPowerNode {
	rv := objc.SendIfResponds[PLPowerNode](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLPowerNode creates a new PLPowerNode instance.
func NewPLPowerNode() PLPowerNode {
	class := getPLPowerNodeClass()
	rv := objc.SendIfResponds[PLPowerNode](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLPowerNodeWithNameWithFGEnergyWithBGEnergyWithFGTimeWithBGTimeWithBGAudioTimeWithBGLocationTimeWithRootNodeEnergyRows(name objectivec.IObject, fGEnergy float64, bGEnergy float64, fGTime float64, bGTime float64, time float64, time2 float64, rows objectivec.IObject) PLPowerNode {
	instance := getPLPowerNodeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:withFGEnergy:withBGEnergy:withFGTime:withBGTime:withBGAudioTime:withBGLocationTime:withRootNodeEnergyRows:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLPowerNode{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:withFGEnergy:withBGEnergy:withFGTime:withBGTime:withBGAudioTime:withBGLocationTime:withRootNodeEnergyRows:"), name, fGEnergy, bGEnergy, fGTime, bGTime, time, time2, rows)
	return PLPowerNodeFromID(rv)
}

func (p PLPowerNode) Energy() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("energy"))
	return objectivec.Object{ID: rv}
}
func (p PLPowerNode) Serialize() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("serialize"))
	return objectivec.Object{ID: rv}
}
func (p PLPowerNode) Time() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("time"))
	return objectivec.Object{ID: rv}
}
func (p PLPowerNode) InitWithNameWithFGEnergyWithBGEnergyWithFGTimeWithBGTimeWithBGAudioTimeWithBGLocationTimeWithRootNodeEnergyRows(name objectivec.IObject, fGEnergy float64, bGEnergy float64, fGTime float64, bGTime float64, time float64, time2 float64, rows objectivec.IObject) PLPowerNode {
	rv := objc.SendIfResponds[PLPowerNode](p.ID, objc.Sel("initWithName:withFGEnergy:withBGEnergy:withFGTime:withBGTime:withBGAudioTime:withBGLocationTime:withRootNodeEnergyRows:"), name, fGEnergy, bGEnergy, fGTime, bGTime, time, time2, rows)
	return rv
}

func (p PLPowerNode) BgAudioTime() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("bgAudioTime"))
	return rv
}
func (p PLPowerNode) SetBgAudioTime(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setBgAudioTime:"), value)
}
func (p PLPowerNode) BgEnergy() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("bgEnergy"))
	return rv
}
func (p PLPowerNode) SetBgEnergy(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setBgEnergy:"), value)
}
func (p PLPowerNode) BgLocationTime() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("bgLocationTime"))
	return rv
}
func (p PLPowerNode) SetBgLocationTime(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setBgLocationTime:"), value)
}
func (p PLPowerNode) BgTime() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("bgTime"))
	return rv
}
func (p PLPowerNode) SetBgTime(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setBgTime:"), value)
}
func (p PLPowerNode) FgEnergy() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("fgEnergy"))
	return rv
}
func (p PLPowerNode) SetFgEnergy(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setFgEnergy:"), value)
}
func (p PLPowerNode) FgTime() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("fgTime"))
	return rv
}
func (p PLPowerNode) SetFgTime(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setFgTime:"), value)
}
func (p PLPowerNode) Name() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLPowerNode) SetName(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setName:"), objc.String(value))
}
func (p PLPowerNode) RootNodeEnergyRows() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("rootNodeEnergyRows"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLPowerNode) SetRootNodeEnergyRows(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setRootNodeEnergyRows:"), value)
}
