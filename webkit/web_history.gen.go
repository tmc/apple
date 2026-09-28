// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [WebHistory] class.
var (
	_WebHistoryClass     WebHistoryClass
	_WebHistoryClassOnce sync.Once
)

func getWebHistoryClass() WebHistoryClass {
	_WebHistoryClassOnce.Do(func() {
		_WebHistoryClass = WebHistoryClass{class: objc.GetClass("WebHistory")}
	})
	return _WebHistoryClass
}

// GetWebHistoryClass returns the class object for WebHistory.
func GetWebHistoryClass() WebHistoryClass {
	return getWebHistoryClass()
}

type WebHistoryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (wc WebHistoryClass) Class() objc.Class {
	return wc.class
}

// Alloc allocates memory for a new instance of the class.
func (wc WebHistoryClass) Alloc() WebHistory {
	rv := objc.Send[WebHistory](objc.ID(wc.class), objc.Sel("alloc"))
	return rv
}

// [WebHistory] objects are used to maintain the pages visited by users.
// Visited pages are represented by [WebHistoryItem] objects. You add and
// remove history items using the [addItems(_:)] and [removeItems(_:)]
// methods. These methods post appropriate notifications when items are added
// or removed so you can update the display. [WebHistory] organizes the
// [WebHistoryItem] objects by the day they were visited, ordered from most
// recent to oldest. You can request all the days that contain history items
// using the [WebHistory.OrderedLastVisitedDays] method or request the items
// visited on a particular day using the [orderedItemsLastVisited(onDay:)]
// method. [WebHistory] objects can be loaded and saved by specifying a file
// URL (see [load(from:)]).
//
// # Getting Web History Items
//
//   - [WebHistory.OrderedLastVisitedDays]: An array of all calendar days represented in the web history.
//
// # Getting and Setting Attributes
//
//   - [WebHistory.HistoryAgeInDaysLimit]: The maximum age of web history items that can be retrieved.
//   - [WebHistory.SetHistoryAgeInDaysLimit]
//   - [WebHistory.HistoryItemLimit]: The maximum number of web history items that can be stored.
//   - [WebHistory.SetHistoryItemLimit]
//
// See: https://developer.apple.com/documentation/WebKit/WebHistory
//
// [addItems(_:)]: https://developer.apple.com/documentation/WebKit/WebHistory/addItems(_:)
// [load(from:)]: https://developer.apple.com/documentation/WebKit/WebHistory/load(from:)
// [orderedItemsLastVisited(onDay:)]: https://developer.apple.com/documentation/WebKit/WebHistory/orderedItemsLastVisited(onDay:)
// [removeItems(_:)]: https://developer.apple.com/documentation/WebKit/WebHistory/removeItems(_:)
type WebHistory struct {
	objectivec.Object
}

// WebHistoryFromID constructs a [WebHistory] from an objc.ID.
//
// [WebHistory] objects are used to maintain the pages visited by users.
// Visited pages are represented by [WebHistoryItem] objects. You add and
// remove history items using the [addItems(_:)] and [removeItems(_:)]
// methods. These methods post appropriate notifications when items are added
// or removed so you can update the display. [WebHistory] organizes the
// [WebHistoryItem] objects by the day they were visited, ordered from most
// recent to oldest. You can request all the days that contain history items
// using the [WebHistory.OrderedLastVisitedDays] method or request the items
// visited on a particular day using the [orderedItemsLastVisited(onDay:)]
// method. [WebHistory] objects can be loaded and saved by specifying a file
// URL (see [load(from:)]).
//
// [addItems(_:)]: https://developer.apple.com/documentation/WebKit/WebHistory/addItems(_:)
// [load(from:)]: https://developer.apple.com/documentation/WebKit/WebHistory/load(from:)
// [orderedItemsLastVisited(onDay:)]: https://developer.apple.com/documentation/WebKit/WebHistory/orderedItemsLastVisited(onDay:)
// [removeItems(_:)]: https://developer.apple.com/documentation/WebKit/WebHistory/removeItems(_:)
func WebHistoryFromID(id objc.ID) WebHistory {
	return WebHistory{objectivec.Object{ID: id}}
}

// NOTE: WebHistory adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [WebHistory] class.
//
// # Getting Web History Items
//
//   - [IWebHistory.OrderedLastVisitedDays]: An array of all calendar days represented in the web history.
//
// # Getting and Setting Attributes
//
//   - [IWebHistory.HistoryAgeInDaysLimit]: The maximum age of web history items that can be retrieved.
//   - [IWebHistory.SetHistoryAgeInDaysLimit]
//   - [IWebHistory.HistoryItemLimit]: The maximum number of web history items that can be stored.
//   - [IWebHistory.SetHistoryItemLimit]
//
// See: https://developer.apple.com/documentation/WebKit/WebHistory
type IWebHistory interface {
	objectivec.IObject

	// Topic: Getting Web History Items

	// An array of all calendar days represented in the web history.
	OrderedLastVisitedDays() foundation.INSArray

	// Topic: Getting and Setting Attributes

	// The maximum age of web history items that can be retrieved.
	HistoryAgeInDaysLimit() int32
	SetHistoryAgeInDaysLimit(value int32)
	// The maximum number of web history items that can be stored.
	HistoryItemLimit() int32
	SetHistoryItemLimit(value int32)
}

// Init initializes the instance.
func (w WebHistory) Init() WebHistory {
	rv := objc.Send[WebHistory](w.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (w WebHistory) Autorelease() WebHistory {
	rv := objc.Send[WebHistory](w.ID, objc.Sel("autorelease"))
	return rv
}

// NewWebHistory creates a new WebHistory instance.
func NewWebHistory() WebHistory {
	class := getWebHistoryClass()
	rv := objc.Send[WebHistory](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// An array of all calendar days represented in the web history.
//
// See: https://developer.apple.com/documentation/WebKit/WebHistory/orderedLastVisitedDays
func (w WebHistory) OrderedLastVisitedDays() foundation.INSArray {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("orderedLastVisitedDays"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// The maximum age of web history items that can be retrieved.
//
// See: https://developer.apple.com/documentation/WebKit/WebHistory/historyAgeInDaysLimit
func (w WebHistory) HistoryAgeInDaysLimit() int32 {
	rv := objc.Send[int32](w.ID, objc.Sel("historyAgeInDaysLimit"))
	return rv
}
func (w WebHistory) SetHistoryAgeInDaysLimit(value int32) {
	objc.Send[struct{}](w.ID, objc.Sel("setHistoryAgeInDaysLimit:"), value)
}

// The maximum number of web history items that can be stored.
//
// See: https://developer.apple.com/documentation/WebKit/WebHistory/historyItemLimit
func (w WebHistory) HistoryItemLimit() int32 {
	rv := objc.Send[int32](w.ID, objc.Sel("historyItemLimit"))
	return rv
}
func (w WebHistory) SetHistoryItemLimit(value int32) {
	objc.Send[struct{}](w.ID, objc.Sel("setHistoryItemLimit:"), value)
}
