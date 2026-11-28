// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [WebBackForwardList] class.
var (
	_WebBackForwardListClass     WebBackForwardListClass
	_WebBackForwardListClassOnce sync.Once
)

func getWebBackForwardListClass() WebBackForwardListClass {
	_WebBackForwardListClassOnce.Do(func() {
		_WebBackForwardListClass = WebBackForwardListClass{class: objc.GetClass("WebBackForwardList")}
	})
	return _WebBackForwardListClass
}

// GetWebBackForwardListClass returns the class object for WebBackForwardList.
func GetWebBackForwardListClass() WebBackForwardListClass {
	return getWebBackForwardListClass()
}

type WebBackForwardListClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (wc WebBackForwardListClass) Class() objc.Class {
	return wc.class
}

// Alloc allocates memory for a new instance of the class.
func (wc WebBackForwardListClass) Alloc() WebBackForwardList {
	rv := objc.Send[WebBackForwardList](objc.ID(wc.class), objc.Sel("alloc"))
	return rv
}

// A [WebBackForwardList] object maintains a list of visited pages used to go
// back and forward to the most recent page. A [WebBackForwardList] object
// maintains only the list data—it does not perform actual page loads (in
// other words, it does not make any client requests). If you need to perform
// a page load, see the [load(_:)] method in [WebFrame] to find out how to do
// this.
//
// # Overview
//
// Items are typically inserted in a back-forward list in the order they are
// visited. A [WebBackForwardList] object also maintains the notion of the
// current item (which is always at index `0`), the preceding item (which is
// at index `-1`), and the following item (which is at index `1`). The
// [goBack()] and [goForward()] methods move the current item backward or
// forward by one. The [go(to:)] method sets the current item to the specified
// item. All other methods that return [WebHistoryItem] objects do not change
// the value of the current item, they just return the requested item or
// items. You can also limit the number of history items stored in the
// back-forward list using [WebBackForwardList.Capacity].
//
// [WebBackForwardList] objects also control the number of pages cached. You
// can turn page caching off by setting the page cache size to `0` using the
// [WebBackForwardList.PageCacheSize] method, or limit the number of pages
// cached by passing a value greater than 0.
//
// # Querying the Back-Forward List
//
//   - [WebBackForwardList.BackItem]: The item that precedes the current item in the back-forward list.
//   - [WebBackForwardList.BackListCount]: The number of items that precede the current item in the back-forward list.
//   - [WebBackForwardList.CurrentItem]: The current item in the back-forward list.
//   - [WebBackForwardList.ForwardItem]: The item that follows the current item in the back-forward list.
//   - [WebBackForwardList.ForwardListCount]: The number of items that follow the current item in the back-forward list.
//
// # Page Caching
//
//   - [WebBackForwardList.PageCacheSize]: Returns the maximum number of pages that the receiver can cache.
//   - [WebBackForwardList.SetPageCacheSize]: Sets the maximum number of pages the receiver can cache.
//
// # Setting Attributes
//
//   - [WebBackForwardList.Capacity]: The maximum number of items that the back-forward list can contain.
//   - [WebBackForwardList.SetCapacity]
//
// See: https://developer.apple.com/documentation/WebKit/WebBackForwardList
//
// [load(_:)]: https://developer.apple.com/documentation/WebKit/WebFrame/load(_:)-47p2s
// [go(to:)]: https://developer.apple.com/documentation/WebKit/WebBackForwardList/go(to:)
// [goBack()]: https://developer.apple.com/documentation/WebKit/WebBackForwardList/goBack()
// [goForward()]: https://developer.apple.com/documentation/WebKit/WebBackForwardList/goForward()
type WebBackForwardList struct {
	objectivec.Object
}

// WebBackForwardListFromID constructs a [WebBackForwardList] from an objc.ID.
//
// A [WebBackForwardList] object maintains a list of visited pages used to go
// back and forward to the most recent page. A [WebBackForwardList] object
// maintains only the list data—it does not perform actual page loads (in
// other words, it does not make any client requests). If you need to perform
// a page load, see the [load(_:)] method in [WebFrame] to find out how to do
// this.
//
// [load(_:)]: https://developer.apple.com/documentation/WebKit/WebFrame/load(_:)-47p2s
func WebBackForwardListFromID(id objc.ID) WebBackForwardList {
	return WebBackForwardList{objectivec.Object{ID: id}}
}

