// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugColumn] class.
var (
	_GTDebugColumnClass     GTDebugColumnClass
	_GTDebugColumnClassOnce sync.Once
)

func getGTDebugColumnClass() GTDebugColumnClass {
	_GTDebugColumnClassOnce.Do(func() {
		_GTDebugColumnClass = GTDebugColumnClass{class: objc.GetClass("GTDebugColumn")}
	})
	return _GTDebugColumnClass
}

// GetGTDebugColumnClass returns the class object for GTDebugColumn.
func GetGTDebugColumnClass() GTDebugColumnClass {
	return getGTDebugColumnClass()
}

type GTDebugColumnClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugColumnClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugColumnClass) Alloc() GTDebugColumn {
	rv := objc.SendIfResponds[GTDebugColumn](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugColumn.EncodeWithCoder]
//   - [GTDebugColumn.MaxWidth]
//   - [GTDebugColumn.SetMaxWidth]
//   - [GTDebugColumn.Name]
//   - [GTDebugColumn.SetName]
//   - [GTDebugColumn.Searchable]
//   - [GTDebugColumn.SetSearchable]
//   - [GTDebugColumn.InitWithCoder]
type GTDebugColumn struct {
	objectivec.Object
}

// GTDebugColumnFromID constructs a [GTDebugColumn] from an objc.ID.
func GTDebugColumnFromID(id objc.ID) GTDebugColumn {
	return GTDebugColumn{objectivec.Object{ID: id}}
}

// Ensure GTDebugColumn implements IGTDebugColumn.
var _ IGTDebugColumn = GTDebugColumn{}

// An interface definition for the [GTDebugColumn] class.
//
// # Methods
//
//   - [IGTDebugColumn.EncodeWithCoder]
//   - [IGTDebugColumn.MaxWidth]
//   - [IGTDebugColumn.SetMaxWidth]
//   - [IGTDebugColumn.Name]
//   - [IGTDebugColumn.SetName]
//   - [IGTDebugColumn.Searchable]
//   - [IGTDebugColumn.SetSearchable]
//   - [IGTDebugColumn.InitWithCoder]
type IGTDebugColumn interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	MaxWidth() uint32
	SetMaxWidth(value uint32)
	Name() string
	SetName(value string)
	Searchable() bool
	SetSearchable(value bool)
	InitWithCoder(coder foundation.INSCoder) GTDebugColumn
}

// Init initializes the instance.
func (g GTDebugColumn) Init() GTDebugColumn {
	rv := objc.SendIfResponds[GTDebugColumn](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugColumn) Autorelease() GTDebugColumn {
	rv := objc.SendIfResponds[GTDebugColumn](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugColumn creates a new GTDebugColumn instance.
func NewGTDebugColumn() GTDebugColumn {
	class := getGTDebugColumnClass()
	rv := objc.SendIfResponds[GTDebugColumn](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugColumnWithCoder(coder objectivec.IObject) GTDebugColumn {
	instance := getGTDebugColumnClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugColumn{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDebugColumnFromID(rv)
}

func (g GTDebugColumn) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTDebugColumn) InitWithCoder(coder foundation.INSCoder) GTDebugColumn {
	rv := objc.SendIfResponds[GTDebugColumn](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTDebugColumnClass GTDebugColumnClass) NameMaxWidthSearchable(name objectivec.IObject, width uint32, searchable bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTDebugColumnClass.class), objc.Sel("name:maxWidth:searchable:"), name, width, searchable)
	return objectivec.Object{ID: rv}
}
func (_GTDebugColumnClass GTDebugColumnClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTDebugColumnClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTDebugColumn) MaxWidth() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("maxWidth"))
	return rv
}
func (g GTDebugColumn) SetMaxWidth(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMaxWidth:"), value)
}
func (g GTDebugColumn) Name() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDebugColumn) SetName(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setName:"), objc.String(value))
}
func (g GTDebugColumn) Searchable() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("searchable"))
	return rv
}
func (g GTDebugColumn) SetSearchable(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSearchable:"), value)
}
