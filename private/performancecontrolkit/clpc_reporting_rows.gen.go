// Code generated from Apple documentation for performancecontrolkit. DO NOT EDIT.

package performancecontrolkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CLPCReportingRows] class.
var (
	_CLPCReportingRowsClass     CLPCReportingRowsClass
	_CLPCReportingRowsClassOnce sync.Once
)

func getCLPCReportingRowsClass() CLPCReportingRowsClass {
	_CLPCReportingRowsClassOnce.Do(func() {
		_CLPCReportingRowsClass = CLPCReportingRowsClass{class: objc.GetClass("CLPCReportingRows")}
	})
	return _CLPCReportingRowsClass
}

// GetCLPCReportingRowsClass returns the class object for CLPCReportingRows.
func GetCLPCReportingRowsClass() CLPCReportingRowsClass {
	return getCLPCReportingRowsClass()
}

type CLPCReportingRowsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CLPCReportingRowsClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CLPCReportingRowsClass) Alloc() CLPCReportingRows {
	rv := objc.SendIfResponds[CLPCReportingRows](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CLPCReportingRows.Rows]
//   - [CLPCReportingRows.SetRows]
//   - [CLPCReportingRows.Schema]
//   - [CLPCReportingRows.SetSchema]
type CLPCReportingRows struct {
	objectivec.Object
}

// CLPCReportingRowsFromID constructs a [CLPCReportingRows] from an objc.ID.
func CLPCReportingRowsFromID(id objc.ID) CLPCReportingRows {
	return CLPCReportingRows{objectivec.Object{ID: id}}
}

// Ensure CLPCReportingRows implements ICLPCReportingRows.
var _ ICLPCReportingRows = CLPCReportingRows{}

// An interface definition for the [CLPCReportingRows] class.
//
// # Methods
//
//   - [ICLPCReportingRows.Rows]
//   - [ICLPCReportingRows.SetRows]
//   - [ICLPCReportingRows.Schema]
//   - [ICLPCReportingRows.SetSchema]
type ICLPCReportingRows interface {
	objectivec.IObject

	// Topic: Methods

	Rows() foundation.INSArray
	SetRows(value foundation.INSArray)
	Schema() ICLPCReportingSchema
	SetSchema(value ICLPCReportingSchema)
}

// Init initializes the instance.
func (c CLPCReportingRows) Init() CLPCReportingRows {
	rv := objc.SendIfResponds[CLPCReportingRows](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CLPCReportingRows) Autorelease() CLPCReportingRows {
	rv := objc.SendIfResponds[CLPCReportingRows](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCLPCReportingRows creates a new CLPCReportingRows instance.
func NewCLPCReportingRows() CLPCReportingRows {
	class := getCLPCReportingRowsClass()
	rv := objc.SendIfResponds[CLPCReportingRows](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (c CLPCReportingRows) Rows() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("rows"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (c CLPCReportingRows) SetRows(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setRows:"), value)
}
func (c CLPCReportingRows) Schema() ICLPCReportingSchema {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("schema"))
	return CLPCReportingSchemaFromID(objc.ID(rv))
}
func (c CLPCReportingRows) SetSchema(value ICLPCReportingSchema) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setSchema:"), value)
}
