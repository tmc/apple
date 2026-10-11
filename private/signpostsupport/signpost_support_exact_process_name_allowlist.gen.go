// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [SignpostSupportExactProcessNameAllowlist] class.
var (
	_SignpostSupportExactProcessNameAllowlistClass     SignpostSupportExactProcessNameAllowlistClass
	_SignpostSupportExactProcessNameAllowlistClassOnce sync.Once
)

func getSignpostSupportExactProcessNameAllowlistClass() SignpostSupportExactProcessNameAllowlistClass {
	_SignpostSupportExactProcessNameAllowlistClassOnce.Do(func() {
		_SignpostSupportExactProcessNameAllowlistClass = SignpostSupportExactProcessNameAllowlistClass{class: objc.GetClass("SignpostSupportExactProcessNameAllowlist")}
	})
	return _SignpostSupportExactProcessNameAllowlistClass
}

// GetSignpostSupportExactProcessNameAllowlistClass returns the class object for SignpostSupportExactProcessNameAllowlist.
func GetSignpostSupportExactProcessNameAllowlistClass() SignpostSupportExactProcessNameAllowlistClass {
	return getSignpostSupportExactProcessNameAllowlistClass()
}

type SignpostSupportExactProcessNameAllowlistClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportExactProcessNameAllowlistClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportExactProcessNameAllowlistClass) Alloc() SignpostSupportExactProcessNameAllowlist {
	rv := objc.SendIfResponds[SignpostSupportExactProcessNameAllowlist](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

type SignpostSupportExactProcessNameAllowlist struct {
	SignpostSupportExactProcessNameFilter
}

// SignpostSupportExactProcessNameAllowlistFromID constructs a [SignpostSupportExactProcessNameAllowlist] from an objc.ID.
func SignpostSupportExactProcessNameAllowlistFromID(id objc.ID) SignpostSupportExactProcessNameAllowlist {
	return SignpostSupportExactProcessNameAllowlist{SignpostSupportExactProcessNameFilter: SignpostSupportExactProcessNameFilterFromID(id)}
}

// Ensure SignpostSupportExactProcessNameAllowlist implements ISignpostSupportExactProcessNameAllowlist.
var _ ISignpostSupportExactProcessNameAllowlist = SignpostSupportExactProcessNameAllowlist{}

// An interface definition for the [SignpostSupportExactProcessNameAllowlist] class.
type ISignpostSupportExactProcessNameAllowlist interface {
	ISignpostSupportExactProcessNameFilter
}

// Init initializes the instance.
func (s SignpostSupportExactProcessNameAllowlist) Init() SignpostSupportExactProcessNameAllowlist {
	rv := objc.SendIfResponds[SignpostSupportExactProcessNameAllowlist](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportExactProcessNameAllowlist) Autorelease() SignpostSupportExactProcessNameAllowlist {
	rv := objc.SendIfResponds[SignpostSupportExactProcessNameAllowlist](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportExactProcessNameAllowlist creates a new SignpostSupportExactProcessNameAllowlist instance.
func NewSignpostSupportExactProcessNameAllowlist() SignpostSupportExactProcessNameAllowlist {
	class := getSignpostSupportExactProcessNameAllowlistClass()
	rv := objc.SendIfResponds[SignpostSupportExactProcessNameAllowlist](objc.ID(class.class), objc.Sel("new"))
	return rv
}
