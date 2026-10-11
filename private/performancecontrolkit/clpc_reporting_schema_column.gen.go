// Code generated from Apple documentation for performancecontrolkit. DO NOT EDIT.

package performancecontrolkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CLPCReportingSchemaColumn] class.
var (
	_CLPCReportingSchemaColumnClass     CLPCReportingSchemaColumnClass
	_CLPCReportingSchemaColumnClassOnce sync.Once
)

func getCLPCReportingSchemaColumnClass() CLPCReportingSchemaColumnClass {
	_CLPCReportingSchemaColumnClassOnce.Do(func() {
		_CLPCReportingSchemaColumnClass = CLPCReportingSchemaColumnClass{class: objc.GetClass("CLPCReportingSchemaColumn")}
	})
	return _CLPCReportingSchemaColumnClass
}

// GetCLPCReportingSchemaColumnClass returns the class object for CLPCReportingSchemaColumn.
func GetCLPCReportingSchemaColumnClass() CLPCReportingSchemaColumnClass {
	return getCLPCReportingSchemaColumnClass()
}

type CLPCReportingSchemaColumnClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CLPCReportingSchemaColumnClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CLPCReportingSchemaColumnClass) Alloc() CLPCReportingSchemaColumn {
	rv := objc.SendIfResponds[CLPCReportingSchemaColumn](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CLPCReportingSchemaColumn.Format]
//   - [CLPCReportingSchemaColumn.SetFormat]
//   - [CLPCReportingSchemaColumn.Type]
//   - [CLPCReportingSchemaColumn.SetType]
//   - [CLPCReportingSchemaColumn.StatID]
//   - [CLPCReportingSchemaColumn.SetStatID]
//   - [CLPCReportingSchemaColumn.MetadataType]
//   - [CLPCReportingSchemaColumn.SetMetadataType]
//   - [CLPCReportingSchemaColumn.ValueID]
//   - [CLPCReportingSchemaColumn.SetValueID]
//   - [CLPCReportingSchemaColumn.Name]
//   - [CLPCReportingSchemaColumn.SetName]
type CLPCReportingSchemaColumn struct {
	objectivec.Object
}

// CLPCReportingSchemaColumnFromID constructs a [CLPCReportingSchemaColumn] from an objc.ID.
func CLPCReportingSchemaColumnFromID(id objc.ID) CLPCReportingSchemaColumn {
	return CLPCReportingSchemaColumn{objectivec.Object{ID: id}}
}

// Ensure CLPCReportingSchemaColumn implements ICLPCReportingSchemaColumn.
var _ ICLPCReportingSchemaColumn = CLPCReportingSchemaColumn{}

// An interface definition for the [CLPCReportingSchemaColumn] class.
//
// # Methods
//
//   - [ICLPCReportingSchemaColumn.Format]
//   - [ICLPCReportingSchemaColumn.SetFormat]
//   - [ICLPCReportingSchemaColumn.Type]
//   - [ICLPCReportingSchemaColumn.SetType]
//   - [ICLPCReportingSchemaColumn.StatID]
//   - [ICLPCReportingSchemaColumn.SetStatID]
//   - [ICLPCReportingSchemaColumn.MetadataType]
//   - [ICLPCReportingSchemaColumn.SetMetadataType]
//   - [ICLPCReportingSchemaColumn.ValueID]
//   - [ICLPCReportingSchemaColumn.SetValueID]
//   - [ICLPCReportingSchemaColumn.Name]
//   - [ICLPCReportingSchemaColumn.SetName]
type ICLPCReportingSchemaColumn interface {
	objectivec.IObject

	// Topic: Methods

	Format() uint64
	SetFormat(value uint64)
	Type() uint64
	SetType(value uint64)
	StatID() uint64
	SetStatID(value uint64)
	MetadataType() uint64
	SetMetadataType(value uint64)
	ValueID() foundation.NSNumber
	SetValueID(value foundation.NSNumber)
	Name() string
	SetName(value string)
}

// Init initializes the instance.
func (c CLPCReportingSchemaColumn) Init() CLPCReportingSchemaColumn {
	rv := objc.SendIfResponds[CLPCReportingSchemaColumn](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CLPCReportingSchemaColumn) Autorelease() CLPCReportingSchemaColumn {
	rv := objc.SendIfResponds[CLPCReportingSchemaColumn](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCLPCReportingSchemaColumn creates a new CLPCReportingSchemaColumn instance.
func NewCLPCReportingSchemaColumn() CLPCReportingSchemaColumn {
	class := getCLPCReportingSchemaColumnClass()
	rv := objc.SendIfResponds[CLPCReportingSchemaColumn](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (c CLPCReportingSchemaColumn) Format() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("format"))
	return rv
}
func (c CLPCReportingSchemaColumn) SetFormat(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setFormat:"), value)
}
func (c CLPCReportingSchemaColumn) Type() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("type"))
	return rv
}
func (c CLPCReportingSchemaColumn) SetType(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setType:"), value)
}
func (c CLPCReportingSchemaColumn) StatID() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("statID"))
	return rv
}
func (c CLPCReportingSchemaColumn) SetStatID(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setStatID:"), value)
}
func (c CLPCReportingSchemaColumn) MetadataType() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("metadataType"))
	return rv
}
func (c CLPCReportingSchemaColumn) SetMetadataType(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setMetadataType:"), value)
}
func (c CLPCReportingSchemaColumn) ValueID() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("valueID"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (c CLPCReportingSchemaColumn) SetValueID(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setValueID:"), value)
}
func (c CLPCReportingSchemaColumn) Name() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (c CLPCReportingSchemaColumn) SetName(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setName:"), objc.String(value))
}
