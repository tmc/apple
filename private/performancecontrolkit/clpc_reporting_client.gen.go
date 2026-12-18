// Code generated from Apple documentation for performancecontrolkit. DO NOT EDIT.

package performancecontrolkit

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CLPCReportingClient] class.
var (
	_CLPCReportingClientClass     CLPCReportingClientClass
	_CLPCReportingClientClassOnce sync.Once
)

func getCLPCReportingClientClass() CLPCReportingClientClass {
	_CLPCReportingClientClassOnce.Do(func() {
		_CLPCReportingClientClass = CLPCReportingClientClass{class: objc.GetClass("CLPCReportingClient")}
	})
	return _CLPCReportingClientClass
}

// GetCLPCReportingClientClass returns the class object for CLPCReportingClient.
func GetCLPCReportingClientClass() CLPCReportingClientClass {
	return getCLPCReportingClientClass()
}

type CLPCReportingClientClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CLPCReportingClientClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CLPCReportingClientClass) Alloc() CLPCReportingClient {
	rv := objc.SendIfResponds[CLPCReportingClient](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CLPCReportingClient.EnableStatsError]
//   - [CLPCReportingClient.EnabledStats]
//   - [CLPCReportingClient.ReadDeltaStats]
//   - [CLPCReportingClient.ReadStats]
//   - [CLPCReportingClient.SchemaIDForStatIDError]
//   - [CLPCReportingClient.SetNumberOfThreadGroupsError]
//   - [CLPCReportingClient.SetPreviousTimestampError]
//   - [CLPCReportingClient.SetTGSortingMetricError]
//   - [CLPCReportingClient.SupportedStats]
type CLPCReportingClient struct {
	CLPCUserClient
}

// CLPCReportingClientFromID constructs a [CLPCReportingClient] from an objc.ID.
func CLPCReportingClientFromID(id objc.ID) CLPCReportingClient {
	return CLPCReportingClient{CLPCUserClient: CLPCUserClientFromID(id)}
}

// Ensure CLPCReportingClient implements ICLPCReportingClient.
var _ ICLPCReportingClient = CLPCReportingClient{}

// An interface definition for the [CLPCReportingClient] class.
//
// # Methods
//
//   - [ICLPCReportingClient.EnableStatsError]
//   - [ICLPCReportingClient.EnabledStats]
//   - [ICLPCReportingClient.ReadDeltaStats]
//   - [ICLPCReportingClient.ReadStats]
//   - [ICLPCReportingClient.SchemaIDForStatIDError]
//   - [ICLPCReportingClient.SetNumberOfThreadGroupsError]
//   - [ICLPCReportingClient.SetPreviousTimestampError]
//   - [ICLPCReportingClient.SetTGSortingMetricError]
//   - [ICLPCReportingClient.SupportedStats]
type ICLPCReportingClient interface {
	ICLPCUserClient

	// Topic: Methods

	EnableStatsError(stats objectivec.IObject) (bool, error)
	EnabledStats() objectivec.IObject
	ReadDeltaStats(stats *objc.ID) objectivec.IObject
	ReadStats(stats *objc.ID) objectivec.IObject
	SchemaIDForStatIDError(id uint64) (uint64, error)
	SetNumberOfThreadGroupsError(groups objectivec.IObject) error
	SetPreviousTimestampError(timestamp objectivec.IObject) error
	SetTGSortingMetricError(metric uint64) (bool, error)
	SupportedStats() objectivec.IObject
}

// Init initializes the instance.
func (c CLPCReportingClient) Init() CLPCReportingClient {
	rv := objc.SendIfResponds[CLPCReportingClient](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CLPCReportingClient) Autorelease() CLPCReportingClient {
	rv := objc.SendIfResponds[CLPCReportingClient](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCLPCReportingClient creates a new CLPCReportingClient instance.
func NewCLPCReportingClient() CLPCReportingClient {
	class := getCLPCReportingClientClass()
	rv := objc.SendIfResponds[CLPCReportingClient](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCLPCReportingClientWithValue(init_ *objc.ID) CLPCReportingClient {
	instance := getCLPCReportingClientClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("init:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CLPCReportingClient{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("init:"), unsafe.Pointer(init_))
	return CLPCReportingClientFromID(rv)
}

func (c CLPCReportingClient) EnableStatsError(stats objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("enableStats:error:"), stats, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("enableStats:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CLPCReportingClient) EnabledStats() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("enabledStats"))
	return objectivec.Object{ID: rv}
}
func (c CLPCReportingClient) ReadDeltaStats(stats *objc.ID) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("readDeltaStats:"), unsafe.Pointer(stats))
	return objectivec.Object{ID: rv}
}
func (c CLPCReportingClient) ReadStats(stats *objc.ID) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("readStats:"), unsafe.Pointer(stats))
	return objectivec.Object{ID: rv}
}
func (c CLPCReportingClient) SchemaIDForStatIDError(id uint64) (uint64, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("schemaIDForStatID:error:"), id, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}
func (c CLPCReportingClient) SetNumberOfThreadGroupsError(groups objectivec.IObject) error {
	var errorPtr objc.ID
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setNumberOfThreadGroups:error:"), groups, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return foundation.NSErrorFrom(errorPtr)
	}
	return nil

}
func (c CLPCReportingClient) SetPreviousTimestampError(timestamp objectivec.IObject) error {
	var errorPtr objc.ID
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setPreviousTimestamp:error:"), timestamp, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return foundation.NSErrorFrom(errorPtr)
	}
	return nil

}
func (c CLPCReportingClient) SetTGSortingMetricError(metric uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("setTGSortingMetric:error:"), metric, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("setTGSortingMetric:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CLPCReportingClient) SupportedStats() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("supportedStats"))
	return objectivec.Object{ID: rv}
}
