// Code generated from Apple documentation for performancecontrolkit. DO NOT EDIT.

package performancecontrolkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CLPCReportingSchema] class.
var (
	_CLPCReportingSchemaClass     CLPCReportingSchemaClass
	_CLPCReportingSchemaClassOnce sync.Once
)

func getCLPCReportingSchemaClass() CLPCReportingSchemaClass {
	_CLPCReportingSchemaClassOnce.Do(func() {
		_CLPCReportingSchemaClass = CLPCReportingSchemaClass{class: objc.GetClass("CLPCReportingSchema")}
	})
	return _CLPCReportingSchemaClass
}

// GetCLPCReportingSchemaClass returns the class object for CLPCReportingSchema.
func GetCLPCReportingSchemaClass() CLPCReportingSchemaClass {
	return getCLPCReportingSchemaClass()
}

type CLPCReportingSchemaClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CLPCReportingSchemaClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CLPCReportingSchemaClass) Alloc() CLPCReportingSchema {
	rv := objc.SendIfResponds[CLPCReportingSchema](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CLPCReportingSchema.SchemaID]
//   - [CLPCReportingSchema.SetSchemaID]
//   - [CLPCReportingSchema.Columns]
type CLPCReportingSchema struct {
	objectivec.Object
}

// CLPCReportingSchemaFromID constructs a [CLPCReportingSchema] from an objc.ID.
func CLPCReportingSchemaFromID(id objc.ID) CLPCReportingSchema {
	return CLPCReportingSchema{objectivec.Object{ID: id}}
}

// Ensure CLPCReportingSchema implements ICLPCReportingSchema.
var _ ICLPCReportingSchema = CLPCReportingSchema{}

// An interface definition for the [CLPCReportingSchema] class.
//
// # Methods
//
//   - [ICLPCReportingSchema.SchemaID]
//   - [ICLPCReportingSchema.SetSchemaID]
//   - [ICLPCReportingSchema.Columns]
type ICLPCReportingSchema interface {
	objectivec.IObject

	// Topic: Methods

	SchemaID() uint64
	SetSchemaID(value uint64)
	Columns() foundation.INSArray
}

// Init initializes the instance.
func (c CLPCReportingSchema) Init() CLPCReportingSchema {
	rv := objc.SendIfResponds[CLPCReportingSchema](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CLPCReportingSchema) Autorelease() CLPCReportingSchema {
	rv := objc.SendIfResponds[CLPCReportingSchema](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCLPCReportingSchema creates a new CLPCReportingSchema instance.
func NewCLPCReportingSchema() CLPCReportingSchema {
	class := getCLPCReportingSchemaClass()
	rv := objc.SendIfResponds[CLPCReportingSchema](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (c CLPCReportingSchema) SchemaID() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("schemaID"))
	return rv
}
func (c CLPCReportingSchema) SetSchemaID(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setSchemaID:"), value)
}
func (c CLPCReportingSchema) Columns() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("columns"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
