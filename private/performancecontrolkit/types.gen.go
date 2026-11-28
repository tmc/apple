// Code generated from Apple documentation for performancecontrolkit. DO NOT EDIT.

package performancecontrolkit

import (
	"github.com/tmc/apple/foundation"
)

// C struct types

// CLPC
type CLPC struct {
	Object          uint32
	Connect         uint32
	Rpc_buffer      [1]uint64
	Rpc_buffer_size uint64
}

// ChannelList
type ChannelList struct {
	Channels *foundation.NSMutableDictionary
}

// LPGMInfo
type LPGMInfo struct {
	Info              ResponseInfo
	Package_energy_nj uint64
	Lpgm_timestamp    uint64
	Lpgm_target       float32
}

// ResponseInfo
type ResponseInfo struct {
	Id       uint32
	Version  uint16
	Reserved uint16
	Size     uint64
}

// SampleList
type SampleList struct {
	Samples *foundation.NSMutableDictionary
}

// Service
type Service struct {
	Object  uint32
	Connect uint32
}

// Subscription
type Subscription struct {
	Subscription        IOReportSubscriptionCFRef
	Subscribed_channels *foundation.NSMutableDictionary
}

// IOReportSubscriptionCF
type IOReportSubscriptionCF struct {
}
