// Code generated from Apple documentation for ktrace. DO NOT EDIT.

package ktrace

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [KtraceCStringArray] class.
var (
	_KtraceCStringArrayClass     KtraceCStringArrayClass
	_KtraceCStringArrayClassOnce sync.Once
)

func getKtraceCStringArrayClass() KtraceCStringArrayClass {
	_KtraceCStringArrayClassOnce.Do(func() {
		_KtraceCStringArrayClass = KtraceCStringArrayClass{class: objc.GetClass("ktrace.CStringArray")}
	})
	return _KtraceCStringArrayClass
}

// GetKtraceCStringArrayClass returns the class object for ktrace.CStringArray.
func GetKtraceCStringArrayClass() KtraceCStringArrayClass {
	return getKtraceCStringArrayClass()
}

type KtraceCStringArrayClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (kc KtraceCStringArrayClass) Class() objc.Class {
	return kc.class
}

// Alloc allocates memory for a new instance of the class.
func (kc KtraceCStringArrayClass) Alloc() KtraceCStringArray {
	rv := objc.SendIfResponds[KtraceCStringArray](objc.ID(kc.class), objc.Sel("alloc"))
	return rv
}

type KtraceCStringArray struct {
	objectivec.Object
}

// KtraceCStringArrayFromID constructs a [KtraceCStringArray] from an objc.ID.
func KtraceCStringArrayFromID(id objc.ID) KtraceCStringArray {
	return KtraceCStringArray{objectivec.Object{ID: id}}
}

// Ensure KtraceCStringArray implements IKtraceCStringArray.
var _ IKtraceCStringArray = KtraceCStringArray{}

// An interface definition for the [KtraceCStringArray] class.
type IKtraceCStringArray interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (k KtraceCStringArray) Autorelease() KtraceCStringArray {
	rv := objc.SendIfResponds[KtraceCStringArray](k.ID, objc.Sel("autorelease"))
	return rv
}
