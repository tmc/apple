// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [SignpostSupportExactProcessNameBlacklist] class.
var (
	_SignpostSupportExactProcessNameBlacklistClass     SignpostSupportExactProcessNameBlacklistClass
	_SignpostSupportExactProcessNameBlacklistClassOnce sync.Once
)

func getSignpostSupportExactProcessNameBlacklistClass() SignpostSupportExactProcessNameBlacklistClass {
	_SignpostSupportExactProcessNameBlacklistClassOnce.Do(func() {
		_SignpostSupportExactProcessNameBlacklistClass = SignpostSupportExactProcessNameBlacklistClass{class: objc.GetClass("SignpostSupportExactProcessNameBlacklist")}
	})
	return _SignpostSupportExactProcessNameBlacklistClass
}

// GetSignpostSupportExactProcessNameBlacklistClass returns the class object for SignpostSupportExactProcessNameBlacklist.
func GetSignpostSupportExactProcessNameBlacklistClass() SignpostSupportExactProcessNameBlacklistClass {
	return getSignpostSupportExactProcessNameBlacklistClass()
}

type SignpostSupportExactProcessNameBlacklistClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportExactProcessNameBlacklistClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportExactProcessNameBlacklistClass) Alloc() SignpostSupportExactProcessNameBlacklist {
	rv := objc.SendIfResponds[SignpostSupportExactProcessNameBlacklist](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

type SignpostSupportExactProcessNameBlacklist struct {
	SignpostSupportExactProcessNameFilter
}

// SignpostSupportExactProcessNameBlacklistFromID constructs a [SignpostSupportExactProcessNameBlacklist] from an objc.ID.
func SignpostSupportExactProcessNameBlacklistFromID(id objc.ID) SignpostSupportExactProcessNameBlacklist {
	return SignpostSupportExactProcessNameBlacklist{SignpostSupportExactProcessNameFilter: SignpostSupportExactProcessNameFilterFromID(id)}
}

// Ensure SignpostSupportExactProcessNameBlacklist implements ISignpostSupportExactProcessNameBlacklist.
var _ ISignpostSupportExactProcessNameBlacklist = SignpostSupportExactProcessNameBlacklist{}

// An interface definition for the [SignpostSupportExactProcessNameBlacklist] class.
type ISignpostSupportExactProcessNameBlacklist interface {
	ISignpostSupportExactProcessNameFilter
}

// Init initializes the instance.
func (s SignpostSupportExactProcessNameBlacklist) Init() SignpostSupportExactProcessNameBlacklist {
	rv := objc.SendIfResponds[SignpostSupportExactProcessNameBlacklist](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportExactProcessNameBlacklist) Autorelease() SignpostSupportExactProcessNameBlacklist {
	rv := objc.SendIfResponds[SignpostSupportExactProcessNameBlacklist](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportExactProcessNameBlacklist creates a new SignpostSupportExactProcessNameBlacklist instance.
func NewSignpostSupportExactProcessNameBlacklist() SignpostSupportExactProcessNameBlacklist {
	class := getSignpostSupportExactProcessNameBlacklistClass()
	rv := objc.SendIfResponds[SignpostSupportExactProcessNameBlacklist](objc.ID(class.class), objc.Sel("new"))
	return rv
}
