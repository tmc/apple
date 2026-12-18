// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLArchiveManager] class.
var (
	_PLArchiveManagerClass     PLArchiveManagerClass
	_PLArchiveManagerClassOnce sync.Once
)

func getPLArchiveManagerClass() PLArchiveManagerClass {
	_PLArchiveManagerClassOnce.Do(func() {
		_PLArchiveManagerClass = PLArchiveManagerClass{class: objc.GetClass("PLArchiveManager")}
	})
	return _PLArchiveManagerClass
}

// GetPLArchiveManagerClass returns the class object for PLArchiveManager.
func GetPLArchiveManagerClass() PLArchiveManagerClass {
	return getPLArchiveManagerClass()
}

type PLArchiveManagerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLArchiveManagerClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLArchiveManagerClass) Alloc() PLArchiveManager {
	rv := objc.SendIfResponds[PLArchiveManager](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLArchiveManager.BGSQLDBDuration]
//   - [PLArchiveManager.SetBGSQLDBDuration]
//   - [PLArchiveManager.CESQLDBDuration]
//   - [PLArchiveManager.SetCESQLDBDuration]
//   - [PLArchiveManager.EPSQLDBDuration]
//   - [PLArchiveManager.SetEPSQLDBDuration]
//   - [PLArchiveManager.EPSQLVacuumInterval]
//   - [PLArchiveManager.SetEPSQLVacuumInterval]
//   - [PLArchiveManager.PLSQLDBDuration]
//   - [PLArchiveManager.SetPLSQLDBDuration]
//   - [PLArchiveManager.XCSQLDBDuration]
//   - [PLArchiveManager.SetXCSQLDBDuration]
//   - [PLArchiveManager.ArchiveJobs]
//   - [PLArchiveManager.SetArchiveJobs]
//   - [PLArchiveManager.ArchiveRetention]
//   - [PLArchiveManager.SetArchiveRetention]
//   - [PLArchiveManager.Cleanup]
//   - [PLArchiveManager.DeprecateTables]
//   - [PLArchiveManager.DeprecateTablesBGSQL]
//   - [PLArchiveManager.DeprecateTablesEPSQL]
//   - [PLArchiveManager.DeprecateTablesXCSQL]
//   - [PLArchiveManager.Disable]
//   - [PLArchiveManager.EliglibleToVacuumEPSQLForDate]
//   - [PLArchiveManager.Enable]
//   - [PLArchiveManager.Enabled]
//   - [PLArchiveManager.SetEnabled]
//   - [PLArchiveManager.FireArchiveListener]
//   - [PLArchiveManager.SetFireArchiveListener]
//   - [PLArchiveManager.GetArchivingCriteria]
//   - [PLArchiveManager.HandleFailureForArchiveEntry]
//   - [PLArchiveManager.Interrupted]
//   - [PLArchiveManager.SetInterrupted]
//   - [PLArchiveManager.Interval]
//   - [PLArchiveManager.SetInterval]
//   - [PLArchiveManager.IsInterrupted]
//   - [PLArchiveManager.LastEPSQLVacuumDate]
//   - [PLArchiveManager.SetLastEPSQLVacuumDate]
//   - [PLArchiveManager.Migrate]
//   - [PLArchiveManager.MigrateArchive]
//   - [PLArchiveManager.MonotonicResetOccurred]
//   - [PLArchiveManager.SetMonotonicResetOccurred]
//   - [PLArchiveManager.MustRunInterval]
//   - [PLArchiveManager.SetMustRunInterval]
//   - [PLArchiveManager.NotificationBlocks]
//   - [PLArchiveManager.SetNotificationBlocks]
//   - [PLArchiveManager.Recover]
//   - [PLArchiveManager.RegisterForArchivingNotificationUsingBlock]
//   - [PLArchiveManager.RunActivityWithLastCompletedDate]
//   - [PLArchiveManager.RunArchiveJobs]
//   - [PLArchiveManager.RunInitialActivity]
//   - [PLArchiveManager.ScheduleArchiveJobs]
//   - [PLArchiveManager.TrimBackgroundProcessingLog]
//   - [PLArchiveManager.TrimCleanEnergyLog]
//   - [PLArchiveManager.TrimExtendedPersistenceLog]
//   - [PLArchiveManager.TrimXcodeOrganizerLog]
//   - [PLArchiveManager.DebugDescription]
//   - [PLArchiveManager.Description]
//   - [PLArchiveManager.Hash]
//   - [PLArchiveManager.Superclass]
type PLArchiveManager struct {
	objectivec.Object
}

// PLArchiveManagerFromID constructs a [PLArchiveManager] from an objc.ID.
func PLArchiveManagerFromID(id objc.ID) PLArchiveManager {
	return PLArchiveManager{objectivec.Object{ID: id}}
}

// Ensure PLArchiveManager implements IPLArchiveManager.
var _ IPLArchiveManager = PLArchiveManager{}

// An interface definition for the [PLArchiveManager] class.
//
// # Methods
//
//   - [IPLArchiveManager.BGSQLDBDuration]
//   - [IPLArchiveManager.SetBGSQLDBDuration]
//   - [IPLArchiveManager.CESQLDBDuration]
//   - [IPLArchiveManager.SetCESQLDBDuration]
//   - [IPLArchiveManager.EPSQLDBDuration]
//   - [IPLArchiveManager.SetEPSQLDBDuration]
//   - [IPLArchiveManager.EPSQLVacuumInterval]
//   - [IPLArchiveManager.SetEPSQLVacuumInterval]
//   - [IPLArchiveManager.PLSQLDBDuration]
//   - [IPLArchiveManager.SetPLSQLDBDuration]
//   - [IPLArchiveManager.XCSQLDBDuration]
//   - [IPLArchiveManager.SetXCSQLDBDuration]
//   - [IPLArchiveManager.ArchiveJobs]
//   - [IPLArchiveManager.SetArchiveJobs]
//   - [IPLArchiveManager.ArchiveRetention]
//   - [IPLArchiveManager.SetArchiveRetention]
//   - [IPLArchiveManager.Cleanup]
//   - [IPLArchiveManager.DeprecateTables]
//   - [IPLArchiveManager.DeprecateTablesBGSQL]
//   - [IPLArchiveManager.DeprecateTablesEPSQL]
//   - [IPLArchiveManager.DeprecateTablesXCSQL]
//   - [IPLArchiveManager.Disable]
//   - [IPLArchiveManager.EliglibleToVacuumEPSQLForDate]
//   - [IPLArchiveManager.Enable]
//   - [IPLArchiveManager.Enabled]
//   - [IPLArchiveManager.SetEnabled]
//   - [IPLArchiveManager.FireArchiveListener]
//   - [IPLArchiveManager.SetFireArchiveListener]
//   - [IPLArchiveManager.GetArchivingCriteria]
//   - [IPLArchiveManager.HandleFailureForArchiveEntry]
//   - [IPLArchiveManager.Interrupted]
//   - [IPLArchiveManager.SetInterrupted]
//   - [IPLArchiveManager.Interval]
//   - [IPLArchiveManager.SetInterval]
//   - [IPLArchiveManager.IsInterrupted]
//   - [IPLArchiveManager.LastEPSQLVacuumDate]
//   - [IPLArchiveManager.SetLastEPSQLVacuumDate]
//   - [IPLArchiveManager.Migrate]
//   - [IPLArchiveManager.MigrateArchive]
//   - [IPLArchiveManager.MonotonicResetOccurred]
//   - [IPLArchiveManager.SetMonotonicResetOccurred]
//   - [IPLArchiveManager.MustRunInterval]
//   - [IPLArchiveManager.SetMustRunInterval]
//   - [IPLArchiveManager.NotificationBlocks]
//   - [IPLArchiveManager.SetNotificationBlocks]
//   - [IPLArchiveManager.Recover]
//   - [IPLArchiveManager.RegisterForArchivingNotificationUsingBlock]
//   - [IPLArchiveManager.RunActivityWithLastCompletedDate]
//   - [IPLArchiveManager.RunArchiveJobs]
//   - [IPLArchiveManager.RunInitialActivity]
//   - [IPLArchiveManager.ScheduleArchiveJobs]
//   - [IPLArchiveManager.TrimBackgroundProcessingLog]
//   - [IPLArchiveManager.TrimCleanEnergyLog]
//   - [IPLArchiveManager.TrimExtendedPersistenceLog]
//   - [IPLArchiveManager.TrimXcodeOrganizerLog]
//   - [IPLArchiveManager.DebugDescription]
//   - [IPLArchiveManager.Description]
//   - [IPLArchiveManager.Hash]
//   - [IPLArchiveManager.Superclass]
type IPLArchiveManager interface {
	objectivec.IObject

	// Topic: Methods

	BGSQLDBDuration() float64
	SetBGSQLDBDuration(value float64)
	CESQLDBDuration() float64
	SetCESQLDBDuration(value float64)
	EPSQLDBDuration() float64
	SetEPSQLDBDuration(value float64)
	EPSQLVacuumInterval() float64
	SetEPSQLVacuumInterval(value float64)
	PLSQLDBDuration() float64
	SetPLSQLDBDuration(value float64)
	XCSQLDBDuration() float64
	SetXCSQLDBDuration(value float64)
	ArchiveJobs() foundation.INSArray
	SetArchiveJobs(value foundation.INSArray)
	ArchiveRetention() float64
	SetArchiveRetention(value float64)
	Cleanup()
	DeprecateTables()
	DeprecateTablesBGSQL()
	DeprecateTablesEPSQL()
	DeprecateTablesXCSQL()
	Disable()
	EliglibleToVacuumEPSQLForDate(date objectivec.IObject) bool
	Enable()
	Enabled() bool
	SetEnabled(value bool)
	FireArchiveListener() IPLCFNotificationOperatorComposition
	SetFireArchiveListener(value IPLCFNotificationOperatorComposition)
	GetArchivingCriteria() objectivec.IObject
	HandleFailureForArchiveEntry(failure int64, entry objectivec.IObject)
	Interrupted() bool
	SetInterrupted(value bool)
	Interval() float64
	SetInterval(value float64)
	IsInterrupted() bool
	LastEPSQLVacuumDate() foundation.NSDate
	SetLastEPSQLVacuumDate(value foundation.NSDate)
	Migrate()
	MigrateArchive(archive objectivec.IObject)
	MonotonicResetOccurred() bool
	SetMonotonicResetOccurred(value bool)
	MustRunInterval() float64
	SetMustRunInterval(value float64)
	NotificationBlocks() foundation.INSArray
	SetNotificationBlocks(value foundation.INSArray)
	Recover()
	RegisterForArchivingNotificationUsingBlock(block VoidHandler)
	RunActivityWithLastCompletedDate(date objectivec.IObject)
	RunArchiveJobs()
	RunInitialActivity()
	ScheduleArchiveJobs()
	TrimBackgroundProcessingLog()
	TrimCleanEnergyLog()
	TrimExtendedPersistenceLog()
	TrimXcodeOrganizerLog()
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (p PLArchiveManager) Init() PLArchiveManager {
	rv := objc.SendIfResponds[PLArchiveManager](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLArchiveManager) Autorelease() PLArchiveManager {
	rv := objc.SendIfResponds[PLArchiveManager](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLArchiveManager creates a new PLArchiveManager instance.
func NewPLArchiveManager() PLArchiveManager {
	class := getPLArchiveManagerClass()
	rv := objc.SendIfResponds[PLArchiveManager](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PLArchiveManager) Cleanup() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("cleanup"))
}
func (p PLArchiveManager) DeprecateTables() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("deprecateTables"))
}
func (p PLArchiveManager) DeprecateTablesBGSQL() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("deprecateTablesBGSQL"))
}
func (p PLArchiveManager) DeprecateTablesEPSQL() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("deprecateTablesEPSQL"))
}
func (p PLArchiveManager) DeprecateTablesXCSQL() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("deprecateTablesXCSQL"))
}
func (p PLArchiveManager) Disable() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("disable"))
}
func (p PLArchiveManager) EliglibleToVacuumEPSQLForDate(date objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("eliglibleToVacuumEPSQLForDate:"), date)
	return rv
}
func (p PLArchiveManager) Enable() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("enable"))
}
func (p PLArchiveManager) GetArchivingCriteria() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getArchivingCriteria"))
	return objectivec.Object{ID: rv}
}
func (p PLArchiveManager) HandleFailureForArchiveEntry(failure int64, entry objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("handleFailure:forArchiveEntry:"), failure, entry)
}
func (p PLArchiveManager) IsInterrupted() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isInterrupted"))
	return rv
}
func (p PLArchiveManager) Migrate() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("migrate"))
}
func (p PLArchiveManager) MigrateArchive(archive objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("migrateArchive:"), archive)
}
func (p PLArchiveManager) Recover() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("recover"))
}
func (p PLArchiveManager) RegisterForArchivingNotificationUsingBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("registerForArchivingNotificationUsingBlock:"), _block0)
}
func (p PLArchiveManager) RunActivityWithLastCompletedDate(date objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("runActivityWithLastCompletedDate:"), date)
}
func (p PLArchiveManager) RunArchiveJobs() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("runArchiveJobs"))
}
func (p PLArchiveManager) RunInitialActivity() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("runInitialActivity"))
}
func (p PLArchiveManager) ScheduleArchiveJobs() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("scheduleArchiveJobs"))
}
func (p PLArchiveManager) TrimBackgroundProcessingLog() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("trimBackgroundProcessingLog"))
}
func (p PLArchiveManager) TrimCleanEnergyLog() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("trimCleanEnergyLog"))
}
func (p PLArchiveManager) TrimExtendedPersistenceLog() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("trimExtendedPersistenceLog"))
}
func (p PLArchiveManager) TrimXcodeOrganizerLog() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("trimXcodeOrganizerLog"))
}

