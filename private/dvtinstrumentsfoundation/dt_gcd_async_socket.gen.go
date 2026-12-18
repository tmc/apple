// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"context"
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DtGCDAsyncSocket] class.
var (
	_DtGCDAsyncSocketClass     DtGCDAsyncSocketClass
	_DtGCDAsyncSocketClassOnce sync.Once
)

func getDtGCDAsyncSocketClass() DtGCDAsyncSocketClass {
	_DtGCDAsyncSocketClassOnce.Do(func() {
		_DtGCDAsyncSocketClass = DtGCDAsyncSocketClass{class: objc.GetClass("_DT_GCDAsyncSocket")}
	})
	return _DtGCDAsyncSocketClass
}

// GetDtGCDAsyncSocketClass returns the class object for _DT_GCDAsyncSocket.
func GetDtGCDAsyncSocketClass() DtGCDAsyncSocketClass {
	return getDtGCDAsyncSocketClass()
}

type DtGCDAsyncSocketClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DtGCDAsyncSocketClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DtGCDAsyncSocketClass) Alloc() DtGCDAsyncSocket {
	rv := objc.SendIfResponds[DtGCDAsyncSocket](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DtGCDAsyncSocket.AcceptOnInterfacePortError]
//   - [DtGCDAsyncSocket.AcceptOnPortError]
//   - [DtGCDAsyncSocket.AutoDisconnectOnClosedReadStream]
//   - [DtGCDAsyncSocket.SetAutoDisconnectOnClosedReadStream]
//   - [DtGCDAsyncSocket.BadConfigError]
//   - [DtGCDAsyncSocket.BadParamError]
//   - [DtGCDAsyncSocket.CloseWithError]
//   - [DtGCDAsyncSocket.CompleteCurrentRead]
//   - [DtGCDAsyncSocket.CompleteCurrentWrite]
//   - [DtGCDAsyncSocket.ConnectTimeoutError]
//   - [DtGCDAsyncSocket.ConnectToAddressError]
//   - [DtGCDAsyncSocket.ConnectToAddressViaInterfaceWithTimeoutError]
//   - [DtGCDAsyncSocket.ConnectToAddressWithTimeoutError]
//   - [DtGCDAsyncSocket.ConnectToHostOnPortError]
//   - [DtGCDAsyncSocket.ConnectToHostOnPortViaInterfaceWithTimeoutError]
//   - [DtGCDAsyncSocket.ConnectToHostOnPortWithTimeoutError]
//   - [DtGCDAsyncSocket.ConnectWithAddress4Address6Error]
//   - [DtGCDAsyncSocket.ConnectedAddress]
//   - [DtGCDAsyncSocket.ConnectedHost]
//   - [DtGCDAsyncSocket.ConnectedHost4]
//   - [DtGCDAsyncSocket.ConnectedHost6]
//   - [DtGCDAsyncSocket.ConnectedHostFromSocket4]
//   - [DtGCDAsyncSocket.ConnectedHostFromSocket6]
//   - [DtGCDAsyncSocket.ConnectedPort]
//   - [DtGCDAsyncSocket.ConnectedPort4]
//   - [DtGCDAsyncSocket.ConnectedPort6]
//   - [DtGCDAsyncSocket.ConnectedPortFromSocket4]
//   - [DtGCDAsyncSocket.ConnectedPortFromSocket6]
//   - [DtGCDAsyncSocket.ConnectionClosedError]
//   - [DtGCDAsyncSocket.Delegate]
//   - [DtGCDAsyncSocket.SetDelegate]
//   - [DtGCDAsyncSocket.DelegateQueue]
//   - [DtGCDAsyncSocket.SetDelegateQueue]
//   - [DtGCDAsyncSocket.DidConnect]
//   - [DtGCDAsyncSocket.DidNotConnectError]
//   - [DtGCDAsyncSocket.Disconnect]
//   - [DtGCDAsyncSocket.DisconnectAfterReading]
//   - [DtGCDAsyncSocket.DisconnectAfterReadingAndWriting]
//   - [DtGCDAsyncSocket.DisconnectAfterWriting]
//   - [DtGCDAsyncSocket.DoAccept]
//   - [DtGCDAsyncSocket.DoConnectTimeout]
//   - [DtGCDAsyncSocket.DoReadData]
//   - [DtGCDAsyncSocket.DoReadEOF]
//   - [DtGCDAsyncSocket.DoReadTimeout]
//   - [DtGCDAsyncSocket.DoReadTimeoutWithExtension]
//   - [DtGCDAsyncSocket.DoWriteData]
//   - [DtGCDAsyncSocket.DoWriteTimeout]
//   - [DtGCDAsyncSocket.DoWriteTimeoutWithExtension]
//   - [DtGCDAsyncSocket.EndConnectTimeout]
//   - [DtGCDAsyncSocket.EndCurrentRead]
//   - [DtGCDAsyncSocket.EndCurrentWrite]
//   - [DtGCDAsyncSocket.ErrnoError]
//   - [DtGCDAsyncSocket.ErrnoErrorWithReason]
//   - [DtGCDAsyncSocket.FlushSSLBuffers]
//   - [DtGCDAsyncSocket.GetDelegateDelegateQueue]
//   - [DtGCDAsyncSocket.GetInterfaceAddress4Address6FromDescriptionPort]
//   - [DtGCDAsyncSocket.IsConnected]
//   - [DtGCDAsyncSocket.IsDisconnected]
//   - [DtGCDAsyncSocket.IsIPv4]
//   - [DtGCDAsyncSocket.IsIPv6]
//   - [DtGCDAsyncSocket.IsSecure]
//   - [DtGCDAsyncSocket.LocalAddress]
//   - [DtGCDAsyncSocket.LocalHost]
//   - [DtGCDAsyncSocket.LocalHost4]
//   - [DtGCDAsyncSocket.LocalHost6]
//   - [DtGCDAsyncSocket.LocalHostFromSocket4]
//   - [DtGCDAsyncSocket.LocalHostFromSocket6]
//   - [DtGCDAsyncSocket.LocalPort]
//   - [DtGCDAsyncSocket.LocalPort4]
//   - [DtGCDAsyncSocket.LocalPort6]
//   - [DtGCDAsyncSocket.LocalPortFromSocket4]
//   - [DtGCDAsyncSocket.LocalPortFromSocket6]
//   - [DtGCDAsyncSocket.LookupDidFail]
//   - [DtGCDAsyncSocket.LookupDidSucceedWithAddress4Address6]
//   - [DtGCDAsyncSocket.MarkSocketQueueTargetQueue]
//   - [DtGCDAsyncSocket.MaybeClose]
//   - [DtGCDAsyncSocket.MaybeDequeueRead]
//   - [DtGCDAsyncSocket.MaybeDequeueWrite]
//   - [DtGCDAsyncSocket.MaybeStartTLS]
//   - [DtGCDAsyncSocket.OtherError]
//   - [DtGCDAsyncSocket.PerformBlock]
//   - [DtGCDAsyncSocket.PreConnectWithInterfaceError]
//   - [DtGCDAsyncSocket.ProgressOfReadReturningTagBytesDoneTotal]
//   - [DtGCDAsyncSocket.ProgressOfWriteReturningTagBytesDoneTotal]
//   - [DtGCDAsyncSocket.ReadDataToDataWithTimeoutBufferBufferOffsetMaxLengthTag]
//   - [DtGCDAsyncSocket.ReadDataToDataWithTimeoutBufferBufferOffsetTag]
//   - [DtGCDAsyncSocket.ReadDataToDataWithTimeoutMaxLengthTag]
//   - [DtGCDAsyncSocket.ReadDataToDataWithTimeoutTag]
//   - [DtGCDAsyncSocket.ReadDataToLengthWithTimeoutBufferBufferOffsetTag]
//   - [DtGCDAsyncSocket.ReadDataToLengthWithTimeoutTag]
//   - [DtGCDAsyncSocket.ReadDataWithTimeoutBufferBufferOffsetMaxLengthTag]
//   - [DtGCDAsyncSocket.ReadDataWithTimeoutBufferBufferOffsetTag]
//   - [DtGCDAsyncSocket.ReadDataWithTimeoutTag]
//   - [DtGCDAsyncSocket.ReadMaxedOutError]
//   - [DtGCDAsyncSocket.ReadTimeoutError]
//   - [DtGCDAsyncSocket.ResumeReadSource]
//   - [DtGCDAsyncSocket.ResumeWriteSource]
//   - [DtGCDAsyncSocket.SetDelegateDelegateQueue]
//   - [DtGCDAsyncSocket.SetDelegateDelegateQueueSynchronously]
//   - [DtGCDAsyncSocket.SetDelegateSynchronously]
//   - [DtGCDAsyncSocket.SetDelegateQueueSynchronously]
//   - [DtGCDAsyncSocket.SetupReadAndWriteSourcesForNewlyConnectedSocket]
//   - [DtGCDAsyncSocket.SetupReadTimerWithTimeout]
//   - [DtGCDAsyncSocket.SetupWriteTimerWithTimeout]
//   - [DtGCDAsyncSocket.Socket4FD]
//   - [DtGCDAsyncSocket.Socket6FD]
//   - [DtGCDAsyncSocket.SocketFD]
//   - [DtGCDAsyncSocket.SslContext]
//   - [DtGCDAsyncSocket.SslError]
//   - [DtGCDAsyncSocket.SslReadWithBufferLength]
//   - [DtGCDAsyncSocket.SslWriteWithBufferLength]
//   - [DtGCDAsyncSocket.Ssl_continueSSLHandshake]
//   - [DtGCDAsyncSocket.Ssl_shouldTrustPeerStateIndex]
//   - [DtGCDAsyncSocket.Ssl_startTLS]
//   - [DtGCDAsyncSocket.StartConnectTimeout]
//   - [DtGCDAsyncSocket.StartTLS]
//   - [DtGCDAsyncSocket.SuspendReadSource]
//   - [DtGCDAsyncSocket.SuspendWriteSource]
//   - [DtGCDAsyncSocket.SynchronouslySetDelegate]
//   - [DtGCDAsyncSocket.SynchronouslySetDelegateDelegateQueue]
//   - [DtGCDAsyncSocket.SynchronouslySetDelegateQueue]
//   - [DtGCDAsyncSocket.UnmarkSocketQueueTargetQueue]
//   - [DtGCDAsyncSocket.UserData]
//   - [DtGCDAsyncSocket.SetUserData]
//   - [DtGCDAsyncSocket.UsingCFStreamForTLS]
//   - [DtGCDAsyncSocket.UsingSecureTransportForTLS]
//   - [DtGCDAsyncSocket.WriteDataWithTimeoutTag]
//   - [DtGCDAsyncSocket.WriteTimeoutError]
//   - [DtGCDAsyncSocket.InitWithDelegateDelegateQueue]
//   - [DtGCDAsyncSocket.InitWithDelegateDelegateQueueSocketQueue]
//   - [DtGCDAsyncSocket.InitWithSocketQueue]
//   - [DtGCDAsyncSocket.IsIPv4Enabled]
//   - [DtGCDAsyncSocket.SetIPv4Enabled]
//   - [DtGCDAsyncSocket.IsIPv4PreferredOverIPv6]
//   - [DtGCDAsyncSocket.SetIPv4PreferredOverIPv6]
//   - [DtGCDAsyncSocket.IsIPv6Enabled]
//   - [DtGCDAsyncSocket.SetIPv6Enabled]
type DtGCDAsyncSocket struct {
	objectivec.Object
}

// DtGCDAsyncSocketFromID constructs a [DtGCDAsyncSocket] from an objc.ID.
func DtGCDAsyncSocketFromID(id objc.ID) DtGCDAsyncSocket {
	return DtGCDAsyncSocket{objectivec.Object{ID: id}}
}

// Ensure DtGCDAsyncSocket implements IDtGCDAsyncSocket.
var _ IDtGCDAsyncSocket = DtGCDAsyncSocket{}

// An interface definition for the [DtGCDAsyncSocket] class.
//
// # Methods
//
//   - [IDtGCDAsyncSocket.AcceptOnInterfacePortError]
//   - [IDtGCDAsyncSocket.AcceptOnPortError]
//   - [IDtGCDAsyncSocket.AutoDisconnectOnClosedReadStream]
//   - [IDtGCDAsyncSocket.SetAutoDisconnectOnClosedReadStream]
//   - [IDtGCDAsyncSocket.BadConfigError]
//   - [IDtGCDAsyncSocket.BadParamError]
//   - [IDtGCDAsyncSocket.CloseWithError]
//   - [IDtGCDAsyncSocket.CompleteCurrentRead]
//   - [IDtGCDAsyncSocket.CompleteCurrentWrite]
//   - [IDtGCDAsyncSocket.ConnectTimeoutError]
//   - [IDtGCDAsyncSocket.ConnectToAddressError]
//   - [IDtGCDAsyncSocket.ConnectToAddressViaInterfaceWithTimeoutError]
//   - [IDtGCDAsyncSocket.ConnectToAddressWithTimeoutError]
//   - [IDtGCDAsyncSocket.ConnectToHostOnPortError]
//   - [IDtGCDAsyncSocket.ConnectToHostOnPortViaInterfaceWithTimeoutError]
//   - [IDtGCDAsyncSocket.ConnectToHostOnPortWithTimeoutError]
//   - [IDtGCDAsyncSocket.ConnectWithAddress4Address6Error]
//   - [IDtGCDAsyncSocket.ConnectedAddress]
//   - [IDtGCDAsyncSocket.ConnectedHost]
//   - [IDtGCDAsyncSocket.ConnectedHost4]
//   - [IDtGCDAsyncSocket.ConnectedHost6]
//   - [IDtGCDAsyncSocket.ConnectedHostFromSocket4]
//   - [IDtGCDAsyncSocket.ConnectedHostFromSocket6]
//   - [IDtGCDAsyncSocket.ConnectedPort]
//   - [IDtGCDAsyncSocket.ConnectedPort4]
//   - [IDtGCDAsyncSocket.ConnectedPort6]
//   - [IDtGCDAsyncSocket.ConnectedPortFromSocket4]
//   - [IDtGCDAsyncSocket.ConnectedPortFromSocket6]
//   - [IDtGCDAsyncSocket.ConnectionClosedError]
//   - [IDtGCDAsyncSocket.Delegate]
//   - [IDtGCDAsyncSocket.SetDelegate]
//   - [IDtGCDAsyncSocket.DelegateQueue]
//   - [IDtGCDAsyncSocket.SetDelegateQueue]
//   - [IDtGCDAsyncSocket.DidConnect]
//   - [IDtGCDAsyncSocket.DidNotConnectError]
//   - [IDtGCDAsyncSocket.Disconnect]
//   - [IDtGCDAsyncSocket.DisconnectAfterReading]
//   - [IDtGCDAsyncSocket.DisconnectAfterReadingAndWriting]
//   - [IDtGCDAsyncSocket.DisconnectAfterWriting]
//   - [IDtGCDAsyncSocket.DoAccept]
//   - [IDtGCDAsyncSocket.DoConnectTimeout]
//   - [IDtGCDAsyncSocket.DoReadData]
//   - [IDtGCDAsyncSocket.DoReadEOF]
//   - [IDtGCDAsyncSocket.DoReadTimeout]
//   - [IDtGCDAsyncSocket.DoReadTimeoutWithExtension]
//   - [IDtGCDAsyncSocket.DoWriteData]
//   - [IDtGCDAsyncSocket.DoWriteTimeout]
//   - [IDtGCDAsyncSocket.DoWriteTimeoutWithExtension]
//   - [IDtGCDAsyncSocket.EndConnectTimeout]
//   - [IDtGCDAsyncSocket.EndCurrentRead]
//   - [IDtGCDAsyncSocket.EndCurrentWrite]
//   - [IDtGCDAsyncSocket.ErrnoError]
//   - [IDtGCDAsyncSocket.ErrnoErrorWithReason]
//   - [IDtGCDAsyncSocket.FlushSSLBuffers]
//   - [IDtGCDAsyncSocket.GetDelegateDelegateQueue]
//   - [IDtGCDAsyncSocket.GetInterfaceAddress4Address6FromDescriptionPort]
//   - [IDtGCDAsyncSocket.IsConnected]
//   - [IDtGCDAsyncSocket.IsDisconnected]
//   - [IDtGCDAsyncSocket.IsIPv4]
//   - [IDtGCDAsyncSocket.IsIPv6]
//   - [IDtGCDAsyncSocket.IsSecure]
//   - [IDtGCDAsyncSocket.LocalAddress]
//   - [IDtGCDAsyncSocket.LocalHost]
//   - [IDtGCDAsyncSocket.LocalHost4]
//   - [IDtGCDAsyncSocket.LocalHost6]
//   - [IDtGCDAsyncSocket.LocalHostFromSocket4]
//   - [IDtGCDAsyncSocket.LocalHostFromSocket6]
//   - [IDtGCDAsyncSocket.LocalPort]
//   - [IDtGCDAsyncSocket.LocalPort4]
//   - [IDtGCDAsyncSocket.LocalPort6]
//   - [IDtGCDAsyncSocket.LocalPortFromSocket4]
//   - [IDtGCDAsyncSocket.LocalPortFromSocket6]
//   - [IDtGCDAsyncSocket.LookupDidFail]
//   - [IDtGCDAsyncSocket.LookupDidSucceedWithAddress4Address6]
//   - [IDtGCDAsyncSocket.MarkSocketQueueTargetQueue]
//   - [IDtGCDAsyncSocket.MaybeClose]
//   - [IDtGCDAsyncSocket.MaybeDequeueRead]
//   - [IDtGCDAsyncSocket.MaybeDequeueWrite]
//   - [IDtGCDAsyncSocket.MaybeStartTLS]
//   - [IDtGCDAsyncSocket.OtherError]
//   - [IDtGCDAsyncSocket.PerformBlock]
//   - [IDtGCDAsyncSocket.PreConnectWithInterfaceError]
//   - [IDtGCDAsyncSocket.ProgressOfReadReturningTagBytesDoneTotal]
//   - [IDtGCDAsyncSocket.ProgressOfWriteReturningTagBytesDoneTotal]
//   - [IDtGCDAsyncSocket.ReadDataToDataWithTimeoutBufferBufferOffsetMaxLengthTag]
//   - [IDtGCDAsyncSocket.ReadDataToDataWithTimeoutBufferBufferOffsetTag]
//   - [IDtGCDAsyncSocket.ReadDataToDataWithTimeoutMaxLengthTag]
//   - [IDtGCDAsyncSocket.ReadDataToDataWithTimeoutTag]
//   - [IDtGCDAsyncSocket.ReadDataToLengthWithTimeoutBufferBufferOffsetTag]
//   - [IDtGCDAsyncSocket.ReadDataToLengthWithTimeoutTag]
//   - [IDtGCDAsyncSocket.ReadDataWithTimeoutBufferBufferOffsetMaxLengthTag]
//   - [IDtGCDAsyncSocket.ReadDataWithTimeoutBufferBufferOffsetTag]
//   - [IDtGCDAsyncSocket.ReadDataWithTimeoutTag]
//   - [IDtGCDAsyncSocket.ReadMaxedOutError]
//   - [IDtGCDAsyncSocket.ReadTimeoutError]
//   - [IDtGCDAsyncSocket.ResumeReadSource]
//   - [IDtGCDAsyncSocket.ResumeWriteSource]
//   - [IDtGCDAsyncSocket.SetDelegateDelegateQueue]
//   - [IDtGCDAsyncSocket.SetDelegateDelegateQueueSynchronously]
//   - [IDtGCDAsyncSocket.SetDelegateSynchronously]
//   - [IDtGCDAsyncSocket.SetDelegateQueueSynchronously]
//   - [IDtGCDAsyncSocket.SetupReadAndWriteSourcesForNewlyConnectedSocket]
//   - [IDtGCDAsyncSocket.SetupReadTimerWithTimeout]
//   - [IDtGCDAsyncSocket.SetupWriteTimerWithTimeout]
//   - [IDtGCDAsyncSocket.Socket4FD]
//   - [IDtGCDAsyncSocket.Socket6FD]
//   - [IDtGCDAsyncSocket.SocketFD]
//   - [IDtGCDAsyncSocket.SslContext]
//   - [IDtGCDAsyncSocket.SslError]
//   - [IDtGCDAsyncSocket.SslReadWithBufferLength]
//   - [IDtGCDAsyncSocket.SslWriteWithBufferLength]
//   - [IDtGCDAsyncSocket.Ssl_continueSSLHandshake]
//   - [IDtGCDAsyncSocket.Ssl_shouldTrustPeerStateIndex]
//   - [IDtGCDAsyncSocket.Ssl_startTLS]
//   - [IDtGCDAsyncSocket.StartConnectTimeout]
//   - [IDtGCDAsyncSocket.StartTLS]
//   - [IDtGCDAsyncSocket.SuspendReadSource]
//   - [IDtGCDAsyncSocket.SuspendWriteSource]
//   - [IDtGCDAsyncSocket.SynchronouslySetDelegate]
//   - [IDtGCDAsyncSocket.SynchronouslySetDelegateDelegateQueue]
//   - [IDtGCDAsyncSocket.SynchronouslySetDelegateQueue]
//   - [IDtGCDAsyncSocket.UnmarkSocketQueueTargetQueue]
//   - [IDtGCDAsyncSocket.UserData]
//   - [IDtGCDAsyncSocket.SetUserData]
//   - [IDtGCDAsyncSocket.UsingCFStreamForTLS]
//   - [IDtGCDAsyncSocket.UsingSecureTransportForTLS]
//   - [IDtGCDAsyncSocket.WriteDataWithTimeoutTag]
//   - [IDtGCDAsyncSocket.WriteTimeoutError]
//   - [IDtGCDAsyncSocket.InitWithDelegateDelegateQueue]
//   - [IDtGCDAsyncSocket.InitWithDelegateDelegateQueueSocketQueue]
//   - [IDtGCDAsyncSocket.InitWithSocketQueue]
//   - [IDtGCDAsyncSocket.IsIPv4Enabled]
//   - [IDtGCDAsyncSocket.SetIPv4Enabled]
//   - [IDtGCDAsyncSocket.IsIPv4PreferredOverIPv6]
//   - [IDtGCDAsyncSocket.SetIPv4PreferredOverIPv6]
//   - [IDtGCDAsyncSocket.IsIPv6Enabled]
//   - [IDtGCDAsyncSocket.SetIPv6Enabled]
type IDtGCDAsyncSocket interface {
	objectivec.IObject

	// Topic: Methods

	AcceptOnInterfacePortError(interface_ objectivec.IObject, port uint16) (bool, error)
	AcceptOnPortError(port uint16) (bool, error)
	AutoDisconnectOnClosedReadStream() bool
	SetAutoDisconnectOnClosedReadStream(value bool)
	BadConfigError(error_ objectivec.IObject) objectivec.IObject
	BadParamError(error_ objectivec.IObject) objectivec.IObject
	CloseWithError(error_ objectivec.IObject)
	CompleteCurrentRead()
	CompleteCurrentWrite()
	ConnectTimeoutError() objectivec.IObject
	ConnectToAddressError(address objectivec.IObject) (bool, error)
	ConnectToAddressViaInterfaceWithTimeoutError(address objectivec.IObject, interface_ objectivec.IObject, timeout float64) (bool, error)
	ConnectToAddressWithTimeoutError(address objectivec.IObject, timeout float64) (bool, error)
	ConnectToHostOnPortError(host objectivec.IObject, port uint16) (bool, error)
	ConnectToHostOnPortViaInterfaceWithTimeoutError(host objectivec.IObject, port uint16, interface_ objectivec.IObject, timeout float64) (bool, error)
	ConnectToHostOnPortWithTimeoutError(host objectivec.IObject, port uint16, timeout float64) (bool, error)
	ConnectWithAddress4Address6Error(address4 objectivec.IObject, address6 objectivec.IObject) (bool, error)
	ConnectedAddress() foundation.NSData
	ConnectedHost() string
	ConnectedHost4() objectivec.IObject
	ConnectedHost6() objectivec.IObject
	ConnectedHostFromSocket4(socket4 int32) objectivec.IObject
	ConnectedHostFromSocket6(socket6 int32) objectivec.IObject
	ConnectedPort() uint16
	ConnectedPort4() uint16
	ConnectedPort6() uint16
	ConnectedPortFromSocket4(socket4 int32) uint16
	ConnectedPortFromSocket6(socket6 int32) uint16
	ConnectionClosedError() objectivec.IObject
	Delegate() objectivec.IObject
	SetDelegate(value objectivec.IObject)
	DelegateQueue() objectivec.Object
	SetDelegateQueue(value objectivec.Object)
	DidConnect(connect int32)
	DidNotConnectError(connect int32, error_ objectivec.IObject)
	Disconnect()
	DisconnectAfterReading()
	DisconnectAfterReadingAndWriting()
	DisconnectAfterWriting()
	DoAccept(accept int32) bool
	DoConnectTimeout()
	DoReadData()
	DoReadEOF()
	DoReadTimeout()
	DoReadTimeoutWithExtension(extension float64)
	DoWriteData()
	DoWriteTimeout()
	DoWriteTimeoutWithExtension(extension float64)
	EndConnectTimeout()
	EndCurrentRead()
	EndCurrentWrite()
	ErrnoError() objectivec.IObject
	ErrnoErrorWithReason(reason objectivec.IObject) objectivec.IObject
	FlushSSLBuffers()
	GetDelegateDelegateQueue(delegate *objc.ID, queue *objc.ID)
	GetInterfaceAddress4Address6FromDescriptionPort(address4 *objc.ID, address6 *objc.ID, description objectivec.IObject, port uint16)
	IsConnected() bool
	IsDisconnected() bool
	IsIPv4() bool
	IsIPv6() bool
	IsSecure() bool
	LocalAddress() foundation.NSData
	LocalHost() string
	LocalHost4() objectivec.IObject
	LocalHost6() objectivec.IObject
	LocalHostFromSocket4(socket4 int32) objectivec.IObject
	LocalHostFromSocket6(socket6 int32) objectivec.IObject
	LocalPort() uint16
	LocalPort4() uint16
	LocalPort6() uint16
	LocalPortFromSocket4(socket4 int32) uint16
	LocalPortFromSocket6(socket6 int32) uint16
	LookupDidFail(lookup int32, fail objectivec.IObject)
	LookupDidSucceedWithAddress4Address6(lookup int32, address4 objectivec.IObject, address6 objectivec.IObject)
	MarkSocketQueueTargetQueue(queue objectivec.IObject)
	MaybeClose()
	MaybeDequeueRead()
	MaybeDequeueWrite()
	MaybeStartTLS()
	OtherError(error_ objectivec.IObject) objectivec.IObject
	PerformBlock(block VoidHandler)
	PreConnectWithInterfaceError(interface_ objectivec.IObject) (bool, error)
	ProgressOfReadReturningTagBytesDoneTotal(tag *int64, done *uint64, total *uint64) float32
	ProgressOfWriteReturningTagBytesDoneTotal(tag *int64, done *uint64, total *uint64) float32
	ReadDataToDataWithTimeoutBufferBufferOffsetMaxLengthTag(data objectivec.IObject, timeout float64, buffer objectivec.IObject, offset uint64, length uint64, tag int64)
	ReadDataToDataWithTimeoutBufferBufferOffsetTag(data objectivec.IObject, timeout float64, buffer objectivec.IObject, offset uint64, tag int64)
	ReadDataToDataWithTimeoutMaxLengthTag(data objectivec.IObject, timeout float64, length uint64, tag int64)
	ReadDataToDataWithTimeoutTag(data objectivec.IObject, timeout float64, tag int64)
	ReadDataToLengthWithTimeoutBufferBufferOffsetTag(length uint64, timeout float64, buffer objectivec.IObject, offset uint64, tag int64)
	ReadDataToLengthWithTimeoutTag(length uint64, timeout float64, tag int64)
	ReadDataWithTimeoutBufferBufferOffsetMaxLengthTag(timeout float64, buffer objectivec.IObject, offset uint64, length uint64, tag int64)
	ReadDataWithTimeoutBufferBufferOffsetTag(timeout float64, buffer objectivec.IObject, offset uint64, tag int64)
	ReadDataWithTimeoutTag(timeout float64, tag int64)
	ReadMaxedOutError() objectivec.IObject
	ReadTimeoutError() objectivec.IObject
	ResumeReadSource()
	ResumeWriteSource()
	SetDelegateDelegateQueue(delegate objectivec.IObject, queue objectivec.IObject)
	SetDelegateDelegateQueueSynchronously(delegate objectivec.IObject, queue objectivec.IObject, synchronously bool)
	SetDelegateSynchronously(delegate objectivec.IObject, synchronously bool)
	SetDelegateQueueSynchronously(queue objectivec.IObject, synchronously bool)
	SetupReadAndWriteSourcesForNewlyConnectedSocket(socket int32)
	SetupReadTimerWithTimeout(timeout float64)
	SetupWriteTimerWithTimeout(timeout float64)
	Socket4FD() int32
	Socket6FD() int32
	SocketFD() int32
	SslContext() SSLContextRef
	SslError(error_ int32) objectivec.IObject
	SslReadWithBufferLength(buffer unsafe.Pointer, length *uint64) int32
	SslWriteWithBufferLength(buffer unsafe.Pointer, length *uint64) int32
	Ssl_continueSSLHandshake()
	Ssl_shouldTrustPeerStateIndex(peer bool, index int32)
	Ssl_startTLS()
	StartConnectTimeout(timeout float64)
	StartTLS(tls objectivec.IObject)
	SuspendReadSource()
	SuspendWriteSource()
	SynchronouslySetDelegate(delegate objectivec.IObject)
	SynchronouslySetDelegateDelegateQueue(delegate objectivec.IObject, queue objectivec.IObject)
	SynchronouslySetDelegateQueue(queue objectivec.IObject)
	UnmarkSocketQueueTargetQueue(queue objectivec.IObject)
	UserData() objectivec.IObject
	SetUserData(value objectivec.IObject)
	UsingCFStreamForTLS() bool
	UsingSecureTransportForTLS() bool
	WriteDataWithTimeoutTag(data objectivec.IObject, timeout float64, tag int64)
	WriteTimeoutError() objectivec.IObject
	InitWithDelegateDelegateQueue(delegate objectivec.IObject, queue objectivec.IObject) DtGCDAsyncSocket
	InitWithDelegateDelegateQueueSocketQueue(delegate objectivec.IObject, queue objectivec.IObject, queue2 objectivec.IObject) DtGCDAsyncSocket
	InitWithSocketQueue(queue objectivec.IObject) DtGCDAsyncSocket
	IsIPv4Enabled() bool
	SetIPv4Enabled(value bool)
	IsIPv4PreferredOverIPv6() bool
	SetIPv4PreferredOverIPv6(value bool)
	IsIPv6Enabled() bool
	SetIPv6Enabled(value bool)
}

// Init initializes the instance.
func (d DtGCDAsyncSocket) Init() DtGCDAsyncSocket {
	rv := objc.SendIfResponds[DtGCDAsyncSocket](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DtGCDAsyncSocket) Autorelease() DtGCDAsyncSocket {
	rv := objc.SendIfResponds[DtGCDAsyncSocket](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDtGCDAsyncSocket creates a new DtGCDAsyncSocket instance.
func NewDtGCDAsyncSocket() DtGCDAsyncSocket {
	class := getDtGCDAsyncSocketClass()
	rv := objc.SendIfResponds[DtGCDAsyncSocket](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDtGCDAsyncSocketWithDelegateDelegateQueue(delegate objectivec.IObject, queue objectivec.IObject) DtGCDAsyncSocket {
	instance := getDtGCDAsyncSocketClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDelegate:delegateQueue:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DtGCDAsyncSocket{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDelegate:delegateQueue:"), delegate, queue)
	return DtGCDAsyncSocketFromID(rv)
}

func NewDtGCDAsyncSocketWithDelegateDelegateQueueSocketQueue(delegate objectivec.IObject, queue objectivec.IObject, queue2 objectivec.IObject) DtGCDAsyncSocket {
	instance := getDtGCDAsyncSocketClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDelegate:delegateQueue:socketQueue:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DtGCDAsyncSocket{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDelegate:delegateQueue:socketQueue:"), delegate, queue, queue2)
	return DtGCDAsyncSocketFromID(rv)
}

func NewDtGCDAsyncSocketWithSocketQueue(queue objectivec.IObject) DtGCDAsyncSocket {
	instance := getDtGCDAsyncSocketClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSocketQueue:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DtGCDAsyncSocket{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSocketQueue:"), queue)
	return DtGCDAsyncSocketFromID(rv)
}

func (d DtGCDAsyncSocket) AcceptOnInterfacePortError(interface_ objectivec.IObject, port uint16) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("acceptOnInterface:port:error:"), interface_, port, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("acceptOnInterface:port:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DtGCDAsyncSocket) AcceptOnPortError(port uint16) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("acceptOnPort:error:"), port, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("acceptOnPort:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DtGCDAsyncSocket) BadConfigError(error_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("badConfigError:"), error_)
	return objectivec.Object{ID: rv}
}
func (d DtGCDAsyncSocket) BadParamError(error_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("badParamError:"), error_)
	return objectivec.Object{ID: rv}
}
func (d DtGCDAsyncSocket) CloseWithError(error_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("closeWithError:"), error_)
}
func (d DtGCDAsyncSocket) CompleteCurrentRead() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("completeCurrentRead"))
}
func (d DtGCDAsyncSocket) CompleteCurrentWrite() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("completeCurrentWrite"))
}
func (d DtGCDAsyncSocket) ConnectTimeoutError() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("connectTimeoutError"))
	return objectivec.Object{ID: rv}
}
func (d DtGCDAsyncSocket) ConnectToAddressError(address objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("connectToAddress:error:"), address, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("connectToAddress:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DtGCDAsyncSocket) ConnectToAddressViaInterfaceWithTimeoutError(address objectivec.IObject, interface_ objectivec.IObject, timeout float64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("connectToAddress:viaInterface:withTimeout:error:"), address, interface_, timeout, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("connectToAddress:viaInterface:withTimeout:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DtGCDAsyncSocket) ConnectToAddressWithTimeoutError(address objectivec.IObject, timeout float64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("connectToAddress:withTimeout:error:"), address, timeout, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("connectToAddress:withTimeout:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DtGCDAsyncSocket) ConnectToHostOnPortError(host objectivec.IObject, port uint16) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("connectToHost:onPort:error:"), host, port, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("connectToHost:onPort:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DtGCDAsyncSocket) ConnectToHostOnPortViaInterfaceWithTimeoutError(host objectivec.IObject, port uint16, interface_ objectivec.IObject, timeout float64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("connectToHost:onPort:viaInterface:withTimeout:error:"), host, port, interface_, timeout, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("connectToHost:onPort:viaInterface:withTimeout:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DtGCDAsyncSocket) ConnectToHostOnPortWithTimeoutError(host objectivec.IObject, port uint16, timeout float64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("connectToHost:onPort:withTimeout:error:"), host, port, timeout, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("connectToHost:onPort:withTimeout:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DtGCDAsyncSocket) ConnectWithAddress4Address6Error(address4 objectivec.IObject, address6 objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("connectWithAddress4:address6:error:"), address4, address6, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("connectWithAddress4:address6:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DtGCDAsyncSocket) ConnectedHost4() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("connectedHost4"))
	return objectivec.Object{ID: rv}
}
func (d DtGCDAsyncSocket) ConnectedHost6() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("connectedHost6"))
	return objectivec.Object{ID: rv}
}
func (d DtGCDAsyncSocket) ConnectedHostFromSocket4(socket4 int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("connectedHostFromSocket4:"), socket4)
	return objectivec.Object{ID: rv}
}
func (d DtGCDAsyncSocket) ConnectedHostFromSocket6(socket6 int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("connectedHostFromSocket6:"), socket6)
	return objectivec.Object{ID: rv}
}
func (d DtGCDAsyncSocket) ConnectedPort4() uint16 {
	rv := objc.SendIfResponds[uint16](d.ID, objc.Sel("connectedPort4"))
	return rv
}
func (d DtGCDAsyncSocket) ConnectedPort6() uint16 {
	rv := objc.SendIfResponds[uint16](d.ID, objc.Sel("connectedPort6"))
	return rv
}
func (d DtGCDAsyncSocket) ConnectedPortFromSocket4(socket4 int32) uint16 {
	rv := objc.SendIfResponds[uint16](d.ID, objc.Sel("connectedPortFromSocket4:"), socket4)
	return rv
}
func (d DtGCDAsyncSocket) ConnectedPortFromSocket6(socket6 int32) uint16 {
	rv := objc.SendIfResponds[uint16](d.ID, objc.Sel("connectedPortFromSocket6:"), socket6)
	return rv
}
func (d DtGCDAsyncSocket) ConnectionClosedError() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("connectionClosedError"))
	return objectivec.Object{ID: rv}
}
func (d DtGCDAsyncSocket) DidConnect(connect int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("didConnect:"), connect)
}
func (d DtGCDAsyncSocket) DidNotConnectError(connect int32, error_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("didNotConnect:error:"), connect, error_)
}
func (d DtGCDAsyncSocket) Disconnect() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("disconnect"))
}
func (d DtGCDAsyncSocket) DisconnectAfterReading() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("disconnectAfterReading"))
}
func (d DtGCDAsyncSocket) DisconnectAfterReadingAndWriting() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("disconnectAfterReadingAndWriting"))
}
func (d DtGCDAsyncSocket) DisconnectAfterWriting() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("disconnectAfterWriting"))
}
func (d DtGCDAsyncSocket) DoAccept(accept int32) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("doAccept:"), accept)
	return rv
}
func (d DtGCDAsyncSocket) DoConnectTimeout() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("doConnectTimeout"))
}
func (d DtGCDAsyncSocket) DoReadData() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("doReadData"))
}
func (d DtGCDAsyncSocket) DoReadEOF() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("doReadEOF"))
}
func (d DtGCDAsyncSocket) DoReadTimeout() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("doReadTimeout"))
}
func (d DtGCDAsyncSocket) DoReadTimeoutWithExtension(extension float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("doReadTimeoutWithExtension:"), extension)
}
func (d DtGCDAsyncSocket) DoWriteData() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("doWriteData"))
}
func (d DtGCDAsyncSocket) DoWriteTimeout() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("doWriteTimeout"))
}
func (d DtGCDAsyncSocket) DoWriteTimeoutWithExtension(extension float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("doWriteTimeoutWithExtension:"), extension)
}
func (d DtGCDAsyncSocket) EndConnectTimeout() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("endConnectTimeout"))
}
func (d DtGCDAsyncSocket) EndCurrentRead() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("endCurrentRead"))
}
func (d DtGCDAsyncSocket) EndCurrentWrite() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("endCurrentWrite"))
}
func (d DtGCDAsyncSocket) ErrnoError() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("errnoError"))
	return objectivec.Object{ID: rv}
}
func (d DtGCDAsyncSocket) ErrnoErrorWithReason(reason objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("errnoErrorWithReason:"), reason)
	return objectivec.Object{ID: rv}
}
func (d DtGCDAsyncSocket) FlushSSLBuffers() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("flushSSLBuffers"))
}
func (d DtGCDAsyncSocket) GetDelegateDelegateQueue(delegate *objc.ID, queue *objc.ID) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("getDelegate:delegateQueue:"), unsafe.Pointer(delegate), unsafe.Pointer(queue))
}
func (d DtGCDAsyncSocket) GetInterfaceAddress4Address6FromDescriptionPort(address4 *objc.ID, address6 *objc.ID, description objectivec.IObject, port uint16) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("getInterfaceAddress4:address6:fromDescription:port:"), unsafe.Pointer(address4), unsafe.Pointer(address6), description, port)
}
func (d DtGCDAsyncSocket) LocalHost4() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("localHost4"))
	return objectivec.Object{ID: rv}
}
func (d DtGCDAsyncSocket) LocalHost6() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("localHost6"))
	return objectivec.Object{ID: rv}
}
func (d DtGCDAsyncSocket) LocalHostFromSocket4(socket4 int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("localHostFromSocket4:"), socket4)
	return objectivec.Object{ID: rv}
}
func (d DtGCDAsyncSocket) LocalHostFromSocket6(socket6 int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("localHostFromSocket6:"), socket6)
	return objectivec.Object{ID: rv}
}
func (d DtGCDAsyncSocket) LocalPort4() uint16 {
	rv := objc.SendIfResponds[uint16](d.ID, objc.Sel("localPort4"))
	return rv
}
func (d DtGCDAsyncSocket) LocalPort6() uint16 {
	rv := objc.SendIfResponds[uint16](d.ID, objc.Sel("localPort6"))
	return rv
}
func (d DtGCDAsyncSocket) LocalPortFromSocket4(socket4 int32) uint16 {
	rv := objc.SendIfResponds[uint16](d.ID, objc.Sel("localPortFromSocket4:"), socket4)
	return rv
}
func (d DtGCDAsyncSocket) LocalPortFromSocket6(socket6 int32) uint16 {
	rv := objc.SendIfResponds[uint16](d.ID, objc.Sel("localPortFromSocket6:"), socket6)
	return rv
}
func (d DtGCDAsyncSocket) LookupDidFail(lookup int32, fail objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("lookup:didFail:"), lookup, fail)
}
func (d DtGCDAsyncSocket) LookupDidSucceedWithAddress4Address6(lookup int32, address4 objectivec.IObject, address6 objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("lookup:didSucceedWithAddress4:address6:"), lookup, address4, address6)
}
func (d DtGCDAsyncSocket) MarkSocketQueueTargetQueue(queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("markSocketQueueTargetQueue:"), queue)
}
func (d DtGCDAsyncSocket) MaybeClose() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("maybeClose"))
}
func (d DtGCDAsyncSocket) MaybeDequeueRead() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("maybeDequeueRead"))
}
func (d DtGCDAsyncSocket) MaybeDequeueWrite() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("maybeDequeueWrite"))
}
func (d DtGCDAsyncSocket) MaybeStartTLS() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("maybeStartTLS"))
}
func (d DtGCDAsyncSocket) OtherError(error_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("otherError:"), error_)
	return objectivec.Object{ID: rv}
}
func (d DtGCDAsyncSocket) PerformBlock(block VoidHandler) {
	_block0, _ := NewVoidBlock(block)
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("performBlock:"), _block0)
}
func (d DtGCDAsyncSocket) PreConnectWithInterfaceError(interface_ objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("preConnectWithInterface:error:"), interface_, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("preConnectWithInterface:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DtGCDAsyncSocket) ProgressOfReadReturningTagBytesDoneTotal(tag *int64, done *uint64, total *uint64) float32 {
	rv := objc.SendIfResponds[float32](d.ID, objc.Sel("progressOfReadReturningTag:bytesDone:total:"), tag, unsafe.Pointer(done), unsafe.Pointer(total))
	return rv
}
func (d DtGCDAsyncSocket) ProgressOfWriteReturningTagBytesDoneTotal(tag *int64, done *uint64, total *uint64) float32 {
	rv := objc.SendIfResponds[float32](d.ID, objc.Sel("progressOfWriteReturningTag:bytesDone:total:"), tag, unsafe.Pointer(done), unsafe.Pointer(total))
	return rv
}
func (d DtGCDAsyncSocket) ReadDataToDataWithTimeoutBufferBufferOffsetMaxLengthTag(data objectivec.IObject, timeout float64, buffer objectivec.IObject, offset uint64, length uint64, tag int64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("readDataToData:withTimeout:buffer:bufferOffset:maxLength:tag:"), data, timeout, buffer, offset, length, tag)
}
func (d DtGCDAsyncSocket) ReadDataToDataWithTimeoutBufferBufferOffsetTag(data objectivec.IObject, timeout float64, buffer objectivec.IObject, offset uint64, tag int64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("readDataToData:withTimeout:buffer:bufferOffset:tag:"), data, timeout, buffer, offset, tag)
}
func (d DtGCDAsyncSocket) ReadDataToDataWithTimeoutMaxLengthTag(data objectivec.IObject, timeout float64, length uint64, tag int64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("readDataToData:withTimeout:maxLength:tag:"), data, timeout, length, tag)
}
func (d DtGCDAsyncSocket) ReadDataToDataWithTimeoutTag(data objectivec.IObject, timeout float64, tag int64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("readDataToData:withTimeout:tag:"), data, timeout, tag)
}
func (d DtGCDAsyncSocket) ReadDataToLengthWithTimeoutBufferBufferOffsetTag(length uint64, timeout float64, buffer objectivec.IObject, offset uint64, tag int64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("readDataToLength:withTimeout:buffer:bufferOffset:tag:"), length, timeout, buffer, offset, tag)
}
func (d DtGCDAsyncSocket) ReadDataToLengthWithTimeoutTag(length uint64, timeout float64, tag int64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("readDataToLength:withTimeout:tag:"), length, timeout, tag)
}
func (d DtGCDAsyncSocket) ReadDataWithTimeoutBufferBufferOffsetMaxLengthTag(timeout float64, buffer objectivec.IObject, offset uint64, length uint64, tag int64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("readDataWithTimeout:buffer:bufferOffset:maxLength:tag:"), timeout, buffer, offset, length, tag)
}
func (d DtGCDAsyncSocket) ReadDataWithTimeoutBufferBufferOffsetTag(timeout float64, buffer objectivec.IObject, offset uint64, tag int64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("readDataWithTimeout:buffer:bufferOffset:tag:"), timeout, buffer, offset, tag)
}
func (d DtGCDAsyncSocket) ReadDataWithTimeoutTag(timeout float64, tag int64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("readDataWithTimeout:tag:"), timeout, tag)
}
func (d DtGCDAsyncSocket) ReadMaxedOutError() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("readMaxedOutError"))
	return objectivec.Object{ID: rv}
}
func (d DtGCDAsyncSocket) ReadTimeoutError() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("readTimeoutError"))
	return objectivec.Object{ID: rv}
}
func (d DtGCDAsyncSocket) ResumeReadSource() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("resumeReadSource"))
}
func (d DtGCDAsyncSocket) ResumeWriteSource() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("resumeWriteSource"))
}
func (d DtGCDAsyncSocket) SetDelegateDelegateQueue(delegate objectivec.IObject, queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDelegate:delegateQueue:"), delegate, queue)
}
func (d DtGCDAsyncSocket) SetDelegateDelegateQueueSynchronously(delegate objectivec.IObject, queue objectivec.IObject, synchronously bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDelegate:delegateQueue:synchronously:"), delegate, queue, synchronously)
}
func (d DtGCDAsyncSocket) SetDelegateSynchronously(delegate objectivec.IObject, synchronously bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDelegate:synchronously:"), delegate, synchronously)
}
func (d DtGCDAsyncSocket) SetDelegateQueueSynchronously(queue objectivec.IObject, synchronously bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDelegateQueue:synchronously:"), queue, synchronously)
}
func (d DtGCDAsyncSocket) SetupReadAndWriteSourcesForNewlyConnectedSocket(socket int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setupReadAndWriteSourcesForNewlyConnectedSocket:"), socket)
}
func (d DtGCDAsyncSocket) SetupReadTimerWithTimeout(timeout float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setupReadTimerWithTimeout:"), timeout)
}
func (d DtGCDAsyncSocket) SetupWriteTimerWithTimeout(timeout float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setupWriteTimerWithTimeout:"), timeout)
}
func (d DtGCDAsyncSocket) Socket4FD() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("socket4FD"))
	return rv
}
func (d DtGCDAsyncSocket) Socket6FD() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("socket6FD"))
	return rv
}
func (d DtGCDAsyncSocket) SocketFD() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("socketFD"))
	return rv
}
func (d DtGCDAsyncSocket) SslContext() SSLContextRef {
	rv := objc.SendIfResponds[SSLContextRef](d.ID, objc.Sel("sslContext"))
	return SSLContextRef(rv)
}
func (d DtGCDAsyncSocket) SslError(error_ int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sslError:"), error_)
	return objectivec.Object{ID: rv}
}
func (d DtGCDAsyncSocket) SslReadWithBufferLength(buffer unsafe.Pointer, length *uint64) int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("sslReadWithBuffer:length:"), buffer, unsafe.Pointer(length))
	return rv
}
func (d DtGCDAsyncSocket) SslWriteWithBufferLength(buffer unsafe.Pointer, length *uint64) int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("sslWriteWithBuffer:length:"), buffer, unsafe.Pointer(length))
	return rv
}
func (d DtGCDAsyncSocket) Ssl_continueSSLHandshake() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("ssl_continueSSLHandshake"))
}
func (d DtGCDAsyncSocket) Ssl_shouldTrustPeerStateIndex(peer bool, index int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("ssl_shouldTrustPeer:stateIndex:"), peer, index)
}
func (d DtGCDAsyncSocket) Ssl_startTLS() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("ssl_startTLS"))
}
func (d DtGCDAsyncSocket) StartConnectTimeout(timeout float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("startConnectTimeout:"), timeout)
}
func (d DtGCDAsyncSocket) StartTLS(tls objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("startTLS:"), tls)
}
func (d DtGCDAsyncSocket) SuspendReadSource() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("suspendReadSource"))
}
func (d DtGCDAsyncSocket) SuspendWriteSource() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("suspendWriteSource"))
}
func (d DtGCDAsyncSocket) SynchronouslySetDelegate(delegate objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("synchronouslySetDelegate:"), delegate)
}
func (d DtGCDAsyncSocket) SynchronouslySetDelegateDelegateQueue(delegate objectivec.IObject, queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("synchronouslySetDelegate:delegateQueue:"), delegate, queue)
}
func (d DtGCDAsyncSocket) SynchronouslySetDelegateQueue(queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("synchronouslySetDelegateQueue:"), queue)
}
func (d DtGCDAsyncSocket) UnmarkSocketQueueTargetQueue(queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("unmarkSocketQueueTargetQueue:"), queue)
}
func (d DtGCDAsyncSocket) UsingCFStreamForTLS() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("usingCFStreamForTLS"))
	return rv
}
func (d DtGCDAsyncSocket) UsingSecureTransportForTLS() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("usingSecureTransportForTLS"))
	return rv
}
func (d DtGCDAsyncSocket) WriteDataWithTimeoutTag(data objectivec.IObject, timeout float64, tag int64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("writeData:withTimeout:tag:"), data, timeout, tag)
}
func (d DtGCDAsyncSocket) WriteTimeoutError() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("writeTimeoutError"))
	return objectivec.Object{ID: rv}
}
func (d DtGCDAsyncSocket) InitWithDelegateDelegateQueue(delegate objectivec.IObject, queue objectivec.IObject) DtGCDAsyncSocket {
	rv := objc.SendIfResponds[DtGCDAsyncSocket](d.ID, objc.Sel("initWithDelegate:delegateQueue:"), delegate, queue)
	return rv
}
func (d DtGCDAsyncSocket) InitWithDelegateDelegateQueueSocketQueue(delegate objectivec.IObject, queue objectivec.IObject, queue2 objectivec.IObject) DtGCDAsyncSocket {
	rv := objc.SendIfResponds[DtGCDAsyncSocket](d.ID, objc.Sel("initWithDelegate:delegateQueue:socketQueue:"), delegate, queue, queue2)
	return rv
}
func (d DtGCDAsyncSocket) InitWithSocketQueue(queue objectivec.IObject) DtGCDAsyncSocket {
	rv := objc.SendIfResponds[DtGCDAsyncSocket](d.ID, objc.Sel("initWithSocketQueue:"), queue)
	return rv
}

