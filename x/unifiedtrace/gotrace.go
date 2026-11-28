//go:build darwin

package unifiedtrace

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
)

// Go execution trace v2 event constants (Go 1.25–1.27 wire format).
const (
	evNone              byte = 0
	evEventBatch        byte = 1
	evStacks            byte = 2
	evStack             byte = 3
	evStrings           byte = 4
	evString            byte = 5
	evCPUSamples        byte = 6
	evCPUSample         byte = 7
	evFrequency         byte = 8
	evProcsChange       byte = 9
	evProcStart         byte = 10
	evProcStop          byte = 11
	evProcSteal         byte = 12
	evProcStatus        byte = 13
	evGoCreate          byte = 14
	evGoCreateSyscall   byte = 15
	evGoStart           byte = 16
	evGoDestroy         byte = 17
	evGoDestroySyscall  byte = 18
	evGoStop            byte = 19
	evGoBlock           byte = 20
	evGoUnblock         byte = 21
	evGoSyscallBegin    byte = 22
	evGoSyscallEnd      byte = 23
	evGoSyscallEndBlock byte = 24
	evGoStatus          byte = 25
	evSTWBegin          byte = 26
	evSTWEnd            byte = 27
	evGCActive          byte = 28
	evGCBegin           byte = 29
	evGCEnd             byte = 30
	evGCSweepActive     byte = 31
	evGCSweepBegin      byte = 32
	evGCSweepEnd        byte = 33
	evGCMarkAssistAct   byte = 34
	evGCMarkAssistBegin byte = 35
	evGCMarkAssistEnd   byte = 36
	evHeapAlloc         byte = 37
	evHeapGoal          byte = 38
	evGoLabel           byte = 39
	evUserTaskBegin     byte = 40
	evUserTaskEnd       byte = 41
	evUserRegionBegin   byte = 42
	evUserRegionEnd     byte = 43
	evUserLog           byte = 44
	evGoSwitch          byte = 45
	evGoSwitchDestroy   byte = 46
	evGoCreateBlocked   byte = 47
	evGoStatusStack     byte = 48
	evExperimentalBatch byte = 49
	evSync              byte = 50
	evClockSnapshot     byte = 51
	evEndOfGeneration   byte = 52
)

// eventArgCount maps trace v2 event types to their fixed uvarint argument counts.
var eventArgCount = map[byte]int{
	evEventBatch:        4, // gen, m, time, size
	evStacks:            0,
	evStack:             2, // id, nframes (+ 4*nframes)
	evStrings:           0,
	evString:            1, // id (+ length-prefixed bytes)
	evCPUSamples:        0,
	evCPUSample:         5, // time, m, p, g, stack
	evFrequency:         1, // freq
	evProcsChange:       3,
	evProcStart:         3,
	evProcStop:          1,
	evProcSteal:         4,
	evProcStatus:        3,
	evGoCreate:          4,
	evGoCreateSyscall:   2,
	evGoStart:           3,
	evGoDestroy:         1,
	evGoDestroySyscall:  1,
	evGoStop:            3,
	evGoBlock:           3,
	evGoUnblock:         4,
	evGoSyscallBegin:    3,
	evGoSyscallEnd:      1,
	evGoSyscallEndBlock: 1,
	evGoStatus:          4,
	evSTWBegin:          3, // dt, kind_string, stack
	evSTWEnd:            1, // dt
	evGCActive:          2,
	evGCBegin:           3,
	evGCEnd:             2,
	evGCSweepActive:     2,
	evGCSweepBegin:      2,
	evGCSweepEnd:        3,
	evGCMarkAssistAct:   2,
	evGCMarkAssistBegin: 2,
	evGCMarkAssistEnd:   1,
	evHeapAlloc:         2,
	evHeapGoal:          2,
	evGoLabel:           2,
	evUserTaskBegin:     5, // dt, task, parent, name_string, stack
	evUserTaskEnd:       3, // dt, task, stack
	evUserRegionBegin:   4, // dt, task, name_string, stack
	evUserRegionEnd:     4, // dt, task, name_string, stack
	evUserLog:           5, // dt, task, key_string, val_string, stack
	evGoSwitch:          3,
	evGoSwitchDestroy:   3,
	evGoCreateBlocked:   4,
	evGoStatusStack:     5,
	evExperimentalBatch: 4, // exp, gen, m, time (+ length-prefixed data)
	evSync:              0,
	evClockSnapshot:     4, // dt, mono, sec, nsec
	evEndOfGeneration:   0,
}