func (_PLArchiveManagerClass PLArchiveManagerClass) AllArchivePaths() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLArchiveManagerClass.class), objc.Sel("allArchivePaths"))
	return objectivec.Object{ID: rv}
}
func (_PLArchiveManagerClass PLArchiveManagerClass) ArchiveEntriesFinished() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLArchiveManagerClass.class), objc.Sel("archiveEntriesFinished"))
	return objectivec.Object{ID: rv}
}
func (_PLArchiveManagerClass PLArchiveManagerClass) ArchiveEntriesUnfinished() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLArchiveManagerClass.class), objc.Sel("archiveEntriesUnfinished"))
	return objectivec.Object{ID: rv}
}
func (_PLArchiveManagerClass PLArchiveManagerClass) ArchiveEntriesWithComparisons(comparisons objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLArchiveManagerClass.class), objc.Sel("archiveEntriesWithComparisons:"), comparisons)
	return objectivec.Object{ID: rv}
}
func (_PLArchiveManagerClass PLArchiveManagerClass) ArchiveForDate(date objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLArchiveManagerClass.class), objc.Sel("archiveForDate:"), date)
	return objectivec.Object{ID: rv}
}
func (_PLArchiveManagerClass PLArchiveManagerClass) LastArchivePath() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLArchiveManagerClass.class), objc.Sel("lastArchivePath"))
	return objectivec.Object{ID: rv}
}
func (_PLArchiveManagerClass PLArchiveManagerClass) SharedInstance() PLArchiveManager {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLArchiveManagerClass.class), objc.Sel("sharedInstance"))
	return PLArchiveManagerFromID(rv)
}
func (_PLArchiveManagerClass PLArchiveManagerClass) StorageQueue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLArchiveManagerClass.class), objc.Sel("storageQueue"))
	return objectivec.Object{ID: rv}
}
func (_PLArchiveManagerClass PLArchiveManagerClass) SystemTimeChangedByOffset(offset float64) {
	objc.SendIfResponds[struct{}](objc.ID(_PLArchiveManagerClass.class), objc.Sel("systemTimeChangedByOffset:"), offset)
}
func (_PLArchiveManagerClass PLArchiveManagerClass) WorkQueue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLArchiveManagerClass.class), objc.Sel("workQueue"))
	return objectivec.Object{ID: rv}
}

