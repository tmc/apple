// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"fmt"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A protocol you implement to track download progress and handle redirects, authentication challenges, and failures.
//
// See: https://developer.apple.com/documentation/WebKit/WKDownloadDelegate
type WKDownloadDelegate interface {
	objectivec.IObject

	// Asks the delegate to provide a file destination where the system should write the download data.
	//
	// See: https://developer.apple.com/documentation/WebKit/WKDownloadDelegate/download(_:decideDestinationUsing:suggestedFilename:completionHandler:)
	DownloadDecideDestinationUsingResponseSuggestedFilenameCompletionHandler(download IWKDownload, response foundation.NSURLResponse, suggestedFilename string, completionHandler URLHandler)
}

// WKDownloadDelegateObject wraps an existing Objective-C object that conforms to the WKDownloadDelegate protocol.
type WKDownloadDelegateObject struct {
	objectivec.Object
}

func (o WKDownloadDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// WKDownloadDelegateObjectFromID constructs a [WKDownloadDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func WKDownloadDelegateObjectFromID(id objc.ID) WKDownloadDelegateObject {
	return WKDownloadDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Asks the delegate to provide a file destination where the system should
// write the download data.
//
// download: The download that needs a file destination where the systems should write
// the download data.
//
// response: A response from the server for an HTTP request, or a synthesized response
// for a blob download.
//
// suggestedFilename: A string with a filename suggestion to use in creating the file
// destination.
//
// completionHandler: A closure you invoke with a destination file URL to begin the download, or
// `nil` to cancel the download.
//
// # Discussion
//
// The suggested filename can come from the response or from the web content.
//
// The destination file URL must meet the following requirements:
//
// - It’s a file that doesn’t exist. - It’s in a directory that exists.
// - It’s in a directory that WebKit can write to.
//
// See: https://developer.apple.com/documentation/WebKit/WKDownloadDelegate/download(_:decideDestinationUsing:suggestedFilename:completionHandler:)
func (o WKDownloadDelegateObject) DownloadDecideDestinationUsingResponseSuggestedFilenameCompletionHandler(download IWKDownload, response foundation.NSURLResponse, suggestedFilename string, completionHandler URLHandler) {
	_block3, _cleanup3 := NewURLBlock(completionHandler)
	defer _cleanup3()
	objc.Send[struct{}](o.ID, objc.Sel("download:decideDestinationUsingResponse:suggestedFilename:completionHandler:"), download, response, objc.String(suggestedFilename), _block3)
}

// Tells the delegate that the download finished.
//
// download: The download that finished.
//
// See: https://developer.apple.com/documentation/WebKit/WKDownloadDelegate/downloadDidFinish(_:)
func (o WKDownloadDelegateObject) DownloadDidFinish(download IWKDownload) {
	objc.Send[struct{}](o.ID, objc.Sel("downloadDidFinish:"), download)
}

// Tells the delegate that the download failed, with error information and
// data you can use to restart the download.
//
// download: The download that failed.
//
// error: An error describing what caused the download to fail.
//
// resumeData: A data object you use to restart the download.
//
// # Discussion
//
// To restart a failed download, call
// [WKWebView.ResumeDownloadFromResumeDataCompletionHandler] with
// `resumeData`.
//
// See: https://developer.apple.com/documentation/WebKit/WKDownloadDelegate/download(_:didFailWithError:resumeData:)
func (o WKDownloadDelegateObject) DownloadDidFailWithErrorResumeData(download IWKDownload, error_ foundation.NSError, resumeData foundation.NSData) {
	objc.Send[struct{}](o.ID, objc.Sel("download:didFailWithError:resumeData:"), download, error_, resumeData)
}

// Asks the delegate to respond to an authentication challenge.
//
// download: The download that received the authentication challenge.
//
// challenge: The authentication challenge.
//
// completionHandler: A closure you must invoke to respond to the authentication challenge.
// Provide the closure with a disposition that describes how to respond to the
// authorization challenge, and optional credentials.
//
// # Discussion
//
// Determine how to respond to the authentication challenge in this method.
// Then invoke `completionHandler` with a disposition that describes how to
// respond to the authorization challenge, and optional credentials.
//
// If you don’t implement this method, the web view responds to the
// challenge with [URLSession.AuthChallengeDisposition.rejectProtectionSpace].
//
// See: https://developer.apple.com/documentation/WebKit/WKDownloadDelegate/download(_:didReceive:completionHandler:)
//
// [URLSession.AuthChallengeDisposition.rejectProtectionSpace]: https://developer.apple.com/documentation/Foundation/URLSession/AuthChallengeDisposition/rejectProtectionSpace
func (o WKDownloadDelegateObject) DownloadDidReceiveAuthenticationChallengeCompletionHandler(download IWKDownload, challenge foundation.NSURLAuthenticationChallenge, completionHandler IntURLCredentialHandler) {
	_block2, _cleanup2 := NewIntURLCredentialBlock(completionHandler)
	defer _cleanup2()
	objc.Send[struct{}](o.ID, objc.Sel("download:didReceiveAuthenticationChallenge:completionHandler:"), download, challenge, _block2)
}

// Asks the delegate to respond to the download’s redirect response.
//
// download: The download that receives the redirect response.
//
// response: The redirect response.
//
// request: The new request the web view sends as a result of the redirect response.
//
// decisionHandler: A closure you must invoke, providing a download redirect policy that
// indicates whether to proceed with the redirect.
//
// # Discussion
//
// Determine whether to proceed with the redirect. Then invoke the
// decisionHandler closure, providing a download redirect policy that
// indicates whether to proceed with the redirect.
//
// If you don’t implement this method, the web view proceeds with all
// redirects.
//
// See: https://developer.apple.com/documentation/WebKit/WKDownloadDelegate/download(_:willPerformHTTPRedirection:newRequest:decisionHandler:)
func (o WKDownloadDelegateObject) DownloadWillPerformHTTPRedirectionNewRequestDecisionHandler(download IWKDownload, response foundation.NSHTTPURLResponse, request foundation.NSURLRequest, decisionHandler WKDownloadRedirectPolicyHandler) {
	_block3, _cleanup3 := NewWKDownloadRedirectPolicyBlock(decisionHandler)
	defer _cleanup3()
	objc.Send[struct{}](o.ID, objc.Sel("download:willPerformHTTPRedirection:newRequest:decisionHandler:"), download, response, request, _block3)
}

// See: https://developer.apple.com/documentation/WebKit/WKDownloadDelegate/download(_:decidePlaceholderPolicy:)
func (o WKDownloadDelegateObject) DownloadDecidePlaceholderPolicy(download IWKDownload, completionHandler IntURLHandler) {
	_block1, _cleanup1 := NewIntURLBlock(completionHandler)
	defer _cleanup1()
	objc.Send[struct{}](o.ID, objc.Sel("download:decidePlaceholderPolicy:"), download, _block1)
}

// See: https://developer.apple.com/documentation/WebKit/WKDownloadDelegate/download(_:didReceiveFinalURL:)
func (o WKDownloadDelegateObject) DownloadDidReceiveFinalURL(download IWKDownload, url foundation.NSURL) {
	objc.Send[struct{}](o.ID, objc.Sel("download:didReceiveFinalURL:"), download, url)
}

// See: https://developer.apple.com/documentation/WebKit/WKDownloadDelegate/download(_:didReceivePlaceholderURL:completionHandler:)
func (o WKDownloadDelegateObject) DownloadDidReceivePlaceholderURLCompletionHandler(download IWKDownload, url foundation.NSURL, completionHandler VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(completionHandler)
	defer _cleanup2()
	objc.Send[struct{}](o.ID, objc.Sel("download:didReceivePlaceholderURL:completionHandler:"), download, url, _block2)
}

// WKDownloadDelegateConfig holds optional typed callbacks for [WKDownloadDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/webkit/wkdownloaddelegate
type WKDownloadDelegateConfig struct {

	// Tracking Download Progress
	// DownloadDidFinish — Tells the delegate that the download finished.
	DownloadDidFinish func(download WKDownload)
	// DownloadDidFailWithErrorResumeData — Tells the delegate that the download failed, with error information and data you can use to restart the download.
	DownloadDidFailWithErrorResumeData func(download WKDownload, error_ foundation.NSError, resumeData foundation.NSData)

	// Instance Methods
	DownloadDidReceiveFinalURL func(download WKDownload, url foundation.NSURL)
}

// NewWKDownloadDelegate creates an Objective-C object implementing the [WKDownloadDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [WKDownloadDelegateObject] satisfies the [WKDownloadDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/webkit/wkdownloaddelegate
func NewWKDownloadDelegate(config WKDownloadDelegateConfig) WKDownloadDelegateObject {
	instance, err := delegateClassWKDownloadDelegate.New(&config, []bool{
		config.DownloadDidFinish != nil,
		config.DownloadDidFailWithErrorResumeData != nil,
		config.DownloadDidReceiveFinalURL != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewWKDownloadDelegate: %v", err))
	}
	return WKDownloadDelegateObjectFromID(instance)
}

// delegateClassWKDownloadDelegate holds the Objective-C classes behind
// [NewWKDownloadDelegate]. Its methods are shared by every object and find the
// object's [WKDownloadDelegateConfig] with [objc.DelegateConfig].
var delegateClassWKDownloadDelegate = objc.NewDelegateClass("WKDownloadDelegate",
	objc.DelegateMethod{
		Selector: "downloadDidFinish:",
		Fn: func(self objc.ID, _cmd objc.SEL, downloadID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WKDownloadDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DownloadDidFinish == nil {
				return
			}
			fn := _delegateConfig.DownloadDidFinish
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WKDownloadDelegate", "downloadDidFinish:")
				}
			}()
			download := WKDownloadFromID(downloadID)
			fn(download)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "download:didFailWithError:resumeData:",
		Fn: func(self objc.ID, _cmd objc.SEL, downloadID objc.ID, error_ID objc.ID, resumeDataID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WKDownloadDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DownloadDidFailWithErrorResumeData == nil {
				return
			}
			fn := _delegateConfig.DownloadDidFailWithErrorResumeData
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WKDownloadDelegate", "download:didFailWithError:resumeData:")
				}
			}()
			download := WKDownloadFromID(downloadID)
			error_ := foundation.NSErrorFromID(error_ID)
			resumeData := foundation.NSDataFromID(resumeDataID)
			fn(download, error_, resumeData)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "download:didReceiveFinalURL:",
		Fn: func(self objc.ID, _cmd objc.SEL, downloadID objc.ID, urlID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*WKDownloadDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DownloadDidReceiveFinalURL == nil {
				return
			}
			fn := _delegateConfig.DownloadDidReceiveFinalURL
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("WKDownloadDelegate", "download:didReceiveFinalURL:")
				}
			}()
			download := WKDownloadFromID(downloadID)
			url := foundation.NSURLFromID(urlID)
			fn(download, url)
			_delegateDone = true
		},
	},
)
