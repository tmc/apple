// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLSQLStatement] class.
var (
	_PLSQLStatementClass     PLSQLStatementClass
	_PLSQLStatementClassOnce sync.Once
)

func getPLSQLStatementClass() PLSQLStatementClass {
	_PLSQLStatementClassOnce.Do(func() {
		_PLSQLStatementClass = PLSQLStatementClass{class: objc.GetClass("PLSQLStatement")}
	})
	return _PLSQLStatementClass
}

// GetPLSQLStatementClass returns the class object for PLSQLStatement.
func GetPLSQLStatementClass() PLSQLStatementClass {
	return getPLSQLStatementClass()
}

type PLSQLStatementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLSQLStatementClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLSQLStatementClass) Alloc() PLSQLStatement {
	rv := objc.SendIfResponds[PLSQLStatement](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLSQLStatement.Finalize]
//   - [PLSQLStatement.BindValueWithFormaterAtPosition]
//   - [PLSQLStatement.Perform]
//   - [PLSQLStatement.Dealloc]
//   - [PLSQLStatement.Reset]
//   - [PLSQLStatement.InitWithSQLQueryForDatabaseWithDBSemResult]
//   - [PLSQLStatement.Statement]
//   - [PLSQLStatement.SetStatement]
//   - [PLSQLStatement.IsInsert]
//   - [PLSQLStatement.IsDelete]
//   - [PLSQLStatement.DbSem]
//   - [PLSQLStatement.SetDbSem]
type PLSQLStatement struct {
	objectivec.Object
}

// PLSQLStatementFromID constructs a [PLSQLStatement] from an objc.ID.
func PLSQLStatementFromID(id objc.ID) PLSQLStatement {
	return PLSQLStatement{objectivec.Object{ID: id}}
}

// Ensure PLSQLStatement implements IPLSQLStatement.
var _ IPLSQLStatement = PLSQLStatement{}

// An interface definition for the [PLSQLStatement] class.
//
// # Methods
//
//   - [IPLSQLStatement.Finalize]
//   - [IPLSQLStatement.BindValueWithFormaterAtPosition]
//   - [IPLSQLStatement.Perform]
//   - [IPLSQLStatement.Dealloc]
//   - [IPLSQLStatement.Reset]
//   - [IPLSQLStatement.InitWithSQLQueryForDatabaseWithDBSemResult]
//   - [IPLSQLStatement.Statement]
//   - [IPLSQLStatement.SetStatement]
//   - [IPLSQLStatement.IsInsert]
//   - [IPLSQLStatement.IsDelete]
//   - [IPLSQLStatement.DbSem]
//   - [IPLSQLStatement.SetDbSem]
type IPLSQLStatement interface {
	objectivec.IObject

	// Topic: Methods

	Finalize()
	BindValueWithFormaterAtPosition(value objectivec.IObject, formater int16, position int) int
	Perform() objectivec.IObject
	Dealloc()
	Reset()
	InitWithSQLQueryForDatabaseWithDBSemResult(sqlquery objectivec.IObject, database unsafe.Pointer, dbsem objectivec.IObject, result *int32) PLSQLStatement
	Statement() unsafe.Pointer
	SetStatement(value unsafe.Pointer)
	IsInsert() bool
	IsDelete() bool
	DbSem() objectivec.Object
	SetDbSem(value objectivec.Object)
}

// Init initializes the instance.
func (p PLSQLStatement) Init() PLSQLStatement {
	rv := objc.SendIfResponds[PLSQLStatement](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLSQLStatement) Autorelease() PLSQLStatement {
	rv := objc.SendIfResponds[PLSQLStatement](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLSQLStatement creates a new PLSQLStatement instance.
func NewPLSQLStatement() PLSQLStatement {
	class := getPLSQLStatementClass()
	rv := objc.SendIfResponds[PLSQLStatement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLSQLStatementWithSQLQueryForDatabaseWithDBSemResult(sqlquery objectivec.IObject, database unsafe.Pointer, dbsem objectivec.IObject, result *int32) PLSQLStatement {
	instance := getPLSQLStatementClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSQLQuery:forDatabase:withDBSem:result:"), sqlquery, database, dbsem, result)
	return PLSQLStatementFromID(rv)
}

func (p PLSQLStatement) Finalize() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("finalize"))
}
func (p PLSQLStatement) BindValueWithFormaterAtPosition(value objectivec.IObject, formater int16, position int) int {
	rv := objc.SendIfResponds[int](p.ID, objc.Sel("bindValue:withFormater:atPosition:"), value, formater, position)
	return rv
}
func (p PLSQLStatement) Perform() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("perform"))
	return objectivec.Object{ID: rv}
}
func (p PLSQLStatement) Dealloc() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dealloc"))
}
func (p PLSQLStatement) Reset() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("reset"))
}
func (p PLSQLStatement) InitWithSQLQueryForDatabaseWithDBSemResult(sqlquery objectivec.IObject, database unsafe.Pointer, dbsem objectivec.IObject, result *int32) PLSQLStatement {
	rv := objc.SendIfResponds[PLSQLStatement](p.ID, objc.Sel("initWithSQLQuery:forDatabase:withDBSem:result:"), sqlquery, database, dbsem, result)
	return rv
}

func (p PLSQLStatement) Statement() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](p.ID, objc.Sel("statement"))
	return rv
}
func (p PLSQLStatement) SetStatement(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStatement:"), value)
}
func (p PLSQLStatement) IsInsert() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isInsert"))
	return rv
}
func (p PLSQLStatement) IsDelete() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isDelete"))
	return rv
}
func (p PLSQLStatement) DbSem() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dbSem"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PLSQLStatement) SetDbSem(value objectivec.Object) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setDbSem:"), value)
}
