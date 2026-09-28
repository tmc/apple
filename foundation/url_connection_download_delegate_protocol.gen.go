// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A protocol that delegates of a URL connection created with Newsstand Kit implement to receive data associated with a download.
//
// See: https://developer.apple.com/documentation/Foundation/NSURLConnectionDownloadDelegate
type NSURLConnectionDownloadDelegate interface {
	objectivec.IObject
	NSURLConnectionDelegate

	// Sent to the delegate when the URL connection has successfully downloaded the URL asset to a destination file.
	//
	// See: https://developer.apple.com/documentation/Foundation/NSURLConnectionDownloadDelegate/connectionDidFinishDownloading(_:destinationURL:)
	ConnectionDidFinishDownloadingDestinationURL(connection INSURLConnection, destinationURL INSURL)
}

// NSURLConnectionDownloadDelegateObject wraps an existing Objective-C object that conforms to the NSURLConnectionDownloadDelegate protocol.
type NSURLConnectionDownloadDelegateObject struct {
	objectivec.Object
}

func (o NSURLConnectionDownloadDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSURLConnectionDownloadDelegateObjectFromID constructs a [NSURLConnectionDownloadDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSURLConnectionDownloadDelegateObjectFromID(id objc.ID) NSURLConnectionDownloadDelegateObject {
	return NSURLConnectionDownloadDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Sent to the delegate when the URL connection has successfully downloaded
// the URL asset to a destination file.
//
// connection: The URL connection object that downloaded the asset.
//
// destinationURL: A file URL specifying a destination in the file system. For iOS
// applications, this is a location in the application sandbox.
//
// # Discussion
//
// This method will be called once after a successful download. The file
// downloaded to `destinationURL` is guaranteed to exist there only for the
// duration of this method implementation; the delegate should copy or move
// the file to a more persistent and appropriate location.
//
// See: https://developer.apple.com/documentation/Foundation/NSURLConnectionDownloadDelegate/connectionDidFinishDownloading(_:destinationURL:)
func (o NSURLConnectionDownloadDelegateObject) ConnectionDidFinishDownloadingDestinationURL(connection INSURLConnection, destinationURL INSURL) {
	objc.Send[struct{}](o.ID, objc.Sel("connectionDidFinishDownloading:destinationURL:"), connection, destinationURL)
}

// Sent to the delegate to deliver progress information for a download of a
// URL asset to a destination file.
//
// connection: The URL connection object downloading the asset.
//
// bytesWritten: The number of bytes written since the last call of this method.
//
// totalBytesWritten: The total number of bytes of the downloading asset that have been written
// to the file.
//
// expectedTotalBytes: The total number of bytes of the URL asset once it is completely downloaded
// and written to a file. This parameter can be zero if the total number of
// bytes is not known.
//
// # Discussion
//
// This method is invoked repeatedly during the download of a URL asset to the
// destination file. The delegate typically uses the values of the three
// “bytes” parameters to update a progress indicator in the
// application’s user interface.
//
// See: https://developer.apple.com/documentation/Foundation/NSURLConnectionDownloadDelegate/connection(_:didWriteData:totalBytesWritten:expectedTotalBytes:)
func (o NSURLConnectionDownloadDelegateObject) ConnectionDidWriteDataTotalBytesWrittenExpectedTotalBytes(connection INSURLConnection, bytesWritten int64, totalBytesWritten int64, expectedTotalBytes int64) {
	objc.Send[struct{}](o.ID, objc.Sel("connection:didWriteData:totalBytesWritten:expectedTotalBytes:"), connection, bytesWritten, totalBytesWritten, expectedTotalBytes)
}

// Sent to the delegate when an URL connection resumes downloading a URL asset
// that was earlier suspended.
//
// connection: The URL connection object downloading the asset.
//
// totalBytesWritten: The total number of bytes of the downloading asset that have been written
// to the destination file.
//
// expectedTotalBytes: The total number of bytes of the URL asset once it is completely downloaded
// and written to a file.
//
// # Discussion
//
// This method is invoked once a suspended download of a URL asset resumes
// downloading. In response, the delegate can display a progress indicator,
// setting the initial value of the indicator to where it was when downloading
// was suspended. After the URL-connection object sends this message, it sends
// one or more [ConnectionDidWriteDataTotalBytesWrittenExpectedTotalBytes] to
// the delegate until the download concludes.
//
// See: https://developer.apple.com/documentation/Foundation/NSURLConnectionDownloadDelegate/connectionDidResumeDownloading(_:totalBytesWritten:expectedTotalBytes:)
func (o NSURLConnectionDownloadDelegateObject) ConnectionDidResumeDownloadingTotalBytesWrittenExpectedTotalBytes(connection INSURLConnection, totalBytesWritten int64, expectedTotalBytes int64) {
	objc.Send[struct{}](o.ID, objc.Sel("connectionDidResumeDownloading:totalBytesWritten:expectedTotalBytes:"), connection, totalBytesWritten, expectedTotalBytes)
}

// Tells the delegate that the connection will send a request for an
// authentication challenge.
//
// connection: The connection sending the message.
//
// challenge: The authentication challenge for which a request is being sent.
//
// # Discussion
//
// This method allows the delegate to make an informed decision about
// connection authentication at once. If the delegate implements this method,
// it has no need to implement
// [ConnectionCanAuthenticateAgainstProtectionSpace] or
// [ConnectionDidReceiveAuthenticationChallenge]. In fact, those other methods
// are not invoked (except on older operating systems, where applicable).
//
// In this method,you must invoke one of the challenge-responder methods
// ([NSURLAuthenticationChallengeSender] protocol):
//
// - [UseCredentialForAuthenticationChallenge] -
// [ContinueWithoutCredentialForAuthenticationChallenge] -
// [CancelAuthenticationChallenge] -
// [PerformDefaultHandlingForAuthenticationChallenge] -
// [RejectProtectionSpaceAndContinueWithChallenge]
//
// You might also want to analyze `challenge` for the authentication scheme
// and the proposed credential before calling a
// [NSURLAuthenticationChallengeSender] method. You should never assume that a
// proposed credential is present. You can either create your own credential
// and respond with that, or you can send the proposed credential back.
// (Because this object is immutable, if you want to change it you must copy
// it and then modify the copy.)
//
// See: https://developer.apple.com/documentation/Foundation/NSURLConnectionDelegate/connection(_:willSendRequestFor:)
func (o NSURLConnectionDownloadDelegateObject) ConnectionWillSendRequestForAuthenticationChallenge(connection INSURLConnection, challenge INSURLAuthenticationChallenge) {
	objc.Send[struct{}](o.ID, objc.Sel("connection:willSendRequestForAuthenticationChallenge:"), connection, challenge)
}

// Sent to determine whether the delegate is able to respond to a protection
// space’s form of authentication.
//
// connection: The connection sending the message.
//
// protectionSpace: The protection space that generates an authentication challenge.
//
// # Return Value
//
// true if the delegate if able to respond to a protection space’s form of
// authentication, otherwise false.
//
// # Discussion
//
// This method is called before [ConnectionDidReceiveAuthenticationChallenge],
// allowing the delegate to inspect a protection space before attempting to
// authenticate against it. By returning true, the delegate indicates that it
// can handle the form of authentication, which it does in the subsequent call
// to [ConnectionDidReceiveAuthenticationChallenge]. If the delegate returns
// false, the system attempts to use the user’s keychain to authenticate. If
// your delegate does not implement this method and the protection space uses
// client certificate authentication or server trust authentication, the
// system behaves as if you returned false. The system behaves as if you
// returned true for all other authentication methods.
//
// See: https://developer.apple.com/documentation/Foundation/NSURLConnectionDelegate/connection(_:canAuthenticateAgainstProtectionSpace:)
func (o NSURLConnectionDownloadDelegateObject) ConnectionCanAuthenticateAgainstProtectionSpace(connection INSURLConnection, protectionSpace INSURLProtectionSpace) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("connection:canAuthenticateAgainstProtectionSpace:"), connection, protectionSpace)
	return rv
}

// Sent when a connection cancels an authentication challenge.
//
// connection: The connection sending the message.
//
// challenge: The challenge that was canceled.
//
// See: https://developer.apple.com/documentation/Foundation/NSURLConnectionDelegate/connection(_:didCancel:)
func (o NSURLConnectionDownloadDelegateObject) ConnectionDidCancelAuthenticationChallenge(connection INSURLConnection, challenge INSURLAuthenticationChallenge) {
	objc.Send[struct{}](o.ID, objc.Sel("connection:didCancelAuthenticationChallenge:"), connection, challenge)
}

// Sent when a connection must authenticate a challenge in order to download
// its request.
//
// connection: The connection sending the message.
//
// challenge: The challenge that `connection` must authenticate in order to download its
// request.
//
// # Discussion
//
// This method gives the delegate the opportunity to determine the course of
// action taken for the challenge: provide credentials, continue without
// providing credentials, or cancel the authentication challenge and the
// download.
//
// The delegate can determine the number of previous authentication challenges
// by sending the message [NSURLAuthenticationChallenge.PreviousFailureCount]
// to `challenge`.
//
// If the previous failure count is 0 and the value returned by
// [NSURLAuthenticationChallenge.ProposedCredential] is `nil`, the delegate
// can create a new NSURLCredential object, providing information specific to
// the type of credential, and send a
// [UseCredentialForAuthenticationChallenge] message to `[challenge sender]`,
// passing the credential and `challenge` as parameters. If
// [NSURLAuthenticationChallenge.ProposedCredential] is not `nil`, the value
// is a credential from the URL or the shared credential storage that can be
// provided to the user as feedback.
//
// The delegate may decide to abandon further attempts at authentication at
// any time by sending `[challenge sender]` a
// [ContinueWithoutCredentialForAuthenticationChallenge] or a
// [CancelAuthenticationChallenge] message. The specific action is
// implementation dependent.
//
// If the delegate implements this method, the download will suspend until
// `[challenge sender]` is sent one of the following messages:
// [UseCredentialForAuthenticationChallenge],
// [ContinueWithoutCredentialForAuthenticationChallenge] or
// [CancelAuthenticationChallenge].
//
// If the delegate does not implement this method the default implementation
// is used. If a valid credential for the request is provided as part of the
// URL, or is available from the NSURLCredentialStorage the `[challenge
// sender]` is sent a [UseCredentialForAuthenticationChallenge] with the
// credential. If the challenge has no credential or the credentials fail to
// authorize access, then
// [ContinueWithoutCredentialForAuthenticationChallenge] is sent to
// `[challenge sender]` instead.
//
// See: https://developer.apple.com/documentation/Foundation/NSURLConnectionDelegate/connection(_:didReceive:)
func (o NSURLConnectionDownloadDelegateObject) ConnectionDidReceiveAuthenticationChallenge(connection INSURLConnection, challenge INSURLAuthenticationChallenge) {
	objc.Send[struct{}](o.ID, objc.Sel("connection:didReceiveAuthenticationChallenge:"), connection, challenge)
}

// Sent to determine whether the URL loader should use the credential storage
// for authenticating the connection.
//
// connection: The connection sending the message.
//
// # Discussion
//
// This method is called before any attempt to authenticate is made.
//
// If you return false, the connection does not consult the credential storage
// automatically, and does not store credentials. However, in your
// connection:didReceiveAuthenticationChallenge: method, you can consult the
// credential storage yourself and store credentials yourself, as needed.
//
// Not implementing this method is the same as returning true.
//
// See: https://developer.apple.com/documentation/Foundation/NSURLConnectionDelegate/connectionShouldUseCredentialStorage(_:)
func (o NSURLConnectionDownloadDelegateObject) ConnectionShouldUseCredentialStorage(connection INSURLConnection) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("connectionShouldUseCredentialStorage:"), connection)
	return rv
}

