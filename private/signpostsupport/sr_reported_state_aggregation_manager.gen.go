// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SRReportedStateAggregationManager] class.
var (
	_SRReportedStateAggregationManagerClass     SRReportedStateAggregationManagerClass
	_SRReportedStateAggregationManagerClassOnce sync.Once
)

func getSRReportedStateAggregationManagerClass() SRReportedStateAggregationManagerClass {
	_SRReportedStateAggregationManagerClassOnce.Do(func() {
		_SRReportedStateAggregationManagerClass = SRReportedStateAggregationManagerClass{class: objc.GetClass("SRReportedStateAggregationManager")}
	})
	return _SRReportedStateAggregationManagerClass
}

// GetSRReportedStateAggregationManagerClass returns the class object for SRReportedStateAggregationManager.
func GetSRReportedStateAggregationManagerClass() SRReportedStateAggregationManagerClass {
	return getSRReportedStateAggregationManagerClass()
}

type SRReportedStateAggregationManagerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SRReportedStateAggregationManagerClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SRReportedStateAggregationManagerClass) Alloc() SRReportedStateAggregationManager {
	rv := objc.SendIfResponds[SRReportedStateAggregationManager](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SRReportedStateAggregationManager.AggregationForKeyCreateIfMissing]
//   - [SRReportedStateAggregationManager.CurrentAggregations]
//   - [SRReportedStateAggregationManager.DropAllAggregations]
//   - [SRReportedStateAggregationManager.KeyToAggregation]
//   - [SRReportedStateAggregationManager.RemoveAggregationForKey]
//   - [SRReportedStateAggregationManager.InitWithCreationBlock]
type SRReportedStateAggregationManager struct {
	objectivec.Object
}

// SRReportedStateAggregationManagerFromID constructs a [SRReportedStateAggregationManager] from an objc.ID.
func SRReportedStateAggregationManagerFromID(id objc.ID) SRReportedStateAggregationManager {
	return SRReportedStateAggregationManager{objectivec.Object{ID: id}}
}

// Ensure SRReportedStateAggregationManager implements ISRReportedStateAggregationManager.
var _ ISRReportedStateAggregationManager = SRReportedStateAggregationManager{}

// An interface definition for the [SRReportedStateAggregationManager] class.
//
// # Methods
//
//   - [ISRReportedStateAggregationManager.AggregationForKeyCreateIfMissing]
//   - [ISRReportedStateAggregationManager.CurrentAggregations]
//   - [ISRReportedStateAggregationManager.DropAllAggregations]
//   - [ISRReportedStateAggregationManager.KeyToAggregation]
//   - [ISRReportedStateAggregationManager.RemoveAggregationForKey]
//   - [ISRReportedStateAggregationManager.InitWithCreationBlock]
type ISRReportedStateAggregationManager interface {
	objectivec.IObject

	// Topic: Methods

	AggregationForKeyCreateIfMissing(key objectivec.IObject, missing bool) objectivec.IObject
	CurrentAggregations() objectivec.IObject
	DropAllAggregations()
	KeyToAggregation() foundation.INSDictionary
	RemoveAggregationForKey(key objectivec.IObject)
	InitWithCreationBlock(block VoidHandler) SRReportedStateAggregationManager
}

// Init initializes the instance.
func (s SRReportedStateAggregationManager) Init() SRReportedStateAggregationManager {
	rv := objc.SendIfResponds[SRReportedStateAggregationManager](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SRReportedStateAggregationManager) Autorelease() SRReportedStateAggregationManager {
	rv := objc.SendIfResponds[SRReportedStateAggregationManager](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSRReportedStateAggregationManager creates a new SRReportedStateAggregationManager instance.
func NewSRReportedStateAggregationManager() SRReportedStateAggregationManager {
	class := getSRReportedStateAggregationManagerClass()
	rv := objc.SendIfResponds[SRReportedStateAggregationManager](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SRReportedStateAggregationManager) AggregationForKeyCreateIfMissing(key objectivec.IObject, missing bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("aggregationForKey:createIfMissing:"), key, missing)
	return objectivec.Object{ID: rv}
}
func (s SRReportedStateAggregationManager) CurrentAggregations() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("currentAggregations"))
	return objectivec.Object{ID: rv}
}
func (s SRReportedStateAggregationManager) DropAllAggregations() {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("dropAllAggregations"))
}
func (s SRReportedStateAggregationManager) RemoveAggregationForKey(key objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("removeAggregationForKey:"), key)
}
func (s SRReportedStateAggregationManager) InitWithCreationBlock(block VoidHandler) SRReportedStateAggregationManager {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[SRReportedStateAggregationManager](s.ID, objc.Sel("initWithCreationBlock:"), _block0)
	return rv
}

func (s SRReportedStateAggregationManager) KeyToAggregation() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("keyToAggregation"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