func (p PLArchiveManager) BGSQLDBDuration() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("BGSQLDBDuration"))
	return rv
}
func (p PLArchiveManager) SetBGSQLDBDuration(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setBGSQLDBDuration:"), value)
}
func (p PLArchiveManager) CESQLDBDuration() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("CESQLDBDuration"))
	return rv
}
func (p PLArchiveManager) SetCESQLDBDuration(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCESQLDBDuration:"), value)
}
func (p PLArchiveManager) EPSQLDBDuration() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("EPSQLDBDuration"))
	return rv
}
func (p PLArchiveManager) SetEPSQLDBDuration(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEPSQLDBDuration:"), value)
}
func (p PLArchiveManager) EPSQLVacuumInterval() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("EPSQLVacuumInterval"))
	return rv
}
func (p PLArchiveManager) SetEPSQLVacuumInterval(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEPSQLVacuumInterval:"), value)
}
func (p PLArchiveManager) PLSQLDBDuration() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("PLSQLDBDuration"))
	return rv
}
func (p PLArchiveManager) SetPLSQLDBDuration(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setPLSQLDBDuration:"), value)
}
func (p PLArchiveManager) XCSQLDBDuration() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("XCSQLDBDuration"))
	return rv
}
func (p PLArchiveManager) SetXCSQLDBDuration(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setXCSQLDBDuration:"), value)
}
func (p PLArchiveManager) ArchiveJobs() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("archiveJobs"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLArchiveManager) SetArchiveJobs(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setArchiveJobs:"), value)
}
func (p PLArchiveManager) ArchiveRetention() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("archiveRetention"))
	return rv
}
func (p PLArchiveManager) SetArchiveRetention(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setArchiveRetention:"), value)
}
func (p PLArchiveManager) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLArchiveManager) Description() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLArchiveManager) Enabled() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("enabled"))
	return rv
}
func (p PLArchiveManager) SetEnabled(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEnabled:"), value)
}
func (p PLArchiveManager) FireArchiveListener() IPLCFNotificationOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("fireArchiveListener"))
	return PLCFNotificationOperatorCompositionFromID(objc.ID(rv))
}
func (p PLArchiveManager) SetFireArchiveListener(value IPLCFNotificationOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setFireArchiveListener:"), value)
}
func (p PLArchiveManager) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("hash"))
	return rv
}
func (p PLArchiveManager) Interrupted() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("interrupted"))
	return rv
}
func (p PLArchiveManager) SetInterrupted(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setInterrupted:"), value)
}
func (p PLArchiveManager) Interval() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("interval"))
	return rv
}
func (p PLArchiveManager) SetInterval(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setInterval:"), value)
}
func (p PLArchiveManager) LastEPSQLVacuumDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastEPSQLVacuumDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLArchiveManager) SetLastEPSQLVacuumDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setLastEPSQLVacuumDate:"), value)
}
func (p PLArchiveManager) MonotonicResetOccurred() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("monotonicResetOccurred"))
	return rv
}
func (p PLArchiveManager) SetMonotonicResetOccurred(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setMonotonicResetOccurred:"), value)
}
func (p PLArchiveManager) MustRunInterval() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("mustRunInterval"))
	return rv
}
func (p PLArchiveManager) SetMustRunInterval(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setMustRunInterval:"), value)
}
func (p PLArchiveManager) NotificationBlocks() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("notificationBlocks"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLArchiveManager) SetNotificationBlocks(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setNotificationBlocks:"), value)
}
func (p PLArchiveManager) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](p.ID, objc.Sel("superclass"))
	return rv
}

// RegisterForArchivingNotificationUsingBlockSync is a synchronous wrapper around [PLArchiveManager.RegisterForArchivingNotificationUsingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLArchiveManager) RegisterForArchivingNotificationUsingBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	p.RegisterForArchivingNotificationUsingBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