// Sent when a connection fails to load its request successfully.
//
// connection: The connection sending the message.
//
// error: An error object containing details of why the connection failed to load the
// request successfully.
//
// # Discussion
//
// Once the delegate receives this message, it will receive no further
// messages for `connection`.
//
// See: https://developer.apple.com/documentation/Foundation/NSURLConnectionDelegate/connection(_:didFailWithError:)
func (o NSURLConnectionDownloadDelegateObject) ConnectionDidFailWithError(connection INSURLConnection, error_ INSError) {
	objc.Send[struct{}](o.ID, objc.Sel("connection:didFailWithError:"), connection, error_)
}

// NSURLConnectionDownloadDelegateConfig holds optional typed callbacks for [NSURLConnectionDownloadDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/foundation/nsurlconnectiondownloaddelegate
type NSURLConnectionDownloadDelegateConfig struct {

	// Managing Downloads of URL Assets
	// ConnectionDidWriteDataTotalBytesWrittenExpectedTotalBytes — Sent to the delegate to deliver progress information for a download of a URL asset to a destination file.
	ConnectionDidWriteDataTotalBytesWrittenExpectedTotalBytes func(connection NSURLConnection, bytesWritten int64, totalBytesWritten int64, expectedTotalBytes int64)
	// ConnectionDidResumeDownloadingTotalBytesWrittenExpectedTotalBytes — Sent to the delegate when an URL connection resumes downloading a URL asset that was earlier suspended.
	ConnectionDidResumeDownloadingTotalBytesWrittenExpectedTotalBytes func(connection NSURLConnection, totalBytesWritten int64, expectedTotalBytes int64)
	// ConnectionDidFinishDownloadingDestinationURL — Sent to the delegate when the URL connection has successfully downloaded the URL asset to a destination file.
	ConnectionDidFinishDownloadingDestinationURL func(connection NSURLConnection, destinationURL objectivec.Object)
}

