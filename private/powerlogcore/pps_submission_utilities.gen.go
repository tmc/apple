// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PPSSubmissionUtilities] class.
var (
	_PPSSubmissionUtilitiesClass     PPSSubmissionUtilitiesClass
	_PPSSubmissionUtilitiesClassOnce sync.Once
)

func getPPSSubmissionUtilitiesClass() PPSSubmissionUtilitiesClass {
	_PPSSubmissionUtilitiesClassOnce.Do(func() {
		_PPSSubmissionUtilitiesClass = PPSSubmissionUtilitiesClass{class: objc.GetClass("PPSSubmissionUtilities")}
	})
	return _PPSSubmissionUtilitiesClass
}

// GetPPSSubmissionUtilitiesClass returns the class object for PPSSubmissionUtilities.
func GetPPSSubmissionUtilitiesClass() PPSSubmissionUtilitiesClass {
	return getPPSSubmissionUtilitiesClass()
}

type PPSSubmissionUtilitiesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PPSSubmissionUtilitiesClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PPSSubmissionUtilitiesClass) Alloc() PPSSubmissionUtilities {
	rv := objc.SendIfResponds[PPSSubmissionUtilities](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

type PPSSubmissionUtilities struct {
	objectivec.Object
}

// PPSSubmissionUtilitiesFromID constructs a [PPSSubmissionUtilities] from an objc.ID.
func PPSSubmissionUtilitiesFromID(id objc.ID) PPSSubmissionUtilities {
	return PPSSubmissionUtilities{objectivec.Object{ID: id}}
}

// Ensure PPSSubmissionUtilities implements IPPSSubmissionUtilities.
var _ IPPSSubmissionUtilities = PPSSubmissionUtilities{}

// An interface definition for the [PPSSubmissionUtilities] class.
type IPPSSubmissionUtilities interface {
	objectivec.IObject
}

// Init initializes the instance.
func (p PPSSubmissionUtilities) Init() PPSSubmissionUtilities {
	rv := objc.SendIfResponds[PPSSubmissionUtilities](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PPSSubmissionUtilities) Autorelease() PPSSubmissionUtilities {
	rv := objc.SendIfResponds[PPSSubmissionUtilities](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPPSSubmissionUtilities creates a new PPSSubmissionUtilities instance.
func NewPPSSubmissionUtilities() PPSSubmissionUtilities {
	class := getPPSSubmissionUtilitiesClass()
	rv := objc.SendIfResponds[PPSSubmissionUtilities](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_PPSSubmissionUtilitiesClass PPSSubmissionUtilitiesClass) Submit(submit objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PPSSubmissionUtilitiesClass.class), objc.Sel("submit:"), submit)
	return rv
}
func (_PPSSubmissionUtilitiesClass PPSSubmissionUtilitiesClass) TaskingTables() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSSubmissionUtilitiesClass.class), objc.Sel("taskingTables"))
	return objectivec.Object{ID: rv}
}
