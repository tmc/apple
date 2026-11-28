// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DualSpotColor] class.
var (
	_DualSpotColorClass     DualSpotColorClass
	_DualSpotColorClassOnce sync.Once
)

func getDualSpotColorClass() DualSpotColorClass {
	_DualSpotColorClassOnce.Do(func() {
		_DualSpotColorClass = DualSpotColorClass{class: objc.GetClass("_TtCC7Ganache17GanacheAppearanceP33_CBD206C68A0578B5D4C2CE4798A46C7013DualSpotColor")}
	})
	return _DualSpotColorClass
}

// GetDualSpotColorClass returns the class object for _TtCC7Ganache17GanacheAppearanceP33_CBD206C68A0578B5D4C2CE4798A46C7013DualSpotColor.
func GetDualSpotColorClass() DualSpotColorClass {
	return getDualSpotColorClass()
}

type DualSpotColorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DualSpotColorClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DualSpotColorClass) Alloc() DualSpotColor {
	rv := objc.SendIfResponds[DualSpotColor](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DualSpotColor struct {
	objectivec.Object
}

// DualSpotColorFromID constructs a [DualSpotColor] from an objc.ID.
func DualSpotColorFromID(id objc.ID) DualSpotColor {
	return DualSpotColor{objectivec.Object{ID: id}}
}

// Ensure DualSpotColor implements IDualSpotColor.
var _ IDualSpotColor = DualSpotColor{}

// An interface definition for the [DualSpotColor] class.
type IDualSpotColor interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DualSpotColor) Autorelease() DualSpotColor {
	rv := objc.SendIfResponds[DualSpotColor](d.ID, objc.Sel("autorelease"))
	return rv
}
