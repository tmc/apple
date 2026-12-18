// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTKPCPUEvent] class.
var (
	_DTKPCPUEventClass     DTKPCPUEventClass
	_DTKPCPUEventClassOnce sync.Once
)

func getDTKPCPUEventClass() DTKPCPUEventClass {
	_DTKPCPUEventClassOnce.Do(func() {
		_DTKPCPUEventClass = DTKPCPUEventClass{class: objc.GetClass("DTKPCPUEvent")}
	})
	return _DTKPCPUEventClass
}

// GetDTKPCPUEventClass returns the class object for DTKPCPUEvent.
func GetDTKPCPUEventClass() DTKPCPUEventClass {
	return getDTKPCPUEventClass()
}

type DTKPCPUEventClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTKPCPUEventClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTKPCPUEventClass) Alloc() DTKPCPUEvent {
	rv := objc.SendIfResponds[DTKPCPUEvent](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTKPCPUEvent.Alias]
//   - [DTKPCPUEvent.SetAlias]
//   - [DTKPCPUEvent.AliasOrName]
//   - [DTKPCPUEvent.Definition]
//   - [DTKPCPUEvent.DisplayName]
//   - [DTKPCPUEvent.KpepEvent]
//   - [DTKPCPUEvent.Name]
//   - [DTKPCPUEvent.InitWithNameAliasDefinitionKpepEvent]
type DTKPCPUEvent struct {
	objectivec.Object
}

// DTKPCPUEventFromID constructs a [DTKPCPUEvent] from an objc.ID.
func DTKPCPUEventFromID(id objc.ID) DTKPCPUEvent {
	return DTKPCPUEvent{objectivec.Object{ID: id}}
}

// Ensure DTKPCPUEvent implements IDTKPCPUEvent.
var _ IDTKPCPUEvent = DTKPCPUEvent{}

// An interface definition for the [DTKPCPUEvent] class.
//
// # Methods
//
//   - [IDTKPCPUEvent.Alias]
//   - [IDTKPCPUEvent.SetAlias]
//   - [IDTKPCPUEvent.AliasOrName]
//   - [IDTKPCPUEvent.Definition]
//   - [IDTKPCPUEvent.DisplayName]
//   - [IDTKPCPUEvent.KpepEvent]
//   - [IDTKPCPUEvent.Name]
//   - [IDTKPCPUEvent.InitWithNameAliasDefinitionKpepEvent]
type IDTKPCPUEvent interface {
	objectivec.IObject

	// Topic: Methods

	Alias() string
	SetAlias(value string)
	AliasOrName() string
	Definition() string
	DisplayName() string
	KpepEvent() KpepEventRef
	Name() string
	InitWithNameAliasDefinitionKpepEvent(name objectivec.IObject, alias objectivec.IObject, definition objectivec.IObject, event KpepEventRef) DTKPCPUEvent
}

// Init initializes the instance.
func (d DTKPCPUEvent) Init() DTKPCPUEvent {
	rv := objc.SendIfResponds[DTKPCPUEvent](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTKPCPUEvent) Autorelease() DTKPCPUEvent {
	rv := objc.SendIfResponds[DTKPCPUEvent](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTKPCPUEvent creates a new DTKPCPUEvent instance.
func NewDTKPCPUEvent() DTKPCPUEvent {
	class := getDTKPCPUEventClass()
	rv := objc.SendIfResponds[DTKPCPUEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTKPCPUEventWithNameAliasDefinitionKpepEvent(name objectivec.IObject, alias objectivec.IObject, definition objectivec.IObject, event KpepEventRef) DTKPCPUEvent {
	instance := getDTKPCPUEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:alias:definition:kpepEvent:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTKPCPUEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:alias:definition:kpepEvent:"), name, alias, definition, event)
	return DTKPCPUEventFromID(rv)
}

func (d DTKPCPUEvent) InitWithNameAliasDefinitionKpepEvent(name objectivec.IObject, alias objectivec.IObject, definition objectivec.IObject, event KpepEventRef) DTKPCPUEvent {
	rv := objc.SendIfResponds[DTKPCPUEvent](d.ID, objc.Sel("initWithName:alias:definition:kpepEvent:"), name, alias, definition, event)
	return rv
}

func (d DTKPCPUEvent) Alias() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("alias"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTKPCPUEvent) SetAlias(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAlias:"), objc.String(value))
}
func (d DTKPCPUEvent) AliasOrName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("aliasOrName"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTKPCPUEvent) Definition() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("definition"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTKPCPUEvent) DisplayName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("displayName"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTKPCPUEvent) KpepEvent() KpepEventRef {
	rv := objc.SendIfResponds[KpepEventRef](d.ID, objc.Sel("kpepEvent"))
	return KpepEventRef(rv)
}
func (d DTKPCPUEvent) Name() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