// NOTE: WebBackForwardList adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [WebBackForwardList] class.
//
// # Querying the Back-Forward List
//
//   - [IWebBackForwardList.BackItem]: The item that precedes the current item in the back-forward list.
//   - [IWebBackForwardList.BackListCount]: The number of items that precede the current item in the back-forward list.
//   - [IWebBackForwardList.CurrentItem]: The current item in the back-forward list.
//   - [IWebBackForwardList.ForwardItem]: The item that follows the current item in the back-forward list.
//   - [IWebBackForwardList.ForwardListCount]: The number of items that follow the current item in the back-forward list.
//
// # Page Caching
//
//   - [IWebBackForwardList.PageCacheSize]: Returns the maximum number of pages that the receiver can cache.
//   - [IWebBackForwardList.SetPageCacheSize]: Sets the maximum number of pages the receiver can cache.
//
// # Setting Attributes
//
//   - [IWebBackForwardList.Capacity]: The maximum number of items that the back-forward list can contain.
//   - [IWebBackForwardList.SetCapacity]
//
// See: https://developer.apple.com/documentation/WebKit/WebBackForwardList
type IWebBackForwardList interface {
	objectivec.IObject

	// Topic: Querying the Back-Forward List

	// The item that precedes the current item in the back-forward list.
	BackItem() IWebHistoryItem
	// The number of items that precede the current item in the back-forward list.
	BackListCount() int32
	// The current item in the back-forward list.
	CurrentItem() IWebHistoryItem
	// The item that follows the current item in the back-forward list.
	ForwardItem() IWebHistoryItem
	// The number of items that follow the current item in the back-forward list.
	ForwardListCount() int32

	// Topic: Page Caching

	// Returns the maximum number of pages that the receiver can cache.
	PageCacheSize() uint
	// Sets the maximum number of pages the receiver can cache.
	SetPageCacheSize(size uint)

	// Topic: Setting Attributes

	// The maximum number of items that the back-forward list can contain.
	Capacity() int32
	SetCapacity(value int32)
}

// Init initializes the instance.
func (w WebBackForwardList) Init() WebBackForwardList {
	rv := objc.Send[WebBackForwardList](w.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (w WebBackForwardList) Autorelease() WebBackForwardList {
	rv := objc.Send[WebBackForwardList](w.ID, objc.Sel("autorelease"))
	return rv
}

// NewWebBackForwardList creates a new WebBackForwardList instance.
func NewWebBackForwardList() WebBackForwardList {
	class := getWebBackForwardListClass()
	rv := objc.Send[WebBackForwardList](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Returns the maximum number of pages that the receiver can cache.
//
// # Return Value
//
// The maximum number of pages that can be cached.
//
// See: https://developer.apple.com/documentation/WebKit/WebBackForwardList/pageCacheSize()
func (w WebBackForwardList) PageCacheSize() uint {
	rv := objc.Send[uint](w.ID, objc.Sel("pageCacheSize"))
	return rv
}

// Sets the maximum number of pages the receiver can cache.
//
// size: The maximum number of pages that can be cached.
//
// # Discussion
//
// The default page cache size can vary depending on the computer’s
// configuration. Use [WebBackForwardList.PageCacheSize] to get the current
// setting.
//
// See: https://developer.apple.com/documentation/WebKit/WebBackForwardList/setPageCacheSize(_:)
func (w WebBackForwardList) SetPageCacheSize(size uint) {
	objc.Send[struct{}](w.ID, objc.Sel("setPageCacheSize:"), size)
}

// The item that precedes the current item in the back-forward list.
//
// # Discussion
//
// `nil` if none precedes it.
//
// See: https://developer.apple.com/documentation/WebKit/WebBackForwardList/backItem
func (w WebBackForwardList) BackItem() IWebHistoryItem {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("backItem"))
	return WebHistoryItemFromID(objc.ID(rv))
}

// The number of items that precede the current item in the back-forward list.
//
// See: https://developer.apple.com/documentation/WebKit/WebBackForwardList/backListCount
func (w WebBackForwardList) BackListCount() int32 {
	rv := objc.Send[int32](w.ID, objc.Sel("backListCount"))
	return rv
}

// The current item in the back-forward list.
//
// See: https://developer.apple.com/documentation/WebKit/WebBackForwardList/currentItem
func (w WebBackForwardList) CurrentItem() IWebHistoryItem {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("currentItem"))
	return WebHistoryItemFromID(objc.ID(rv))
}

// The item that follows the current item in the back-forward list.
//
// See: https://developer.apple.com/documentation/WebKit/WebBackForwardList/forwardItem
func (w WebBackForwardList) ForwardItem() IWebHistoryItem {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("forwardItem"))
	return WebHistoryItemFromID(objc.ID(rv))
}

// The number of items that follow the current item in the back-forward list.
//
// See: https://developer.apple.com/documentation/WebKit/WebBackForwardList/forwardListCount
func (w WebBackForwardList) ForwardListCount() int32 {
	rv := objc.Send[int32](w.ID, objc.Sel("forwardListCount"))
	return rv
}

// The maximum number of items that the back-forward list can contain.
//
// See: https://developer.apple.com/documentation/WebKit/WebBackForwardList/capacity
func (w WebBackForwardList) Capacity() int32 {
	rv := objc.Send[int32](w.ID, objc.Sel("capacity"))
	return rv
}
func (w WebBackForwardList) SetCapacity(value int32) {
	objc.Send[struct{}](w.ID, objc.Sel("setCapacity:"), value)
}
