// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [SignpostSupportPIDWhitelist] class.
var (
	_SignpostSupportPIDWhitelistClass     SignpostSupportPIDWhitelistClass
	_SignpostSupportPIDWhitelistClassOnce sync.Once
)

func getSignpostSupportPIDWhitelistClass() SignpostSupportPIDWhitelistClass {
	_SignpostSupportPIDWhitelistClassOnce.Do(func() {
		_SignpostSupportPIDWhitelistClass = SignpostSupportPIDWhitelistClass{class: objc.GetClass("SignpostSupportPIDWhitelist")}
	})
	return _SignpostSupportPIDWhitelistClass
}

// GetSignpostSupportPIDWhitelistClass returns the class object for SignpostSupportPIDWhitelist.
func GetSignpostSupportPIDWhitelistClass() SignpostSupportPIDWhitelistClass {
	return getSignpostSupportPIDWhitelistClass()
}

type SignpostSupportPIDWhitelistClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportPIDWhitelistClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportPIDWhitelistClass) Alloc() SignpostSupportPIDWhitelist {
	rv := objc.SendIfResponds[SignpostSupportPIDWhitelist](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

type SignpostSupportPIDWhitelist struct {
	SignpostSupportPIDFilter
}

// SignpostSupportPIDWhitelistFromID constructs a [SignpostSupportPIDWhitelist] from an objc.ID.
func SignpostSupportPIDWhitelistFromID(id objc.ID) SignpostSupportPIDWhitelist {
	return SignpostSupportPIDWhitelist{SignpostSupportPIDFilter: SignpostSupportPIDFilterFromID(id)}
}

// Ensure SignpostSupportPIDWhitelist implements ISignpostSupportPIDWhitelist.
var _ ISignpostSupportPIDWhitelist = SignpostSupportPIDWhitelist{}

// An interface definition for the [SignpostSupportPIDWhitelist] class.
type ISignpostSupportPIDWhitelist interface {
	ISignpostSupportPIDFilter
}

// Init initializes the instance.
func (s SignpostSupportPIDWhitelist) Init() SignpostSupportPIDWhitelist {
	rv := objc.SendIfResponds[SignpostSupportPIDWhitelist](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportPIDWhitelist) Autorelease() SignpostSupportPIDWhitelist {
	rv := objc.SendIfResponds[SignpostSupportPIDWhitelist](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportPIDWhitelist creates a new SignpostSupportPIDWhitelist instance.
func NewSignpostSupportPIDWhitelist() SignpostSupportPIDWhitelist {
	class := getSignpostSupportPIDWhitelistClass()
	rv := objc.SendIfResponds[SignpostSupportPIDWhitelist](objc.ID(class.class), objc.Sel("new"))
	return rv
}
