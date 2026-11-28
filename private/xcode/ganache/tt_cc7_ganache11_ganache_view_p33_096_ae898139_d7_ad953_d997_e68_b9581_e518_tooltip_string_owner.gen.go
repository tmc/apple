// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [TooltipStringOwner] class.
var (
	_TooltipStringOwnerClass     TooltipStringOwnerClass
	_TooltipStringOwnerClassOnce sync.Once
)

func getTooltipStringOwnerClass() TooltipStringOwnerClass {
	_TooltipStringOwnerClassOnce.Do(func() {
		_TooltipStringOwnerClass = TooltipStringOwnerClass{class: objc.GetClass("_TtCC7Ganache11GanacheViewP33_096AE898139D7AD953D997E68B9581E518TooltipStringOwner")}
	})
	return _TooltipStringOwnerClass
}

// GetTooltipStringOwnerClass returns the class object for _TtCC7Ganache11GanacheViewP33_096AE898139D7AD953D997E68B9581E518TooltipStringOwner.
func GetTooltipStringOwnerClass() TooltipStringOwnerClass {
	return getTooltipStringOwnerClass()
}

type TooltipStringOwnerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (tc TooltipStringOwnerClass) Class() objc.Class {
	return tc.class
}

// Alloc allocates memory for a new instance of the class.
func (tc TooltipStringOwnerClass) Alloc() TooltipStringOwner {
	rv := objc.SendIfResponds[TooltipStringOwner](objc.ID(tc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [TooltipStringOwner.Description]
type TooltipStringOwner struct {
	objectivec.Object
}

// TooltipStringOwnerFromID constructs a [TooltipStringOwner] from an objc.ID.
func TooltipStringOwnerFromID(id objc.ID) TooltipStringOwner {
	return TooltipStringOwner{objectivec.Object{ID: id}}
}

// Ensure TooltipStringOwner implements ITooltipStringOwner.
var _ ITooltipStringOwner = TooltipStringOwner{}

// An interface definition for the [TooltipStringOwner] class.
//
// # Methods
//
//   - [ITooltipStringOwner.Description]
type ITooltipStringOwner interface {
	objectivec.IObject

	// Topic: Methods

	Description() string
}

// Init initializes the instance.
func (t TooltipStringOwner) Init() TooltipStringOwner {
	rv := objc.SendIfResponds[TooltipStringOwner](t.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (t TooltipStringOwner) Autorelease() TooltipStringOwner {
	rv := objc.SendIfResponds[TooltipStringOwner](t.ID, objc.Sel("autorelease"))
	return rv
}

// NewTooltipStringOwner creates a new TooltipStringOwner instance.
func NewTooltipStringOwner() TooltipStringOwner {
	class := getTooltipStringOwnerClass()
	rv := objc.SendIfResponds[TooltipStringOwner](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (t TooltipStringOwner) Description() string {
	rv := objc.SendIfResponds[objc.ID](t.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
