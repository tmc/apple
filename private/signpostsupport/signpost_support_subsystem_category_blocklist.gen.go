// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostSupportSubsystemCategoryBlocklist] class.
var (
	_SignpostSupportSubsystemCategoryBlocklistClass     SignpostSupportSubsystemCategoryBlocklistClass
	_SignpostSupportSubsystemCategoryBlocklistClassOnce sync.Once
)

func getSignpostSupportSubsystemCategoryBlocklistClass() SignpostSupportSubsystemCategoryBlocklistClass {
	_SignpostSupportSubsystemCategoryBlocklistClassOnce.Do(func() {
		_SignpostSupportSubsystemCategoryBlocklistClass = SignpostSupportSubsystemCategoryBlocklistClass{class: objc.GetClass("SignpostSupportSubsystemCategoryBlocklist")}
	})
	return _SignpostSupportSubsystemCategoryBlocklistClass
}

// GetSignpostSupportSubsystemCategoryBlocklistClass returns the class object for SignpostSupportSubsystemCategoryBlocklist.
func GetSignpostSupportSubsystemCategoryBlocklistClass() SignpostSupportSubsystemCategoryBlocklistClass {
	return getSignpostSupportSubsystemCategoryBlocklistClass()
}

type SignpostSupportSubsystemCategoryBlocklistClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportSubsystemCategoryBlocklistClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportSubsystemCategoryBlocklistClass) Alloc() SignpostSupportSubsystemCategoryBlocklist {
	rv := objc.SendIfResponds[SignpostSupportSubsystemCategoryBlocklist](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostSupportSubsystemCategoryBlocklist.AddBlocklist]
//   - [SignpostSupportSubsystemCategoryBlocklist.InitWithEntries]
type SignpostSupportSubsystemCategoryBlocklist struct {
	SignpostSupportSubsystemCategoryFilter
}

// SignpostSupportSubsystemCategoryBlocklistFromID constructs a [SignpostSupportSubsystemCategoryBlocklist] from an objc.ID.
func SignpostSupportSubsystemCategoryBlocklistFromID(id objc.ID) SignpostSupportSubsystemCategoryBlocklist {
	return SignpostSupportSubsystemCategoryBlocklist{SignpostSupportSubsystemCategoryFilter: SignpostSupportSubsystemCategoryFilterFromID(id)}
}

// Ensure SignpostSupportSubsystemCategoryBlocklist implements ISignpostSupportSubsystemCategoryBlocklist.
var _ ISignpostSupportSubsystemCategoryBlocklist = SignpostSupportSubsystemCategoryBlocklist{}

// An interface definition for the [SignpostSupportSubsystemCategoryBlocklist] class.
//
// # Methods
//
//   - [ISignpostSupportSubsystemCategoryBlocklist.AddBlocklist]
//   - [ISignpostSupportSubsystemCategoryBlocklist.InitWithEntries]
type ISignpostSupportSubsystemCategoryBlocklist interface {
	ISignpostSupportSubsystemCategoryFilter

	// Topic: Methods

	AddBlocklist(blocklist objectivec.IObject)
	InitWithEntries(entries objectivec.IObject) SignpostSupportSubsystemCategoryBlocklist
}

// Init initializes the instance.
func (s SignpostSupportSubsystemCategoryBlocklist) Init() SignpostSupportSubsystemCategoryBlocklist {
	rv := objc.SendIfResponds[SignpostSupportSubsystemCategoryBlocklist](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportSubsystemCategoryBlocklist) Autorelease() SignpostSupportSubsystemCategoryBlocklist {
	rv := objc.SendIfResponds[SignpostSupportSubsystemCategoryBlocklist](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportSubsystemCategoryBlocklist creates a new SignpostSupportSubsystemCategoryBlocklist instance.
func NewSignpostSupportSubsystemCategoryBlocklist() SignpostSupportSubsystemCategoryBlocklist {
	class := getSignpostSupportSubsystemCategoryBlocklistClass()
	rv := objc.SendIfResponds[SignpostSupportSubsystemCategoryBlocklist](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostSupportSubsystemCategoryBlocklistWithEntries(entries objectivec.IObject) SignpostSupportSubsystemCategoryBlocklist {
	instance := getSignpostSupportSubsystemCategoryBlocklistClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEntries:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostSupportSubsystemCategoryBlocklist{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEntries:"), entries)
	return SignpostSupportSubsystemCategoryBlocklistFromID(rv)
}

func (s SignpostSupportSubsystemCategoryBlocklist) AddBlocklist(blocklist objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("addBlocklist:"), blocklist)
}
func (s SignpostSupportSubsystemCategoryBlocklist) InitWithEntries(entries objectivec.IObject) SignpostSupportSubsystemCategoryBlocklist {
	rv := objc.SendIfResponds[SignpostSupportSubsystemCategoryBlocklist](s.ID, objc.Sel("initWithEntries:"), entries)
	return rv
}