func (_DtGCDAsyncSocketClass DtGCDAsyncSocketClass) CRData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DtGCDAsyncSocketClass.class), objc.Sel("CRData"))
	return objectivec.Object{ID: rv}
}
func (_DtGCDAsyncSocketClass DtGCDAsyncSocketClass) CRLFData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DtGCDAsyncSocketClass.class), objc.Sel("CRLFData"))
	return objectivec.Object{ID: rv}
}
func (_DtGCDAsyncSocketClass DtGCDAsyncSocketClass) LFData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DtGCDAsyncSocketClass.class), objc.Sel("LFData"))
	return objectivec.Object{ID: rv}
}
func (_DtGCDAsyncSocketClass DtGCDAsyncSocketClass) ZeroData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DtGCDAsyncSocketClass.class), objc.Sel("ZeroData"))
	return objectivec.Object{ID: rv}
}
func (_DtGCDAsyncSocketClass DtGCDAsyncSocketClass) GaiError(error_ int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DtGCDAsyncSocketClass.class), objc.Sel("gaiError:"), error_)
	return objectivec.Object{ID: rv}
}
func (_DtGCDAsyncSocketClass DtGCDAsyncSocketClass) GetHostPortFamilyFromAddress(host *objc.ID, port *uint16, family string, address objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DtGCDAsyncSocketClass.class), objc.Sel("getHost:port:family:fromAddress:"), unsafe.Pointer(host), unsafe.Pointer(port), unsafe.Pointer(unsafe.StringData(family+"\x00")), address)
	return rv
}
func (_DtGCDAsyncSocketClass DtGCDAsyncSocketClass) GetHostPortFromAddress(host *objc.ID, port *uint16, address objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DtGCDAsyncSocketClass.class), objc.Sel("getHost:port:fromAddress:"), unsafe.Pointer(host), unsafe.Pointer(port), address)
	return rv
}
func (_DtGCDAsyncSocketClass DtGCDAsyncSocketClass) HostFromAddress(address objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DtGCDAsyncSocketClass.class), objc.Sel("hostFromAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (_DtGCDAsyncSocketClass DtGCDAsyncSocketClass) HostFromSockaddr4(sockaddr4 *SockaddrIn) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DtGCDAsyncSocketClass.class), objc.Sel("hostFromSockaddr4:"), unsafe.Pointer(sockaddr4))
	return objectivec.Object{ID: rv}
}
func (_DtGCDAsyncSocketClass DtGCDAsyncSocketClass) HostFromSockaddr6(sockaddr6 *SockaddrIn6) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DtGCDAsyncSocketClass.class), objc.Sel("hostFromSockaddr6:"), unsafe.Pointer(sockaddr6))
	return objectivec.Object{ID: rv}
}
func (_DtGCDAsyncSocketClass DtGCDAsyncSocketClass) IsIPv4Address(iPv4Address objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DtGCDAsyncSocketClass.class), objc.Sel("isIPv4Address:"), iPv4Address)
	return rv
}
func (_DtGCDAsyncSocketClass DtGCDAsyncSocketClass) IsIPv6Address(iPv6Address objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DtGCDAsyncSocketClass.class), objc.Sel("isIPv6Address:"), iPv6Address)
	return rv
}
func (_DtGCDAsyncSocketClass DtGCDAsyncSocketClass) LookupHostPortError(host objectivec.IObject, port uint16) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DtGCDAsyncSocketClass.class), objc.Sel("lookupHost:port:error:"), host, port, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (_DtGCDAsyncSocketClass DtGCDAsyncSocketClass) PortFromAddress(address objectivec.IObject) uint16 {
	rv := objc.SendIfResponds[uint16](objc.ID(_DtGCDAsyncSocketClass.class), objc.Sel("portFromAddress:"), address)
	return rv
}
func (_DtGCDAsyncSocketClass DtGCDAsyncSocketClass) PortFromSockaddr4(sockaddr4 *SockaddrIn) uint16 {
	rv := objc.SendIfResponds[uint16](objc.ID(_DtGCDAsyncSocketClass.class), objc.Sel("portFromSockaddr4:"), unsafe.Pointer(sockaddr4))
	return rv
}
func (_DtGCDAsyncSocketClass DtGCDAsyncSocketClass) PortFromSockaddr6(sockaddr6 *SockaddrIn6) uint16 {
	rv := objc.SendIfResponds[uint16](objc.ID(_DtGCDAsyncSocketClass.class), objc.Sel("portFromSockaddr6:"), unsafe.Pointer(sockaddr6))
	return rv
}

