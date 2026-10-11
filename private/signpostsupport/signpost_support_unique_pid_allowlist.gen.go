// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [SignpostSupportUniquePIDAllowlist] class.
var (
	_SignpostSupportUniquePIDAllowlistClass     SignpostSupportUniquePIDAllowlistClass
	_SignpostSupportUniquePIDAllowlistClassOnce sync.Once
)

func getSignpostSupportUniquePIDAllowlistClass() SignpostSupportUniquePIDAllowlistClass {
	_SignpostSupportUniquePIDAllowlistClassOnce.Do(func() {
		_SignpostSupportUniquePIDAllowlistClass = SignpostSupportUniquePIDAllowlistClass{class: objc.GetClass("SignpostSupportUniquePIDAllowlist")}
	})
	return _SignpostSupportUniquePIDAllowlistClass
}

// GetSignpostSupportUniquePIDAllowlistClass returns the class object for SignpostSupportUniquePIDAllowlist.
func GetSignpostSupportUniquePIDAllowlistClass() SignpostSupportUniquePIDAllowlistClass {
	return getSignpostSupportUniquePIDAllowlistClass()
}

type SignpostSupportUniquePIDAllowlistClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportUniquePIDAllowlistClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportUniquePIDAllowlistClass) Alloc() SignpostSupportUniquePIDAllowlist {
	rv := objc.SendIfResponds[SignpostSupportUniquePIDAllowlist](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

type SignpostSupportUniquePIDAllowlist struct {
	SignpostSupportUniquePIDFilter
}

// SignpostSupportUniquePIDAllowlistFromID constructs a [SignpostSupportUniquePIDAllowlist] from an objc.ID.
func SignpostSupportUniquePIDAllowlistFromID(id objc.ID) SignpostSupportUniquePIDAllowlist {
	return SignpostSupportUniquePIDAllowlist{SignpostSupportUniquePIDFilter: SignpostSupportUniquePIDFilterFromID(id)}
}

// Ensure SignpostSupportUniquePIDAllowlist implements ISignpostSupportUniquePIDAllowlist.
var _ ISignpostSupportUniquePIDAllowlist = SignpostSupportUniquePIDAllowlist{}

// An interface definition for the [SignpostSupportUniquePIDAllowlist] class.
type ISignpostSupportUniquePIDAllowlist interface {
	ISignpostSupportUniquePIDFilter
}

// Init initializes the instance.
func (s SignpostSupportUniquePIDAllowlist) Init() SignpostSupportUniquePIDAllowlist {
	rv := objc.SendIfResponds[SignpostSupportUniquePIDAllowlist](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportUniquePIDAllowlist) Autorelease() SignpostSupportUniquePIDAllowlist {
	rv := objc.SendIfResponds[SignpostSupportUniquePIDAllowlist](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportUniquePIDAllowlist creates a new SignpostSupportUniquePIDAllowlist instance.
func NewSignpostSupportUniquePIDAllowlist() SignpostSupportUniquePIDAllowlist {
	class := getSignpostSupportUniquePIDAllowlistClass()
	rv := objc.SendIfResponds[SignpostSupportUniquePIDAllowlist](objc.ID(class.class), objc.Sel("new"))
	return rv
}
