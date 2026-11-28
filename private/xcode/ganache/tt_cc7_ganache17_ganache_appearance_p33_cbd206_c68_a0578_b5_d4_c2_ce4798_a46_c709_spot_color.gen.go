// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SpotColor] class.
var (
	_SpotColorClass     SpotColorClass
	_SpotColorClassOnce sync.Once
)

func getSpotColorClass() SpotColorClass {
	_SpotColorClassOnce.Do(func() {
		_SpotColorClass = SpotColorClass{class: objc.GetClass("_TtCC7Ganache17GanacheAppearanceP33_CBD206C68A0578B5D4C2CE4798A46C709SpotColor")}
	})
	return _SpotColorClass
}

// GetSpotColorClass returns the class object for _TtCC7Ganache17GanacheAppearanceP33_CBD206C68A0578B5D4C2CE4798A46C709SpotColor.
func GetSpotColorClass() SpotColorClass {
	return getSpotColorClass()
}

type SpotColorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SpotColorClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SpotColorClass) Alloc() SpotColor {
	rv := objc.SendIfResponds[SpotColor](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

type SpotColor struct {
	objectivec.Object
}

// SpotColorFromID constructs a [SpotColor] from an objc.ID.
func SpotColorFromID(id objc.ID) SpotColor {
	return SpotColor{objectivec.Object{ID: id}}
}

// Ensure SpotColor implements ISpotColor.
var _ ISpotColor = SpotColor{}

// An interface definition for the [SpotColor] class.
type ISpotColor interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SpotColor) Autorelease() SpotColor {
	rv := objc.SendIfResponds[SpotColor](s.ID, objc.Sel("autorelease"))
	return rv
}
