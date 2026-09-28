// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [NSMetadataQueryResultGroup] class.
var (
	_NSMetadataQueryResultGroupClass     NSMetadataQueryResultGroupClass
	_NSMetadataQueryResultGroupClassOnce sync.Once
)

func getNSMetadataQueryResultGroupClass() NSMetadataQueryResultGroupClass {
	_NSMetadataQueryResultGroupClassOnce.Do(func() {
		_NSMetadataQueryResultGroupClass = NSMetadataQueryResultGroupClass{class: objc.GetClass("NSMetadataQueryResultGroup")}
	})
	return _NSMetadataQueryResultGroupClass
}

// GetNSMetadataQueryResultGroupClass returns the class object for NSMetadataQueryResultGroup.
func GetNSMetadataQueryResultGroupClass() NSMetadataQueryResultGroupClass {
	return getNSMetadataQueryResultGroupClass()
}

type NSMetadataQueryResultGroupClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSMetadataQueryResultGroupClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSMetadataQueryResultGroupClass) Alloc() NSMetadataQueryResultGroup {
	rv := objc.Send[NSMetadataQueryResultGroup](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// The [NSMetadataQueryResultGroup] class represents a collection of grouped
// attribute results returned by an [NSMetadataQuery] object.
//
// # Getting Query Results
//
//   - [NSMetadataQueryResultGroup.Attribute]: The result group’s attribute name.
//   - [NSMetadataQueryResultGroup.Value]: The result group’s value.
//   - [NSMetadataQueryResultGroup.Results]: An array containing the result group’s result objects.
//   - [NSMetadataQueryResultGroup.ResultCount]: The number of results returned by the result group.
//   - [NSMetadataQueryResultGroup.ResultAtIndex]: Returns the query result at a specific index.
//   - [NSMetadataQueryResultGroup.Subgroups]: An array containing the result group’s subgroups.
//
// See: https://developer.apple.com/documentation/Foundation/NSMetadataQueryResultGroup
type NSMetadataQueryResultGroup struct {
	objectivec.Object
}

// NSMetadataQueryResultGroupFromID constructs a [NSMetadataQueryResultGroup] from an objc.ID.
//
// The [NSMetadataQueryResultGroup] class represents a collection of grouped
// attribute results returned by an [NSMetadataQuery] object.
func NSMetadataQueryResultGroupFromID(id objc.ID) NSMetadataQueryResultGroup {
	return NSMetadataQueryResultGroup{objectivec.Object{ID: id}}
}

// NOTE: NSMetadataQueryResultGroup adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [NSMetadataQueryResultGroup] class.
//
// # Getting Query Results
//
//   - [INSMetadataQueryResultGroup.Attribute]: The result group’s attribute name.
//   - [INSMetadataQueryResultGroup.Value]: The result group’s value.
//   - [INSMetadataQueryResultGroup.Results]: An array containing the result group’s result objects.
//   - [INSMetadataQueryResultGroup.ResultCount]: The number of results returned by the result group.
//   - [INSMetadataQueryResultGroup.ResultAtIndex]: Returns the query result at a specific index.
//   - [INSMetadataQueryResultGroup.Subgroups]: An array containing the result group’s subgroups.
//
// See: https://developer.apple.com/documentation/Foundation/NSMetadataQueryResultGroup
type INSMetadataQueryResultGroup interface {
	objectivec.IObject

	// Topic: Getting Query Results

	// The result group’s attribute name.
	Attribute() string
	// The result group’s value.
	Value() objectivec.IObject
	// An array containing the result group’s result objects.
	Results() INSArray
	// The number of results returned by the result group.
	ResultCount() uint
	// Returns the query result at a specific index.
	ResultAtIndex(idx uint) objectivec.IObject
	// An array containing the result group’s subgroups.
	Subgroups() []NSMetadataQueryResultGroup
}

// Init initializes the instance.
func (m NSMetadataQueryResultGroup) Init() NSMetadataQueryResultGroup {
	rv := objc.Send[NSMetadataQueryResultGroup](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m NSMetadataQueryResultGroup) Autorelease() NSMetadataQueryResultGroup {
	rv := objc.Send[NSMetadataQueryResultGroup](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSMetadataQueryResultGroup creates a new NSMetadataQueryResultGroup instance.
func NewNSMetadataQueryResultGroup() NSMetadataQueryResultGroup {
	class := getNSMetadataQueryResultGroupClass()
	rv := objc.Send[NSMetadataQueryResultGroup](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSMetadataQueryResultGroup] instead.
//
//go:fix inline
func NewMetadataQueryResultGroup() NSMetadataQueryResultGroup {
	return NewNSMetadataQueryResultGroup()
}

// Returns the query result at a specific index.
//
// idx: The index of the desired result.
//
// # Return Value
//
// The query result at a specific index.
//
// # Discussion
//
// For performance reasons, you should use this method when retrieving a
// specific result, rather than they array contained in
// [NSMetadataQueryResultGroup.Results].
//
// See: https://developer.apple.com/documentation/Foundation/NSMetadataQueryResultGroup/result(at:)
func (m NSMetadataQueryResultGroup) ResultAtIndex(idx uint) objectivec.IObject {
	rv := objc.Send[objc.ID](m.ID, objc.Sel("resultAtIndex:"), idx)
	return objectivec.Object{ID: rv}
}

// The result group’s attribute name.
//
// See: https://developer.apple.com/documentation/Foundation/NSMetadataQueryResultGroup/attribute
func (m NSMetadataQueryResultGroup) Attribute() string {
	rv := objc.Send[objc.ID](m.ID, objc.Sel("attribute"))
	return NSStringFromID(rv).String()
}

// The result group’s value.
//
// See: https://developer.apple.com/documentation/Foundation/NSMetadataQueryResultGroup/value
func (m NSMetadataQueryResultGroup) Value() objectivec.IObject {
	rv := objc.Send[objc.ID](m.ID, objc.Sel("value"))
	return objectivec.Object{ID: rv}
}

// An array containing the result group’s result objects.
//
// # Discussion
//
// The results array is a proxy object that is primarily intended for use with
// Cocoa bindings. While it is possible to copy the proxy array to get a
// “snapshot” of the complete current query results, it is generally not
// recommended due to performance and memory issues. To access individual
// result array elements you should instead use the
// [NSMetadataQueryResultGroup.ResultCount] property and the
// [NSMetadataQueryResultGroup.ResultAtIndex] method.
//
// See: https://developer.apple.com/documentation/Foundation/NSMetadataQueryResultGroup/results
func (m NSMetadataQueryResultGroup) Results() INSArray {
	rv := objc.Send[objc.ID](m.ID, objc.Sel("results"))
	return NSArrayFromID(objc.ID(rv))
}

// The number of results returned by the result group.
//
// # Discussion
//
// For performance reasons, you should use this property rather than checking
// the `count` property on [NSMetadataQueryResultGroup.Results].
//
// See: https://developer.apple.com/documentation/Foundation/NSMetadataQueryResultGroup/resultCount
func (m NSMetadataQueryResultGroup) ResultCount() uint {
	rv := objc.Send[uint](m.ID, objc.Sel("resultCount"))
	return rv
}

// An array containing the result group’s subgroups.
//
// See: https://developer.apple.com/documentation/Foundation/NSMetadataQueryResultGroup/subgroups
func (m NSMetadataQueryResultGroup) Subgroups() []NSMetadataQueryResultGroup {
	rv := objc.Send[[]objc.ID](m.ID, objc.Sel("subgroups"))
	return objc.ConvertSlice(rv, func(id objc.ID) NSMetadataQueryResultGroup {
		return NSMetadataQueryResultGroupFromID(id)
	})
}
