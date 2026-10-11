// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTTapFactory] class.
var (
	_DTTapFactoryClass     DTTapFactoryClass
	_DTTapFactoryClassOnce sync.Once
)

func getDTTapFactoryClass() DTTapFactoryClass {
	_DTTapFactoryClassOnce.Do(func() {
		_DTTapFactoryClass = DTTapFactoryClass{class: objc.GetClass("DTTapFactory")}
	})
	return _DTTapFactoryClass
}

// GetDTTapFactoryClass returns the class object for DTTapFactory.
func GetDTTapFactoryClass() DTTapFactoryClass {
	return getDTTapFactoryClass()
}

type DTTapFactoryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTTapFactoryClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTTapFactoryClass) Alloc() DTTapFactory {
	rv := objc.SendIfResponds[DTTapFactory](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTTapFactory.CreateNewTapWithConfigConnectionOptions]
type DTTapFactory struct {
	objectivec.Object
}

// DTTapFactoryFromID constructs a [DTTapFactory] from an objc.ID.
func DTTapFactoryFromID(id objc.ID) DTTapFactory {
	return DTTapFactory{objectivec.Object{ID: id}}
}

// Ensure DTTapFactory implements IDTTapFactory.
var _ IDTTapFactory = DTTapFactory{}

// An interface definition for the [DTTapFactory] class.
//
// # Methods
//
//   - [IDTTapFactory.CreateNewTapWithConfigConnectionOptions]
type IDTTapFactory interface {
	objectivec.IObject

	// Topic: Methods

	CreateNewTapWithConfigConnectionOptions(config objectivec.IObject, connection objectivec.IObject, options objectivec.IObject) objectivec.IObject
}

// Init initializes the instance.
func (d DTTapFactory) Init() DTTapFactory {
	rv := objc.SendIfResponds[DTTapFactory](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTTapFactory) Autorelease() DTTapFactory {
	rv := objc.SendIfResponds[DTTapFactory](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTTapFactory creates a new DTTapFactory instance.
func NewDTTapFactory() DTTapFactory {
	class := getDTTapFactoryClass()
	rv := objc.SendIfResponds[DTTapFactory](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTTapFactory) CreateNewTapWithConfigConnectionOptions(config objectivec.IObject, connection objectivec.IObject, options objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("createNewTapWithConfig:connection:options:"), config, connection, options)
	return objectivec.Object{ID: rv}
}

func (_DTTapFactoryClass DTTapFactoryClass) DefaultFactory() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTTapFactoryClass.class), objc.Sel("defaultFactory"))
	return objectivec.Object{ID: rv}
}
