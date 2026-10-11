// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [SignpostSupportExactProcessNameWhitelist] class.
var (
	_SignpostSupportExactProcessNameWhitelistClass     SignpostSupportExactProcessNameWhitelistClass
	_SignpostSupportExactProcessNameWhitelistClassOnce sync.Once
)

func getSignpostSupportExactProcessNameWhitelistClass() SignpostSupportExactProcessNameWhitelistClass {
	_SignpostSupportExactProcessNameWhitelistClassOnce.Do(func() {
		_SignpostSupportExactProcessNameWhitelistClass = SignpostSupportExactProcessNameWhitelistClass{class: objc.GetClass("SignpostSupportExactProcessNameWhitelist")}
	})
	return _SignpostSupportExactProcessNameWhitelistClass
}

// GetSignpostSupportExactProcessNameWhitelistClass returns the class object for SignpostSupportExactProcessNameWhitelist.
func GetSignpostSupportExactProcessNameWhitelistClass() SignpostSupportExactProcessNameWhitelistClass {
	return getSignpostSupportExactProcessNameWhitelistClass()
}

type SignpostSupportExactProcessNameWhitelistClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportExactProcessNameWhitelistClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportExactProcessNameWhitelistClass) Alloc() SignpostSupportExactProcessNameWhitelist {
	rv := objc.SendIfResponds[SignpostSupportExactProcessNameWhitelist](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

type SignpostSupportExactProcessNameWhitelist struct {
	SignpostSupportExactProcessNameFilter
}

// SignpostSupportExactProcessNameWhitelistFromID constructs a [SignpostSupportExactProcessNameWhitelist] from an objc.ID.
func SignpostSupportExactProcessNameWhitelistFromID(id objc.ID) SignpostSupportExactProcessNameWhitelist {
	return SignpostSupportExactProcessNameWhitelist{SignpostSupportExactProcessNameFilter: SignpostSupportExactProcessNameFilterFromID(id)}
}

// Ensure SignpostSupportExactProcessNameWhitelist implements ISignpostSupportExactProcessNameWhitelist.
var _ ISignpostSupportExactProcessNameWhitelist = SignpostSupportExactProcessNameWhitelist{}

// An interface definition for the [SignpostSupportExactProcessNameWhitelist] class.
type ISignpostSupportExactProcessNameWhitelist interface {
	ISignpostSupportExactProcessNameFilter
}

// Init initializes the instance.
func (s SignpostSupportExactProcessNameWhitelist) Init() SignpostSupportExactProcessNameWhitelist {
	rv := objc.SendIfResponds[SignpostSupportExactProcessNameWhitelist](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportExactProcessNameWhitelist) Autorelease() SignpostSupportExactProcessNameWhitelist {
	rv := objc.SendIfResponds[SignpostSupportExactProcessNameWhitelist](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportExactProcessNameWhitelist creates a new SignpostSupportExactProcessNameWhitelist instance.
func NewSignpostSupportExactProcessNameWhitelist() SignpostSupportExactProcessNameWhitelist {
	class := getSignpostSupportExactProcessNameWhitelistClass()
	rv := objc.SendIfResponds[SignpostSupportExactProcessNameWhitelist](objc.ID(class.class), objc.Sel("new"))
	return rv
}
