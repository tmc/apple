// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLActivityCriterionEntry] class.
var (
	_PLActivityCriterionEntryClass     PLActivityCriterionEntryClass
	_PLActivityCriterionEntryClassOnce sync.Once
)

func getPLActivityCriterionEntryClass() PLActivityCriterionEntryClass {
	_PLActivityCriterionEntryClassOnce.Do(func() {
		_PLActivityCriterionEntryClass = PLActivityCriterionEntryClass{class: objc.GetClass("PLActivityCriterionEntry")}
	})
	return _PLActivityCriterionEntryClass
}

// GetPLActivityCriterionEntryClass returns the class object for PLActivityCriterionEntry.
func GetPLActivityCriterionEntryClass() PLActivityCriterionEntryClass {
	return getPLActivityCriterionEntryClass()
}

type PLActivityCriterionEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLActivityCriterionEntryClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLActivityCriterionEntryClass) Alloc() PLActivityCriterionEntry {
	rv := objc.SendIfResponds[PLActivityCriterionEntry](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLActivityCriterionEntry.EntryKey]
//   - [PLActivityCriterionEntry.EntryListener]
//   - [PLActivityCriterionEntry.SetEntryListener]
//   - [PLActivityCriterionEntry.Filter]
//   - [PLActivityCriterionEntry.SetFilter]
//   - [PLActivityCriterionEntry.ScheduleEntryListener]
//   - [PLActivityCriterionEntry.SetCriterionBlock]
//   - [PLActivityCriterionEntry.InitWithEntryKeyWithCriterionBlock]
//   - [PLActivityCriterionEntry.InitWithEntryKeyWithFilterWithCriterionBlock]
type PLActivityCriterionEntry struct {
	PLActivityCriterion
}

// PLActivityCriterionEntryFromID constructs a [PLActivityCriterionEntry] from an objc.ID.
func PLActivityCriterionEntryFromID(id objc.ID) PLActivityCriterionEntry {
	return PLActivityCriterionEntry{PLActivityCriterion: PLActivityCriterionFromID(id)}
}

// Ensure PLActivityCriterionEntry implements IPLActivityCriterionEntry.
var _ IPLActivityCriterionEntry = PLActivityCriterionEntry{}

// An interface definition for the [PLActivityCriterionEntry] class.
//
// # Methods
//
//   - [IPLActivityCriterionEntry.EntryKey]
//   - [IPLActivityCriterionEntry.EntryListener]
//   - [IPLActivityCriterionEntry.SetEntryListener]
//   - [IPLActivityCriterionEntry.Filter]
//   - [IPLActivityCriterionEntry.SetFilter]
//   - [IPLActivityCriterionEntry.ScheduleEntryListener]
//   - [IPLActivityCriterionEntry.SetCriterionBlock]
//   - [IPLActivityCriterionEntry.InitWithEntryKeyWithCriterionBlock]
//   - [IPLActivityCriterionEntry.InitWithEntryKeyWithFilterWithCriterionBlock]
type IPLActivityCriterionEntry interface {
	IPLActivityCriterion

	// Topic: Methods

	EntryKey() string
	EntryListener() IPLEntryNotificationOperatorComposition
	SetEntryListener(value IPLEntryNotificationOperatorComposition)
	Filter() foundation.INSDictionary
	SetFilter(value foundation.INSDictionary)
	ScheduleEntryListener()
	SetCriterionBlock(block VoidHandler)
	InitWithEntryKeyWithCriterionBlock(key objectivec.IObject, block VoidHandler) PLActivityCriterionEntry
	InitWithEntryKeyWithFilterWithCriterionBlock(key objectivec.IObject, filter objectivec.IObject, block VoidHandler) PLActivityCriterionEntry
}

// Init initializes the instance.
func (p PLActivityCriterionEntry) Init() PLActivityCriterionEntry {
	rv := objc.SendIfResponds[PLActivityCriterionEntry](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLActivityCriterionEntry) Autorelease() PLActivityCriterionEntry {
	rv := objc.SendIfResponds[PLActivityCriterionEntry](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLActivityCriterionEntry creates a new PLActivityCriterionEntry instance.
func NewPLActivityCriterionEntry() PLActivityCriterionEntry {
	class := getPLActivityCriterionEntryClass()
	rv := objc.SendIfResponds[PLActivityCriterionEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PLActivityCriterionEntry) ScheduleEntryListener() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("scheduleEntryListener"))
}

var _plactivitycriterionentry_setcriterionblock_p0_key byte

func (p PLActivityCriterionEntry) SetCriterionBlock(block VoidHandler) {
	_block0, _ := NewVoidBlock(block)
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCriterionBlock:"), _block0)
}
func (p PLActivityCriterionEntry) InitWithEntryKeyWithCriterionBlock(key objectivec.IObject, block VoidHandler) PLActivityCriterionEntry {
	_block1, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[PLActivityCriterionEntry](p.ID, objc.Sel("initWithEntryKey:withCriterionBlock:"), key, _block1)
	return rv
}
func (p PLActivityCriterionEntry) InitWithEntryKeyWithFilterWithCriterionBlock(key objectivec.IObject, filter objectivec.IObject, block VoidHandler) PLActivityCriterionEntry {
	_block2, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[PLActivityCriterionEntry](p.ID, objc.Sel("initWithEntryKey:withFilter:withCriterionBlock:"), key, filter, _block2)
	return rv
}

func (_PLActivityCriterionEntryClass PLActivityCriterionEntryClass) AudioOffCriterion() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLActivityCriterionEntryClass.class), objc.Sel("audioOffCriterion"))
	return objectivec.Object{ID: rv}
}
func (_PLActivityCriterionEntryClass PLActivityCriterionEntryClass) DisplayOffCriterion() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLActivityCriterionEntryClass.class), objc.Sel("displayOffCriterion"))
	return objectivec.Object{ID: rv}
}
func (_PLActivityCriterionEntryClass PLActivityCriterionEntryClass) PluggedInCriterion() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLActivityCriterionEntryClass.class), objc.Sel("pluggedInCriterion"))
	return objectivec.Object{ID: rv}
}

