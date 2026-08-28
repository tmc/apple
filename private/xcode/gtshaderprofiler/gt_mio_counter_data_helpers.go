package gtshaderprofiler

import (
	"fmt"
	"strings"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// encodingGate verifies that the receiver's class declares sel with a return
// type matching wantPrefix (an Objective-C type encoding such as "^d"). The
// encoding is read from the runtime with method_getTypeEncoding, so the check
// holds for whatever object is actually behind the pointer, not just the
// class these bindings were generated from. A missing method or a different
// return encoding is an error: reading N elements of the wrong width is
// exactly the silent corruption this gate exists to stop.
func (g GTMioCounterData) encodingGate(sel, wantPrefix string) error {
	cls := objectivec.Object_getClass(g.Object)
	m := objectivec.Class_getInstanceMethod(cls, objectivec.Sel_registerName(sel))
	if m == 0 {
		return fmt.Errorf("no -%s method on %s", sel, objc.GoString(objectivec.Object_getClassName(g.Object)))
	}
	enc := objc.GoString(objectivec.Method_getTypeEncoding(m))
	if !strings.HasPrefix(enc, wantPrefix) {
		return fmt.Errorf("-%s declares return encoding %q, want %s", sel, enc, wantPrefix)
	}
	return nil
}

// Element widths here come from GTMioCounterData's own Objective-C type
// encodings, read from the loaded framework:
//
//	-values       ^d16@0:8    pointer to double
//	-timestamps   ^Q16@0:8    pointer to unsigned long long
//	-sampleCount  Q16@0:8
//	-valueType    S16@0:8     uint16
//	-dataType     I16@0:8     uint32
//
// The encoding is the ABI, so the element widths are settled: values are
// 8-byte doubles and timestamps are 8-byte uint64s, and no capture is needed
// to establish that.
//
// This also retires an earlier design here that gated reads on a
// (ValueType, DataType) -> width table. That table was premised on the storage
// width varying with those tags. ^d is unconditional, so it does not: the tags
// describe what a sample MEANS, not how wide it is. A gate keyed on them would
// have withheld correct reads forever while proving nothing.
//
// What the encoding does NOT establish is either array's length. SampleCount is
// the sample count; that it bounds the values array is the reading its name
// supports, and that it also bounds the timestamps array is a second and
// weaker assumption that no evidence here covers.

// ValuesRaw returns the values buffer uninterpreted: base pointer and the
// sample count. The elements are doubles per the -values encoding ^d.
//
// Nothing is copied, so the buffer is valid only while the owning
// Objective-C object is alive.
func (g GTMioCounterData) ValuesRaw() (ptr unsafe.Pointer, count uint64, valueType uint16, dataType uint32) {
	return g.Values(), g.SampleCount(), g.ValueType(), g.DataType()
}

// ValuesSlice returns a deep copy of the sample values.
//
// The element width is proven by the -values encoding ^d, so this reads
// float64 unconditionally. The remaining assumption is the bound: SampleCount
// is taken to length the values array, which is what its name asserts.
func (g GTMioCounterData) ValuesSlice() ([]float64, error) {
	if err := g.encodingGate("values", "^d"); err != nil {
		return nil, err
	}
	ptr := g.Values()
	count := g.SampleCount()
	if ptr == nil || count == 0 {
		return nil, nil
	}
	out := make([]float64, count)
	copy(out, unsafe.Slice((*float64)(ptr), int(count)))
	return out, nil
}

// TimestampsRaw returns the timestamps buffer uninterpreted, with SampleCount
// alongside it. The elements are uint64 per the -timestamps encoding ^Q.
//
// SampleCount is returned for the caller's convenience, NOT as a length for
// this array. See TimestampsSlice.
func (g GTMioCounterData) TimestampsRaw() (ptr unsafe.Pointer, sampleCount uint64) {
	return g.Timestamps(), g.SampleCount()
}

// TimestampsSlice returns a deep copy of the sample timestamps.
//
// This read is bounded by SampleCount, which three independent lines of
// evidence support:
//
//   - Allocator extent, on two different captures. On the first,
//     malloc_size(Timestamps()) was 1589248 for SampleCount=196674, which needs
//     1573392 bytes. malloc_size(Values()) reported the same 1589248 and served
//     as the control: a zero there would have meant the pointers are not
//     malloc-backed and the instrument silent, rather than the bound refuted.
//     A second capture of a different workload shape held the same relation at
//     a different size -- SampleCount=277255, both buffers 2228224, needing
//     2218040 -- so the relation is not an artifact of one allocation.
//     Two counters reproduced it exactly in each run.
//   - Repeatability. Isolated runs of 81.62s, 56.31s and 73.70s each copied
//     SampleCount timestamps and got a strictly monotone series
//     (147..1058959713, and 622..2147375046 on the second capture).
//   - Structure. GTMioCounterData declares 14 instance methods and exactly one
//     count. There is no timestampsCount, so if SampleCount does not bound this
//     array, nothing on the class does.
//
// WHAT THIS DOES NOT ESTABLISH: the allocator bound is >=, and 1589248 exceeds
// 1573392 by a size class, so the true array may be shorter and merely share a
// block large enough. What is closed is ARRAY SAFETY -- the read stays inside
// the allocation, which is the whole reason this was ever gated. That every
// element is a timestamp, and what clock it is on, remain inferential.
func (g GTMioCounterData) TimestampsSlice() ([]uint64, error) {
	if err := g.encodingGate("timestamps", "^Q"); err != nil {
		return nil, err
	}
	ptr := g.Timestamps()
	count := g.SampleCount()
	if ptr == nil || count == 0 {
		return nil, nil
	}
	out := make([]uint64, count)
	copy(out, unsafe.Slice((*uint64)(ptr), int(count)))
	return out, nil
}

// TimestampsSliceN returns a deep copy of n timestamps, for a caller that has
// established the bound itself. The elements are uint64 per the -timestamps
// encoding ^Q; n is the caller's responsibility.
func (g GTMioCounterData) TimestampsSliceN(n uint64) []uint64 {
	ptr := g.Timestamps()
	if ptr == nil || n == 0 {
		return nil
	}
	out := make([]uint64, n)
	copy(out, unsafe.Slice((*uint64)(ptr), int(n)))
	return out
}

// ExtractTimelineCounters extracts and retains all GTMioCounterData objects from
// a processor's mioData BEFORE processStreamData mutates the processor state.
func ExtractTimelineCounters(proc GTShaderProfilerStreamDataProcessor) map[string]GTMioCounterData {
	mID := proc.MioData().GetID()
	tcObj := objc.Send[objc.ID](mID, objc.Sel("timelineCounters"))
	cDictObj := objc.Send[objc.ID](tcObj, objc.Sel("counters"))
	allKeys := objc.Send[objc.ID](cDictObj, objc.Sel("allKeys"))
	kCount := objc.Send[uint64](allKeys, objc.Sel("count"))

	retained := make(map[string]GTMioCounterData)
	for i := uint64(0); i < kCount; i++ {
		kObj := objc.Send[objc.ID](allKeys, objc.Sel("objectAtIndexedSubscript:"), i)
		kStr := foundation.NSStringFromID(kObj).String()
		cntID := objc.Send[objc.ID](cDictObj, objc.Sel("objectForKey:"), kObj)
		objc.Send[objc.ID](cntID, objc.Sel("retain"))
		retained[kStr] = GTMioCounterDataFromID(cntID)
	}

	proc.ProcessStreamData()
	return retained
}
