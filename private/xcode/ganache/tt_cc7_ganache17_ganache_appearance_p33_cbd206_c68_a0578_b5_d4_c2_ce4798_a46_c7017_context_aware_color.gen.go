// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [ContextAwareColor] class.
var (
	_ContextAwareColorClass     ContextAwareColorClass
	_ContextAwareColorClassOnce sync.Once
)

func getContextAwareColorClass() ContextAwareColorClass {
	_ContextAwareColorClassOnce.Do(func() {
		_ContextAwareColorClass = ContextAwareColorClass{class: objc.GetClass("_TtCC7Ganache17GanacheAppearanceP33_CBD206C68A0578B5D4C2CE4798A46C7017ContextAwareColor")}
	})
	return _ContextAwareColorClass
}

// GetContextAwareColorClass returns the class object for _TtCC7Ganache17GanacheAppearanceP33_CBD206C68A0578B5D4C2CE4798A46C7017ContextAwareColor.
func GetContextAwareColorClass() ContextAwareColorClass {
	return getContextAwareColorClass()
}

type ContextAwareColorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc ContextAwareColorClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc ContextAwareColorClass) Alloc() ContextAwareColor {
	rv := objc.SendIfResponds[ContextAwareColor](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

type ContextAwareColor struct {
	objectivec.Object
}

// ContextAwareColorFromID constructs a [ContextAwareColor] from an objc.ID.
func ContextAwareColorFromID(id objc.ID) ContextAwareColor {
	return ContextAwareColor{objectivec.Object{ID: id}}
}

// Ensure ContextAwareColor implements IContextAwareColor.
var _ IContextAwareColor = ContextAwareColor{}

// An interface definition for the [ContextAwareColor] class.
type IContextAwareColor interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (c ContextAwareColor) Autorelease() ContextAwareColor {
	rv := objc.SendIfResponds[ContextAwareColor](c.ID, objc.Sel("autorelease"))
	return rv
}
