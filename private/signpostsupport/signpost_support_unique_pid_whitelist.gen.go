// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [SignpostSupportUniquePIDWhitelist] class.
var (
	_SignpostSupportUniquePIDWhitelistClass     SignpostSupportUniquePIDWhitelistClass
	_SignpostSupportUniquePIDWhitelistClassOnce sync.Once
)

func getSignpostSupportUniquePIDWhitelistClass() SignpostSupportUniquePIDWhitelistClass {
	_SignpostSupportUniquePIDWhitelistClassOnce.Do(func() {
		_SignpostSupportUniquePIDWhitelistClass = SignpostSupportUniquePIDWhitelistClass{class: objc.GetClass("SignpostSupportUniquePIDWhitelist")}
	})
	return _SignpostSupportUniquePIDWhitelistClass
}

// GetSignpostSupportUniquePIDWhitelistClass returns the class object for SignpostSupportUniquePIDWhitelist.
func GetSignpostSupportUniquePIDWhitelistClass() SignpostSupportUniquePIDWhitelistClass {
	return getSignpostSupportUniquePIDWhitelistClass()
}

type SignpostSupportUniquePIDWhitelistClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportUniquePIDWhitelistClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportUniquePIDWhitelistClass) Alloc() SignpostSupportUniquePIDWhitelist {
	rv := objc.SendIfResponds[SignpostSupportUniquePIDWhitelist](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

type SignpostSupportUniquePIDWhitelist struct {
	SignpostSupportUniquePIDFilter
}

// SignpostSupportUniquePIDWhitelistFromID constructs a [SignpostSupportUniquePIDWhitelist] from an objc.ID.
func SignpostSupportUniquePIDWhitelistFromID(id objc.ID) SignpostSupportUniquePIDWhitelist {
	return SignpostSupportUniquePIDWhitelist{SignpostSupportUniquePIDFilter: SignpostSupportUniquePIDFilterFromID(id)}
}

// Ensure SignpostSupportUniquePIDWhitelist implements ISignpostSupportUniquePIDWhitelist.
var _ ISignpostSupportUniquePIDWhitelist = SignpostSupportUniquePIDWhitelist{}

// An interface definition for the [SignpostSupportUniquePIDWhitelist] class.
type ISignpostSupportUniquePIDWhitelist interface {
	ISignpostSupportUniquePIDFilter
}

// Init initializes the instance.
func (s SignpostSupportUniquePIDWhitelist) Init() SignpostSupportUniquePIDWhitelist {
	rv := objc.SendIfResponds[SignpostSupportUniquePIDWhitelist](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportUniquePIDWhitelist) Autorelease() SignpostSupportUniquePIDWhitelist {
	rv := objc.SendIfResponds[SignpostSupportUniquePIDWhitelist](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportUniquePIDWhitelist creates a new SignpostSupportUniquePIDWhitelist instance.
func NewSignpostSupportUniquePIDWhitelist() SignpostSupportUniquePIDWhitelist {
	class := getSignpostSupportUniquePIDWhitelistClass()
	rv := objc.SendIfResponds[SignpostSupportUniquePIDWhitelist](objc.ID(class.class), objc.Sel("new"))
	return rv
}
