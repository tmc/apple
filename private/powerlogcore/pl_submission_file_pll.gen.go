// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLSubmissionFilePLL] class.
var (
	_PLSubmissionFilePLLClass     PLSubmissionFilePLLClass
	_PLSubmissionFilePLLClassOnce sync.Once
)

func getPLSubmissionFilePLLClass() PLSubmissionFilePLLClass {
	_PLSubmissionFilePLLClassOnce.Do(func() {
		_PLSubmissionFilePLLClass = PLSubmissionFilePLLClass{class: objc.GetClass("PLSubmissionFilePLL")}
	})
	return _PLSubmissionFilePLLClass
}

// GetPLSubmissionFilePLLClass returns the class object for PLSubmissionFilePLL.
func GetPLSubmissionFilePLLClass() PLSubmissionFilePLLClass {
	return getPLSubmissionFilePLLClass()
}

type PLSubmissionFilePLLClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLSubmissionFilePLLClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLSubmissionFilePLLClass) Alloc() PLSubmissionFilePLL {
	rv := objc.SendIfResponds[PLSubmissionFilePLL](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLSubmissionFilePLL.BaseCADictionary]
//   - [PLSubmissionFilePLL.CopyAndPrepareLog]
//   - [PLSubmissionFilePLL.CopyArchiveAtPathTo]
//   - [PLSubmissionFilePLL.CopyLastArchiveToPath]
//   - [PLSubmissionFilePLL.CopyPowerlogToPath]
//   - [PLSubmissionFilePLL.CopyUpgradePowerlogToPath]
//   - [PLSubmissionFilePLL.DeclaredRetentionIsExactly24HoursForLegacyEntryKeyConfig]
//   - [PLSubmissionFilePLL.DeclaredRetentionIsExactly24HoursForTimeToLiveInDays]
//   - [PLSubmissionFilePLL.EmitCopyResult]
//   - [PLSubmissionFilePLL.EmitDecompressionResult]
//   - [PLSubmissionFilePLL.EmitFileExists]
//   - [PLSubmissionFilePLL.EmitPreparationResult]
//   - [PLSubmissionFilePLL.Flush]
//   - [PLSubmissionFilePLL.GenerateSubmissionTagForCurrentLog]
//   - [PLSubmissionFilePLL.IsEnergyTasking]
//   - [PLSubmissionFilePLL.SetIsEnergyTasking]
//   - [PLSubmissionFilePLL.LogSubmissionSizeToAnalyticsWithUncompressedSize]
//   - [PLSubmissionFilePLL.PrepareDatabaseAtPath]
//   - [PLSubmissionFilePLL.TableHas24HourRetention]
//   - [PLSubmissionFilePLL.TrialsTaskingTrimFiltersForTablesBeforeDate]
//   - [PLSubmissionFilePLL.UpdateSubmissionTagWithConnection]
type PLSubmissionFilePLL struct {
	PLSubmissionFile
}

// PLSubmissionFilePLLFromID constructs a [PLSubmissionFilePLL] from an objc.ID.
func PLSubmissionFilePLLFromID(id objc.ID) PLSubmissionFilePLL {
	return PLSubmissionFilePLL{PLSubmissionFile: PLSubmissionFileFromID(id)}
}

// Ensure PLSubmissionFilePLL implements IPLSubmissionFilePLL.
var _ IPLSubmissionFilePLL = PLSubmissionFilePLL{}

// An interface definition for the [PLSubmissionFilePLL] class.
//
// # Methods
//
//   - [IPLSubmissionFilePLL.BaseCADictionary]
//   - [IPLSubmissionFilePLL.CopyAndPrepareLog]
//   - [IPLSubmissionFilePLL.CopyArchiveAtPathTo]
//   - [IPLSubmissionFilePLL.CopyLastArchiveToPath]
//   - [IPLSubmissionFilePLL.CopyPowerlogToPath]
//   - [IPLSubmissionFilePLL.CopyUpgradePowerlogToPath]
//   - [IPLSubmissionFilePLL.DeclaredRetentionIsExactly24HoursForLegacyEntryKeyConfig]
//   - [IPLSubmissionFilePLL.DeclaredRetentionIsExactly24HoursForTimeToLiveInDays]
//   - [IPLSubmissionFilePLL.EmitCopyResult]
//   - [IPLSubmissionFilePLL.EmitDecompressionResult]
//   - [IPLSubmissionFilePLL.EmitFileExists]
//   - [IPLSubmissionFilePLL.EmitPreparationResult]
//   - [IPLSubmissionFilePLL.Flush]
//   - [IPLSubmissionFilePLL.GenerateSubmissionTagForCurrentLog]
//   - [IPLSubmissionFilePLL.IsEnergyTasking]
//   - [IPLSubmissionFilePLL.SetIsEnergyTasking]
//   - [IPLSubmissionFilePLL.LogSubmissionSizeToAnalyticsWithUncompressedSize]
//   - [IPLSubmissionFilePLL.PrepareDatabaseAtPath]
//   - [IPLSubmissionFilePLL.TableHas24HourRetention]
//   - [IPLSubmissionFilePLL.TrialsTaskingTrimFiltersForTablesBeforeDate]
//   - [IPLSubmissionFilePLL.UpdateSubmissionTagWithConnection]
type IPLSubmissionFilePLL interface {
	IPLSubmissionFile

	// Topic: Methods

	BaseCADictionary() objectivec.IObject
	CopyAndPrepareLog() bool
	CopyArchiveAtPathTo(path objectivec.IObject, to objectivec.IObject) bool
	CopyLastArchiveToPath(path objectivec.IObject) bool
	CopyPowerlogToPath(path objectivec.IObject) bool
	CopyUpgradePowerlogToPath(path objectivec.IObject) bool
	DeclaredRetentionIsExactly24HoursForLegacyEntryKeyConfig(config objectivec.IObject) bool
	DeclaredRetentionIsExactly24HoursForTimeToLiveInDays(days uint64) bool
	EmitCopyResult(result bool)
	EmitDecompressionResult(result bool)
	EmitFileExists(exists bool)
	EmitPreparationResult(result bool)
	Flush()
	GenerateSubmissionTagForCurrentLog()
	IsEnergyTasking() bool
	SetIsEnergyTasking(value bool)
	LogSubmissionSizeToAnalyticsWithUncompressedSize(analytics uint64, size uint64)
	PrepareDatabaseAtPath(path objectivec.IObject) bool
	TableHas24HourRetention(retention objectivec.IObject) bool
	TrialsTaskingTrimFiltersForTablesBeforeDate(tables objectivec.IObject, date objectivec.IObject) objectivec.IObject
	UpdateSubmissionTagWithConnection(connection objectivec.IObject) objectivec.IObject
}

// Init initializes the instance.
func (p PLSubmissionFilePLL) Init() PLSubmissionFilePLL {
	rv := objc.SendIfResponds[PLSubmissionFilePLL](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLSubmissionFilePLL) Autorelease() PLSubmissionFilePLL {
	rv := objc.SendIfResponds[PLSubmissionFilePLL](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLSubmissionFilePLL creates a new PLSubmissionFilePLL instance.
func NewPLSubmissionFilePLL() PLSubmissionFilePLL {
	class := getPLSubmissionFilePLLClass()
	rv := objc.SendIfResponds[PLSubmissionFilePLL](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLSubmissionFilePLLWithConfig(config objectivec.IObject) PLSubmissionFilePLL {
	instance := getPLSubmissionFilePLLClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfig:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLSubmissionFilePLL{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfig:"), config)
	return PLSubmissionFilePLLFromID(rv)
}

func (p PLSubmissionFilePLL) BaseCADictionary() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("baseCADictionary"))
	return objectivec.Object{ID: rv}
}
func (p PLSubmissionFilePLL) CopyAndPrepareLog() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("copyAndPrepareLog"))
	return rv
}
func (p PLSubmissionFilePLL) CopyArchiveAtPathTo(path objectivec.IObject, to objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("copyArchiveAtPath:to:"), path, to)
	return rv
}
func (p PLSubmissionFilePLL) CopyLastArchiveToPath(path objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("copyLastArchiveToPath:"), path)
	return rv
}
func (p PLSubmissionFilePLL) CopyPowerlogToPath(path objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("copyPowerlogToPath:"), path)
	return rv
}
func (p PLSubmissionFilePLL) CopyUpgradePowerlogToPath(path objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("copyUpgradePowerlogToPath:"), path)
	return rv
}
func (p PLSubmissionFilePLL) DeclaredRetentionIsExactly24HoursForLegacyEntryKeyConfig(config objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("declaredRetentionIsExactly24HoursForLegacyEntryKeyConfig:"), config)
	return rv
}
func (p PLSubmissionFilePLL) DeclaredRetentionIsExactly24HoursForTimeToLiveInDays(days uint64) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("declaredRetentionIsExactly24HoursForTimeToLiveInDays:"), days)
	return rv
}
func (p PLSubmissionFilePLL) EmitCopyResult(result bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("emitCopyResult:"), result)
}
func (p PLSubmissionFilePLL) EmitDecompressionResult(result bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("emitDecompressionResult:"), result)
}
func (p PLSubmissionFilePLL) EmitFileExists(exists bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("emitFileExists:"), exists)
}
func (p PLSubmissionFilePLL) EmitPreparationResult(result bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("emitPreparationResult:"), result)
}
func (p PLSubmissionFilePLL) Flush() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("flush"))
}
func (p PLSubmissionFilePLL) GenerateSubmissionTagForCurrentLog() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("generateSubmissionTagForCurrentLog"))
}
func (p PLSubmissionFilePLL) LogSubmissionSizeToAnalyticsWithUncompressedSize(analytics uint64, size uint64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logSubmissionSizeToAnalytics:withUncompressedSize:"), analytics, size)
}
func (p PLSubmissionFilePLL) PrepareDatabaseAtPath(path objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("prepareDatabaseAtPath:"), path)
	return rv
}
func (p PLSubmissionFilePLL) TableHas24HourRetention(retention objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("tableHas24HourRetention:"), retention)
	return rv
}
func (p PLSubmissionFilePLL) TrialsTaskingTrimFiltersForTablesBeforeDate(tables objectivec.IObject, date objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("trialsTaskingTrimFiltersForTables:beforeDate:"), tables, date)
	return objectivec.Object{ID: rv}
}
func (p PLSubmissionFilePLL) UpdateSubmissionTagWithConnection(connection objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("updateSubmissionTagWithConnection:"), connection)
	return objectivec.Object{ID: rv}
}

func (p PLSubmissionFilePLL) IsEnergyTasking() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isEnergyTasking"))
	return rv
}
func (p PLSubmissionFilePLL) SetIsEnergyTasking(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setIsEnergyTasking:"), value)
}
