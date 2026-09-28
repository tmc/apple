// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"fmt"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// The [WebDownloadDelegate] protocol declares one additional method for delegates of [WebDownload](<https://developer.apple.com/documentation/WebKit/WebDownload>).
//
// See: https://developer.apple.com/documentation/WebKit/WebDownloadDelegate
type WebDownloadDelegate interface {
	objectivec.IObject
	foundation.NSURLDownloadDelegate
}

// WebDownloadDelegateObject wraps an existing Objective-C object that conforms to the WebDownloadDelegate protocol.
type WebDownloadDelegateObject struct {
	foundation.NSURLDownloadDelegateObject
}

func (o WebDownloadDelegateObject) BaseObject() objectivec.Object {
	return o.NSURLDownloadDelegateObject.BaseObject()
}

// WebDownloadDelegateObjectFromID constructs a [WebDownloadDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func WebDownloadDelegateObjectFromID(id objc.ID) WebDownloadDelegateObject {
	return WebDownloadDelegateObject{
		NSURLDownloadDelegateObject: foundation.NSURLDownloadDelegateObjectFromID(id),
	}
}

// Returns the window to be used by the authentication sheet.
//
// download: The download object that is requesting the window.
//
// # Return Value
//
// An [NSWindow] object into which the [WebDownload] object should draw its
// authentication sheet.
//
// # Discussion
//
// The default implementation prompts the user for authentication using the
// standard WebKit authentication panel, as either a sheet or window.
//
// See: https://developer.apple.com/documentation/WebKit/WebDownloadDelegate/downloadWindow(forAuthenticationSheet:)
//
// [NSWindow]: https://developer.apple.com/documentation/AppKit/NSWindow
func (o WebDownloadDelegateObject) DownloadWindowForAuthenticationSheet(download IWebDownload) appkit.NSWindow {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("downloadWindowForAuthenticationSheet:"), download)
	return appkit.NSWindowFromID(rv)
}

// WebDownloadDelegateConfig holds optional typed callbacks for [WebDownloadDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/webkit/webdownloaddelegate
type WebDownloadDelegateConfig struct {

	// Other Methods
	// DownloadWindowForAuthenticationSheet — Returns the window to be used by the authentication sheet.
	DownloadWindowForAuthenticationSheet func(download WebDownload) appkit.NSWindow
}

// NewWebDownloadDelegate creates an Objective-C object implementing the [WebDownloadDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [WebDownloadDelegateObject] satisfies the [WebDownloadDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/webkit/webdownloaddelegate
func NewWebDownloadDelegate(config WebDownloadDelegateConfig) WebDownloadDelegateObject {
	instance, err := delegateClassWebDownloadDelegate.New(&config, []bool{
		config.DownloadWindowForAuthenticationSheet != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewWebDownloadDelegate: %v", err))
	}
	return WebDownloadDelegateObjectFromID(instance)
}

// delegateClassWebDownloadDelegate holds the Objective-C classes behind
// [NewWebDownloadDelegate]. Its methods are shared by every object and find the
// object's [WebDownloadDelegateConfig] with [objc.DelegateConfig].
var delegateClassWebDownloadDelegate = objc.NewDelegateClass("WebDownloadDelegate",
	objc.DelegateMethod{
		Selector: "downloadWindowForAuthenticationSheet:",
		Fn: func(self objc.ID, _cmd objc.SEL, downloadID objc.ID) (_delegateResult objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WebDownloadDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DownloadWindowForAuthenticationSheet == nil {
				return
			}
			fn := _delegateConfig.DownloadWindowForAuthenticationSheet
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WebDownloadDelegate", "downloadWindowForAuthenticationSheet:")
				}
			}()
			download := WebDownloadFromID(downloadID)
			_delegateResult = fn(download).GetID()
			_delegateDone = true
			return _delegateResult
		},
	},
)
