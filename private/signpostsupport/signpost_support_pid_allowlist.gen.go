// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [SignpostSupportPIDAllowlist] class.
var (
	_SignpostSupportPIDAllowlistClass     SignpostSupportPIDAllowlistClass
	_SignpostSupportPIDAllowlistClassOnce sync.Once
)

func getSignpostSupportPIDAllowlistClass() SignpostSupportPIDAllowlistClass {
	_SignpostSupportPIDAllowlistClassOnce.Do(func() {
		_SignpostSupportPIDAllowlistClass = SignpostSupportPIDAllowlistClass{class: objc.GetClass("SignpostSupportPIDAllowlist")}
	})
	return _SignpostSupportPIDAllowlistClass
}

// GetSignpostSupportPIDAllowlistClass returns the class object for SignpostSupportPIDAllowlist.
func GetSignpostSupportPIDAllowlistClass() SignpostSupportPIDAllowlistClass {
	return getSignpostSupportPIDAllowlistClass()
}

type SignpostSupportPIDAllowlistClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportPIDAllowlistClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportPIDAllowlistClass) Alloc() SignpostSupportPIDAllowlist {
	rv := objc.SendIfResponds[SignpostSupportPIDAllowlist](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

type SignpostSupportPIDAllowlist struct {
	SignpostSupportPIDFilter
}

// SignpostSupportPIDAllowlistFromID constructs a [SignpostSupportPIDAllowlist] from an objc.ID.
func SignpostSupportPIDAllowlistFromID(id objc.ID) SignpostSupportPIDAllowlist {
	return SignpostSupportPIDAllowlist{SignpostSupportPIDFilter: SignpostSupportPIDFilterFromID(id)}
}

// Ensure SignpostSupportPIDAllowlist implements ISignpostSupportPIDAllowlist.
var _ ISignpostSupportPIDAllowlist = SignpostSupportPIDAllowlist{}

// An interface definition for the [SignpostSupportPIDAllowlist] class.
type ISignpostSupportPIDAllowlist interface {
	ISignpostSupportPIDFilter
}

// Init initializes the instance.
func (s SignpostSupportPIDAllowlist) Init() SignpostSupportPIDAllowlist {
	rv := objc.SendIfResponds[SignpostSupportPIDAllowlist](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportPIDAllowlist) Autorelease() SignpostSupportPIDAllowlist {
	rv := objc.SendIfResponds[SignpostSupportPIDAllowlist](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportPIDAllowlist creates a new SignpostSupportPIDAllowlist instance.
func NewSignpostSupportPIDAllowlist() SignpostSupportPIDAllowlist {
	class := getSignpostSupportPIDAllowlistClass()
	rv := objc.SendIfResponds[SignpostSupportPIDAllowlist](objc.ID(class.class), objc.Sel("new"))
	return rv
}