// TraceInterval is a decoded interval from runtime/trace projected onto the
// unified monotonic nanosecond clock (mach_absolute_time ns on darwin).
type TraceInterval struct {
	Kind    string // "stw", "gc", "lock-wait", "region", "task"
	Name    string
	G       uint64 // goroutine ID (0 if global)
	TaskID  uint64
	StartNS uint64
	EndNS   uint64
}

// ClockAnchor records an EvClockSnapshot from the Go execution trace.
type ClockAnchor struct {
	TraceTS uint64 // raw trace clock ticks
	MonoNS  uint64 // Go runtime monotonic nanoseconds (mach_absolute_time on darwin)
	WallSec uint64
	WallNS  uint64
}

// GoTrace holds correlated intervals extracted from a runtime/trace buffer.
type GoTrace struct {
	Header        string
	FreqHz        uint64
	MinMonoNS     uint64
	MaxMonoNS     uint64
	Anchors       []ClockAnchor
	STWPauses     []TraceInterval
	GCCycles      []TraceInterval
	GCMarkAssists []TraceInterval
	LockWaits     []TraceInterval
	UserRegions   []TraceInterval
	UserTasks     []TraceInterval
	HeapCounters  []CounterSample
	TotalEvents   int
}

type rawTimedEv struct {
	ev   byte
	gen  uint64
	m    uint64
	g    uint64
	ts   uint64
	args [5]uint64
}

