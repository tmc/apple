// Code generated from Apple documentation for ganachebufferviewer. DO NOT EDIT.

package ganachebufferviewer

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheBufferViewerFilterTokenPredicate] class.
var (
	_GanacheBufferViewerFilterTokenPredicateClass     GanacheBufferViewerFilterTokenPredicateClass
	_GanacheBufferViewerFilterTokenPredicateClassOnce sync.Once
)

func getGanacheBufferViewerFilterTokenPredicateClass() GanacheBufferViewerFilterTokenPredicateClass {
	_GanacheBufferViewerFilterTokenPredicateClassOnce.Do(func() {
		_GanacheBufferViewerFilterTokenPredicateClass = GanacheBufferViewerFilterTokenPredicateClass{class: objc.GetClass("GanacheBufferViewerFilterTokenPredicate")}
	})
	return _GanacheBufferViewerFilterTokenPredicateClass
}

// GetGanacheBufferViewerFilterTokenPredicateClass returns the class object for GanacheBufferViewerFilterTokenPredicate.
func GetGanacheBufferViewerFilterTokenPredicateClass() GanacheBufferViewerFilterTokenPredicateClass {
	return getGanacheBufferViewerFilterTokenPredicateClass()
}

type GanacheBufferViewerFilterTokenPredicateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheBufferViewerFilterTokenPredicateClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheBufferViewerFilterTokenPredicateClass) Alloc() GanacheBufferViewerFilterTokenPredicate {
	rv := objc.SendIfResponds[GanacheBufferViewerFilterTokenPredicate](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheBufferViewerFilterTokenPredicate.IsMatchWithNumber]
//   - [GanacheBufferViewerFilterTokenPredicate.IsMatchWithString]
//   - [GanacheBufferViewerFilterTokenPredicate.IsMatchWithBoolean]
//   - [GanacheBufferViewerFilterTokenPredicate.InitWithTokensGlobalOperator]
//   - [GanacheBufferViewerFilterTokenPredicate.Tokens]
//   - [GanacheBufferViewerFilterTokenPredicate.GlobalOperator]
type GanacheBufferViewerFilterTokenPredicate struct {
	objectivec.Object
}

// GanacheBufferViewerFilterTokenPredicateFromID constructs a [GanacheBufferViewerFilterTokenPredicate] from an objc.ID.
func GanacheBufferViewerFilterTokenPredicateFromID(id objc.ID) GanacheBufferViewerFilterTokenPredicate {
	return GanacheBufferViewerFilterTokenPredicate{objectivec.Object{ID: id}}
}

// Ensure GanacheBufferViewerFilterTokenPredicate implements IGanacheBufferViewerFilterTokenPredicate.
var _ IGanacheBufferViewerFilterTokenPredicate = GanacheBufferViewerFilterTokenPredicate{}

// An interface definition for the [GanacheBufferViewerFilterTokenPredicate] class.
//
// # Methods
//
//   - [IGanacheBufferViewerFilterTokenPredicate.IsMatchWithNumber]
//   - [IGanacheBufferViewerFilterTokenPredicate.IsMatchWithString]
//   - [IGanacheBufferViewerFilterTokenPredicate.IsMatchWithBoolean]
//   - [IGanacheBufferViewerFilterTokenPredicate.InitWithTokensGlobalOperator]
//   - [IGanacheBufferViewerFilterTokenPredicate.Tokens]
//   - [IGanacheBufferViewerFilterTokenPredicate.GlobalOperator]
type IGanacheBufferViewerFilterTokenPredicate interface {
	objectivec.IObject

	// Topic: Methods

	IsMatchWithNumber(number objectivec.IObject) bool
	IsMatchWithString(string_ objectivec.IObject) bool
	IsMatchWithBoolean(boolean bool) bool
	InitWithTokensGlobalOperator(tokens objectivec.IObject, _operator int64) GanacheBufferViewerFilterTokenPredicate
	Tokens() foundation.INSArray
	GlobalOperator() int64
}

// Init initializes the instance.
func (g GanacheBufferViewerFilterTokenPredicate) Init() GanacheBufferViewerFilterTokenPredicate {
	rv := objc.SendIfResponds[GanacheBufferViewerFilterTokenPredicate](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheBufferViewerFilterTokenPredicate) Autorelease() GanacheBufferViewerFilterTokenPredicate {
	rv := objc.SendIfResponds[GanacheBufferViewerFilterTokenPredicate](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheBufferViewerFilterTokenPredicate creates a new GanacheBufferViewerFilterTokenPredicate instance.
func NewGanacheBufferViewerFilterTokenPredicate() GanacheBufferViewerFilterTokenPredicate {
	class := getGanacheBufferViewerFilterTokenPredicateClass()
	rv := objc.SendIfResponds[GanacheBufferViewerFilterTokenPredicate](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGanacheBufferViewerFilterTokenPredicateWithTokensGlobalOperator(tokens objectivec.IObject, _operator int64) GanacheBufferViewerFilterTokenPredicate {
	instance := getGanacheBufferViewerFilterTokenPredicateClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTokens:globalOperator:"), tokens, _operator)
	return GanacheBufferViewerFilterTokenPredicateFromID(rv)
}

func (g GanacheBufferViewerFilterTokenPredicate) IsMatchWithNumber(number objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("isMatchWithNumber:"), number)
	return rv
}
func (g GanacheBufferViewerFilterTokenPredicate) IsMatchWithString(string_ objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("isMatchWithString:"), string_)
	return rv
}
func (g GanacheBufferViewerFilterTokenPredicate) IsMatchWithBoolean(boolean bool) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("isMatchWithBoolean:"), boolean)
	return rv
}
func (g GanacheBufferViewerFilterTokenPredicate) InitWithTokensGlobalOperator(tokens objectivec.IObject, _operator int64) GanacheBufferViewerFilterTokenPredicate {
	rv := objc.SendIfResponds[GanacheBufferViewerFilterTokenPredicate](g.ID, objc.Sel("initWithTokens:globalOperator:"), tokens, _operator)
	return rv
}

func (g GanacheBufferViewerFilterTokenPredicate) Tokens() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tokens"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GanacheBufferViewerFilterTokenPredicate) GlobalOperator() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("globalOperator"))
	return rv
}
