// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostSupportSubsystemCategoryWhitelist] class.
var (
	_SignpostSupportSubsystemCategoryWhitelistClass     SignpostSupportSubsystemCategoryWhitelistClass
	_SignpostSupportSubsystemCategoryWhitelistClassOnce sync.Once
)

func getSignpostSupportSubsystemCategoryWhitelistClass() SignpostSupportSubsystemCategoryWhitelistClass {
	_SignpostSupportSubsystemCategoryWhitelistClassOnce.Do(func() {
		_SignpostSupportSubsystemCategoryWhitelistClass = SignpostSupportSubsystemCategoryWhitelistClass{class: objc.GetClass("SignpostSupportSubsystemCategoryWhitelist")}
	})
	return _SignpostSupportSubsystemCategoryWhitelistClass
}

// GetSignpostSupportSubsystemCategoryWhitelistClass returns the class object for SignpostSupportSubsystemCategoryWhitelist.
func GetSignpostSupportSubsystemCategoryWhitelistClass() SignpostSupportSubsystemCategoryWhitelistClass {
	return getSignpostSupportSubsystemCategoryWhitelistClass()
}

type SignpostSupportSubsystemCategoryWhitelistClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportSubsystemCategoryWhitelistClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportSubsystemCategoryWhitelistClass) Alloc() SignpostSupportSubsystemCategoryWhitelist {
	rv := objc.SendIfResponds[SignpostSupportSubsystemCategoryWhitelist](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostSupportSubsystemCategoryWhitelist.InitWithEntries]
type SignpostSupportSubsystemCategoryWhitelist struct {
	SignpostSupportSubsystemCategoryFilter
}

// SignpostSupportSubsystemCategoryWhitelistFromID constructs a [SignpostSupportSubsystemCategoryWhitelist] from an objc.ID.
func SignpostSupportSubsystemCategoryWhitelistFromID(id objc.ID) SignpostSupportSubsystemCategoryWhitelist {
	return SignpostSupportSubsystemCategoryWhitelist{SignpostSupportSubsystemCategoryFilter: SignpostSupportSubsystemCategoryFilterFromID(id)}
}

// Ensure SignpostSupportSubsystemCategoryWhitelist implements ISignpostSupportSubsystemCategoryWhitelist.
var _ ISignpostSupportSubsystemCategoryWhitelist = SignpostSupportSubsystemCategoryWhitelist{}

// An interface definition for the [SignpostSupportSubsystemCategoryWhitelist] class.
//
// # Methods
//
//   - [ISignpostSupportSubsystemCategoryWhitelist.InitWithEntries]
type ISignpostSupportSubsystemCategoryWhitelist interface {
	ISignpostSupportSubsystemCategoryFilter

	// Topic: Methods

	InitWithEntries(entries objectivec.IObject) SignpostSupportSubsystemCategoryWhitelist
}

// Init initializes the instance.
func (s SignpostSupportSubsystemCategoryWhitelist) Init() SignpostSupportSubsystemCategoryWhitelist {
	rv := objc.SendIfResponds[SignpostSupportSubsystemCategoryWhitelist](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportSubsystemCategoryWhitelist) Autorelease() SignpostSupportSubsystemCategoryWhitelist {
	rv := objc.SendIfResponds[SignpostSupportSubsystemCategoryWhitelist](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportSubsystemCategoryWhitelist creates a new SignpostSupportSubsystemCategoryWhitelist instance.
func NewSignpostSupportSubsystemCategoryWhitelist() SignpostSupportSubsystemCategoryWhitelist {
	class := getSignpostSupportSubsystemCategoryWhitelistClass()
	rv := objc.SendIfResponds[SignpostSupportSubsystemCategoryWhitelist](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostSupportSubsystemCategoryWhitelistWithEntries(entries objectivec.IObject) SignpostSupportSubsystemCategoryWhitelist {
	instance := getSignpostSupportSubsystemCategoryWhitelistClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEntries:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostSupportSubsystemCategoryWhitelist{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEntries:"), entries)
	return SignpostSupportSubsystemCategoryWhitelistFromID(rv)
}

func (s SignpostSupportSubsystemCategoryWhitelist) InitWithEntries(entries objectivec.IObject) SignpostSupportSubsystemCategoryWhitelist {
	rv := objc.SendIfResponds[SignpostSupportSubsystemCategoryWhitelist](s.ID, objc.Sel("initWithEntries:"), entries)
	return rv
}