// ParseGoTrace decodes a Go 1.25+ execution trace stream and maps STW pauses,
// GC cycles, sync/mutex lock waits, user tasks, and user regions onto the
// monotonic nanosecond clock using EvFrequency and EvClockSnapshot.
func ParseGoTrace(data []byte) (*GoTrace, error) {
	if len(data) < 16 {
		return nil, fmt.Errorf("unifiedtrace: trace buffer too short (%d bytes)", len(data))
	}
	header := strings.TrimRight(string(data[:16]), "\x00")
	if !strings.HasPrefix(header, "go 1.") || !strings.Contains(header, "trace") {
		return nil, fmt.Errorf("unifiedtrace: unexpected trace header %q", header)
	}

	out := &GoTrace{Header: header}
	genStrings := make(map[uint64]map[uint64]string)
	var (
		events []rawTimedEv
		minTS  uint64
		maxTS  uint64
	)

	r := bufio.NewReader(bytes.NewReader(data[16:]))
	for {
		evb, err := r.ReadByte()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("unifiedtrace: read event byte: %w", err)
		}
		switch evb {
		case evEventBatch:
			args, err := readUvarints(r, 4)
			if err != nil {
				return nil, fmt.Errorf("unifiedtrace: read EventBatch header: %w", err)
			}
			gen, mID, batchTS, size := args[0], args[1], args[2], args[3]
			payload := make([]byte, size)
			if _, err := io.ReadFull(r, payload); err != nil {
				return nil, fmt.Errorf("unifiedtrace: read EventBatch payload (%d bytes): %w", size, err)
			}
			if err := parseBatch(gen, mID, batchTS, payload, out, genStrings, &events, &minTS, &maxTS); err != nil {
				return nil, err
			}
		case evExperimentalBatch:
			if _, err := readUvarints(r, 4); err != nil {
				return nil, fmt.Errorf("unifiedtrace: read ExperimentalBatch header: %w", err)
			}
			n, err := binary.ReadUvarint(r)
			if err != nil {
				return nil, fmt.Errorf("unifiedtrace: read ExperimentalBatch len: %w", err)
			}
			if _, err := io.CopyN(io.Discard, r, int64(n)); err != nil {
				return nil, fmt.Errorf("unifiedtrace: skip ExperimentalBatch: %w", err)
			}
		case evEndOfGeneration:
			// Zero-arg marker between generations.
		default:
			if err := skipEvent(r, evb); err != nil {
				return nil, fmt.Errorf("unifiedtrace: top-level event %d: %w", evb, err)
			}
		}
	}

	if out.FreqHz == 0 {
		return nil, errors.New("unifiedtrace: missing EvFrequency in trace")
	}

	sort.SliceStable(events, func(i, j int) bool {
		return events[i].ts < events[j].ts
	})

	toMonoNS := func(ts uint64) uint64 {
		if len(out.Anchors) == 0 {
			return ticksToNS(ts, out.FreqHz)
		}
		anchor := out.Anchors[0]
		for _, a := range out.Anchors[1:] {
			if a.TraceTS <= ts {
				anchor = a
			}
		}
		if ts >= anchor.TraceTS {
			return anchor.MonoNS + ticksToNS(ts-anchor.TraceTS, out.FreqHz)
		}
		delta := ticksToNS(anchor.TraceTS-ts, out.FreqHz)
		if delta > anchor.MonoNS {
			return 0
		}
		return anchor.MonoNS - delta
	}

	lookupStr := func(gen, id uint64) string {
		if m := genStrings[gen]; m != nil {
			if s, ok := m[id]; ok {
				return s
			}
		}
		return fmt.Sprintf("str#%d", id)
	}

	updateMonoBounds := func(ns uint64) {
		if ns == 0 {
			return
		}
		if out.MinMonoNS == 0 || ns < out.MinMonoNS {
			out.MinMonoNS = ns
		}
		if ns > out.MaxMonoNS {
			out.MaxMonoNS = ns
		}
	}
	if minTS > 0 {
		updateMonoBounds(toMonoNS(minTS))
	}
	if maxTS > 0 {
		updateMonoBounds(toMonoNS(maxTS))
	}
	for _, a := range out.Anchors {
		updateMonoBounds(a.MonoNS)
	}

	var (
		stwOpen        = make(map[uint64]rawTimedEv)
		gcActive       bool
		gcStartTS      uint64
		markAssistOpen = make(map[uint64]rawTimedEv)
		blkOpen        = make(map[uint64]rawTimedEv)
		regStack       = make(map[uint64][]rawTimedEv)
		taskOpen       = make(map[uint64]rawTimedEv)
	)

	for _, e := range events {
		switch e.ev {
		case evSTWBegin:
			stwOpen[e.m] = e
		case evSTWEnd:
			if start, ok := stwOpen[e.m]; ok {
				delete(stwOpen, e.m)
				sNS, eNS := toMonoNS(start.ts), toMonoNS(e.ts)
				if eNS >= sNS {
					out.STWPauses = append(out.STWPauses, TraceInterval{
						Kind:    "stw",
						Name:    lookupStr(start.gen, start.args[1]),
						G:       start.g,
						StartNS: sNS,
						EndNS:   eNS,
					})
				}
			}
		case evGCActive:
			if !gcActive {
				gcActive = true
				gcStartTS = e.ts
			}
		case evGCBegin:
			gcActive = true
			gcStartTS = e.ts
		case evGCEnd:
			if gcActive {
				gcActive = false
				sNS, eNS := toMonoNS(gcStartTS), toMonoNS(e.ts)
				if eNS >= sNS {
					out.GCCycles = append(out.GCCycles, TraceInterval{
						Kind:    "gc",
						Name:    fmt.Sprintf("GC#%d", len(out.GCCycles)+1),
						StartNS: sNS,
						EndNS:   eNS,
					})
				}
			}
		case evGCMarkAssistAct:
			g := e.args[1]
			if g != 0 {
				if _, ok := markAssistOpen[g]; !ok {
					markAssistOpen[g] = e
				}
			}
		case evGCMarkAssistBegin:
			if e.g != 0 {
				markAssistOpen[e.g] = e
			}
		case evGCMarkAssistEnd:
			if start, ok := markAssistOpen[e.g]; ok {
				delete(markAssistOpen, e.g)
				sNS, eNS := toMonoNS(start.ts), toMonoNS(e.ts)
				if eNS >= sNS {
					out.GCMarkAssists = append(out.GCMarkAssists, TraceInterval{
						Kind:    "gc-mark-assist",
						Name:    "GC Mark Assist",
						G:       e.g,
						StartNS: sNS,
						EndNS:   eNS,
					})
				}
			}
		case evHeapAlloc:
			out.HeapCounters = append(out.HeapCounters, CounterSample{
				Name:   "Go Heap Alloc",
				TSNS:   toMonoNS(e.ts),
				Values: map[string]float64{"bytes": float64(e.args[1])},
			})
		case evHeapGoal:
			out.HeapCounters = append(out.HeapCounters, CounterSample{
				Name:   "Go Heap Goal",
				TSNS:   toMonoNS(e.ts),
				Values: map[string]float64{"bytes": float64(e.args[1])},
			})
		case evGoBlock:
			if e.g != 0 {
				reason := lookupStr(e.gen, e.args[1])
				lower := strings.ToLower(reason)
				if strings.Contains(lower, "sync") || strings.Contains(lower, "mutex") {
					blkOpen[e.g] = e
				}
			}
		case evGoStart:
			g := e.args[1]
			if start, ok := blkOpen[g]; ok {
				delete(blkOpen, g)
				sNS, eNS := toMonoNS(start.ts), toMonoNS(e.ts)
				if eNS >= sNS {
					out.LockWaits = append(out.LockWaits, TraceInterval{
						Kind:    "lock-wait",
						Name:    lookupStr(start.gen, start.args[1]),
						G:       g,
						StartNS: sNS,
						EndNS:   eNS,
					})
				}
			}
		case evUserRegionBegin:
			if e.g != 0 {
				regStack[e.g] = append(regStack[e.g], e)
			}
		case evUserRegionEnd:
			if st := regStack[e.g]; len(st) > 0 {
				start := st[len(st)-1]
				regStack[e.g] = st[:len(st)-1]
				sNS, eNS := toMonoNS(start.ts), toMonoNS(e.ts)
				if eNS >= sNS {
					out.UserRegions = append(out.UserRegions, TraceInterval{
						Kind:    "region",
						Name:    lookupStr(start.gen, start.args[2]),
						G:       e.g,
						TaskID:  start.args[1],
						StartNS: sNS,
						EndNS:   eNS,
					})
				}
			}
		case evUserTaskBegin:
			taskOpen[e.args[1]] = e
		case evUserTaskEnd:
			if start, ok := taskOpen[e.args[1]]; ok {
				delete(taskOpen, e.args[1])
				sNS, eNS := toMonoNS(start.ts), toMonoNS(e.ts)
				if eNS >= sNS {
					out.UserTasks = append(out.UserTasks, TraceInterval{
						Kind:    "task",
						Name:    lookupStr(start.gen, start.args[3]),
						G:       start.g,
						TaskID:  start.args[1],
						StartNS: sNS,
						EndNS:   eNS,
					})
				}
			}
		}
	}

	// Preserve a GC cycle still in progress at the end of a FlightRecorder snapshot.
	if gcActive && maxTS >= gcStartTS {
		sNS, eNS := toMonoNS(gcStartTS), toMonoNS(maxTS)
		if eNS >= sNS {
			out.GCCycles = append(out.GCCycles, TraceInterval{
				Kind:    "gc",
				Name:    fmt.Sprintf("GC#%d", len(out.GCCycles)+1),
				StartNS: sNS,
				EndNS:   eNS,
			})
		}
	}

	return out, nil
}

