// Code generated from Apple documentation. DO NOT EDIT.

package webkit

import (
	"github.com/ebitengine/purego"
	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

var (
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/DOMEventException
	DOMEventException string
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/DOMException
	DOMException string
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/DOMRangeException
	DOMRangeException string
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/DOMXPathException
	DOMXPathException string
	// WKErrorDomain is string that identifies the WebKit error domain.
	//
	// See: https://developer.apple.com/documentation/WebKit/WKErrorDomain
	WKErrorDomain string
	// WKWebsiteDataTypeCookies is cookies.
	//
	// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataTypeCookies
	WKWebsiteDataTypeCookies string
	// WKWebsiteDataTypeDiskCache is on-disk caches.
	//
	// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataTypeDiskCache
	WKWebsiteDataTypeDiskCache string
	// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataTypeFetchCache
	WKWebsiteDataTypeFetchCache string
	// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataTypeFileSystem
	WKWebsiteDataTypeFileSystem string
	// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataTypeHashSalt
	WKWebsiteDataTypeHashSalt string
	// WKWebsiteDataTypeIndexedDBDatabases is indexedDB databases.
	//
	// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataTypeIndexedDBDatabases
	WKWebsiteDataTypeIndexedDBDatabases string
	// WKWebsiteDataTypeLocalStorage is hTML local storage.
	//
	// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataTypeLocalStorage
	WKWebsiteDataTypeLocalStorage string
	// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataTypeMediaKeys
	WKWebsiteDataTypeMediaKeys string
	// WKWebsiteDataTypeMemoryCache is in-memory caches.
	//
	// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataTypeMemoryCache
	WKWebsiteDataTypeMemoryCache string
	// WKWebsiteDataTypeOfflineWebApplicationCache is hTML offline web app caches.
	//
	// Deprecated: Deprecated since macOS 26.2. WebApplicationCache is no longer supported
	//
	// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataTypeOfflineWebApplicationCache
	WKWebsiteDataTypeOfflineWebApplicationCache string
	// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataTypeScreenTime
	WKWebsiteDataTypeScreenTime string
	// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataTypeSearchFieldRecentSearches
	WKWebsiteDataTypeSearchFieldRecentSearches string
	// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataTypeServiceWorkerRegistrations
	WKWebsiteDataTypeServiceWorkerRegistrations string
	// WKWebsiteDataTypeSessionStorage is hTML session storage.
	//
	// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataTypeSessionStorage
	WKWebsiteDataTypeSessionStorage string
	// WKWebsiteDataTypeWebSQLDatabases is webSQL databases.
	//
	// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataTypeWebSQLDatabases
	WKWebsiteDataTypeWebSQLDatabases string
	// WebActionButtonKey is an NSNumber object where `0` indicates the left button, `1` indicates the middle button, and `2` indicates the right button.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebActionButtonKey
	WebActionButtonKey string
	// WebActionElementKey is a dictionary containing element information. See [WebView] for a description of the key-value pairs in this dictionary.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebActionElementKey
	WebActionElementKey string
	// WebActionModifierFlagsKey is an unsigned number that indicates the modifier flag.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebActionModifierFlagsKey
	WebActionModifierFlagsKey string
	// WebActionNavigationTypeKey is the navigation type of the action. Can be any of the values defined in [WebNavigationType] below.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebActionNavigationTypeKey
	WebActionNavigationTypeKey string
	// WebActionOriginalURLKey is the URL that initiated the action.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebActionOriginalURLKey
	WebActionOriginalURLKey string
	// WebArchivePboardType is the pasteboard type constant used when adding or accessing a WebArchive on the pasteboard.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebArchivePboardType
	WebArchivePboardType string
	// WebElementDOMNodeKey is the DOMNode for this element.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebElementDOMNodeKey
	WebElementDOMNodeKey string
	// WebElementFrameKey is the WebFrame object associated with this element.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebElementFrameKey
	WebElementFrameKey string
	// WebElementImageAltStringKey is an NSString of the ALT attribute of an image element.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebElementImageAltStringKey
	WebElementImageAltStringKey string
	// WebElementImageKey is an NSImage representing an image element.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebElementImageKey
	WebElementImageKey string
	// WebElementImageRectKey is an NSValue containing an NSRect, the size of an image element.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebElementImageRectKey
	WebElementImageRectKey string
	// WebElementImageURLKey is an NSURL containing the location of an image element.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebElementImageURLKey
	WebElementImageURLKey string
	// WebElementIsSelectedKey is an NSNumber used as a BOOL value to indicate whether a text element is selected or not. Zero value indicates false, true otherwise.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebElementIsSelectedKey
	WebElementIsSelectedKey string
	// WebElementLinkLabelKey is an NSString containing the text within an anchor.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebElementLinkLabelKey
	WebElementLinkLabelKey string
	// WebElementLinkTargetFrameKey is the WebFrame object associated with the target of the anchor.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebElementLinkTargetFrameKey
	WebElementLinkTargetFrameKey string
	// WebElementLinkTitleKey is an NSString containing the title of an anchor.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebElementLinkTitleKey
	WebElementLinkTitleKey string
	// WebElementLinkURLKey is an NSURL containing the location of a link if the element is within an anchor.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebElementLinkURLKey
	WebElementLinkURLKey string
	// WebHistoryAllItemsRemovedNotification is posted when all history items have been removed from the web history.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebHistoryAllItemsRemovedNotification
	WebHistoryAllItemsRemovedNotification string
	// WebHistoryItemChangedNotification is posted by a WebHistoryItem object when the value of the history item’s title, alternate title, URL strings, or last visited interval changes.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebHistoryItemChangedNotification
	WebHistoryItemChangedNotification string
	// WebHistoryItemsAddedNotification is posted when history items have been added to a web history.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebHistoryItemsAddedNotification
	WebHistoryItemsAddedNotification string
	// WebHistoryItemsKey is the key to access an array containing the added or removed web history items.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebHistoryItemsKey
	WebHistoryItemsKey string
	// WebHistoryItemsRemovedNotification is posted when items have been removed from the web history.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebHistoryItemsRemovedNotification
	WebHistoryItemsRemovedNotification string
	// WebHistoryLoadedNotification is posted when web history items have been loaded from a URL.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebHistoryLoadedNotification
	WebHistoryLoadedNotification string
	// WebHistorySavedNotification is posted when web history items have been saved to a URL.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebHistorySavedNotification
	WebHistorySavedNotification string
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebKitErrorDomain
	WebKitErrorDomain string
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebKitErrorMIMETypeKey
	WebKitErrorMIMETypeKey string
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebKitErrorPlugInNameKey
	WebKitErrorPlugInNameKey string
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebKitErrorPlugInPageURLStringKey
	WebKitErrorPlugInPageURLStringKey string
	// WebPlugInAttributesKey is the [NSDictionary] object containing all names and values of all attributes of the plug-in’s associated HTML element, as well as all names and values of the parameters to be passed to the plug-in. For example, this dictionary will contain all [PARAM] elements within an [APPLET] element. If attribute and parameter names conflict, the attributes of an element take precedence over any of its parameters. All keys and values in this dictionary must be of type [NSString]. Required key.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebPlugInAttributesKey
	WebPlugInAttributesKey string
	// WebPlugInBaseURLKey is the base URL of the document containing the plug-in’s view. Required key.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebPlugInBaseURLKey
	WebPlugInBaseURLKey string
	// WebPlugInContainerKey is an object that conforms to the [WebPlugInContainer] informal protocol. This object is used for callbacks from the plug-in to the enclosing application. If [WebPlugInContainerKey] is `nil`, no callbacks will occur.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebPlugInContainerKey
	WebPlugInContainerKey string
	// WebPlugInContainingElementKey is if an element of the page’s Document Object Model was used to specify the plug-in, this will contain that element. Otherwise, it will be `nil`.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebPlugInContainingElementKey
	WebPlugInContainingElementKey string
	// WebPlugInShouldLoadMainResourceKey is a Boolean value indicating whether the plug-in should load its own main resource (the `src` URL, in most cases).
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebPlugInShouldLoadMainResourceKey
	WebPlugInShouldLoadMainResourceKey string
	// WebPreferencesChangedNotification is posted when the web preference settings are changed.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebPreferencesChangedNotification
	WebPreferencesChangedNotification string
	// WebViewDidBeginEditingNotification is posted when a web view begins any operation that changes its contents in response to user editing.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebViewDidBeginEditingNotification
	WebViewDidBeginEditingNotification string
	// WebViewDidChangeNotification is posted when a web view performs any operation that changes its contents in response to user editing.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebViewDidChangeNotification
	WebViewDidChangeNotification string
	// WebViewDidChangeSelectionNotification is posted when a web view changes its typing selection.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebViewDidChangeSelectionNotification
	WebViewDidChangeSelectionNotification string
	// WebViewDidChangeTypingStyleNotification is posted when a web view changes its typing style.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebViewDidChangeTypingStyleNotification
	WebViewDidChangeTypingStyleNotification string
	// WebViewDidEndEditingNotification is posted when a web view ends any operation that changes its contents in response to user editing.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebViewDidEndEditingNotification
	WebViewDidEndEditingNotification string
	// WebViewProgressEstimateChangedNotification is posted by a WebView object when the estimated progress value of a load changes.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebViewProgressEstimateChangedNotification
	WebViewProgressEstimateChangedNotification string
	// WebViewProgressFinishedNotification is posted by a WebView object when the load has finished.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebViewProgressFinishedNotification
	WebViewProgressFinishedNotification string
	// WebViewProgressStartedNotification is posted by a WebView object when a load begins, including a load that is initiated in a subframe.
	//
	// Deprecated: Deprecated since macOS 10.14.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebViewProgressStartedNotification
	WebViewProgressStartedNotification string
)

var (
	// See: https://developer.apple.com/documentation/WebKit/NSReadAccessURLDocumentOption
	ReadAccessURLDocumentOption appkit.NSAttributedStringDocumentReadingOptionKey
)

var (
	// WKWebExtensionContextDeniedPermissionMatchPatternsWereRemovedNotification is a notification the system sends whenever a web extension context has newly removed denied permission match patterns.
	//
	// See: https://developer.apple.com/documentation/WebKit/WKWebExtensionContext/deniedPermissionMatchPatternsWereRemovedNotification
	WKWebExtensionContextDeniedPermissionMatchPatternsWereRemovedNotification foundation.NSNotificationName
	// WKWebExtensionContextDeniedPermissionsWereRemovedNotification is a notification the system sends whenever a web extension context has newly removed denied permissions.
	//
	// See: https://developer.apple.com/documentation/WebKit/WKWebExtensionContext/deniedPermissionsWereRemovedNotification
	WKWebExtensionContextDeniedPermissionsWereRemovedNotification foundation.NSNotificationName
	// WKWebExtensionContextErrorsDidUpdateNotification is this notification is sent whenever a web extension context has new errors or errors were cleared.
	//
	// See: https://developer.apple.com/documentation/WebKit/WKWebExtensionContext/errorsDidUpdateNotification
	WKWebExtensionContextErrorsDidUpdateNotification foundation.NSNotificationName
	// WKWebExtensionContextGrantedPermissionMatchPatternsWereRemovedNotification is this notification is sent whenever a web extension context has newly removed granted permission match patterns.
	//
	// See: https://developer.apple.com/documentation/WebKit/WKWebExtensionContext/grantedPermissionMatchPatternsWereRemovedNotification
	WKWebExtensionContextGrantedPermissionMatchPatternsWereRemovedNotification foundation.NSNotificationName
	// WKWebExtensionContextGrantedPermissionsWereRemovedNotification is this notification is sent whenever a web extension context has newly removed granted permissions.
	//
	// See: https://developer.apple.com/documentation/WebKit/WKWebExtensionContext/grantedPermissionsWereRemovedNotification
	WKWebExtensionContextGrantedPermissionsWereRemovedNotification foundation.NSNotificationName
	// WKWebExtensionContextPermissionMatchPatternsWereDeniedNotification is this notification is sent whenever a web extension context has newly denied permission match patterns.
	//
	// See: https://developer.apple.com/documentation/WebKit/WKWebExtensionContext/permissionMatchPatternsWereDeniedNotification
	WKWebExtensionContextPermissionMatchPatternsWereDeniedNotification foundation.NSNotificationName
	// WKWebExtensionContextPermissionMatchPatternsWereGrantedNotification is this notification is sent whenever a web extension context has newly granted permission match patterns.
	//
	// See: https://developer.apple.com/documentation/WebKit/WKWebExtensionContext/permissionMatchPatternsWereGrantedNotification
	WKWebExtensionContextPermissionMatchPatternsWereGrantedNotification foundation.NSNotificationName
	// WKWebExtensionContextPermissionsWereDeniedNotification is this notification is sent whenever a web extension context has newly denied permissions.
	//
	// See: https://developer.apple.com/documentation/WebKit/WKWebExtensionContext/permissionsWereDeniedNotification
	WKWebExtensionContextPermissionsWereDeniedNotification foundation.NSNotificationName
	// WKWebExtensionContextPermissionsWereGrantedNotification is this notification is sent whenever a web extension context has newly granted permissions.
	//
	// See: https://developer.apple.com/documentation/WebKit/WKWebExtensionContext/permissionsWereGrantedNotification
	WKWebExtensionContextPermissionsWereGrantedNotification foundation.NSNotificationName
)

var (
	// See: https://developer.apple.com/documentation/WebKit/WKWebExtensionContext/errorDomain
	WKWebExtensionContextErrorDomain foundation.NSErrorDomain
	// WKWebExtensionDataRecordErrorDomain is indicates a [WKWebExtension.DataRecord] error.
	//
	// See: https://developer.apple.com/documentation/WebKit/WKWebExtension/DataRecord/errorDomain
	WKWebExtensionDataRecordErrorDomain foundation.NSErrorDomain
	// WKWebExtensionErrorDomain is indicates a web extension error.
	//
	// See: https://developer.apple.com/documentation/WebKit/WKWebExtension/errorDomain
	WKWebExtensionErrorDomain foundation.NSErrorDomain
	// WKWebExtensionMatchPatternErrorDomain is a string that identifies the error domain.
	//
	// See: https://developer.apple.com/documentation/WebKit/WKWebExtension/MatchPattern/errorDomain
	WKWebExtensionMatchPatternErrorDomain foundation.NSErrorDomain
	// WKWebExtensionMessagePortErrorDomain is a string that identifies the error domain.
	//
	// See: https://developer.apple.com/documentation/WebKit/WKWebExtension/MessagePort/errorDomain
	WKWebExtensionMessagePortErrorDomain foundation.NSErrorDomain
)

var ()

var ()

var ()

func init() {
	if frameworkHandle == 0 {
		return
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "DOMEventException"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				DOMEventException = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "DOMException"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				DOMException = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "DOMRangeException"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				DOMRangeException = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "DOMXPathException"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				DOMXPathException = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "NSReadAccessURLDocumentOption"); err == nil && ptr != 0 {
		ReadAccessURLDocumentOption = objc.ValueAt[appkit.NSAttributedStringDocumentReadingOptionKey](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKErrorDomain"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKErrorDomain = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionContextDeniedPermissionMatchPatternsWereRemovedNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionContextDeniedPermissionMatchPatternsWereRemovedNotification = foundation.NSNotificationName(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionContextDeniedPermissionsWereRemovedNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionContextDeniedPermissionsWereRemovedNotification = foundation.NSNotificationName(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionContextErrorDomain"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionContextErrorDomain = foundation.NSErrorDomain(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionContextErrorsDidUpdateNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionContextErrorsDidUpdateNotification = foundation.NSNotificationName(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionContextGrantedPermissionMatchPatternsWereRemovedNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionContextGrantedPermissionMatchPatternsWereRemovedNotification = foundation.NSNotificationName(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionContextGrantedPermissionsWereRemovedNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionContextGrantedPermissionsWereRemovedNotification = foundation.NSNotificationName(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionContextNotificationUserInfoKeyMatchPatterns"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionContextNotificationUserInfoKeys.MatchPatterns = WKWebExtensionContextNotificationUserInfoKey(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionContextNotificationUserInfoKeyPermissions"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionContextNotificationUserInfoKeys.Permissions = WKWebExtensionContextNotificationUserInfoKey(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionContextPermissionMatchPatternsWereDeniedNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionContextPermissionMatchPatternsWereDeniedNotification = foundation.NSNotificationName(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionContextPermissionMatchPatternsWereGrantedNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionContextPermissionMatchPatternsWereGrantedNotification = foundation.NSNotificationName(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionContextPermissionsWereDeniedNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionContextPermissionsWereDeniedNotification = foundation.NSNotificationName(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionContextPermissionsWereGrantedNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionContextPermissionsWereGrantedNotification = foundation.NSNotificationName(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionDataRecordErrorDomain"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionDataRecordErrorDomain = foundation.NSErrorDomain(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionDataTypeLocal"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionDataTypes.Local = WKWebExtensionDataType(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionDataTypeSession"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionDataTypes.Session = WKWebExtensionDataType(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionDataTypeSynchronized"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionDataTypes.Synchronized = WKWebExtensionDataType(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionErrorDomain"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionErrorDomain = foundation.NSErrorDomain(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionMatchPatternErrorDomain"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionMatchPatternErrorDomain = foundation.NSErrorDomain(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionMessagePortErrorDomain"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionMessagePortErrorDomain = foundation.NSErrorDomain(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionPermissionActiveTab"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionPermissions.ActiveTab = WKWebExtensionPermission(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionPermissionAlarms"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionPermissions.Alarms = WKWebExtensionPermission(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionPermissionClipboardWrite"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionPermissions.ClipboardWrite = WKWebExtensionPermission(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionPermissionContextMenus"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionPermissions.ContextMenus = WKWebExtensionPermission(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionPermissionCookies"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionPermissions.Cookies = WKWebExtensionPermission(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionPermissionDeclarativeNetRequest"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionPermissions.DeclarativeNetRequest = WKWebExtensionPermission(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionPermissionDeclarativeNetRequestFeedback"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionPermissions.DeclarativeNetRequestFeedback = WKWebExtensionPermission(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionPermissionDeclarativeNetRequestWithHostAccess"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionPermissions.DeclarativeNetRequestWithHostAccess = WKWebExtensionPermission(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionPermissionMenus"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionPermissions.Menus = WKWebExtensionPermission(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionPermissionNativeMessaging"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionPermissions.NativeMessaging = WKWebExtensionPermission(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionPermissionScripting"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionPermissions.Scripting = WKWebExtensionPermission(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionPermissionStorage"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionPermissions.Storage = WKWebExtensionPermission(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionPermissionTabs"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionPermissions.Tabs = WKWebExtensionPermission(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionPermissionUnlimitedStorage"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionPermissions.UnlimitedStorage = WKWebExtensionPermission(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionPermissionWebNavigation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionPermissions.WebNavigation = WKWebExtensionPermission(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebExtensionPermissionWebRequest"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebExtensionPermissions.WebRequest = WKWebExtensionPermission(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebsiteDataTypeCookies"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebsiteDataTypeCookies = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebsiteDataTypeDiskCache"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebsiteDataTypeDiskCache = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebsiteDataTypeFetchCache"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebsiteDataTypeFetchCache = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebsiteDataTypeFileSystem"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebsiteDataTypeFileSystem = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebsiteDataTypeHashSalt"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebsiteDataTypeHashSalt = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebsiteDataTypeIndexedDBDatabases"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebsiteDataTypeIndexedDBDatabases = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebsiteDataTypeLocalStorage"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebsiteDataTypeLocalStorage = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebsiteDataTypeMediaKeys"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebsiteDataTypeMediaKeys = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebsiteDataTypeMemoryCache"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebsiteDataTypeMemoryCache = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebsiteDataTypeOfflineWebApplicationCache"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebsiteDataTypeOfflineWebApplicationCache = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebsiteDataTypeScreenTime"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebsiteDataTypeScreenTime = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebsiteDataTypeSearchFieldRecentSearches"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebsiteDataTypeSearchFieldRecentSearches = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebsiteDataTypeServiceWorkerRegistrations"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebsiteDataTypeServiceWorkerRegistrations = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebsiteDataTypeSessionStorage"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebsiteDataTypeSessionStorage = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WKWebsiteDataTypeWebSQLDatabases"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WKWebsiteDataTypeWebSQLDatabases = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebActionButtonKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebActionButtonKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebActionElementKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebActionElementKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebActionModifierFlagsKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebActionModifierFlagsKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebActionNavigationTypeKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebActionNavigationTypeKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebActionOriginalURLKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebActionOriginalURLKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebArchivePboardType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebArchivePboardType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebElementDOMNodeKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebElementDOMNodeKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebElementFrameKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebElementFrameKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebElementImageAltStringKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebElementImageAltStringKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebElementImageKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebElementImageKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebElementImageRectKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebElementImageRectKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebElementImageURLKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebElementImageURLKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebElementIsSelectedKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebElementIsSelectedKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebElementLinkLabelKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebElementLinkLabelKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebElementLinkTargetFrameKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebElementLinkTargetFrameKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebElementLinkTitleKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebElementLinkTitleKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebElementLinkURLKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebElementLinkURLKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebHistoryAllItemsRemovedNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebHistoryAllItemsRemovedNotification = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebHistoryItemChangedNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebHistoryItemChangedNotification = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebHistoryItemsAddedNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebHistoryItemsAddedNotification = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebHistoryItemsKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebHistoryItemsKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebHistoryItemsRemovedNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebHistoryItemsRemovedNotification = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebHistoryLoadedNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebHistoryLoadedNotification = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebHistorySavedNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebHistorySavedNotification = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebKitErrorDomain"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebKitErrorDomain = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebKitErrorMIMETypeKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebKitErrorMIMETypeKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebKitErrorPlugInNameKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebKitErrorPlugInNameKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebKitErrorPlugInPageURLStringKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebKitErrorPlugInPageURLStringKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebPlugInAttributesKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebPlugInAttributesKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebPlugInBaseURLKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebPlugInBaseURLKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebPlugInContainerKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebPlugInContainerKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebPlugInContainingElementKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebPlugInContainingElementKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebPlugInShouldLoadMainResourceKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebPlugInShouldLoadMainResourceKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebPreferencesChangedNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebPreferencesChangedNotification = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebViewDidBeginEditingNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebViewDidBeginEditingNotification = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebViewDidChangeNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebViewDidChangeNotification = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebViewDidChangeSelectionNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebViewDidChangeSelectionNotification = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebViewDidChangeTypingStyleNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebViewDidChangeTypingStyleNotification = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebViewDidEndEditingNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebViewDidEndEditingNotification = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebViewProgressEstimateChangedNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebViewProgressEstimateChangedNotification = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebViewProgressFinishedNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebViewProgressFinishedNotification = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "WebViewProgressStartedNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				WebViewProgressStartedNotification = objc.GoString(cstr)
			}
		}
	}

}

// WKWebExtensionContextNotificationUserInfoKeys provides typed accessors for [WKWebExtensionContextNotificationUserInfoKey] constants.
var WKWebExtensionContextNotificationUserInfoKeys struct {
	// MatchPatterns: The corresponding value represents the affected permission match patterns in [WKWebExtensionContext](<https://developer.apple.com/documentation/WebKit/WKWebExtensionContext>) notifications.
	MatchPatterns WKWebExtensionContextNotificationUserInfoKey
	// Permissions: The corresponding value represents the affected permissions in [WKWebExtensionContext](<https://developer.apple.com/documentation/WebKit/WKWebExtensionContext>) notifications.
	Permissions WKWebExtensionContextNotificationUserInfoKey
}

// WKWebExtensionDataTypes provides typed accessors for [WKWebExtensionDataType] constants.
var WKWebExtensionDataTypes struct {
	// Local: Specifies local storage, including `browser.StorageXCUIElementTypeLocal()`.
	Local WKWebExtensionDataType
	// Session: Specifies session storage, including `browser.StorageXCUIElementTypeSession()`.
	Session WKWebExtensionDataType
	// Synchronized: Specifies synchronized storage, including `browser.StorageXCUIElementTypeSync()`.
	Synchronized WKWebExtensionDataType
}

// WKWebExtensionPermissions provides typed accessors for [WKWebExtensionPermission] constants.
var WKWebExtensionPermissions struct {
	// ActiveTab: A request indicating that when a person interacts with the extension, the system grants extra permissions for the active tab only.
	ActiveTab WKWebExtensionPermission
	// Alarms: A request for access to the `browser.Alarms()` APIs.
	Alarms WKWebExtensionPermission
	// ClipboardWrite: A request for access to write to the clipboard.
	ClipboardWrite WKWebExtensionPermission
	// ContextMenus: A request for access to the `browser.ContextMenus()` APIs.
	ContextMenus WKWebExtensionPermission
	// Cookies: A request for access to the `browser.Cookies()` APIs.
	Cookies WKWebExtensionPermission
	// DeclarativeNetRequest: A request for access to the `browser.DeclarativeNetRequest()` APIs.
	DeclarativeNetRequest WKWebExtensionPermission
	// DeclarativeNetRequestFeedback: A request for access to the `browser.DeclarativeNetRequest()` APIs with extra information on matched rules.
	DeclarativeNetRequestFeedback WKWebExtensionPermission
	// DeclarativeNetRequestWithHostAccess: A request for access to the `browser.DeclarativeNetRequest()` APIs with the ability to modify or redirect requests.
	DeclarativeNetRequestWithHostAccess WKWebExtensionPermission
	// Menus: A request for access to the `browser.Menus()` APIs.
	Menus WKWebExtensionPermission
	// NativeMessaging: A request for access to send messages to the app extension bundle.
	NativeMessaging WKWebExtensionPermission
	// Scripting: A request for access to the `browser.Scripting()` APIs.
	Scripting WKWebExtensionPermission
	// Storage: A request for access to the `browser.Storage()` APIs.
	Storage WKWebExtensionPermission
	// Tabs: A request for access to extra information on the `browser.Tabs()` APIs.
	Tabs WKWebExtensionPermission
	// UnlimitedStorage: A request for access to an unlimited quota on the `browser.StorageXCUIElementTypeLocal()` APIs.
	UnlimitedStorage WKWebExtensionPermission
	// WebNavigation: A request for access to the `browser.WebNavigation()` APIs.
	WebNavigation WKWebExtensionPermission
	// WebRequest: A request for access to the `browser.WebRequest()` APIs.
	WebRequest WKWebExtensionPermission
}
