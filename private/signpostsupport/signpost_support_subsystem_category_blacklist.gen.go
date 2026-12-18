// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostSupportSubsystemCategoryBlacklist] class.
var (
	_SignpostSupportSubsystemCategoryBlacklistClass     SignpostSupportSubsystemCategoryBlacklistClass
	_SignpostSupportSubsystemCategoryBlacklistClassOnce sync.Once
)

func getSignpostSupportSubsystemCategoryBlacklistClass() SignpostSupportSubsystemCategoryBlacklistClass {
	_SignpostSupportSubsystemCategoryBlacklistClassOnce.Do(func() {
		_SignpostSupportSubsystemCategoryBlacklistClass = SignpostSupportSubsystemCategoryBlacklistClass{class: objc.GetClass("SignpostSupportSubsystemCategoryBlacklist")}
	})
	return _SignpostSupportSubsystemCategoryBlacklistClass
}

// GetSignpostSupportSubsystemCategoryBlacklistClass returns the class object for SignpostSupportSubsystemCategoryBlacklist.
func GetSignpostSupportSubsystemCategoryBlacklistClass() SignpostSupportSubsystemCategoryBlacklistClass {
	return getSignpostSupportSubsystemCategoryBlacklistClass()
}

type SignpostSupportSubsystemCategoryBlacklistClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportSubsystemCategoryBlacklistClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportSubsystemCategoryBlacklistClass) Alloc() SignpostSupportSubsystemCategoryBlacklist {
	rv := objc.SendIfResponds[SignpostSupportSubsystemCategoryBlacklist](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostSupportSubsystemCategoryBlacklist.InitWithEntries]
type SignpostSupportSubsystemCategoryBlacklist struct {
	SignpostSupportSubsystemCategoryFilter
}

// SignpostSupportSubsystemCategoryBlacklistFromID constructs a [SignpostSupportSubsystemCategoryBlacklist] from an objc.ID.
func SignpostSupportSubsystemCategoryBlacklistFromID(id objc.ID) SignpostSupportSubsystemCategoryBlacklist {
	return SignpostSupportSubsystemCategoryBlacklist{SignpostSupportSubsystemCategoryFilter: SignpostSupportSubsystemCategoryFilterFromID(id)}
}

// Ensure SignpostSupportSubsystemCategoryBlacklist implements ISignpostSupportSubsystemCategoryBlacklist.
var _ ISignpostSupportSubsystemCategoryBlacklist = SignpostSupportSubsystemCategoryBlacklist{}

// An interface definition for the [SignpostSupportSubsystemCategoryBlacklist] class.
//
// # Methods
//
//   - [ISignpostSupportSubsystemCategoryBlacklist.InitWithEntries]
type ISignpostSupportSubsystemCategoryBlacklist interface {
	ISignpostSupportSubsystemCategoryFilter

	// Topic: Methods

	InitWithEntries(entries objectivec.IObject) SignpostSupportSubsystemCategoryBlacklist
}

// Init initializes the instance.
func (s SignpostSupportSubsystemCategoryBlacklist) Init() SignpostSupportSubsystemCategoryBlacklist {
	rv := objc.SendIfResponds[SignpostSupportSubsystemCategoryBlacklist](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportSubsystemCategoryBlacklist) Autorelease() SignpostSupportSubsystemCategoryBlacklist {
	rv := objc.SendIfResponds[SignpostSupportSubsystemCategoryBlacklist](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportSubsystemCategoryBlacklist creates a new SignpostSupportSubsystemCategoryBlacklist instance.
func NewSignpostSupportSubsystemCategoryBlacklist() SignpostSupportSubsystemCategoryBlacklist {
	class := getSignpostSupportSubsystemCategoryBlacklistClass()
	rv := objc.SendIfResponds[SignpostSupportSubsystemCategoryBlacklist](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostSupportSubsystemCategoryBlacklistWithEntries(entries objectivec.IObject) SignpostSupportSubsystemCategoryBlacklist {
	instance := getSignpostSupportSubsystemCategoryBlacklistClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEntries:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostSupportSubsystemCategoryBlacklist{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEntries:"), entries)
	return SignpostSupportSubsystemCategoryBlacklistFromID(rv)
}

func (s SignpostSupportSubsystemCategoryBlacklist) InitWithEntries(entries objectivec.IObject) SignpostSupportSubsystemCategoryBlacklist {
	rv := objc.SendIfResponds[SignpostSupportSubsystemCategoryBlacklist](s.ID, objc.Sel("initWithEntries:"), entries)
	return rv
}
