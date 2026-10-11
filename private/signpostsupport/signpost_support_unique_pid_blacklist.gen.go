// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [SignpostSupportUniquePIDBlacklist] class.
var (
	_SignpostSupportUniquePIDBlacklistClass     SignpostSupportUniquePIDBlacklistClass
	_SignpostSupportUniquePIDBlacklistClassOnce sync.Once
)

func getSignpostSupportUniquePIDBlacklistClass() SignpostSupportUniquePIDBlacklistClass {
	_SignpostSupportUniquePIDBlacklistClassOnce.Do(func() {
		_SignpostSupportUniquePIDBlacklistClass = SignpostSupportUniquePIDBlacklistClass{class: objc.GetClass("SignpostSupportUniquePIDBlacklist")}
	})
	return _SignpostSupportUniquePIDBlacklistClass
}

// GetSignpostSupportUniquePIDBlacklistClass returns the class object for SignpostSupportUniquePIDBlacklist.
func GetSignpostSupportUniquePIDBlacklistClass() SignpostSupportUniquePIDBlacklistClass {
	return getSignpostSupportUniquePIDBlacklistClass()
}

type SignpostSupportUniquePIDBlacklistClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportUniquePIDBlacklistClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportUniquePIDBlacklistClass) Alloc() SignpostSupportUniquePIDBlacklist {
	rv := objc.SendIfResponds[SignpostSupportUniquePIDBlacklist](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

type SignpostSupportUniquePIDBlacklist struct {
	SignpostSupportUniquePIDFilter
}

// SignpostSupportUniquePIDBlacklistFromID constructs a [SignpostSupportUniquePIDBlacklist] from an objc.ID.
func SignpostSupportUniquePIDBlacklistFromID(id objc.ID) SignpostSupportUniquePIDBlacklist {
	return SignpostSupportUniquePIDBlacklist{SignpostSupportUniquePIDFilter: SignpostSupportUniquePIDFilterFromID(id)}
}

// Ensure SignpostSupportUniquePIDBlacklist implements ISignpostSupportUniquePIDBlacklist.
var _ ISignpostSupportUniquePIDBlacklist = SignpostSupportUniquePIDBlacklist{}

// An interface definition for the [SignpostSupportUniquePIDBlacklist] class.
type ISignpostSupportUniquePIDBlacklist interface {
	ISignpostSupportUniquePIDFilter
}

// Init initializes the instance.
func (s SignpostSupportUniquePIDBlacklist) Init() SignpostSupportUniquePIDBlacklist {
	rv := objc.SendIfResponds[SignpostSupportUniquePIDBlacklist](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportUniquePIDBlacklist) Autorelease() SignpostSupportUniquePIDBlacklist {
	rv := objc.SendIfResponds[SignpostSupportUniquePIDBlacklist](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportUniquePIDBlacklist creates a new SignpostSupportUniquePIDBlacklist instance.
func NewSignpostSupportUniquePIDBlacklist() SignpostSupportUniquePIDBlacklist {
	class := getSignpostSupportUniquePIDBlacklistClass()
	rv := objc.SendIfResponds[SignpostSupportUniquePIDBlacklist](objc.ID(class.class), objc.Sel("new"))
	return rv
}
