// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [SignpostSupportUniquePIDBlocklist] class.
var (
	_SignpostSupportUniquePIDBlocklistClass     SignpostSupportUniquePIDBlocklistClass
	_SignpostSupportUniquePIDBlocklistClassOnce sync.Once
)

func getSignpostSupportUniquePIDBlocklistClass() SignpostSupportUniquePIDBlocklistClass {
	_SignpostSupportUniquePIDBlocklistClassOnce.Do(func() {
		_SignpostSupportUniquePIDBlocklistClass = SignpostSupportUniquePIDBlocklistClass{class: objc.GetClass("SignpostSupportUniquePIDBlocklist")}
	})
	return _SignpostSupportUniquePIDBlocklistClass
}

// GetSignpostSupportUniquePIDBlocklistClass returns the class object for SignpostSupportUniquePIDBlocklist.
func GetSignpostSupportUniquePIDBlocklistClass() SignpostSupportUniquePIDBlocklistClass {
	return getSignpostSupportUniquePIDBlocklistClass()
}

type SignpostSupportUniquePIDBlocklistClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportUniquePIDBlocklistClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportUniquePIDBlocklistClass) Alloc() SignpostSupportUniquePIDBlocklist {
	rv := objc.SendIfResponds[SignpostSupportUniquePIDBlocklist](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

type SignpostSupportUniquePIDBlocklist struct {
	SignpostSupportUniquePIDFilter
}

// SignpostSupportUniquePIDBlocklistFromID constructs a [SignpostSupportUniquePIDBlocklist] from an objc.ID.
func SignpostSupportUniquePIDBlocklistFromID(id objc.ID) SignpostSupportUniquePIDBlocklist {
	return SignpostSupportUniquePIDBlocklist{SignpostSupportUniquePIDFilter: SignpostSupportUniquePIDFilterFromID(id)}
}

// Ensure SignpostSupportUniquePIDBlocklist implements ISignpostSupportUniquePIDBlocklist.
var _ ISignpostSupportUniquePIDBlocklist = SignpostSupportUniquePIDBlocklist{}

// An interface definition for the [SignpostSupportUniquePIDBlocklist] class.
type ISignpostSupportUniquePIDBlocklist interface {
	ISignpostSupportUniquePIDFilter
}

// Init initializes the instance.
func (s SignpostSupportUniquePIDBlocklist) Init() SignpostSupportUniquePIDBlocklist {
	rv := objc.SendIfResponds[SignpostSupportUniquePIDBlocklist](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportUniquePIDBlocklist) Autorelease() SignpostSupportUniquePIDBlocklist {
	rv := objc.SendIfResponds[SignpostSupportUniquePIDBlocklist](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportUniquePIDBlocklist creates a new SignpostSupportUniquePIDBlocklist instance.
func NewSignpostSupportUniquePIDBlocklist() SignpostSupportUniquePIDBlocklist {
	class := getSignpostSupportUniquePIDBlocklistClass()
	rv := objc.SendIfResponds[SignpostSupportUniquePIDBlocklist](objc.ID(class.class), objc.Sel("new"))
	return rv
}