func parseBatch(gen, mID, batchTS uint64, payload []byte, out *GoTrace, genStrings map[uint64]map[uint64]string, events *[]rawTimedEv, minTS, maxTS *uint64) error {
	br := bufio.NewReader(bytes.NewReader(payload))
	first, err := br.ReadByte()
	if errors.Is(err, io.EOF) {
		return nil
	}
	if err != nil {
		return err
	}

	switch first {
	case evStrings:
		strs := genStrings[gen]
		if strs == nil {
			strs = make(map[uint64]string)
			genStrings[gen] = strs
		}
		for {
			b, err := br.ReadByte()
			if errors.Is(err, io.EOF) {
				return nil
			}
			if err != nil {
				return err
			}
			if b != evString {
				return fmt.Errorf("unifiedtrace: expected EvString in EvStrings batch, got %d", b)
			}
			id, err := binary.ReadUvarint(br)
			if err != nil {
				return err
			}
			n, err := binary.ReadUvarint(br)
			if err != nil {
				return err
			}
			buf := make([]byte, n)
			if _, err := io.ReadFull(br, buf); err != nil {
				return err
			}
			strs[id] = string(buf)
		}

	case evStacks, evCPUSamples:
		return nil

	case evSync:
		curTS := batchTS
		for {
			b, err := br.ReadByte()
			if errors.Is(err, io.EOF) {
				return nil
			}
			if err != nil {
				return err
			}
			switch b {
			case evFrequency:
				freq, err := binary.ReadUvarint(br)
				if err != nil {
					return err
				}
				out.FreqHz = freq
			case evClockSnapshot:
				args, err := readUvarints(br, 4)
				if err != nil {
					return err
				}
				curTS += args[0]
				out.Anchors = append(out.Anchors, ClockAnchor{
					TraceTS: curTS,
					MonoNS:  args[1],
					WallSec: args[2],
					WallNS:  args[3],
				})
			default:
				if err := skipEvent(br, b); err != nil {
					return err
				}
			}
		}

	case evFrequency:
		freq, err := binary.ReadUvarint(br)
		if err != nil {
			return err
		}
		out.FreqHz = freq
		return nil
	}

	if err := br.UnreadByte(); err != nil {
		return err
	}
	curTS := batchTS
	var curG uint64

	for {
		b, err := br.ReadByte()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		argc, ok := eventArgCount[b]
		if !ok {
			return fmt.Errorf("unifiedtrace: unknown timed event %d in M=%d gen=%d", b, mID, gen)
		}
		args, err := readUvarints(br, argc)
		if err != nil {
			return fmt.Errorf("unifiedtrace: read args for event %d: %w", b, err)
		}
		if argc > 0 {
			curTS += args[0]
		}
		if curTS > 0 {
			if *minTS == 0 || curTS < *minTS {
				*minTS = curTS
			}
			if curTS > *maxTS {
				*maxTS = curTS
			}
		}
		out.TotalEvents++

		switch b {
		case evGoStart, evGoSwitch, evGoSwitchDestroy:
			curG = args[1]
		case evGoStatus, evGoStatusStack:
			if args[3] == 2 && args[2] == mID {
				curG = args[1]
			}
		}

		switch b {
		case evSTWBegin, evSTWEnd,
			evGCActive, evGCBegin, evGCEnd,
			evGCMarkAssistAct, evGCMarkAssistBegin, evGCMarkAssistEnd,
			evHeapAlloc, evHeapGoal,
			evGoBlock, evGoStart,
			evUserRegionBegin, evUserRegionEnd,
			evUserTaskBegin, evUserTaskEnd:
			re := rawTimedEv{
				ev:  b,
				gen: gen,
				m:   mID,
				g:   curG,
				ts:  curTS,
			}
			copy(re.args[:], args)
			*events = append(*events, re)
		}

		switch b {
		case evGoBlock, evGoStop, evGoDestroy, evGoDestroySyscall, evProcStop:
			curG = 0
		}
	}
}

