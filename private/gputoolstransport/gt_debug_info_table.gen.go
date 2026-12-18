// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugInfoTable] class.
var (
	_GTDebugInfoTableClass     GTDebugInfoTableClass
	_GTDebugInfoTableClassOnce sync.Once
)

func getGTDebugInfoTableClass() GTDebugInfoTableClass {
	_GTDebugInfoTableClassOnce.Do(func() {
		_GTDebugInfoTableClass = GTDebugInfoTableClass{class: objc.GetClass("GTDebugInfoTable")}
	})
	return _GTDebugInfoTableClass
}

// GetGTDebugInfoTableClass returns the class object for GTDebugInfoTable.
func GetGTDebugInfoTableClass() GTDebugInfoTableClass {
	return getGTDebugInfoTableClass()
}

type GTDebugInfoTableClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugInfoTableClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugInfoTableClass) Alloc() GTDebugInfoTable {
	rv := objc.SendIfResponds[GTDebugInfoTable](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugInfoTable.Headers]
//   - [GTDebugInfoTable.SetHeaders]
//   - [GTDebugInfoTable.Rows]
//   - [GTDebugInfoTable.SetRows]
type GTDebugInfoTable struct {
	GTDebugInfoEntry
}

// GTDebugInfoTableFromID constructs a [GTDebugInfoTable] from an objc.ID.
func GTDebugInfoTableFromID(id objc.ID) GTDebugInfoTable {
	return GTDebugInfoTable{GTDebugInfoEntry: GTDebugInfoEntryFromID(id)}
}

// Ensure GTDebugInfoTable implements IGTDebugInfoTable.
var _ IGTDebugInfoTable = GTDebugInfoTable{}

// An interface definition for the [GTDebugInfoTable] class.
//
// # Methods
//
//   - [IGTDebugInfoTable.Headers]
//   - [IGTDebugInfoTable.SetHeaders]
//   - [IGTDebugInfoTable.Rows]
//   - [IGTDebugInfoTable.SetRows]
type IGTDebugInfoTable interface {
	IGTDebugInfoEntry

	// Topic: Methods

	Headers() foundation.INSArray
	SetHeaders(value foundation.INSArray)
	Rows() foundation.INSArray
	SetRows(value foundation.INSArray)
}

// Init initializes the instance.
func (g GTDebugInfoTable) Init() GTDebugInfoTable {
	rv := objc.SendIfResponds[GTDebugInfoTable](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugInfoTable) Autorelease() GTDebugInfoTable {
	rv := objc.SendIfResponds[GTDebugInfoTable](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugInfoTable creates a new GTDebugInfoTable instance.
func NewGTDebugInfoTable() GTDebugInfoTable {
	class := getGTDebugInfoTableClass()
	rv := objc.SendIfResponds[GTDebugInfoTable](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugInfoTableWithCoder(coder objectivec.IObject) GTDebugInfoTable {
	instance := getGTDebugInfoTableClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugInfoTable{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDebugInfoTableFromID(rv)
}

func (g GTDebugInfoTable) Headers() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("headers"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTDebugInfoTable) SetHeaders(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setHeaders:"), value)
}
func (g GTDebugInfoTable) Rows() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("rows"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTDebugInfoTable) SetRows(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRows:"), value)
}