func (d DtGCDAsyncSocket) IsIPv4Enabled() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isIPv4Enabled"))
	return rv
}
func (d DtGCDAsyncSocket) SetIPv4Enabled(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIPv4Enabled:"), value)
}
func (d DtGCDAsyncSocket) IsIPv4PreferredOverIPv6() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isIPv4PreferredOverIPv6"))
	return rv
}
func (d DtGCDAsyncSocket) SetIPv4PreferredOverIPv6(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIPv4PreferredOverIPv6:"), value)
}
func (d DtGCDAsyncSocket) IsIPv6Enabled() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isIPv6Enabled"))
	return rv
}
func (d DtGCDAsyncSocket) SetIPv6Enabled(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIPv6Enabled:"), value)
}
func (d DtGCDAsyncSocket) AutoDisconnectOnClosedReadStream() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("autoDisconnectOnClosedReadStream"))
	return rv
}
func (d DtGCDAsyncSocket) SetAutoDisconnectOnClosedReadStream(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAutoDisconnectOnClosedReadStream:"), value)
}
func (d DtGCDAsyncSocket) ConnectedAddress() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("connectedAddress"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (d DtGCDAsyncSocket) ConnectedHost() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("connectedHost"))
	return foundation.NSStringFromID(rv).String()
}
func (d DtGCDAsyncSocket) ConnectedPort() uint16 {
	rv := objc.SendIfResponds[uint16](d.ID, objc.Sel("connectedPort"))
	return rv
}
func (d DtGCDAsyncSocket) Delegate() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("delegate"))
	return objectivec.Object{ID: rv}
}
func (d DtGCDAsyncSocket) SetDelegate(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDelegate:"), value)
}
func (d DtGCDAsyncSocket) DelegateQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("delegateQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (d DtGCDAsyncSocket) SetDelegateQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDelegateQueue:"), value)
}
func (d DtGCDAsyncSocket) IsConnected() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isConnected"))
	return rv
}
func (d DtGCDAsyncSocket) IsDisconnected() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isDisconnected"))
	return rv
}
func (d DtGCDAsyncSocket) IsIPv4() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isIPv4"))
	return rv
}
func (d DtGCDAsyncSocket) IsIPv6() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isIPv6"))
	return rv
}
func (d DtGCDAsyncSocket) IsSecure() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isSecure"))
	return rv
}
func (d DtGCDAsyncSocket) LocalAddress() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("localAddress"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (d DtGCDAsyncSocket) LocalHost() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("localHost"))
	return foundation.NSStringFromID(rv).String()
}
func (d DtGCDAsyncSocket) LocalPort() uint16 {
	rv := objc.SendIfResponds[uint16](d.ID, objc.Sel("localPort"))
	return rv
}
func (d DtGCDAsyncSocket) UserData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("userData"))
	return objectivec.Object{ID: rv}
}
func (d DtGCDAsyncSocket) SetUserData(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setUserData:"), value)
}

// PerformBlockSync is a synchronous wrapper around [DtGCDAsyncSocket.PerformBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DtGCDAsyncSocket) PerformBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	d.PerformBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
