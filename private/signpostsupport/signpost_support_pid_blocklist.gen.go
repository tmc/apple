// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [SignpostSupportPIDBlocklist] class.
var (
	_SignpostSupportPIDBlocklistClass     SignpostSupportPIDBlocklistClass
	_SignpostSupportPIDBlocklistClassOnce sync.Once
)

func getSignpostSupportPIDBlocklistClass() SignpostSupportPIDBlocklistClass {
	_SignpostSupportPIDBlocklistClassOnce.Do(func() {
		_SignpostSupportPIDBlocklistClass = SignpostSupportPIDBlocklistClass{class: objc.GetClass("SignpostSupportPIDBlocklist")}
	})
	return _SignpostSupportPIDBlocklistClass
}

// GetSignpostSupportPIDBlocklistClass returns the class object for SignpostSupportPIDBlocklist.
func GetSignpostSupportPIDBlocklistClass() SignpostSupportPIDBlocklistClass {
	return getSignpostSupportPIDBlocklistClass()
}

type SignpostSupportPIDBlocklistClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportPIDBlocklistClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportPIDBlocklistClass) Alloc() SignpostSupportPIDBlocklist {
	rv := objc.SendIfResponds[SignpostSupportPIDBlocklist](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

type SignpostSupportPIDBlocklist struct {
	SignpostSupportPIDFilter
}

// SignpostSupportPIDBlocklistFromID constructs a [SignpostSupportPIDBlocklist] from an objc.ID.
func SignpostSupportPIDBlocklistFromID(id objc.ID) SignpostSupportPIDBlocklist {
	return SignpostSupportPIDBlocklist{SignpostSupportPIDFilter: SignpostSupportPIDFilterFromID(id)}
}

// Ensure SignpostSupportPIDBlocklist implements ISignpostSupportPIDBlocklist.
var _ ISignpostSupportPIDBlocklist = SignpostSupportPIDBlocklist{}

// An interface definition for the [SignpostSupportPIDBlocklist] class.
type ISignpostSupportPIDBlocklist interface {
	ISignpostSupportPIDFilter
}

// Init initializes the instance.
func (s SignpostSupportPIDBlocklist) Init() SignpostSupportPIDBlocklist {
	rv := objc.SendIfResponds[SignpostSupportPIDBlocklist](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportPIDBlocklist) Autorelease() SignpostSupportPIDBlocklist {
	rv := objc.SendIfResponds[SignpostSupportPIDBlocklist](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportPIDBlocklist creates a new SignpostSupportPIDBlocklist instance.
func NewSignpostSupportPIDBlocklist() SignpostSupportPIDBlocklist {
	class := getSignpostSupportPIDBlocklistClass()
	rv := objc.SendIfResponds[SignpostSupportPIDBlocklist](objc.ID(class.class), objc.Sel("new"))
	return rv
}
