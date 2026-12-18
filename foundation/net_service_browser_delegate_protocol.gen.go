// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// The interface a net service browser uses to inform a delegate about the state of service discovery.
//
// See: https://developer.apple.com/documentation/Foundation/NetServiceBrowserDelegate
type NSNetServiceBrowserDelegate interface {
	objectivec.IObject
}

// NSNetServiceBrowserDelegateObject wraps an existing Objective-C object that conforms to the NSNetServiceBrowserDelegate protocol.
type NSNetServiceBrowserDelegateObject struct {
	objectivec.Object
}

func (o NSNetServiceBrowserDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSNetServiceBrowserDelegateObjectFromID constructs a [NSNetServiceBrowserDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSNetServiceBrowserDelegateObjectFromID(id objc.ID) NSNetServiceBrowserDelegateObject {
	return NSNetServiceBrowserDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Tells the delegate the sender found a domain.
//
// browser: Sender of this delegate message.
//
// domainString: Name of the domain found by `netServiceBrowser`.
//
// moreComing: true when `netServiceBrowser` is waiting for additional domains. false when
// there are no additional domains.
//
// # Discussion
//
// The delegate uses this message to compile a list of available domains. It
// should wait until `moreDomainsComing` is false to do a bulk update of user
// interface elements.
//
// See: https://developer.apple.com/documentation/Foundation/NetServiceBrowserDelegate/netServiceBrowser(_:didFindDomain:moreComing:)
func (o NSNetServiceBrowserDelegateObject) NetServiceBrowserDidFindDomainMoreComing(browser INSNetServiceBrowser, domainString string, moreComing bool) {
	objc.Send[struct{}](o.ID, objc.Sel("netServiceBrowser:didFindDomain:moreComing:"), browser, objc.String(domainString), moreComing)
}

// Tells the delegate the a domain has disappeared or has become unavailable.
//
// browser: Sender of this delegate message.
//
// domainString: Name of the domain that became unavailable.
//
// moreComing: true when `netServiceBrowser` is waiting for additional domains. false when
// there are no additional domains.
//
// # Discussion
//
// The delegate uses this message to compile a list of unavailable domains. It
// should wait until `moreDomainsComing` is false to do a bulk update of user
// interface elements.
//
// See: https://developer.apple.com/documentation/Foundation/NetServiceBrowserDelegate/netServiceBrowser(_:didRemoveDomain:moreComing:)
func (o NSNetServiceBrowserDelegateObject) NetServiceBrowserDidRemoveDomainMoreComing(browser INSNetServiceBrowser, domainString string, moreComing bool) {
	objc.Send[struct{}](o.ID, objc.Sel("netServiceBrowser:didRemoveDomain:moreComing:"), browser, objc.String(domainString), moreComing)
}

// Tells the delegate the sender found a service.
//
// browser: Sender of this delegate message.
//
// service: Network service found by `netServiceBrowser`. The delegate can use this
// object to connect to and use the service.
//
// moreComing: true when `netServiceBrowser` is waiting for additional services. false
// when there are no additional services.
//
// # Discussion
//
// The delegate uses this message to compile a list of available services. It
// should wait until `moreServicesComing` is false to do a bulk update of user
// interface elements.
//
// # Special Considerations
//
// If the delegate chooses to resolve `netService`, it should retain
// `netService` and set itself as that service’s delegate. The delegate
// should, therefore, release that service when it receives the
// [NetServiceDidResolveAddress] or [NetServiceDidNotResolve] delegate
// messages of the [NSNetService] class.
//
// See: https://developer.apple.com/documentation/Foundation/NetServiceBrowserDelegate/netServiceBrowser(_:didFind:moreComing:)
func (o NSNetServiceBrowserDelegateObject) NetServiceBrowserDidFindServiceMoreComing(browser INSNetServiceBrowser, service INSNetService, moreComing bool) {
	objc.Send[struct{}](o.ID, objc.Sel("netServiceBrowser:didFindService:moreComing:"), browser, service, moreComing)
}

// Tells the delegate a service has disappeared or has become unavailable.
//
// browser: Sender of this delegate message.
//
// service: Network service that has become unavailable.
//
// moreComing: true when `netServiceBrowser` is waiting for additional services. false
// when there are no additional services.
//
// # Discussion
//
// The delegate uses this message to compile a list of unavailable services.
// It should wait until `moreServicesComing` is false to do a bulk update of
// user interface elements.
//
// See: https://developer.apple.com/documentation/Foundation/NetServiceBrowserDelegate/netServiceBrowser(_:didRemove:moreComing:)
func (o NSNetServiceBrowserDelegateObject) NetServiceBrowserDidRemoveServiceMoreComing(browser INSNetServiceBrowser, service INSNetService, moreComing bool) {
	objc.Send[struct{}](o.ID, objc.Sel("netServiceBrowser:didRemoveService:moreComing:"), browser, service, moreComing)
}

// Tells the delegate that a search is commencing.
//
// browser: Sender of this delegate message.
//
// # Discussion
//
// This message is sent to the delegate only if the underlying network layer
// is ready to begin a search. The delegate can use this notification to
// prepare its data structures to receive data.
//
// See: https://developer.apple.com/documentation/Foundation/NetServiceBrowserDelegate/netServiceBrowserWillSearch(_:)
func (o NSNetServiceBrowserDelegateObject) NetServiceBrowserWillSearch(browser INSNetServiceBrowser) {
	objc.Send[struct{}](o.ID, objc.Sel("netServiceBrowserWillSearch:"), browser)
}

// Tells the delegate that a search was not successful.
//
// browser: Sender of this delegate message.
//
// errorDict: Dictionary with the reasons the search was unsuccessful. Use the dictionary
// keys [errorCode] and [errorDomain] to retrieve the error information from
// the dictionary.
//
// See: https://developer.apple.com/documentation/Foundation/NetServiceBrowserDelegate/netServiceBrowser(_:didNotSearch:)
//
// [errorCode]: https://developer.apple.com/documentation/Foundation/NetService/errorCode-swift.type.property
// [errorDomain]: https://developer.apple.com/documentation/Foundation/NetService/errorDomain
func (o NSNetServiceBrowserDelegateObject) NetServiceBrowserDidNotSearch(browser INSNetServiceBrowser, errorDict INSDictionary) {
	objc.Send[struct{}](o.ID, objc.Sel("netServiceBrowser:didNotSearch:"), browser, errorDict)
}

// Tells the delegate that a search was stopped.
//
// browser: Sender of this delegate message.
//
// # Discussion
//
// When `netServiceBrowser` receives a [stop()] message from its client,
// `netServiceBrowser` sends a “ message to its delegate. The delegate then
// performs any necessary cleanup.
//
// See: https://developer.apple.com/documentation/Foundation/NetServiceBrowserDelegate/netServiceBrowserDidStopSearch(_:)
//
// [stop()]: https://developer.apple.com/documentation/Foundation/NetServiceBrowser/stop()
func (o NSNetServiceBrowserDelegateObject) NetServiceBrowserDidStopSearch(browser INSNetServiceBrowser) {
	objc.Send[struct{}](o.ID, objc.Sel("netServiceBrowserDidStopSearch:"), browser)
}

// NSNetServiceBrowserDelegateConfig holds optional typed callbacks for [NSNetServiceBrowserDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/foundation/nsnetservicebrowserdelegate
type NSNetServiceBrowserDelegateConfig struct {

	// Using Network Service Browsers
	// NetServiceBrowserWillSearch — Tells the delegate that a search is commencing.
	NetServiceBrowserWillSearch func(browser NSNetServiceBrowser)
	// NetServiceBrowserDidStopSearch — Tells the delegate that a search was stopped.
	NetServiceBrowserDidStopSearch func(browser NSNetServiceBrowser)

	// Other Methods
	// NetServiceBrowserDidFindServiceMoreComing — Tells the delegate the sender found a service.
	NetServiceBrowserDidFindServiceMoreComing func(browser NSNetServiceBrowser, service NSNetService, moreComing bool)
	// NetServiceBrowserDidRemoveServiceMoreComing — Tells the delegate a service has disappeared or has become unavailable.
	NetServiceBrowserDidRemoveServiceMoreComing func(browser NSNetServiceBrowser, service NSNetService, moreComing bool)
}

// NewNSNetServiceBrowserDelegate creates an Objective-C object implementing the [NSNetServiceBrowserDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [NSNetServiceBrowserDelegateObject] satisfies the [NSNetServiceBrowserDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/foundation/nsnetservicebrowserdelegate
func NewNSNetServiceBrowserDelegate(config NSNetServiceBrowserDelegateConfig) NSNetServiceBrowserDelegateObject {
	instance, err := delegateClassNSNetServiceBrowserDelegate.New(&config, []bool{
		config.NetServiceBrowserDidFindServiceMoreComing != nil,
		config.NetServiceBrowserDidRemoveServiceMoreComing != nil,
		config.NetServiceBrowserWillSearch != nil,
		config.NetServiceBrowserDidStopSearch != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewNSNetServiceBrowserDelegate: %v", err))
	}
	return NSNetServiceBrowserDelegateObjectFromID(instance)
}

// delegateClassNSNetServiceBrowserDelegate holds the Objective-C classes behind
// [NewNSNetServiceBrowserDelegate]. Its methods are shared by every object and find the
// object's [NSNetServiceBrowserDelegateConfig] with [objc.DelegateConfig].
var delegateClassNSNetServiceBrowserDelegate = objc.NewDelegateClass("NSNetServiceBrowserDelegate",
	objc.DelegateMethod{
		Selector: "netServiceBrowser:didFindService:moreComing:",
		Fn: func(self objc.ID, _cmd objc.SEL, browserID objc.ID, serviceID objc.ID, moreComing bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSNetServiceBrowserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.NetServiceBrowserDidFindServiceMoreComing == nil {
				return
			}
			fn := _delegateConfig.NetServiceBrowserDidFindServiceMoreComing
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSNetServiceBrowserDelegate", "netServiceBrowser:didFindService:moreComing:")
				}
			}()
			browser := NSNetServiceBrowserFromID(browserID)
			service := NSNetServiceFromID(serviceID)
			fn(browser, service, moreComing)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "netServiceBrowser:didRemoveService:moreComing:",
		Fn: func(self objc.ID, _cmd objc.SEL, browserID objc.ID, serviceID objc.ID, moreComing bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSNetServiceBrowserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.NetServiceBrowserDidRemoveServiceMoreComing == nil {
				return
			}
			fn := _delegateConfig.NetServiceBrowserDidRemoveServiceMoreComing
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSNetServiceBrowserDelegate", "netServiceBrowser:didRemoveService:moreComing:")
				}
			}()
			browser := NSNetServiceBrowserFromID(browserID)
			service := NSNetServiceFromID(serviceID)
			fn(browser, service, moreComing)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "netServiceBrowserWillSearch:",
		Fn: func(self objc.ID, _cmd objc.SEL, browserID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSNetServiceBrowserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.NetServiceBrowserWillSearch == nil {
				return
			}
			fn := _delegateConfig.NetServiceBrowserWillSearch
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSNetServiceBrowserDelegate", "netServiceBrowserWillSearch:")
				}
			}()
			browser := NSNetServiceBrowserFromID(browserID)
			fn(browser)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "netServiceBrowserDidStopSearch:",
		Fn: func(self objc.ID, _cmd objc.SEL, browserID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSNetServiceBrowserDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.NetServiceBrowserDidStopSearch == nil {
				return
			}
			fn := _delegateConfig.NetServiceBrowserDidStopSearch
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSNetServiceBrowserDelegate", "netServiceBrowserDidStopSearch:")
				}
			}()
			browser := NSNetServiceBrowserFromID(browserID)
			fn(browser)
			_delegateDone = true
		},
	},
)
