// Code generated from Apple documentation for ktrace. DO NOT EDIT.

package ktrace

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CStringArray] class.
var (
	_CStringArrayClass     CStringArrayClass
	_CStringArrayClassOnce sync.Once
)

func getCStringArrayClass() CStringArrayClass {
	_CStringArrayClassOnce.Do(func() {
		_CStringArrayClass = CStringArrayClass{class: objc.GetClass("_TtC6ktrace12CStringArray")}
	})
	return _CStringArrayClass
}

// GetCStringArrayClass returns the class object for _TtC6ktrace12CStringArray.
func GetCStringArrayClass() CStringArrayClass {
	return getCStringArrayClass()
}

type CStringArrayClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CStringArrayClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CStringArrayClass) Alloc() CStringArray {
	rv := objc.SendIfResponds[CStringArray](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

type CStringArray struct {
	objectivec.Object
}

// CStringArrayFromID constructs a [CStringArray] from an objc.ID.
func CStringArrayFromID(id objc.ID) CStringArray {
	return CStringArray{objectivec.Object{ID: id}}
}

// NOTE: CStringArray struct embeds objectivec.Object (parent type unavailable) but
// ICStringArray embeds the parent interface; skip compile-time assertion.

// An interface definition for the [CStringArray] class.
type ICStringArray interface {
	objectivec.IObject
}

// Init initializes the instance.
func (c CStringArray) Init() CStringArray {
	rv := objc.SendIfResponds[CStringArray](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CStringArray) Autorelease() CStringArray {
	rv := objc.SendIfResponds[CStringArray](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCStringArray creates a new CStringArray instance.
func NewCStringArray() CStringArray {
	class := getCStringArrayClass()
	rv := objc.SendIfResponds[CStringArray](objc.ID(class.class), objc.Sel("new"))
	return rv
}
