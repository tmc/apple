// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [WebHistoryItem] class.
var (
	_WebHistoryItemClass     WebHistoryItemClass
	_WebHistoryItemClassOnce sync.Once
)

func getWebHistoryItemClass() WebHistoryItemClass {
	_WebHistoryItemClassOnce.Do(func() {
		_WebHistoryItemClass = WebHistoryItemClass{class: objc.GetClass("WebHistoryItem")}
	})
	return _WebHistoryItemClass
}

// GetWebHistoryItemClass returns the class object for WebHistoryItem.
func GetWebHistoryItemClass() WebHistoryItemClass {
	return getWebHistoryItemClass()
}

type WebHistoryItemClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (wc WebHistoryItemClass) Class() objc.Class {
	return wc.class
}

// Alloc allocates memory for a new instance of the class.
func (wc WebHistoryItemClass) Alloc() WebHistoryItem {
	rv := objc.Send[WebHistoryItem](objc.ID(wc.class), objc.Sel("alloc"))
	return rv
}

// WebHistoryItem objects encapsulate information about visiting a page so
// that users can return to that page. WebHistory and WebBackForwardList
// objects manage lists of WebHistoryItem objects. WebHistoryItem objects are
// created and added to these lists automatically when loading pages, so you
// do not need to create WebHistoryItem objects directly.
//
// # Getting URL information
//
//   - [WebHistoryItem.URLString]: The string representation of the URL for the receiver’s page.
//   - [WebHistoryItem.OriginalURLString]: The string representation of the original URL for the receiver’s page.
//
// # Getting and setting page titles
//
//   - [WebHistoryItem.Title]: The receiver’s original page title.
//   - [WebHistoryItem.AlternateTitle]: An alternate title that may be used in place of the receiver’s page title.
//   - [WebHistoryItem.SetAlternateTitle]
//
// # Getting other attributes
//
//   - [WebHistoryItem.Icon]: The icon for the receiver’s page, or `nil` if none exists.
//   - [WebHistoryItem.LastVisitedTimeInterval]: The last time and date the receiver’s page was visited.
//
// See: https://developer.apple.com/documentation/WebKit/WebHistoryItem
type WebHistoryItem struct {
	objectivec.Object
}

// WebHistoryItemFromID constructs a [WebHistoryItem] from an objc.ID.
//
// WebHistoryItem objects encapsulate information about visiting a page so
// that users can return to that page. WebHistory and WebBackForwardList
// objects manage lists of WebHistoryItem objects. WebHistoryItem objects are
// created and added to these lists automatically when loading pages, so you
// do not need to create WebHistoryItem objects directly.
func WebHistoryItemFromID(id objc.ID) WebHistoryItem {
	return WebHistoryItem{objectivec.Object{ID: id}}
}

// NOTE: WebHistoryItem adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [WebHistoryItem] class.
//
// # Getting URL information
//
//   - [IWebHistoryItem.URLString]: The string representation of the URL for the receiver’s page.
//   - [IWebHistoryItem.OriginalURLString]: The string representation of the original URL for the receiver’s page.
//
// # Getting and setting page titles
//
//   - [IWebHistoryItem.Title]: The receiver’s original page title.
//   - [IWebHistoryItem.AlternateTitle]: An alternate title that may be used in place of the receiver’s page title.
//   - [IWebHistoryItem.SetAlternateTitle]
//
// # Getting other attributes
//
//   - [IWebHistoryItem.Icon]: The icon for the receiver’s page, or `nil` if none exists.
//   - [IWebHistoryItem.LastVisitedTimeInterval]: The last time and date the receiver’s page was visited.
//
// See: https://developer.apple.com/documentation/WebKit/WebHistoryItem
type IWebHistoryItem interface {
	objectivec.IObject

	// Topic: Getting URL information

	// The string representation of the URL for the receiver’s page.
	URLString() string
	// The string representation of the original URL for the receiver’s page.
	OriginalURLString() string

	// Topic: Getting and setting page titles

	// The receiver’s original page title.
	Title() string
	// An alternate title that may be used in place of the receiver’s page title.
	AlternateTitle() string
	SetAlternateTitle(value string)

	// Topic: Getting other attributes

	// The icon for the receiver’s page, or `nil` if none exists.
	Icon() appkit.NSImage
	// The last time and date the receiver’s page was visited.
	LastVisitedTimeInterval() foundation.NSTimeInterval
}