func (p PLActivityCriterionEntry) EntryKey() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entryKey"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLActivityCriterionEntry) EntryListener() IPLEntryNotificationOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entryListener"))
	return PLEntryNotificationOperatorCompositionFromID(objc.ID(rv))
}
func (p PLActivityCriterionEntry) SetEntryListener(value IPLEntryNotificationOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEntryListener:"), value)
}
func (p PLActivityCriterionEntry) Filter() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("filter"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLActivityCriterionEntry) SetFilter(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setFilter:"), value)
}

// SetCriterionBlockSync is a synchronous wrapper around [PLActivityCriterionEntry.SetCriterionBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLActivityCriterionEntry) SetCriterionBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	p.SetCriterionBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// InitWithEntryKeyWithCriterionBlockSync is a synchronous wrapper around [PLActivityCriterionEntry.InitWithEntryKeyWithCriterionBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLActivityCriterionEntry) InitWithEntryKeyWithCriterionBlockSync(ctx context.Context, key objectivec.IObject) error {
	done := make(chan struct{}, 1)
	p.InitWithEntryKeyWithCriterionBlock(key, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// InitWithEntryKeyWithFilterWithCriterionBlockSync is a synchronous wrapper around [PLActivityCriterionEntry.InitWithEntryKeyWithFilterWithCriterionBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLActivityCriterionEntry) InitWithEntryKeyWithFilterWithCriterionBlockSync(ctx context.Context, key objectivec.IObject, filter objectivec.IObject) error {
	done := make(chan struct{}, 1)
	p.InitWithEntryKeyWithFilterWithCriterionBlock(key, filter, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
