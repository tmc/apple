// Code generated from Apple documentation for performancecontrolkit. DO NOT EDIT.

package performancecontrolkit

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// CLPCReportingAccess protocol.
type CLPCReportingAccess interface {
	objectivec.IObject

	// ReadDeltaStats protocol.
	ReadDeltaStats(stats []objectivec.IObject) objectivec.IObject

	// EnableStatsError protocol.
	EnableStatsError(stats objectivec.IObject) (bool, error)

	// SetNumberOfThreadGroupsError protocol.
	SetNumberOfThreadGroupsError(groups objectivec.IObject) error

	// SetPreviousTimestampError protocol.
	SetPreviousTimestampError(timestamp objectivec.IObject) error

	// EnabledStats protocol.
	EnabledStats() objectivec.IObject

	// ReadStats protocol.
	ReadStats(stats []objectivec.IObject) objectivec.IObject

	// SchemaIDForStatIDError protocol.
	SchemaIDForStatIDError(id uint64) (uint64, error)

	// SetTGSortingMetricError protocol.
	SetTGSortingMetricError(metric uint64) (bool, error)

	// SupportedStats protocol.
	SupportedStats() objectivec.IObject
}

// CLPCReportingAccessObject wraps an existing Objective-C object that conforms to the CLPCReportingAccess protocol.
type CLPCReportingAccessObject struct {
	objectivec.Object
}

func (o CLPCReportingAccessObject) BaseObject() objectivec.Object {
	return o.Object
}

// CLPCReportingAccessObjectFromID constructs a [CLPCReportingAccessObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func CLPCReportingAccessObjectFromID(id objc.ID) CLPCReportingAccessObject {
	return CLPCReportingAccessObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o CLPCReportingAccessObject) ReadDeltaStats(stats []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("readDeltaStats:"), objectivec.IObjectSliceToNSArray(stats))
	return objectivec.Object{ID: rv}
}
func (o CLPCReportingAccessObject) EnableStatsError(stats objectivec.IObject) (bool, error) {
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("enableStats:error:"), stats)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o CLPCReportingAccessObject) SetNumberOfThreadGroupsError(groups objectivec.IObject) error {
	return objc.CallWithError(o.ID, objc.Sel("setNumberOfThreadGroups:error:"), groups)
}
func (o CLPCReportingAccessObject) SetPreviousTimestampError(timestamp objectivec.IObject) error {
	return objc.CallWithError(o.ID, objc.Sel("setPreviousTimestamp:error:"), timestamp)
}
func (o CLPCReportingAccessObject) EnabledStats() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("enabledStats"))
	return objectivec.Object{ID: rv}
}
func (o CLPCReportingAccessObject) ReadStats(stats []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("readStats:"), objectivec.IObjectSliceToNSArray(stats))
	return objectivec.Object{ID: rv}
}
func (o CLPCReportingAccessObject) SchemaIDForStatIDError(id uint64) (uint64, error) {
	rv, err := objc.SendWithError[uint64](o.ID, objc.Sel("schemaIDForStatID:error:"), id)
	if err != nil {
		return 0, err
	}
	return rv, nil
}
func (o CLPCReportingAccessObject) SetTGSortingMetricError(metric uint64) (bool, error) {
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("setTGSortingMetric:error:"), metric)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o CLPCReportingAccessObject) SupportedStats() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("supportedStats"))
	return objectivec.Object{ID: rv}
}
