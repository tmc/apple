// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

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
//   - [PLSQLStatement.BindValueWithFormaterAtPosition]
//   - [PLSQLStatement.DbSem]
//   - [PLSQLStatement.SetDbSem]
//   - [PLSQLStatement.IsDelete]
//   - [PLSQLStatement.IsInsert]
//   - [PLSQLStatement.Perform]
//   - [PLSQLStatement.Reset]
//   - [PLSQLStatement.Statement]
//   - [PLSQLStatement.SetStatement]
//   - [PLSQLStatement.InitWithSQLQueryForDatabaseWithDBSemResult]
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
//   - [IPLSQLStatement.BindValueWithFormaterAtPosition]
//   - [IPLSQLStatement.DbSem]
//   - [IPLSQLStatement.SetDbSem]
//   - [IPLSQLStatement.IsDelete]
//   - [IPLSQLStatement.IsInsert]
//   - [IPLSQLStatement.Perform]
//   - [IPLSQLStatement.Reset]
//   - [IPLSQLStatement.Statement]
//   - [IPLSQLStatement.SetStatement]
//   - [IPLSQLStatement.InitWithSQLQueryForDatabaseWithDBSemResult]
type IPLSQLStatement interface {
	objectivec.IObject

	// Topic: Methods

	BindValueWithFormaterAtPosition(value objectivec.IObject, formater int16, position int32) int32
	DbSem() objectivec.Object
	SetDbSem(value objectivec.Object)
	IsDelete() bool
	IsInsert() bool
	Perform() objectivec.IObject
	Reset()
	Statement() Sqlite3StmtRef
	SetStatement(value Sqlite3StmtRef)
	InitWithSQLQueryForDatabaseWithDBSemResult(sQLQuery objectivec.IObject, database Sqlite3Ref, dBSem objectivec.IObject, result *int32) PLSQLStatement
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

func NewPLSQLStatementWithSQLQueryForDatabaseWithDBSemResult(sQLQuery objectivec.IObject, database Sqlite3Ref, dBSem objectivec.IObject, result *int32) PLSQLStatement {
	instance := getPLSQLStatementClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSQLQuery:forDatabase:withDBSem:result:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLSQLStatement{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSQLQuery:forDatabase:withDBSem:result:"), sQLQuery, database, dBSem, result)
	return PLSQLStatementFromID(rv)
}

func (p PLSQLStatement) BindValueWithFormaterAtPosition(value objectivec.IObject, formater int16, position int32) int32 {
	rv := objc.SendIfResponds[int32](p.ID, objc.Sel("bindValue:withFormater:atPosition:"), value, formater, position)
	return rv
}
func (p PLSQLStatement) Perform() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("perform"))
	return objectivec.Object{ID: rv}
}
func (p PLSQLStatement) Reset() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("reset"))
}
func (p PLSQLStatement) InitWithSQLQueryForDatabaseWithDBSemResult(sQLQuery objectivec.IObject, database Sqlite3Ref, dBSem objectivec.IObject, result *int32) PLSQLStatement {
	rv := objc.SendIfResponds[PLSQLStatement](p.ID, objc.Sel("initWithSQLQuery:forDatabase:withDBSem:result:"), sQLQuery, database, dBSem, result)
	return rv
}

func (p PLSQLStatement) DbSem() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dbSem"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PLSQLStatement) SetDbSem(value objectivec.Object) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setDbSem:"), value)
}
func (p PLSQLStatement) IsDelete() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isDelete"))
	return rv
}
func (p PLSQLStatement) IsInsert() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isInsert"))
	return rv
}
func (p PLSQLStatement) Statement() Sqlite3StmtRef {
	rv := objc.SendIfResponds[Sqlite3StmtRef](p.ID, objc.Sel("statement"))
	return Sqlite3StmtRef(rv)
}
func (p PLSQLStatement) SetStatement(value Sqlite3StmtRef) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStatement:"), value)
}
