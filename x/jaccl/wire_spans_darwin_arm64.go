//go:build darwin && arm64

package jaccl

import (
	"sort"

	"github.com/tmc/apple/x/unifiedtrace"
)

type wireSpanSample struct {
	postRecvNS  uint64
	stageCopyNS uint64
	postSendNS  uint64
	pollWaitNS  uint64
	reduceNS    uint64
}

type wireSpanSink struct {
	clk     *unifiedtrace.MachClock
	samples []wireSpanSample
}

var activeWireSpans *wireSpanSink

func newWireSpanSink(capN int) *wireSpanSink {
	clk, _ := unifiedtrace.NewMachClock()
	return &wireSpanSink{
		clk:     clk,
		samples: make([]wireSpanSample, 0, capN),
	}
}

func (s *wireSpanSink) nowNS() uint64 {
	if s.clk == nil {
		return 0
	}
	return s.clk.AbsoluteNowNS()
}

func (s *wireSpanSink) record(sample wireSpanSample) {
	if len(s.samples) < cap(s.samples) {
		s.samples = append(s.samples, sample)
	}
}

type wireSpanSummary struct {
	n         int
	postRecv  uint64
	stageCopy uint64
	postSend  uint64
	pollWait  uint64
	reduce    uint64
	total     uint64
}

func p50U64(vals []uint64) uint64 {
	if len(vals) == 0 {
		return 0
	}
	cp := append([]uint64(nil), vals...)
	sort.Slice(cp, func(i, j int) bool { return cp[i] < cp[j] })
	return cp[len(cp)/2]
}

func (s *wireSpanSink) summarize() wireSpanSummary {
	n := len(s.samples)
	if n == 0 {
		return wireSpanSummary{}
	}
	pr := make([]uint64, n)
	sc := make([]uint64, n)
	ps := make([]uint64, n)
	pw := make([]uint64, n)
	rd := make([]uint64, n)
	tot := make([]uint64, n)
	for i, sp := range s.samples {
		pr[i] = sp.postRecvNS
		sc[i] = sp.stageCopyNS
		ps[i] = sp.postSendNS
		pw[i] = sp.pollWaitNS
		rd[i] = sp.reduceNS
		tot[i] = sp.postRecvNS + sp.stageCopyNS + sp.postSendNS + sp.pollWaitNS + sp.reduceNS
	}
	return wireSpanSummary{
		n:         n,
		postRecv:  p50U64(pr),
		stageCopy: p50U64(sc),
		postSend:  p50U64(ps),
		pollWait:  p50U64(pw),
		reduce:    p50U64(rd),
		total:     p50U64(tot),
	}
}
