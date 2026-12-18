// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostSupportSubsystemCategoryFilterEntry] class.
var (
	_SignpostSupportSubsystemCategoryFilterEntryClass     SignpostSupportSubsystemCategoryFilterEntryClass
	_SignpostSupportSubsystemCategoryFilterEntryClassOnce sync.Once
)

func getSignpostSupportSubsystemCategoryFilterEntryClass() SignpostSupportSubsystemCategoryFilterEntryClass {
	_SignpostSupportSubsystemCategoryFilterEntryClassOnce.Do(func() {
		_SignpostSupportSubsystemCategoryFilterEntryClass = SignpostSupportSubsystemCategoryFilterEntryClass{class: objc.GetClass("SignpostSupportSubsystemCategoryFilterEntry")}
	})
	return _SignpostSupportSubsystemCategoryFilterEntryClass
}

// GetSignpostSupportSubsystemCategoryFilterEntryClass returns the class object for SignpostSupportSubsystemCategoryFilterEntry.
func GetSignpostSupportSubsystemCategoryFilterEntryClass() SignpostSupportSubsystemCategoryFilterEntryClass {
	return getSignpostSupportSubsystemCategoryFilterEntryClass()
}

type SignpostSupportSubsystemCategoryFilterEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportSubsystemCategoryFilterEntryClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportSubsystemCategoryFilterEntryClass) Alloc() SignpostSupportSubsystemCategoryFilterEntry {
	rv := objc.SendIfResponds[SignpostSupportSubsystemCategoryFilterEntry](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostSupportSubsystemCategoryFilterEntry.Category]
//   - [SignpostSupportSubsystemCategoryFilterEntry.Subsystem]
//   - [SignpostSupportSubsystemCategoryFilterEntry.InitWithSubsystemCategory]
type SignpostSupportSubsystemCategoryFilterEntry struct {
	objectivec.Object
}

// SignpostSupportSubsystemCategoryFilterEntryFromID constructs a [SignpostSupportSubsystemCategoryFilterEntry] from an objc.ID.
func SignpostSupportSubsystemCategoryFilterEntryFromID(id objc.ID) SignpostSupportSubsystemCategoryFilterEntry {
	return SignpostSupportSubsystemCategoryFilterEntry{objectivec.Object{ID: id}}
}

// Ensure SignpostSupportSubsystemCategoryFilterEntry implements ISignpostSupportSubsystemCategoryFilterEntry.
var _ ISignpostSupportSubsystemCategoryFilterEntry = SignpostSupportSubsystemCategoryFilterEntry{}

// An interface definition for the [SignpostSupportSubsystemCategoryFilterEntry] class.
//
// # Methods
//
//   - [ISignpostSupportSubsystemCategoryFilterEntry.Category]
//   - [ISignpostSupportSubsystemCategoryFilterEntry.Subsystem]
//   - [ISignpostSupportSubsystemCategoryFilterEntry.InitWithSubsystemCategory]
type ISignpostSupportSubsystemCategoryFilterEntry interface {
	objectivec.IObject

	// Topic: Methods

	Category() string
	Subsystem() string
	InitWithSubsystemCategory(subsystem objectivec.IObject, category objectivec.IObject) SignpostSupportSubsystemCategoryFilterEntry
}

// Init initializes the instance.
func (s SignpostSupportSubsystemCategoryFilterEntry) Init() SignpostSupportSubsystemCategoryFilterEntry {
	rv := objc.SendIfResponds[SignpostSupportSubsystemCategoryFilterEntry](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportSubsystemCategoryFilterEntry) Autorelease() SignpostSupportSubsystemCategoryFilterEntry {
	rv := objc.SendIfResponds[SignpostSupportSubsystemCategoryFilterEntry](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportSubsystemCategoryFilterEntry creates a new SignpostSupportSubsystemCategoryFilterEntry instance.
func NewSignpostSupportSubsystemCategoryFilterEntry() SignpostSupportSubsystemCategoryFilterEntry {
	class := getSignpostSupportSubsystemCategoryFilterEntryClass()
	rv := objc.SendIfResponds[SignpostSupportSubsystemCategoryFilterEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostSupportSubsystemCategoryFilterEntryWithSubsystemCategory(subsystem objectivec.IObject, category objectivec.IObject) SignpostSupportSubsystemCategoryFilterEntry {
	instance := getSignpostSupportSubsystemCategoryFilterEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSubsystem:category:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostSupportSubsystemCategoryFilterEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSubsystem:category:"), subsystem, category)
	return SignpostSupportSubsystemCategoryFilterEntryFromID(rv)
}

func (s SignpostSupportSubsystemCategoryFilterEntry) InitWithSubsystemCategory(subsystem objectivec.IObject, category objectivec.IObject) SignpostSupportSubsystemCategoryFilterEntry {
	rv := objc.SendIfResponds[SignpostSupportSubsystemCategoryFilterEntry](s.ID, objc.Sel("initWithSubsystem:category:"), subsystem, category)
	return rv
}

func (s SignpostSupportSubsystemCategoryFilterEntry) Category() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("category"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostSupportSubsystemCategoryFilterEntry) Subsystem() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("subsystem"))
	return foundation.NSStringFromID(rv).String()
}
