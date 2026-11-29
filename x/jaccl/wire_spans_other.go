//go:build !(darwin && arm64)

package jaccl

type wireSpanSample struct {
	postRecvNS  uint64
	stageCopyNS uint64
	postSendNS  uint64
	pollWaitNS  uint64
	reduceNS    uint64
}

type wireSpanSink struct{}

var activeWireSpans *wireSpanSink

func (*wireSpanSink) nowNS() uint64         { return 0 }
func (*wireSpanSink) record(wireSpanSample) {}
