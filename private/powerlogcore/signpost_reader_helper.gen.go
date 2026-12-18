// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostReaderHelper] class.
var (
	_SignpostReaderHelperClass     SignpostReaderHelperClass
	_SignpostReaderHelperClassOnce sync.Once
)

func getSignpostReaderHelperClass() SignpostReaderHelperClass {
	_SignpostReaderHelperClassOnce.Do(func() {
		_SignpostReaderHelperClass = SignpostReaderHelperClass{class: objc.GetClass("SignpostReaderHelper")}
	})
	return _SignpostReaderHelperClass
}

// GetSignpostReaderHelperClass returns the class object for SignpostReaderHelper.
func GetSignpostReaderHelperClass() SignpostReaderHelperClass {
	return getSignpostReaderHelperClass()
}

type SignpostReaderHelperClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostReaderHelperClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostReaderHelperClass) Alloc() SignpostReaderHelper {
	rv := objc.SendIfResponds[SignpostReaderHelper](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostReaderHelper.CloseXPCConnection]
//   - [SignpostReaderHelper.ConnectionToServer]
//   - [SignpostReaderHelper.SetConnectionToServer]
//   - [SignpostReaderHelper.CreateXPCConnection]
//   - [SignpostReaderHelper.CustomGetNearestMidnight]
//   - [SignpostReaderHelper.GenerateRapidMSSWithStartDateEndDateAtPath]
//   - [SignpostReaderHelper.GenerateRapidSignpostSummaryWithStartDateEndDate]
//   - [SignpostReaderHelper.GenerateSignpostSubmissionWithTagConfigWithAllowlistWithStartDateWithEndDateIncludeSPFile]
//   - [SignpostReaderHelper.GenerateTaskingMSSWithStartDateEndDateAtPath]
//   - [SignpostReaderHelper.GetSignpostMetricsWithStartDateWithEndDateProcessMXSignpostCollectStateIntervalsChunkIntervalsStateAwareClientsAllowlist]
//   - [SignpostReaderHelper.GetSignpostSummaryWithAllowlistWithStartDateWithEndDate]
//   - [SignpostReaderHelper.ProcessSignpostWithConfigWithServiceType]
type SignpostReaderHelper struct {
	objectivec.Object
}

// SignpostReaderHelperFromID constructs a [SignpostReaderHelper] from an objc.ID.
func SignpostReaderHelperFromID(id objc.ID) SignpostReaderHelper {
	return SignpostReaderHelper{objectivec.Object{ID: id}}
}

// Ensure SignpostReaderHelper implements ISignpostReaderHelper.
var _ ISignpostReaderHelper = SignpostReaderHelper{}

// An interface definition for the [SignpostReaderHelper] class.
//
// # Methods
//
//   - [ISignpostReaderHelper.CloseXPCConnection]
//   - [ISignpostReaderHelper.ConnectionToServer]
//   - [ISignpostReaderHelper.SetConnectionToServer]
//   - [ISignpostReaderHelper.CreateXPCConnection]
//   - [ISignpostReaderHelper.CustomGetNearestMidnight]
//   - [ISignpostReaderHelper.GenerateRapidMSSWithStartDateEndDateAtPath]
//   - [ISignpostReaderHelper.GenerateRapidSignpostSummaryWithStartDateEndDate]
//   - [ISignpostReaderHelper.GenerateSignpostSubmissionWithTagConfigWithAllowlistWithStartDateWithEndDateIncludeSPFile]
//   - [ISignpostReaderHelper.GenerateTaskingMSSWithStartDateEndDateAtPath]
//   - [ISignpostReaderHelper.GetSignpostMetricsWithStartDateWithEndDateProcessMXSignpostCollectStateIntervalsChunkIntervalsStateAwareClientsAllowlist]
//   - [ISignpostReaderHelper.GetSignpostSummaryWithAllowlistWithStartDateWithEndDate]
//   - [ISignpostReaderHelper.ProcessSignpostWithConfigWithServiceType]
type ISignpostReaderHelper interface {
	objectivec.IObject

	// Topic: Methods

	CloseXPCConnection()
	ConnectionToServer() foundation.NSXPCConnection
	SetConnectionToServer(value foundation.NSXPCConnection)
	CreateXPCConnection() objectivec.IObject
	CustomGetNearestMidnight() objectivec.IObject
	GenerateRapidMSSWithStartDateEndDateAtPath(date objectivec.IObject, date2 objectivec.IObject, path objectivec.IObject) objectivec.IObject
	GenerateRapidSignpostSummaryWithStartDateEndDate(date objectivec.IObject, date2 objectivec.IObject) objectivec.IObject
	GenerateSignpostSubmissionWithTagConfigWithAllowlistWithStartDateWithEndDateIncludeSPFile(config objectivec.IObject, allowlist objectivec.IObject, date objectivec.IObject, date2 objectivec.IObject, sPFile bool) objectivec.IObject
	GenerateTaskingMSSWithStartDateEndDateAtPath(date objectivec.IObject, date2 objectivec.IObject, path objectivec.IObject) objectivec.IObject
	GetSignpostMetricsWithStartDateWithEndDateProcessMXSignpostCollectStateIntervalsChunkIntervalsStateAwareClientsAllowlist(date objectivec.IObject, date2 objectivec.IObject, mXSignpost bool, intervals bool, intervals2 objectivec.IObject, allowlist objectivec.IObject) objectivec.IObject
	GetSignpostSummaryWithAllowlistWithStartDateWithEndDate(allowlist objectivec.IObject, date objectivec.IObject, date2 objectivec.IObject) objectivec.IObject
	ProcessSignpostWithConfigWithServiceType(config objectivec.IObject, type_ int32) objectivec.IObject
}

// Init initializes the instance.
func (s SignpostReaderHelper) Init() SignpostReaderHelper {
	rv := objc.SendIfResponds[SignpostReaderHelper](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostReaderHelper) Autorelease() SignpostReaderHelper {
	rv := objc.SendIfResponds[SignpostReaderHelper](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostReaderHelper creates a new SignpostReaderHelper instance.
func NewSignpostReaderHelper() SignpostReaderHelper {
	class := getSignpostReaderHelperClass()
	rv := objc.SendIfResponds[SignpostReaderHelper](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SignpostReaderHelper) CloseXPCConnection() {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("closeXPCConnection"))
}
func (s SignpostReaderHelper) CreateXPCConnection() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("createXPCConnection"))
	return objectivec.Object{ID: rv}
}
func (s SignpostReaderHelper) CustomGetNearestMidnight() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("customGetNearestMidnight"))
	return objectivec.Object{ID: rv}
}
func (s SignpostReaderHelper) GenerateRapidMSSWithStartDateEndDateAtPath(date objectivec.IObject, date2 objectivec.IObject, path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("generateRapidMSSWithStartDate:endDate:atPath:"), date, date2, path)
	return objectivec.Object{ID: rv}
}
func (s SignpostReaderHelper) GenerateRapidSignpostSummaryWithStartDateEndDate(date objectivec.IObject, date2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("generateRapidSignpostSummaryWithStartDate:endDate:"), date, date2)
	return objectivec.Object{ID: rv}
}
func (s SignpostReaderHelper) GenerateSignpostSubmissionWithTagConfigWithAllowlistWithStartDateWithEndDateIncludeSPFile(config objectivec.IObject, allowlist objectivec.IObject, date objectivec.IObject, date2 objectivec.IObject, sPFile bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("generateSignpostSubmissionWithTagConfig:withAllowlist:withStartDate:withEndDate:includeSPFile:"), config, allowlist, date, date2, sPFile)
	return objectivec.Object{ID: rv}
}
func (s SignpostReaderHelper) GenerateTaskingMSSWithStartDateEndDateAtPath(date objectivec.IObject, date2 objectivec.IObject, path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("generateTaskingMSSWithStartDate:endDate:atPath:"), date, date2, path)
	return objectivec.Object{ID: rv}
}
func (s SignpostReaderHelper) GetSignpostMetricsWithStartDateWithEndDateProcessMXSignpostCollectStateIntervalsChunkIntervalsStateAwareClientsAllowlist(date objectivec.IObject, date2 objectivec.IObject, mXSignpost bool, intervals bool, intervals2 objectivec.IObject, allowlist objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("getSignpostMetricsWithStartDate:withEndDate:processMXSignpost:collectStateIntervals:chunkIntervals:stateAwareClientsAllowlist:"), date, date2, mXSignpost, intervals, intervals2, allowlist)
	return objectivec.Object{ID: rv}
}
func (s SignpostReaderHelper) GetSignpostSummaryWithAllowlistWithStartDateWithEndDate(allowlist objectivec.IObject, date objectivec.IObject, date2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("getSignpostSummaryWithAllowlist:withStartDate:withEndDate:"), allowlist, date, date2)
	return objectivec.Object{ID: rv}
}
func (s SignpostReaderHelper) ProcessSignpostWithConfigWithServiceType(config objectivec.IObject, type_ int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processSignpostWithConfig:withServiceType:"), config, type_)
	return objectivec.Object{ID: rv}
}

func (_SignpostReaderHelperClass SignpostReaderHelperClass) ExtractStateIntervalsFromSignpostData(data objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostReaderHelperClass.class), objc.Sel("extractStateIntervalsFromSignpostData:"), data)
	return objectivec.Object{ID: rv}
}

func (s SignpostReaderHelper) ConnectionToServer() foundation.NSXPCConnection {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("connectionToServer"))
	return foundation.NSXPCConnectionFromID(objc.ID(rv))
}
func (s SignpostReaderHelper) SetConnectionToServer(value foundation.NSXPCConnection) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setConnectionToServer:"), value)
}
