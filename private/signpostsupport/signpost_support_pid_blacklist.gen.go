// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [SignpostSupportPIDBlacklist] class.
var (
	_SignpostSupportPIDBlacklistClass     SignpostSupportPIDBlacklistClass
	_SignpostSupportPIDBlacklistClassOnce sync.Once
)

func getSignpostSupportPIDBlacklistClass() SignpostSupportPIDBlacklistClass {
	_SignpostSupportPIDBlacklistClassOnce.Do(func() {
		_SignpostSupportPIDBlacklistClass = SignpostSupportPIDBlacklistClass{class: objc.GetClass("SignpostSupportPIDBlacklist")}
	})
	return _SignpostSupportPIDBlacklistClass
}

// GetSignpostSupportPIDBlacklistClass returns the class object for SignpostSupportPIDBlacklist.
func GetSignpostSupportPIDBlacklistClass() SignpostSupportPIDBlacklistClass {
	return getSignpostSupportPIDBlacklistClass()
}

type SignpostSupportPIDBlacklistClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportPIDBlacklistClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportPIDBlacklistClass) Alloc() SignpostSupportPIDBlacklist {
	rv := objc.SendIfResponds[SignpostSupportPIDBlacklist](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

type SignpostSupportPIDBlacklist struct {
	SignpostSupportPIDFilter
}

// SignpostSupportPIDBlacklistFromID constructs a [SignpostSupportPIDBlacklist] from an objc.ID.
func SignpostSupportPIDBlacklistFromID(id objc.ID) SignpostSupportPIDBlacklist {
	return SignpostSupportPIDBlacklist{SignpostSupportPIDFilter: SignpostSupportPIDFilterFromID(id)}
}

// Ensure SignpostSupportPIDBlacklist implements ISignpostSupportPIDBlacklist.
var _ ISignpostSupportPIDBlacklist = SignpostSupportPIDBlacklist{}

// An interface definition for the [SignpostSupportPIDBlacklist] class.
type ISignpostSupportPIDBlacklist interface {
	ISignpostSupportPIDFilter
}

// Init initializes the instance.
func (s SignpostSupportPIDBlacklist) Init() SignpostSupportPIDBlacklist {
	rv := objc.SendIfResponds[SignpostSupportPIDBlacklist](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportPIDBlacklist) Autorelease() SignpostSupportPIDBlacklist {
	rv := objc.SendIfResponds[SignpostSupportPIDBlacklist](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportPIDBlacklist creates a new SignpostSupportPIDBlacklist instance.
func NewSignpostSupportPIDBlacklist() SignpostSupportPIDBlacklist {
	class := getSignpostSupportPIDBlacklistClass()
	rv := objc.SendIfResponds[SignpostSupportPIDBlacklist](objc.ID(class.class), objc.Sel("new"))
	return rv
}
