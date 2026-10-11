// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTDeviceKTraceSupport] class.
var (
	_DTDeviceKTraceSupportClass     DTDeviceKTraceSupportClass
	_DTDeviceKTraceSupportClassOnce sync.Once
)

func getDTDeviceKTraceSupportClass() DTDeviceKTraceSupportClass {
	_DTDeviceKTraceSupportClassOnce.Do(func() {
		_DTDeviceKTraceSupportClass = DTDeviceKTraceSupportClass{class: objc.GetClass("DTDeviceKTraceSupport")}
	})
	return _DTDeviceKTraceSupportClass
}

// GetDTDeviceKTraceSupportClass returns the class object for DTDeviceKTraceSupport.
func GetDTDeviceKTraceSupportClass() DTDeviceKTraceSupportClass {
	return getDTDeviceKTraceSupportClass()
}

type DTDeviceKTraceSupportClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTDeviceKTraceSupportClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTDeviceKTraceSupportClass) Alloc() DTDeviceKTraceSupport {
	rv := objc.SendIfResponds[DTDeviceKTraceSupport](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DTDeviceKTraceSupport struct {
	objectivec.Object
}

// DTDeviceKTraceSupportFromID constructs a [DTDeviceKTraceSupport] from an objc.ID.
func DTDeviceKTraceSupportFromID(id objc.ID) DTDeviceKTraceSupport {
	return DTDeviceKTraceSupport{objectivec.Object{ID: id}}
}

// Ensure DTDeviceKTraceSupport implements IDTDeviceKTraceSupport.
var _ IDTDeviceKTraceSupport = DTDeviceKTraceSupport{}

// An interface definition for the [DTDeviceKTraceSupport] class.
type IDTDeviceKTraceSupport interface {
	objectivec.IObject
}

// Init initializes the instance.
func (d DTDeviceKTraceSupport) Init() DTDeviceKTraceSupport {
	rv := objc.SendIfResponds[DTDeviceKTraceSupport](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTDeviceKTraceSupport) Autorelease() DTDeviceKTraceSupport {
	rv := objc.SendIfResponds[DTDeviceKTraceSupport](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTDeviceKTraceSupport creates a new DTDeviceKTraceSupport instance.
func NewDTDeviceKTraceSupport() DTDeviceKTraceSupport {
	class := getDTDeviceKTraceSupportClass()
	rv := objc.SendIfResponds[DTDeviceKTraceSupport](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_DTDeviceKTraceSupportClass DTDeviceKTraceSupportClass) Capabilities() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTDeviceKTraceSupportClass.class), objc.Sel("capabilities"))
	return objectivec.Object{ID: rv}
}
