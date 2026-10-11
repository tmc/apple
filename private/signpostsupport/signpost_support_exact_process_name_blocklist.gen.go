// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [SignpostSupportExactProcessNameBlocklist] class.
var (
	_SignpostSupportExactProcessNameBlocklistClass     SignpostSupportExactProcessNameBlocklistClass
	_SignpostSupportExactProcessNameBlocklistClassOnce sync.Once
)

func getSignpostSupportExactProcessNameBlocklistClass() SignpostSupportExactProcessNameBlocklistClass {
	_SignpostSupportExactProcessNameBlocklistClassOnce.Do(func() {
		_SignpostSupportExactProcessNameBlocklistClass = SignpostSupportExactProcessNameBlocklistClass{class: objc.GetClass("SignpostSupportExactProcessNameBlocklist")}
	})
	return _SignpostSupportExactProcessNameBlocklistClass
}

// GetSignpostSupportExactProcessNameBlocklistClass returns the class object for SignpostSupportExactProcessNameBlocklist.
func GetSignpostSupportExactProcessNameBlocklistClass() SignpostSupportExactProcessNameBlocklistClass {
	return getSignpostSupportExactProcessNameBlocklistClass()
}

type SignpostSupportExactProcessNameBlocklistClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportExactProcessNameBlocklistClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportExactProcessNameBlocklistClass) Alloc() SignpostSupportExactProcessNameBlocklist {
	rv := objc.SendIfResponds[SignpostSupportExactProcessNameBlocklist](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

type SignpostSupportExactProcessNameBlocklist struct {
	SignpostSupportExactProcessNameFilter
}

// SignpostSupportExactProcessNameBlocklistFromID constructs a [SignpostSupportExactProcessNameBlocklist] from an objc.ID.
func SignpostSupportExactProcessNameBlocklistFromID(id objc.ID) SignpostSupportExactProcessNameBlocklist {
	return SignpostSupportExactProcessNameBlocklist{SignpostSupportExactProcessNameFilter: SignpostSupportExactProcessNameFilterFromID(id)}
}

// Ensure SignpostSupportExactProcessNameBlocklist implements ISignpostSupportExactProcessNameBlocklist.
var _ ISignpostSupportExactProcessNameBlocklist = SignpostSupportExactProcessNameBlocklist{}

// An interface definition for the [SignpostSupportExactProcessNameBlocklist] class.
type ISignpostSupportExactProcessNameBlocklist interface {
	ISignpostSupportExactProcessNameFilter
}

// Init initializes the instance.
func (s SignpostSupportExactProcessNameBlocklist) Init() SignpostSupportExactProcessNameBlocklist {
	rv := objc.SendIfResponds[SignpostSupportExactProcessNameBlocklist](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportExactProcessNameBlocklist) Autorelease() SignpostSupportExactProcessNameBlocklist {
	rv := objc.SendIfResponds[SignpostSupportExactProcessNameBlocklist](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportExactProcessNameBlocklist creates a new SignpostSupportExactProcessNameBlocklist instance.
func NewSignpostSupportExactProcessNameBlocklist() SignpostSupportExactProcessNameBlocklist {
	class := getSignpostSupportExactProcessNameBlocklistClass()
	rv := objc.SendIfResponds[SignpostSupportExactProcessNameBlocklist](objc.ID(class.class), objc.Sel("new"))
	return rv
}
