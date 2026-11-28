// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [NSMutableURLRequest] class.
var (
	_NSMutableURLRequestClass     NSMutableURLRequestClass
	_NSMutableURLRequestClassOnce sync.Once
)

func getNSMutableURLRequestClass() NSMutableURLRequestClass {
	_NSMutableURLRequestClassOnce.Do(func() {
		_NSMutableURLRequestClass = NSMutableURLRequestClass{class: objc.GetClass("NSMutableURLRequest")}
	})
	return _NSMutableURLRequestClass
}

// GetNSMutableURLRequestClass returns the class object for NSMutableURLRequest.
func GetNSMutableURLRequestClass() NSMutableURLRequestClass {
	return getNSMutableURLRequestClass()
}

type NSMutableURLRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSMutableURLRequestClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSMutableURLRequestClass) Alloc() NSMutableURLRequest {
	rv := objc.Send[NSMutableURLRequest](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// A mutable URL load request that is independent of protocol or URL scheme.
//
// # Overview
//
// In Swift, this object bridges to [NSURLRequest] and you use when you need
// reference semantics or other Foundation-specific behavior.
//
// [NSMutableURLRequest] is a subclass of [NSURLRequest] that allows you to
// change the request’s properties.
//
// [NSMutableURLRequest] only represents information about the request. Use
// other classes, such as [NSURLSession], to send the request to a server. See
// [Fetching website data into memory] and [Uploading data to a website] for
// an introduction to these techniques.
//
// Classes that create a network operation based on a request make a deep copy
// of that request. Thus, changing the request after creating a network
// operation has no effect on the ongoing operation. For example, if you use
// [NSURLSession.DataTaskWithRequestCompletionHandler] to create a data task
// from a request, and then later change the request, the data task continues
// using the original request.
//
// # Working with a cache policy
//
//   - [NSMutableURLRequest.SetCachePolicy]: The request’s cache policy.
//
// # Accessing request components
//
//   - [NSMutableURLRequest.SetHTTPMethod]: The HTTP request method.
//   - [NSMutableURLRequest.SetURL]: The URL being requested.
//   - [NSMutableURLRequest.SetHTTPBody]: The request body.
//   - [NSMutableURLRequest.SetHTTPBodyStream]: The request body as an input stream.
//   - [NSMutableURLRequest.SetMainDocumentURL]: The main document URL.
//
// # Accessing header fields
//
//   - [NSMutableURLRequest.SetAllHTTPHeaderFields]: A dictionary containing all of the HTTP header fields for a request.
//   - [NSMutableURLRequest.AddValueForHTTPHeaderField]: Adds a value to the header field.
//   - [NSMutableURLRequest.SetValueForHTTPHeaderField]: Sets a value for the header field.
//
// # Controlling request behavior
//
//   - [NSMutableURLRequest.SetTimeoutInterval]: The request’s timeout interval, in seconds.
//   - [NSMutableURLRequest.SetHTTPShouldHandleCookies]: A Boolean value that indicates whether the request should use the default cookie handling for the request.
//   - [NSMutableURLRequest.SetHTTPShouldUsePipelining]: A Boolean value that indicates whether the request can continue transmitting data before receiving a response from an earlier transmission.
//   - [NSMutableURLRequest.SetAllowsCellularAccess]: A Boolean value that indicates whether a connection can use the device’s cellular network (if present).
//
// # Supporting limited modes
//
//   - [NSMutableURLRequest.SetAllowsConstrainedNetworkAccess]: A Boolean value that indicates whether connections may use the network when the user has specified Low Data Mode.
//   - [NSMutableURLRequest.SetAllowsExpensiveNetworkAccess]: A Boolean value that indicates whether connections may use a network interface that the system considers expensive.
//
// # Accessing the service type
//
//   - [NSMutableURLRequest.SetNetworkServiceType]: The network service type of the connection.
//
// # Indicating the source of the request
//
//   - [NSMutableURLRequest.SetAttribution]: The entity that initiates the network request.
//
// # Instance Properties
//
//   - [NSMutableURLRequest.SetAllowsPersistentDNS]
//   - [NSMutableURLRequest.SetAllowsUltraConstrainedNetworkAccess]
//   - [NSMutableURLRequest.SetAssumesHTTP3Capable]
//   - [NSMutableURLRequest.SetCookiePartitionIdentifier]
//   - [NSMutableURLRequest.SetRequiresDNSSECValidation]
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableURLRequest
//
// [Fetching website data into memory]: https://developer.apple.com/documentation/Foundation/fetching-website-data-into-memory
// [Uploading data to a website]: https://developer.apple.com/documentation/Foundation/uploading-data-to-a-website
type NSMutableURLRequest struct {
	NSURLRequest
}

// NSMutableURLRequestFromID constructs a [NSMutableURLRequest] from an objc.ID.
//
// A mutable URL load request that is independent of protocol or URL scheme.
func NSMutableURLRequestFromID(id objc.ID) NSMutableURLRequest {
	return NSMutableURLRequest{NSURLRequest: NSURLRequestFromID(id)}
}

// NOTE: NSMutableURLRequest adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [NSMutableURLRequest] class.
//
// # Working with a cache policy
//
//   - [INSMutableURLRequest.SetCachePolicy]: The request’s cache policy.
//
// # Accessing request components
//
//   - [INSMutableURLRequest.SetHTTPMethod]: The HTTP request method.
//   - [INSMutableURLRequest.SetURL]: The URL being requested.
//   - [INSMutableURLRequest.SetHTTPBody]: The request body.
//   - [INSMutableURLRequest.SetHTTPBodyStream]: The request body as an input stream.
//   - [INSMutableURLRequest.SetMainDocumentURL]: The main document URL.
//
// # Accessing header fields
//
//   - [INSMutableURLRequest.SetAllHTTPHeaderFields]: A dictionary containing all of the HTTP header fields for a request.
//   - [INSMutableURLRequest.AddValueForHTTPHeaderField]: Adds a value to the header field.
//   - [INSMutableURLRequest.SetValueForHTTPHeaderField]: Sets a value for the header field.
//
// # Controlling request behavior
//
//   - [INSMutableURLRequest.SetTimeoutInterval]: The request’s timeout interval, in seconds.
//   - [INSMutableURLRequest.SetHTTPShouldHandleCookies]: A Boolean value that indicates whether the request should use the default cookie handling for the request.
//   - [INSMutableURLRequest.SetHTTPShouldUsePipelining]: A Boolean value that indicates whether the request can continue transmitting data before receiving a response from an earlier transmission.
//   - [INSMutableURLRequest.SetAllowsCellularAccess]: A Boolean value that indicates whether a connection can use the device’s cellular network (if present).
//
// # Supporting limited modes
//
//   - [INSMutableURLRequest.SetAllowsConstrainedNetworkAccess]: A Boolean value that indicates whether connections may use the network when the user has specified Low Data Mode.
//   - [INSMutableURLRequest.SetAllowsExpensiveNetworkAccess]: A Boolean value that indicates whether connections may use a network interface that the system considers expensive.
//
// # Accessing the service type
//
//   - [INSMutableURLRequest.SetNetworkServiceType]: The network service type of the connection.
//
// # Indicating the source of the request
//
//   - [INSMutableURLRequest.SetAttribution]: The entity that initiates the network request.
//
// # Instance Properties
//
//   - [INSMutableURLRequest.SetAllowsPersistentDNS]
//   - [INSMutableURLRequest.SetAllowsUltraConstrainedNetworkAccess]
//   - [INSMutableURLRequest.SetAssumesHTTP3Capable]
//   - [INSMutableURLRequest.SetCookiePartitionIdentifier]
//   - [INSMutableURLRequest.SetRequiresDNSSECValidation]
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableURLRequest
type INSMutableURLRequest interface {
	INSURLRequest

	// Topic: Working with a cache policy

	// The request’s cache policy.
	SetCachePolicy(value NSURLRequestCachePolicy)

	// Topic: Accessing request components

	// The HTTP request method.
	SetHTTPMethod(value string)
	// The URL being requested.
	SetURL(value INSURL)
	// The request body.
	SetHTTPBody(value INSData)
	// The request body as an input stream.
	SetHTTPBodyStream(value INSInputStream)
	// The main document URL.
	SetMainDocumentURL(value INSURL)

	// Topic: Accessing header fields

	// A dictionary containing all of the HTTP header fields for a request.
	SetAllHTTPHeaderFields(value INSDictionary)
	// Adds a value to the header field.
	AddValueForHTTPHeaderField(value string, field string)
	// Sets a value for the header field.
	SetValueForHTTPHeaderField(value string, field string)

	// Topic: Controlling request behavior

	// The request’s timeout interval, in seconds.
	SetTimeoutInterval(value float64)
	// A Boolean value that indicates whether the request should use the default cookie handling for the request.
	SetHTTPShouldHandleCookies(value bool)
	// A Boolean value that indicates whether the request can continue transmitting data before receiving a response from an earlier transmission.
	SetHTTPShouldUsePipelining(value bool)
	// A Boolean value that indicates whether a connection can use the device’s cellular network (if present).
	SetAllowsCellularAccess(value bool)

	// Topic: Supporting limited modes

	// A Boolean value that indicates whether connections may use the network when the user has specified Low Data Mode.
	SetAllowsConstrainedNetworkAccess(value bool)
	// A Boolean value that indicates whether connections may use a network interface that the system considers expensive.
	SetAllowsExpensiveNetworkAccess(value bool)

	// Topic: Accessing the service type

	// The network service type of the connection.
	SetNetworkServiceType(value NSURLRequestNetworkServiceType)

	// Topic: Indicating the source of the request

	// The entity that initiates the network request.
	SetAttribution(value NSURLRequestAttribution)

	// Topic: Instance Properties

	SetAllowsPersistentDNS(value bool)
	SetAllowsUltraConstrainedNetworkAccess(value bool)
	SetAssumesHTTP3Capable(value bool)
	SetCookiePartitionIdentifier(value string)
	SetRequiresDNSSECValidation(value bool)
}

// Init initializes the instance.
func (m NSMutableURLRequest) Init() NSMutableURLRequest {
	rv := objc.Send[NSMutableURLRequest](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m NSMutableURLRequest) Autorelease() NSMutableURLRequest {
	rv := objc.Send[NSMutableURLRequest](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSMutableURLRequest creates a new NSMutableURLRequest instance.
func NewNSMutableURLRequest() NSMutableURLRequest {
	class := getNSMutableURLRequestClass()
	rv := objc.Send[NSMutableURLRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSMutableURLRequest] instead.
//
//go:fix inline
func NewMutableURLRequest() NSMutableURLRequest {
	return NewNSMutableURLRequest()
}

// See: https://developer.apple.com/documentation/Foundation/NSCoding/init(coder:)
func NewNSMutableURLRequestWithCoder(coder INSCoder) NSMutableURLRequest {
	instance := getNSMutableURLRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return NSMutableURLRequestFromID(rv)
}

// Deprecated: Use [NewNSMutableURLRequestWithCoder] instead.
//
//go:fix inline
func NewMutableURLRequestWithCoder(coder INSCoder) NSMutableURLRequest {
	return NewNSMutableURLRequestWithCoder(coder)
}

// Creates a URL request for a specified URL.
//
// URL: The URL for the request.
//
// # Return Value
//
// The initialized URL request.
//
// # Discussion
//
// The request is created with the with the default cache policy
// ([NSURLRequestUseProtocolCachePolicy]), and the default timeout interval
// (60 seconds).
//
// See: https://developer.apple.com/documentation/Foundation/NSURLRequest/init(url:)
func NewNSMutableURLRequestWithURL(URL INSURL) NSMutableURLRequest {
	instance := getNSMutableURLRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithURL:"), URL)
	return NSMutableURLRequestFromID(rv)
}

// Deprecated: Use [NewNSMutableURLRequestWithURL] instead.
//
//go:fix inline
func NewMutableURLRequestWithURL(URL INSURL) NSMutableURLRequest {
	return NewNSMutableURLRequestWithURL(URL)
}

// Creates a URL request with the specified URL, cache policy, and timeout
// values.
//
// URL: The URL for the request.
//
// cachePolicy: The cache policy for the request.
//
// timeoutInterval: The timeout interval for the request, in seconds.
//
// # Return Value
//
// The initialized URL request.
//
// # Discussion
//
// This is the designated initializer for [NSURLRequest].
//
// See: https://developer.apple.com/documentation/Foundation/NSURLRequest/init(url:cachePolicy:timeoutInterval:)
func NewNSMutableURLRequestWithURLCachePolicyTimeoutInterval(URL INSURL, cachePolicy NSURLRequestCachePolicy, timeoutInterval float64) NSMutableURLRequest {
	instance := getNSMutableURLRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithURL:cachePolicy:timeoutInterval:"), URL, cachePolicy, timeoutInterval)
	return NSMutableURLRequestFromID(rv)
}

// Deprecated: Use [NewNSMutableURLRequestWithURLCachePolicyTimeoutInterval] instead.
//
//go:fix inline
func NewMutableURLRequestWithURLCachePolicyTimeoutInterval(URL INSURL, cachePolicy NSURLRequestCachePolicy, timeoutInterval float64) NSMutableURLRequest {
	return NewNSMutableURLRequestWithURLCachePolicyTimeoutInterval(URL, cachePolicy, timeoutInterval)
}

// Adds a value to the header field.
//
// value: The value for the header field.
//
// field: The name of the header field. In keeping with the HTTP RFC, HTTP header
// field names are case insensitive.
//
// # Discussion
//
// This method provides the ability to add values to header fields
// incrementally. If a value was previously set for the specified field, the
// supplied value is appended to the existing value using the appropriate
// field delimiter (a comma).
//
// Certain header fields are reserved (see [NSURLRequest]). Do not use this
// method to change such headers.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableURLRequest/addValue(_:forHTTPHeaderField:)
func (m NSMutableURLRequest) AddValueForHTTPHeaderField(value string, field string) {
	objc.Send[struct{}](m.ID, objc.Sel("addValue:forHTTPHeaderField:"), objc.String(value), objc.String(field))
}

// Sets a value for the header field.
//
// value: The new value for the header field. Any existing value for the field is
// replaced by the new value.
//
// field: The name of the header field to set. In keeping with the HTTP RFC, HTTP
// header field names are case insensitive.
//
// # Discussion
//
// Certain header fields are reserved. Do not use this method to set such
// headers. Specifically, there is no need for you to set the `Content-Length`
// header. See [NSURLRequest].
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableURLRequest/setValue(_:forHTTPHeaderField:)
func (m NSMutableURLRequest) SetValueForHTTPHeaderField(value string, field string) {
	objc.Send[struct{}](m.ID, objc.Sel("setValue:forHTTPHeaderField:"), objc.String(value), objc.String(field))
}

// SetCachePolicy sets the cachePolicy property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableURLRequest/cachePolicy
func (m NSMutableURLRequest) SetCachePolicy(value NSURLRequestCachePolicy) {
	objc.Send[struct{}](m.ID, objc.Sel("setCachePolicy:"), value)
}

// SetHTTPMethod sets the HTTPMethod property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableURLRequest/httpMethod
func (m NSMutableURLRequest) SetHTTPMethod(value string) {
	objc.Send[struct{}](m.ID, objc.Sel("setHTTPMethod:"), objc.String(value))
}

// SetURL sets the URL property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableURLRequest/url
func (m NSMutableURLRequest) SetURL(value INSURL) {
	objc.Send[struct{}](m.ID, objc.Sel("setURL:"), value)
}

// SetHTTPBody sets the HTTPBody property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableURLRequest/httpBody
func (m NSMutableURLRequest) SetHTTPBody(value INSData) {
	objc.Send[struct{}](m.ID, objc.Sel("setHTTPBody:"), value)
}

// SetHTTPBodyStream sets the HTTPBodyStream property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableURLRequest/httpBodyStream
func (m NSMutableURLRequest) SetHTTPBodyStream(value INSInputStream) {
	objc.Send[struct{}](m.ID, objc.Sel("setHTTPBodyStream:"), value)
}

// SetMainDocumentURL sets the mainDocumentURL property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableURLRequest/mainDocumentURL
func (m NSMutableURLRequest) SetMainDocumentURL(value INSURL) {
	objc.Send[struct{}](m.ID, objc.Sel("setMainDocumentURL:"), value)
}

// SetAllHTTPHeaderFields sets the allHTTPHeaderFields property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableURLRequest/allHTTPHeaderFields
func (m NSMutableURLRequest) SetAllHTTPHeaderFields(value INSDictionary) {
	objc.Send[struct{}](m.ID, objc.Sel("setAllHTTPHeaderFields:"), value)
}

// SetTimeoutInterval sets the timeoutInterval property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableURLRequest/timeoutInterval
func (m NSMutableURLRequest) SetTimeoutInterval(value float64) {
	objc.Send[struct{}](m.ID, objc.Sel("setTimeoutInterval:"), value)
}

// SetHTTPShouldHandleCookies sets the HTTPShouldHandleCookies property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableURLRequest/httpShouldHandleCookies
func (m NSMutableURLRequest) SetHTTPShouldHandleCookies(value bool) {
	objc.Send[struct{}](m.ID, objc.Sel("setHTTPShouldHandleCookies:"), value)
}

// SetHTTPShouldUsePipelining sets the HTTPShouldUsePipelining property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableURLRequest/httpShouldUsePipelining
func (m NSMutableURLRequest) SetHTTPShouldUsePipelining(value bool) {
	objc.Send[struct{}](m.ID, objc.Sel("setHTTPShouldUsePipelining:"), value)
}

// SetAllowsCellularAccess sets the allowsCellularAccess property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableURLRequest/allowsCellularAccess
func (m NSMutableURLRequest) SetAllowsCellularAccess(value bool) {
	objc.Send[struct{}](m.ID, objc.Sel("setAllowsCellularAccess:"), value)
}

// SetAllowsConstrainedNetworkAccess sets the allowsConstrainedNetworkAccess property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableURLRequest/allowsConstrainedNetworkAccess
func (m NSMutableURLRequest) SetAllowsConstrainedNetworkAccess(value bool) {
	objc.Send[struct{}](m.ID, objc.Sel("setAllowsConstrainedNetworkAccess:"), value)
}

// SetAllowsExpensiveNetworkAccess sets the allowsExpensiveNetworkAccess property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableURLRequest/allowsExpensiveNetworkAccess
func (m NSMutableURLRequest) SetAllowsExpensiveNetworkAccess(value bool) {
	objc.Send[struct{}](m.ID, objc.Sel("setAllowsExpensiveNetworkAccess:"), value)
}

// SetNetworkServiceType sets the networkServiceType property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableURLRequest/networkServiceType
func (m NSMutableURLRequest) SetNetworkServiceType(value NSURLRequestNetworkServiceType) {
	objc.Send[struct{}](m.ID, objc.Sel("setNetworkServiceType:"), value)
}

// SetAttribution sets the attribution property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableURLRequest/attribution
func (m NSMutableURLRequest) SetAttribution(value NSURLRequestAttribution) {
	objc.Send[struct{}](m.ID, objc.Sel("setAttribution:"), value)
}

// SetAllowsPersistentDNS sets the allowsPersistentDNS property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableURLRequest/allowsPersistentDNS
func (m NSMutableURLRequest) SetAllowsPersistentDNS(value bool) {
	objc.Send[struct{}](m.ID, objc.Sel("setAllowsPersistentDNS:"), value)
}

// SetAllowsUltraConstrainedNetworkAccess sets the allowsUltraConstrainedNetworkAccess property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableURLRequest/allowsUltraConstrainedNetworkAccess
func (m NSMutableURLRequest) SetAllowsUltraConstrainedNetworkAccess(value bool) {
	objc.Send[struct{}](m.ID, objc.Sel("setAllowsUltraConstrainedNetworkAccess:"), value)
}

// SetAllowsUltraConstrainedNetworkAccessChecked calls SetAllowsUltraConstrainedNetworkAccess if the receiver responds to the setter selector.
// It returns an error matching objc.ErrUnrecognizedSelector when unavailable.
func (m NSMutableURLRequest) SetAllowsUltraConstrainedNetworkAccessChecked(value bool) error {
	if !objc.RespondsToSelector(m.ID, objc.Sel("setAllowsUltraConstrainedNetworkAccess:")) {
		return &objc.UnrecognizedSelectorError{Selector: "setAllowsUltraConstrainedNetworkAccess:"}
	}
	m.SetAllowsUltraConstrainedNetworkAccess(value)
	return nil
}

// SetAssumesHTTP3Capable sets the assumesHTTP3Capable property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableURLRequest/assumesHTTP3Capable
func (m NSMutableURLRequest) SetAssumesHTTP3Capable(value bool) {
	objc.Send[struct{}](m.ID, objc.Sel("setAssumesHTTP3Capable:"), value)
}

// SetCookiePartitionIdentifier sets the cookiePartitionIdentifier property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableURLRequest/cookiePartitionIdentifier
func (m NSMutableURLRequest) SetCookiePartitionIdentifier(value string) {
	objc.Send[struct{}](m.ID, objc.Sel("setCookiePartitionIdentifier:"), objc.String(value))
}

// SetRequiresDNSSECValidation sets the requiresDNSSECValidation property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableURLRequest/requiresDNSSECValidation
func (m NSMutableURLRequest) SetRequiresDNSSECValidation(value bool) {
	objc.Send[struct{}](m.ID, objc.Sel("setRequiresDNSSECValidation:"), value)
}