// NewNSURLConnectionDownloadDelegate creates an Objective-C object implementing the [NSURLConnectionDownloadDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [NSURLConnectionDownloadDelegateObject] satisfies the [NSURLConnectionDownloadDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/foundation/nsurlconnectiondownloaddelegate
func NewNSURLConnectionDownloadDelegate(config NSURLConnectionDownloadDelegateConfig) NSURLConnectionDownloadDelegateObject {
	instance, err := delegateClassNSURLConnectionDownloadDelegate.New(&config, []bool{
		config.ConnectionDidFinishDownloadingDestinationURL != nil,
		config.ConnectionDidWriteDataTotalBytesWrittenExpectedTotalBytes != nil,
		config.ConnectionDidResumeDownloadingTotalBytesWrittenExpectedTotalBytes != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewNSURLConnectionDownloadDelegate: %v", err))
	}
	return NSURLConnectionDownloadDelegateObjectFromID(instance)
}

// delegateClassNSURLConnectionDownloadDelegate holds the Objective-C classes behind
// [NewNSURLConnectionDownloadDelegate]. Its methods are shared by every object and find the
// object's [NSURLConnectionDownloadDelegateConfig] with [objc.DelegateConfig].
var delegateClassNSURLConnectionDownloadDelegate = objc.NewDelegateClass("NSURLConnectionDownloadDelegate",
	objc.DelegateMethod{
		Selector: "connectionDidFinishDownloading:destinationURL:",
		Fn: func(self objc.ID, _cmd objc.SEL, connectionID objc.ID, destinationURLID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSURLConnectionDownloadDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ConnectionDidFinishDownloadingDestinationURL == nil {
				return
			}
			fn := _delegateConfig.ConnectionDidFinishDownloadingDestinationURL
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSURLConnectionDownloadDelegate", "connectionDidFinishDownloading:destinationURL:")
				}
			}()
			connection := NSURLConnectionFromID(connectionID)
			destinationURL := objectivec.ObjectFromID(destinationURLID)
			fn(connection, destinationURL)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "connection:didWriteData:totalBytesWritten:expectedTotalBytes:",
		Fn: func(self objc.ID, _cmd objc.SEL, connectionID objc.ID, bytesWritten int64, totalBytesWritten int64, expectedTotalBytes int64) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSURLConnectionDownloadDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ConnectionDidWriteDataTotalBytesWrittenExpectedTotalBytes == nil {
				return
			}
			fn := _delegateConfig.ConnectionDidWriteDataTotalBytesWrittenExpectedTotalBytes
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSURLConnectionDownloadDelegate", "connection:didWriteData:totalBytesWritten:expectedTotalBytes:")
				}
			}()
			connection := NSURLConnectionFromID(connectionID)
			fn(connection, bytesWritten, totalBytesWritten, expectedTotalBytes)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "connectionDidResumeDownloading:totalBytesWritten:expectedTotalBytes:",
		Fn: func(self objc.ID, _cmd objc.SEL, connectionID objc.ID, totalBytesWritten int64, expectedTotalBytes int64) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSURLConnectionDownloadDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ConnectionDidResumeDownloadingTotalBytesWrittenExpectedTotalBytes == nil {
				return
			}
			fn := _delegateConfig.ConnectionDidResumeDownloadingTotalBytesWrittenExpectedTotalBytes
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSURLConnectionDownloadDelegate", "connectionDidResumeDownloading:totalBytesWritten:expectedTotalBytes:")
				}
			}()
			connection := NSURLConnectionFromID(connectionID)
			fn(connection, totalBytesWritten, expectedTotalBytes)
			_delegateDone = true
		},
	},
)
