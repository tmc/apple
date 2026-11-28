// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PPSSubmissionRecord] class.
var (
	_PPSSubmissionRecordClass     PPSSubmissionRecordClass
	_PPSSubmissionRecordClassOnce sync.Once
)

func getPPSSubmissionRecordClass() PPSSubmissionRecordClass {
	_PPSSubmissionRecordClassOnce.Do(func() {
		_PPSSubmissionRecordClass = PPSSubmissionRecordClass{class: objc.GetClass("PPSSubmissionRecord")}
	})
	return _PPSSubmissionRecordClass
}

// GetPPSSubmissionRecordClass returns the class object for PPSSubmissionRecord.
func GetPPSSubmissionRecordClass() PPSSubmissionRecordClass {
	return getPPSSubmissionRecordClass()
}

type PPSSubmissionRecordClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PPSSubmissionRecordClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PPSSubmissionRecordClass) Alloc() PPSSubmissionRecord {
	rv := objc.SendIfResponds[PPSSubmissionRecord](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PPSSubmissionRecord.Cleanup]
//   - [PPSSubmissionRecord.ContextDictionary]
//   - [PPSSubmissionRecord.SetContextDictionary]
//   - [PPSSubmissionRecord.FilePath]
//   - [PPSSubmissionRecord.SetFilePath]
//   - [PPSSubmissionRecord.FileType]
//   - [PPSSubmissionRecord.SetFileType]
//   - [PPSSubmissionRecord.IsExpedited]
//   - [PPSSubmissionRecord.SetIsExpedited]
//   - [PPSSubmissionRecord.IsValid]
//   - [PPSSubmissionRecord.IssueCategory]
//   - [PPSSubmissionRecord.SetIssueCategory]
//   - [PPSSubmissionRecord.IssueDescription]
//   - [PPSSubmissionRecord.SetIssueDescription]
//   - [PPSSubmissionRecord.RecordType]
//   - [PPSSubmissionRecord.SetRecordType]
//   - [PPSSubmissionRecord.TargetContainer]
//   - [PPSSubmissionRecord.SetTargetContainer]
type PPSSubmissionRecord struct {
	objectivec.Object
}

// PPSSubmissionRecordFromID constructs a [PPSSubmissionRecord] from an objc.ID.
func PPSSubmissionRecordFromID(id objc.ID) PPSSubmissionRecord {
	return PPSSubmissionRecord{objectivec.Object{ID: id}}
}

// Ensure PPSSubmissionRecord implements IPPSSubmissionRecord.
var _ IPPSSubmissionRecord = PPSSubmissionRecord{}

// An interface definition for the [PPSSubmissionRecord] class.
//
// # Methods
//
//   - [IPPSSubmissionRecord.Cleanup]
//   - [IPPSSubmissionRecord.ContextDictionary]
//   - [IPPSSubmissionRecord.SetContextDictionary]
//   - [IPPSSubmissionRecord.FilePath]
//   - [IPPSSubmissionRecord.SetFilePath]
//   - [IPPSSubmissionRecord.FileType]
//   - [IPPSSubmissionRecord.SetFileType]
//   - [IPPSSubmissionRecord.IsExpedited]
//   - [IPPSSubmissionRecord.SetIsExpedited]
//   - [IPPSSubmissionRecord.IsValid]
//   - [IPPSSubmissionRecord.IssueCategory]
//   - [IPPSSubmissionRecord.SetIssueCategory]
//   - [IPPSSubmissionRecord.IssueDescription]
//   - [IPPSSubmissionRecord.SetIssueDescription]
//   - [IPPSSubmissionRecord.RecordType]
//   - [IPPSSubmissionRecord.SetRecordType]
//   - [IPPSSubmissionRecord.TargetContainer]
//   - [IPPSSubmissionRecord.SetTargetContainer]
type IPPSSubmissionRecord interface {
	objectivec.IObject

	// Topic: Methods

	Cleanup()
	ContextDictionary() foundation.INSDictionary
	SetContextDictionary(value foundation.INSDictionary)
	FilePath() foundation.NSURL
	SetFilePath(value foundation.NSURL)
	FileType() string
	SetFileType(value string)
	IsExpedited() bool
	SetIsExpedited(value bool)
	IsValid() bool
	IssueCategory() string
	SetIssueCategory(value string)
	IssueDescription() string
	SetIssueDescription(value string)
	RecordType() string
	SetRecordType(value string)
	TargetContainer() string
	SetTargetContainer(value string)
}

// Init initializes the instance.
func (p PPSSubmissionRecord) Init() PPSSubmissionRecord {
	rv := objc.SendIfResponds[PPSSubmissionRecord](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PPSSubmissionRecord) Autorelease() PPSSubmissionRecord {
	rv := objc.SendIfResponds[PPSSubmissionRecord](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPPSSubmissionRecord creates a new PPSSubmissionRecord instance.
func NewPPSSubmissionRecord() PPSSubmissionRecord {
	class := getPPSSubmissionRecordClass()
	rv := objc.SendIfResponds[PPSSubmissionRecord](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PPSSubmissionRecord) Cleanup() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("cleanup"))
}

func (p PPSSubmissionRecord) ContextDictionary() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("contextDictionary"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PPSSubmissionRecord) SetContextDictionary(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setContextDictionary:"), value)
}
func (p PPSSubmissionRecord) FilePath() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("filePath"))
	return foundation.NSURLFromID(objc.ID(rv))
}
func (p PPSSubmissionRecord) SetFilePath(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setFilePath:"), value)
}
func (p PPSSubmissionRecord) FileType() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("fileType"))
	return foundation.NSStringFromID(rv).String()
}
func (p PPSSubmissionRecord) SetFileType(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setFileType:"), objc.String(value))
}
func (p PPSSubmissionRecord) IsExpedited() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isExpedited"))
	return rv
}
func (p PPSSubmissionRecord) SetIsExpedited(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setIsExpedited:"), value)
}
func (p PPSSubmissionRecord) IsValid() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isValid"))
	return rv
}
func (p PPSSubmissionRecord) IssueCategory() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("issueCategory"))
	return foundation.NSStringFromID(rv).String()
}
func (p PPSSubmissionRecord) SetIssueCategory(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setIssueCategory:"), objc.String(value))
}
func (p PPSSubmissionRecord) IssueDescription() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("issueDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (p PPSSubmissionRecord) SetIssueDescription(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setIssueDescription:"), objc.String(value))
}
func (p PPSSubmissionRecord) RecordType() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("recordType"))
	return foundation.NSStringFromID(rv).String()
}
func (p PPSSubmissionRecord) SetRecordType(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setRecordType:"), objc.String(value))
}
func (p PPSSubmissionRecord) TargetContainer() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("targetContainer"))
	return foundation.NSStringFromID(rv).String()
}
func (p PPSSubmissionRecord) SetTargetContainer(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTargetContainer:"), objc.String(value))
}
