package specdecode

import (
	"errors"
	"fmt"
)

// KVCopy represents a single slot copy SrcSlot -> DstSlot in a KV cache buffer.
type KVCopy struct {
	SrcSlot int
	DstSlot int
}

// CompactionPlan describes how to compact the KV cache in-place after
// verifying a speculative tree.
//
// During tree verification, node i is written to KV slot prefixLen + i.
// Because acceptedNodes is strictly increasing starting at 0, every copy has
// DstSlot < SrcSlot and Copies is ordered by ascending DstSlot. Executing
// Copies in order is therefore safe in-place with no temporary scratch buffer.
type CompactionPlan struct {
	PrefixLen int
	NewSeqLen int
	Copies    []KVCopy
}

// PlanKVCompaction computes the minimal in-place-safe copy schedule to commit
// acceptedNodes into contiguous KV slots starting at prefixLen.
func PlanKVCompaction(prefixLen int, acceptedNodes []int) (CompactionPlan, error) {
	if prefixLen < 0 {
		return CompactionPlan{}, fmt.Errorf("specdecode: negative prefix length %d", prefixLen)
	}
	if len(acceptedNodes) == 0 {
		return CompactionPlan{}, errors.New("specdecode: acceptedNodes must contain at least the root node")
	}
	if acceptedNodes[0] != 0 {
		return CompactionPlan{}, fmt.Errorf("specdecode: acceptedNodes[0] = %d, want root 0", acceptedNodes[0])
	}

	var copies []KVCopy
	for pos, nodeID := range acceptedNodes {
		if pos > 0 && nodeID <= acceptedNodes[pos-1] {
			return CompactionPlan{}, fmt.Errorf("specdecode: acceptedNodes not strictly increasing at %d (%d <= %d)", pos, nodeID, acceptedNodes[pos-1])
		}
		src := prefixLen + nodeID
		dst := prefixLen + pos
		if src != dst {
			copies = append(copies, KVCopy{SrcSlot: src, DstSlot: dst})
		}
	}

	return CompactionPlan{
		PrefixLen: prefixLen,
		NewSeqLen: prefixLen + len(acceptedNodes),
		Copies:    copies,
	}, nil
}

// ApplyKVCompaction executes plan in-place on a flat KV buffer where each
// sequence slot occupies stride elements.
func ApplyKVCompaction[T any](buf []T, stride int, plan CompactionPlan) error {
	if stride <= 0 {
		return fmt.Errorf("specdecode: invalid KV stride %d", stride)
	}
	slots := len(buf) / stride
	for _, cp := range plan.Copies {
		if cp.SrcSlot < 0 || cp.SrcSlot >= slots || cp.DstSlot < 0 || cp.DstSlot >= slots {
			return fmt.Errorf("specdecode: KV copy %d->%d out of range [0,%d)", cp.SrcSlot, cp.DstSlot, slots)
		}
		srcOff := cp.SrcSlot * stride
		dstOff := cp.DstSlot * stride
		copy(buf[dstOff:dstOff+stride], buf[srcOff:srcOff+stride])
	}
	return nil
}
