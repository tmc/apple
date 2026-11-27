//go:build ios

// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"fmt"
)

// See: https://developer.apple.com/documentation/Foundation/URLSessionConfiguration/MultipathServiceType-swift.enum
type NSURLSessionMultipathServiceType int

const (
	// NSURLSessionMultipathServiceTypeAggregate: A service that aggregates the capacities of other Multipath options in an attempt to increase throughput and minimize latency.
	NSURLSessionMultipathServiceTypeAggregate NSURLSessionMultipathServiceType = 3
	// NSURLSessionMultipathServiceTypeHandover: A Multipath TCP service that provides seamless handover between Wi-Fi and cellular in order to preserve the connection.
	NSURLSessionMultipathServiceTypeHandover NSURLSessionMultipathServiceType = 1
	// NSURLSessionMultipathServiceTypeInteractive: A service whereby Multipath TCP attempts to use the lowest-latency interface.
	NSURLSessionMultipathServiceTypeInteractive NSURLSessionMultipathServiceType = 2
	// NSURLSessionMultipathServiceTypeNone: The default service type indicating that Multipath TCP should not be used.
	NSURLSessionMultipathServiceTypeNone NSURLSessionMultipathServiceType = 0
)

func (e NSURLSessionMultipathServiceType) String() string {
	switch e {
	case NSURLSessionMultipathServiceTypeAggregate:
		return "NSURLSessionMultipathServiceTypeAggregate"
	case NSURLSessionMultipathServiceTypeHandover:
		return "NSURLSessionMultipathServiceTypeHandover"
	case NSURLSessionMultipathServiceTypeInteractive:
		return "NSURLSessionMultipathServiceTypeInteractive"
	case NSURLSessionMultipathServiceTypeNone:
		return "NSURLSessionMultipathServiceTypeNone"
	default:
		return fmt.Sprintf("NSURLSessionMultipathServiceType(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/Foundation/NSItemProvider/PreferredPresentationStyle-swift.enum
type UIPreferredPresentationStyle int

const ()