func skipEvent(r *bufio.Reader, evb byte) error {
	argc, ok := eventArgCount[evb]
	if !ok {
		return fmt.Errorf("unknown event %d", evb)
	}
	args, err := readUvarints(r, argc)
	if err != nil {
		return err
	}
	if evb == evStack {
		nframes := int(args[1])
		for range nframes {
			if _, err := readUvarints(r, 4); err != nil {
				return err
			}
		}
	}
	if evb == evString || evb == evExperimentalBatch {
		n, err := binary.ReadUvarint(r)
		if err != nil {
			return err
		}
		if _, err := io.CopyN(io.Discard, r, int64(n)); err != nil {
			return err
		}
	}
	return nil
}

func readUvarints(r *bufio.Reader, n int) ([]uint64, error) {
	if n == 0 {
		return nil, nil
	}
	args := make([]uint64, n)
	for i := range n {
		v, err := binary.ReadUvarint(r)
		if err != nil {
			return nil, err
		}
		args[i] = v
	}
	return args, nil
}

func ticksToNS(ticks, freqHz uint64) uint64 {
	if freqHz == 0 {
		return 0
	}
	sec := ticks / freqHz
	rem := ticks % freqHz
	return sec*1_000_000_000 + (rem*1_000_000_000)/freqHz
}