// Init initializes the instance.
func (w WebHistoryItem) Init() WebHistoryItem {
	rv := objc.Send[WebHistoryItem](w.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (w WebHistoryItem) Autorelease() WebHistoryItem {
	rv := objc.Send[WebHistoryItem](w.ID, objc.Sel("autorelease"))
	return rv
}

// NewWebHistoryItem creates a new WebHistoryItem instance.
func NewWebHistoryItem() WebHistoryItem {
	class := getWebHistoryItemClass()
	rv := objc.Send[WebHistoryItem](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Initializes the receiver with a URL,[URLString], a title specified by
// `title` and the last time this item was visited specified by `time` title,
// and time last visited.
//
// # Discussion
//
// WebKit normally creates WebHistoryItem objects for you but on occasion you
// might want to create an item and add it to the WebBackForwardList yourself.
// Note that when an instance is first initialized the strings returned by
// [WebHistoryItem.URLString] and [WebHistoryItem.OriginalURLString] are the
// same.
//
// See: https://developer.apple.com/documentation/WebKit/WebHistoryItem/init(urlString:title:lastVisitedTimeInterval:)
func NewWebHistoryItemWithURLStringTitleLastVisitedTimeInterval(URLString string, title string, time foundation.NSTimeInterval) WebHistoryItem {
	instance := getWebHistoryItemClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithURLString:title:lastVisitedTimeInterval:"), objc.String(URLString), objc.String(title), time)
	return WebHistoryItemFromID(rv)
}

// The string representation of the URL for the receiver’s page.
//
// # Discussion
//
// This URL may differ from the original URL if the page was, for example,
// redirected to a new location.
//
// See: https://developer.apple.com/documentation/WebKit/WebHistoryItem/urlString
func (w WebHistoryItem) URLString() string {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("URLString"))
	return foundation.NSStringFromID(rv).String()
}

// The string representation of the original URL for the receiver’s page.
//
// See: https://developer.apple.com/documentation/WebKit/WebHistoryItem/originalURLString
func (w WebHistoryItem) OriginalURLString() string {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("originalURLString"))
	return foundation.NSStringFromID(rv).String()
}

// The receiver’s original page title.
//
// # Discussion
//
// The title returned comes from the title HTML tag for HTML documents.
//
// See: https://developer.apple.com/documentation/WebKit/WebHistoryItem/title
func (w WebHistoryItem) Title() string {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("title"))
	return foundation.NSStringFromID(rv).String()
}

// An alternate title that may be used in place of the receiver’s page
// title.
//
// # Discussion
//
// This method returns `nil` if no alternate title exists.
//
// See: https://developer.apple.com/documentation/WebKit/WebHistoryItem/alternateTitle
func (w WebHistoryItem) AlternateTitle() string {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("alternateTitle"))
	return foundation.NSStringFromID(rv).String()
}
func (w WebHistoryItem) SetAlternateTitle(value string) {
	objc.Send[struct{}](w.ID, objc.Sel("setAlternateTitle:"), objc.String(value))
}

// The icon for the receiver’s page, or `nil` if none exists.
//
// See: https://developer.apple.com/documentation/WebKit/WebHistoryItem/icon
func (w WebHistoryItem) Icon() appkit.NSImage {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("icon"))
	return appkit.NSImageFromID(objc.ID(rv))
}

// The last time and date the receiver’s page was visited.
//
// # Discussion
//
// The interval is from a reference date as determined by [NSDate].
//
// See: https://developer.apple.com/documentation/WebKit/WebHistoryItem/lastVisitedTimeInterval
//
// [NSDate]: https://developer.apple.com/documentation/Foundation/NSDate
func (w WebHistoryItem) LastVisitedTimeInterval() foundation.NSTimeInterval {
	rv := objc.Send[foundation.NSTimeInterval](w.ID, objc.Sel("lastVisitedTimeInterval"))
	return foundation.NSTimeInterval(rv)
}
