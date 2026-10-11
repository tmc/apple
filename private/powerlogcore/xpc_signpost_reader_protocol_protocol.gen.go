// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// XPCSignpostReaderProtocol protocol.
type XPCSignpostReaderProtocol interface {
	objectivec.IObject

	// AggregateSignpostDataWithReply protocol.
	AggregateSignpostDataWithReply(data objectivec.IObject, reply unsafe.Pointer)

	// GenerateMSSReportForRAPIDWithReply protocol.
	GenerateMSSReportForRAPIDWithReply(rapid objectivec.IObject, reply unsafe.Pointer)

	// GenerateMSSReportForTaskingWithReply protocol.
	GenerateMSSReportForTaskingWithReply(tasking objectivec.IObject, reply unsafe.Pointer)

	// ReadRawSignpostDataWithReply protocol.
	ReadRawSignpostDataWithReply(data objectivec.IObject, reply unsafe.Pointer)

	// SubmitSignpostDataWithConfigWithReply protocol.
	SubmitSignpostDataWithConfigWithReply(config objectivec.IObject, reply unsafe.Pointer)

	// SummarizeSignpostMetricsWithReply protocol.
	SummarizeSignpostMetricsWithReply(metrics objectivec.IObject, reply unsafe.Pointer)
}

// XPCSignpostReaderProtocolObject wraps an existing Objective-C object that conforms to the XPCSignpostReaderProtocol protocol.
type XPCSignpostReaderProtocolObject struct {
	objectivec.Object
}

func (o XPCSignpostReaderProtocolObject) BaseObject() objectivec.Object {
	return o.Object
}

// XPCSignpostReaderProtocolObjectFromID constructs a [XPCSignpostReaderProtocolObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func XPCSignpostReaderProtocolObjectFromID(id objc.ID) XPCSignpostReaderProtocolObject {
	return XPCSignpostReaderProtocolObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o XPCSignpostReaderProtocolObject) AggregateSignpostDataWithReply(data objectivec.IObject, reply unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("aggregateSignpostData:withReply:"), data, reply)
}
func (o XPCSignpostReaderProtocolObject) GenerateMSSReportForRAPIDWithReply(rapid objectivec.IObject, reply unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("generateMSSReportForRAPID:withReply:"), rapid, reply)
}
func (o XPCSignpostReaderProtocolObject) GenerateMSSReportForTaskingWithReply(tasking objectivec.IObject, reply unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("generateMSSReportForTasking:withReply:"), tasking, reply)
}
func (o XPCSignpostReaderProtocolObject) ReadRawSignpostDataWithReply(data objectivec.IObject, reply unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("readRawSignpostData:withReply:"), data, reply)
}
func (o XPCSignpostReaderProtocolObject) SubmitSignpostDataWithConfigWithReply(config objectivec.IObject, reply unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("submitSignpostDataWithConfig:withReply:"), config, reply)
}
func (o XPCSignpostReaderProtocolObject) SummarizeSignpostMetricsWithReply(metrics objectivec.IObject, reply unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("summarizeSignpostMetrics:withReply:"), metrics, reply)
}
