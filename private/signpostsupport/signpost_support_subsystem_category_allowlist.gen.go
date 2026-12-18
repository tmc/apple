// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostSupportSubsystemCategoryAllowlist] class.
var (
	_SignpostSupportSubsystemCategoryAllowlistClass     SignpostSupportSubsystemCategoryAllowlistClass
	_SignpostSupportSubsystemCategoryAllowlistClassOnce sync.Once
)

func getSignpostSupportSubsystemCategoryAllowlistClass() SignpostSupportSubsystemCategoryAllowlistClass {
	_SignpostSupportSubsystemCategoryAllowlistClassOnce.Do(func() {
		_SignpostSupportSubsystemCategoryAllowlistClass = SignpostSupportSubsystemCategoryAllowlistClass{class: objc.GetClass("SignpostSupportSubsystemCategoryAllowlist")}
	})
	return _SignpostSupportSubsystemCategoryAllowlistClass
}

// GetSignpostSupportSubsystemCategoryAllowlistClass returns the class object for SignpostSupportSubsystemCategoryAllowlist.
func GetSignpostSupportSubsystemCategoryAllowlistClass() SignpostSupportSubsystemCategoryAllowlistClass {
	return getSignpostSupportSubsystemCategoryAllowlistClass()
}

type SignpostSupportSubsystemCategoryAllowlistClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportSubsystemCategoryAllowlistClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportSubsystemCategoryAllowlistClass) Alloc() SignpostSupportSubsystemCategoryAllowlist {
	rv := objc.SendIfResponds[SignpostSupportSubsystemCategoryAllowlist](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostSupportSubsystemCategoryAllowlist.AddAllowlist]
//   - [SignpostSupportSubsystemCategoryAllowlist.InitWithEntries]
type SignpostSupportSubsystemCategoryAllowlist struct {
	SignpostSupportSubsystemCategoryFilter
}

// SignpostSupportSubsystemCategoryAllowlistFromID constructs a [SignpostSupportSubsystemCategoryAllowlist] from an objc.ID.
func SignpostSupportSubsystemCategoryAllowlistFromID(id objc.ID) SignpostSupportSubsystemCategoryAllowlist {
	return SignpostSupportSubsystemCategoryAllowlist{SignpostSupportSubsystemCategoryFilter: SignpostSupportSubsystemCategoryFilterFromID(id)}
}

// Ensure SignpostSupportSubsystemCategoryAllowlist implements ISignpostSupportSubsystemCategoryAllowlist.
var _ ISignpostSupportSubsystemCategoryAllowlist = SignpostSupportSubsystemCategoryAllowlist{}

// An interface definition for the [SignpostSupportSubsystemCategoryAllowlist] class.
//
// # Methods
//
//   - [ISignpostSupportSubsystemCategoryAllowlist.AddAllowlist]
//   - [ISignpostSupportSubsystemCategoryAllowlist.InitWithEntries]
type ISignpostSupportSubsystemCategoryAllowlist interface {
	ISignpostSupportSubsystemCategoryFilter

	// Topic: Methods

	AddAllowlist(allowlist objectivec.IObject)
	InitWithEntries(entries objectivec.IObject) SignpostSupportSubsystemCategoryAllowlist
}

// Init initializes the instance.
func (s SignpostSupportSubsystemCategoryAllowlist) Init() SignpostSupportSubsystemCategoryAllowlist {
	rv := objc.SendIfResponds[SignpostSupportSubsystemCategoryAllowlist](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportSubsystemCategoryAllowlist) Autorelease() SignpostSupportSubsystemCategoryAllowlist {
	rv := objc.SendIfResponds[SignpostSupportSubsystemCategoryAllowlist](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportSubsystemCategoryAllowlist creates a new SignpostSupportSubsystemCategoryAllowlist instance.
func NewSignpostSupportSubsystemCategoryAllowlist() SignpostSupportSubsystemCategoryAllowlist {
	class := getSignpostSupportSubsystemCategoryAllowlistClass()
	rv := objc.SendIfResponds[SignpostSupportSubsystemCategoryAllowlist](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostSupportSubsystemCategoryAllowlistWithEntries(entries objectivec.IObject) SignpostSupportSubsystemCategoryAllowlist {
	instance := getSignpostSupportSubsystemCategoryAllowlistClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEntries:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostSupportSubsystemCategoryAllowlist{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEntries:"), entries)
	return SignpostSupportSubsystemCategoryAllowlistFromID(rv)
}

func (s SignpostSupportSubsystemCategoryAllowlist) AddAllowlist(allowlist objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("addAllowlist:"), allowlist)
}
func (s SignpostSupportSubsystemCategoryAllowlist) InitWithEntries(entries objectivec.IObject) SignpostSupportSubsystemCategoryAllowlist {
	rv := objc.SendIfResponds[SignpostSupportSubsystemCategoryAllowlist](s.ID, objc.Sel("initWithEntries:"), entries)
	return rv
}
