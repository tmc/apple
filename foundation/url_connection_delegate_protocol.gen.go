// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A protocol that delegates of a URL connection implement to receive status about and provide feedback to the connection object.
//
// See: https://developer.apple.com/documentation/Foundation/NSURLConnectionDelegate
type NSURLConnectionDelegate interface {
	objectivec.IObject
}

// NSURLConnectionDelegateObject wraps an existing Objective-C object that conforms to the NSURLConnectionDelegate protocol.
type NSURLConnectionDelegateObject struct {
	objectivec.Object
}

func (o NSURLConnectionDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSURLConnectionDelegateObjectFromID constructs a [NSURLConnectionDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSURLConnectionDelegateObjectFromID(id objc.ID) NSURLConnectionDelegateObject {
	return NSURLConnectionDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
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
func (o NSURLConnectionDelegateObject) ConnectionWillSendRequestForAuthenticationChallenge(connection INSURLConnection, challenge INSURLAuthenticationChallenge) {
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
func (o NSURLConnectionDelegateObject) ConnectionCanAuthenticateAgainstProtectionSpace(connection INSURLConnection, protectionSpace INSURLProtectionSpace) bool {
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
func (o NSURLConnectionDelegateObject) ConnectionDidCancelAuthenticationChallenge(connection INSURLConnection, challenge INSURLAuthenticationChallenge) {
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
func (o NSURLConnectionDelegateObject) ConnectionDidReceiveAuthenticationChallenge(connection INSURLConnection, challenge INSURLAuthenticationChallenge) {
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
func (o NSURLConnectionDelegateObject) ConnectionShouldUseCredentialStorage(connection INSURLConnection) bool {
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
func (o NSURLConnectionDelegateObject) ConnectionDidFailWithError(connection INSURLConnection, error_ INSError) {
	objc.Send[struct{}](o.ID, objc.Sel("connection:didFailWithError:"), connection, error_)
}

// NSURLConnectionDelegateConfig holds optional typed callbacks for [NSURLConnectionDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/foundation/nsurlconnectiondelegate
type NSURLConnectionDelegateConfig struct {

	// Connection Authentication
	// ConnectionCanAuthenticateAgainstProtectionSpace — Sent to determine whether the delegate is able to respond to a protection space’s form of authentication.
	ConnectionCanAuthenticateAgainstProtectionSpace func(connection NSURLConnection, protectionSpace NSURLProtectionSpace) bool
	// ConnectionShouldUseCredentialStorage — Sent to determine whether the URL loader should use the credential storage for authenticating the connection.
	ConnectionShouldUseCredentialStorage func(connection NSURLConnection) bool

	// Connection Completion
	// ConnectionDidFailWithError — Sent when a connection fails to load its request successfully.
	ConnectionDidFailWithError func(connection NSURLConnection, error_ objectivec.Object)

	// Other Methods
	// ConnectionWillSendRequestForAuthenticationChallenge — Tells the delegate that the connection will send a request for an authentication challenge.
	ConnectionWillSendRequestForAuthenticationChallenge func(connection NSURLConnection, challenge NSURLAuthenticationChallenge)
	// ConnectionDidCancelAuthenticationChallenge — Sent when a connection cancels an authentication challenge.
	ConnectionDidCancelAuthenticationChallenge func(connection NSURLConnection, challenge NSURLAuthenticationChallenge)
	// ConnectionDidReceiveAuthenticationChallenge — Sent when a connection must authenticate a challenge in order to download its request.
	ConnectionDidReceiveAuthenticationChallenge func(connection NSURLConnection, challenge NSURLAuthenticationChallenge)
}

// NewNSURLConnectionDelegate creates an Objective-C object implementing the [NSURLConnectionDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [NSURLConnectionDelegateObject] satisfies the [NSURLConnectionDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/foundation/nsurlconnectiondelegate
func NewNSURLConnectionDelegate(config NSURLConnectionDelegateConfig) NSURLConnectionDelegateObject {
	instance, err := delegateClassNSURLConnectionDelegate.New(&config, []bool{
		config.ConnectionWillSendRequestForAuthenticationChallenge != nil,
		config.ConnectionCanAuthenticateAgainstProtectionSpace != nil,
		config.ConnectionDidCancelAuthenticationChallenge != nil,
		config.ConnectionDidReceiveAuthenticationChallenge != nil,
		config.ConnectionShouldUseCredentialStorage != nil,
		config.ConnectionDidFailWithError != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewNSURLConnectionDelegate: %v", err))
	}
	return NSURLConnectionDelegateObjectFromID(instance)
}

// delegateClassNSURLConnectionDelegate holds the Objective-C classes behind
// [NewNSURLConnectionDelegate]. Its methods are shared by every object and find the
// object's [NSURLConnectionDelegateConfig] with [objc.DelegateConfig].
var delegateClassNSURLConnectionDelegate = objc.NewDelegateClass("NSURLConnectionDelegate",
	objc.DelegateMethod{
		Selector: "connection:willSendRequestForAuthenticationChallenge:",
		Fn: func(self objc.ID, _cmd objc.SEL, connectionID objc.ID, challengeID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSURLConnectionDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ConnectionWillSendRequestForAuthenticationChallenge == nil {
				return
			}
			fn := _delegateConfig.ConnectionWillSendRequestForAuthenticationChallenge
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSURLConnectionDelegate", "connection:willSendRequestForAuthenticationChallenge:")
				}
			}()
			connection := NSURLConnectionFromID(connectionID)
			challenge := NSURLAuthenticationChallengeFromID(challengeID)
			fn(connection, challenge)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "connection:canAuthenticateAgainstProtectionSpace:",
		Fn: func(self objc.ID, _cmd objc.SEL, connectionID objc.ID, protectionSpaceID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSURLConnectionDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ConnectionCanAuthenticateAgainstProtectionSpace == nil {
				return
			}
			fn := _delegateConfig.ConnectionCanAuthenticateAgainstProtectionSpace
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSURLConnectionDelegate", "connection:canAuthenticateAgainstProtectionSpace:")
				}
			}()
			connection := NSURLConnectionFromID(connectionID)
			protectionSpace := NSURLProtectionSpaceFromID(protectionSpaceID)
			_delegateResult = fn(connection, protectionSpace)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "connection:didCancelAuthenticationChallenge:",
		Fn: func(self objc.ID, _cmd objc.SEL, connectionID objc.ID, challengeID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSURLConnectionDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ConnectionDidCancelAuthenticationChallenge == nil {
				return
			}
			fn := _delegateConfig.ConnectionDidCancelAuthenticationChallenge
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSURLConnectionDelegate", "connection:didCancelAuthenticationChallenge:")
				}
			}()
			connection := NSURLConnectionFromID(connectionID)
			challenge := NSURLAuthenticationChallengeFromID(challengeID)
			fn(connection, challenge)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "connection:didReceiveAuthenticationChallenge:",
		Fn: func(self objc.ID, _cmd objc.SEL, connectionID objc.ID, challengeID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSURLConnectionDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ConnectionDidReceiveAuthenticationChallenge == nil {
				return
			}
			fn := _delegateConfig.ConnectionDidReceiveAuthenticationChallenge
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSURLConnectionDelegate", "connection:didReceiveAuthenticationChallenge:")
				}
			}()
			connection := NSURLConnectionFromID(connectionID)
			challenge := NSURLAuthenticationChallengeFromID(challengeID)
			fn(connection, challenge)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "connectionShouldUseCredentialStorage:",
		Fn: func(self objc.ID, _cmd objc.SEL, connectionID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSURLConnectionDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ConnectionShouldUseCredentialStorage == nil {
				return
			}
			fn := _delegateConfig.ConnectionShouldUseCredentialStorage
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSURLConnectionDelegate", "connectionShouldUseCredentialStorage:")
				}
			}()
			connection := NSURLConnectionFromID(connectionID)
			_delegateResult = fn(connection)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "connection:didFailWithError:",
		Fn: func(self objc.ID, _cmd objc.SEL, connectionID objc.ID, error_ID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSURLConnectionDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ConnectionDidFailWithError == nil {
				return
			}
			fn := _delegateConfig.ConnectionDidFailWithError
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSURLConnectionDelegate", "connection:didFailWithError:")
				}
			}()
			connection := NSURLConnectionFromID(connectionID)
			error_ := objectivec.ObjectFromID(error_ID)
			fn(connection, error_)
			_delegateDone = true
		},
	},
)
