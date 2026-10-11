// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PPSEntryDefinition] class.
var (
	_PPSEntryDefinitionClass     PPSEntryDefinitionClass
	_PPSEntryDefinitionClassOnce sync.Once
)

func getPPSEntryDefinitionClass() PPSEntryDefinitionClass {
	_PPSEntryDefinitionClassOnce.Do(func() {
		_PPSEntryDefinitionClass = PPSEntryDefinitionClass{class: objc.GetClass("PPSEntryDefinition")}
	})
	return _PPSEntryDefinitionClass
}

// GetPPSEntryDefinitionClass returns the class object for PPSEntryDefinition.
func GetPPSEntryDefinitionClass() PPSEntryDefinitionClass {
	return getPPSEntryDefinitionClass()
}

type PPSEntryDefinitionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PPSEntryDefinitionClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PPSEntryDefinitionClass) Alloc() PPSEntryDefinition {
	rv := objc.SendIfResponds[PPSEntryDefinition](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

type PPSEntryDefinition struct {
	objectivec.Object
}

// PPSEntryDefinitionFromID constructs a [PPSEntryDefinition] from an objc.ID.
func PPSEntryDefinitionFromID(id objc.ID) PPSEntryDefinition {
	return PPSEntryDefinition{objectivec.Object{ID: id}}
}

// Ensure PPSEntryDefinition implements IPPSEntryDefinition.
var _ IPPSEntryDefinition = PPSEntryDefinition{}

// An interface definition for the [PPSEntryDefinition] class.
type IPPSEntryDefinition interface {
	objectivec.IObject
}

// Init initializes the instance.
func (p PPSEntryDefinition) Init() PPSEntryDefinition {
	rv := objc.SendIfResponds[PPSEntryDefinition](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PPSEntryDefinition) Autorelease() PPSEntryDefinition {
	rv := objc.SendIfResponds[PPSEntryDefinition](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPPSEntryDefinition creates a new PPSEntryDefinition instance.
func NewPPSEntryDefinition() PPSEntryDefinition {
	class := getPPSEntryDefinitionClass()
	rv := objc.SendIfResponds[PPSEntryDefinition](objc.ID(class.class), objc.Sel("new"))
	return rv
}
