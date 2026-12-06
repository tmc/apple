package specdecode

import (
	"math"
	"math/rand"
	"reflect"
	"testing"
)

func buildSampleTree(t *testing.T) *Tree {
	t.Helper()
	// Tree topology:
	//        0 (tok=10, depth=0)
	//       / \
	//  1 (tok=20)  2 (tok=30)   (depth=1)
	//     / \          \
	// 3(40) 4(50)    5(60)      (depth=2)
	tr := NewTree(10)
	n1, err := tr.Add(0, 20)
	if err != nil {
		t.Fatal(err)
	}
	n2, err := tr.Add(0, 30)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tr.Add(n1, 40); err != nil {
		t.Fatal(err)
	}
	if _, err := tr.Add(n1, 50); err != nil {
		t.Fatal(err)
	}
	if _, err := tr.Add(n2, 60); err != nil {
		t.Fatal(err)
	}
	return tr
}

func TestTreeTopologyAndMasks(t *testing.T) {
	tr := buildSampleTree(t)

	if got := tr.Len(); got != 6 {
		t.Fatalf("Len() = %d, want 6", got)
	}
	if got := tr.MaxDepth(); got != 2 {
		t.Fatalf("MaxDepth() = %d, want 2", got)
	}
	if got := tr.Tokens(); !reflect.DeepEqual(got, []int32{10, 20, 30, 40, 50, 60}) {
		t.Fatalf("Tokens() = %v", got)
	}
	if got := tr.Positions(100); !reflect.DeepEqual(got, []int{100, 101, 101, 102, 102, 102}) {
		t.Fatalf("Positions(100) = %v", got)
	}

	path, err := tr.PathToRoot(5)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(path, []int{0, 2, 5}) {
		t.Fatalf("PathToRoot(5) = %v, want [0 2 5]", path)
	}

	// Expected 6x6 causal mask:
	// row 0: {0}
	// row 1: {0,1}
	// row 2: {0,2}
	// row 3: {0,1,3}
	// row 4: {0,1,4}
	// row 5: {0,2,5}
	wantRows := [][]int{
		{0},
		{0, 1},
		{0, 2},
		{0, 1, 3},
		{0, 1, 4},
		{0, 2, 5},
	}

	mask := tr.BuildCausalMask()
	if err := tr.ValidateCausalMask(mask); err != nil {
		t.Fatalf("ValidateCausalMask: %v", err)
	}
	bitmask, err := tr.BuildBitmask()
	if err != nil {
		t.Fatalf("BuildBitmask: %v", err)
	}
	const prefixLen = 4
	const negInf float32 = -1e9
	addMask, err := tr.BuildAdditiveMask(prefixLen, negInf)
	if err != nil {
		t.Fatalf("BuildAdditiveMask: %v", err)
	}

	n := tr.Len()
	cols := prefixLen + n
	for i, want := range wantRows {
		wantSet := make(map[int]bool, len(want))
		for _, k := range want {
			wantSet[k] = true
		}
		for p := 0; p < prefixLen; p++ {
			if addMask[i*cols+p] != 0 {
				t.Fatalf("addMask[%d][%d] = %v, want 0", i, p, addMask[i*cols+p])
			}
		}
		for j := 0; j < n; j++ {
			exp := wantSet[j]
			if mask[i*n+j] != exp {
				t.Fatalf("mask[%d][%d] = %v, want %v", i, j, mask[i*n+j], exp)
			}
			bitSet := (bitmask[i] & (1 << uint(j))) != 0
			if bitSet != exp {
				t.Fatalf("bitmask[%d] bit %d = %v, want %v", i, j, bitSet, exp)
			}
			wantAdd := float32(0)
			if !exp {
				wantAdd = negInf
			}
			if addMask[i*cols+prefixLen+j] != wantAdd {
				t.Fatalf("addMask[%d][%d] = %v, want %v", i, prefixLen+j, addMask[i*cols+prefixLen+j], wantAdd)
			}
		}
	}

	// Verify DFS pre-order TrieInterval encoding matches the exact causal mask
	// for every (q, k) pair after mapping DFS indices back to original IDs.
	intervals := tr.LinearizeDFS()
	if len(intervals) != n {
		t.Fatalf("LinearizeDFS len = %d, want %d", len(intervals), n)
	}
	for q := 0; q < n; q++ {
		for k := 0; k < n; k++ {
			got := Attends(intervals, q, k)
			want := mask[intervals[q].OrigID*n+intervals[k].OrigID]
			if got != want {
				t.Fatalf("DFS Attends(q=%d[orig=%d], k=%d[orig=%d]) = %v, want %v",
					q, intervals[q].OrigID, k, intervals[k].OrigID, got, want)
			}
		}
	}
}

func TestVerifyGreedy(t *testing.T) {
	tr := buildSampleTree(t)

	onehot := func(vocab int, idx int) []float32 {
		v := make([]float32, vocab)
		v[idx] = 10.0
		return v
	}

	tests := []struct {
		name      string
		preds     []int // argmax per node 0..5
		wantNodes []int
		wantEmit  []int32
	}{
		{
			name:      "reject_at_root",
			preds:     []int{99, 40, 60, 70, 71, 72},
			wantNodes: []int{0},
			wantEmit:  []int32{99},
		},
		{
			name:      "accept_left_branch_depth_1_only",
			preds:     []int{20, 77, 60, 70, 71, 72},
			wantNodes: []int{0, 1},
			wantEmit:  []int32{20, 77},
		},
		{
			name:      "accept_left_branch_full_leaf_4",
			preds:     []int{20, 50, 60, 70, 88, 72},
			wantNodes: []int{0, 1, 4},
			wantEmit:  []int32{20, 50, 88},
		},
		{
			name:      "accept_right_branch_full_leaf_5",
			preds:     []int{30, 40, 60, 70, 71, 91},
			wantNodes: []int{0, 2, 5},
			wantEmit:  []int32{30, 60, 91},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			logits := make([][]float32, len(tc.preds))
			for i, p := range tc.preds {
				logits[i] = onehot(128, p)
			}
			res, err := VerifyGreedy(tr, logits)
			if err != nil {
				t.Fatalf("VerifyGreedy: %v", err)
			}
			if !reflect.DeepEqual(res.AcceptedNodes, tc.wantNodes) {
				t.Fatalf("AcceptedNodes = %v, want %v", res.AcceptedNodes, tc.wantNodes)
			}
			if !reflect.DeepEqual(res.EmittedTokens, tc.wantEmit) {
				t.Fatalf("EmittedTokens = %v, want %v", res.EmittedTokens, tc.wantEmit)
			}
		})
	}
}

// measureFirstTokenTVD runs nSamples trials of speculative sampling at the root
// where two i.i.d. draft children are drawn from q and verified against p, and
// returns the Total Variation Distance between the empirical first emitted
// token distribution and the exact target distribution p.
func measureFirstTokenTVD(
	t *testing.T,
	p, q []float32,
	nSamples int,
	acceptScale float64,
	useResidual bool,
) float64 {
	t.Helper()
	rng := rand.New(rand.NewSource(42))
	counts := make([]int, len(p))
	for s := 0; s < nSamples; s++ {
		tr := NewTree(0)
		// Draw 2 i.i.d. draft children from q.
		c1, err := sampleCategorical(q, rng)
		if err != nil {
			t.Fatal(err)
		}
		c2, err := sampleCategorical(q, rng)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tr.Add(0, c1); err != nil {
			t.Fatal(err)
		}
		if _, err := tr.Add(0, c2); err != nil {
			t.Fatal(err)
		}
		// Leaf distributions (unused for first emitted token, but required).
		targetProbs := [][]float32{p, p, p}
		draftProbs := [][]float32{q, q, q}
		res, err := verifyStochasticInternal(tr, targetProbs, draftProbs, rng, acceptScale, useResidual)
		if err != nil {
			t.Fatal(err)
		}
		counts[res.EmittedTokens[0]]++
	}
	var tvd float64
	for i := range p {
		emp := float64(counts[i]) / float64(nSamples)
		tvd += math.Abs(emp - float64(p[i]))
	}
	return 0.5 * tvd
}

func TestVerifyStochasticLossless(t *testing.T) {
	p := []float32{0.50, 0.25, 0.15, 0.07, 0.03}
	q := []float32{0.10, 0.45, 0.25, 0.15, 0.05}

	tvd := measureFirstTokenTVD(t, p, q, 60000, 1.0, true)
	if tvd > 0.01 {
		t.Fatalf("stochastic tree verification TVD = %.4f, want <= 0.01 (lossless target distribution)", tvd)
	}
}

func TestKVCompactionInPlace(t *testing.T) {
	// Prefix length 3 (slots 0,1,2), tree has 6 nodes (slots 3..8).
	// Suppose accepted path is [0, 2, 5] -> slots [3, 5, 8] must compact to [3, 4, 5].
	const prefixLen = 3
	const stride = 4
	accepted := []int{0, 2, 5}

	plan, err := PlanKVCompaction(prefixLen, accepted)
	if err != nil {
		t.Fatalf("PlanKVCompaction: %v", err)
	}
	if plan.NewSeqLen != prefixLen+len(accepted) {
		t.Fatalf("NewSeqLen = %d, want %d", plan.NewSeqLen, prefixLen+len(accepted))
	}
	// Slot 3 -> 3 is skipped; 5 -> 4 and 8 -> 5 remain.
	wantCopies := []KVCopy{{SrcSlot: 5, DstSlot: 4}, {SrcSlot: 8, DstSlot: 5}}
	if !reflect.DeepEqual(plan.Copies, wantCopies) {
		t.Fatalf("Copies = %v, want %v", plan.Copies, wantCopies)
	}

	// Fill synthetic KV cache where slot s holds [s*10, s*10+1, s*10+2, s*10+3].
	kv := make([]int, 9*stride)
	for s := 0; s < 9; s++ {
		for d := 0; d < stride; d++ {
			kv[s*stride+d] = s*10 + d
		}
	}

	if err := ApplyKVCompaction(kv, stride, plan); err != nil {
		t.Fatalf("ApplyKVCompaction: %v", err)
	}

	wantSlots := []int{0, 1, 2, 3, 5, 8}
	for dst, origSlot := range wantSlots {
		for d := 0; d < stride; d++ {
			got := kv[dst*stride+d]
			want := origSlot*10 + d
			if got != want {
				t.Fatalf("kv[slot=%d][%d] = %d, want %d", dst, d, got, want)
			}
		}
	}
}

func TestAdaptiveMoETruncation(t *testing.T) {
	// Build tree:
	//   0 (root, experts L0:{0,1}, L1:{0,1})
	//   |-- 1 (reuses root experts L0:{0,1}, L1:{0,1} -> added=0, cheap!)
	//   |   `-- 3 (adds 4 brand-new experts L0:{4,5}, L1:{4,5} -> added=4, expensive!)
	//   `-- 2 (adds 4 brand-new experts L0:{2,3}, L1:{2,3} -> added=4, low prob -> pruned!)
	//       `-- 4 (child of pruned node 2 -> must also be pruned even if added=0!)
	tr := NewTree(1)
	n1, _ := tr.Add(0, 2)
	n2, _ := tr.Add(0, 3)
	_, _ = tr.Add(n1, 4)
	_, _ = tr.Add(n2, 5)

	routes := []LayerRoutes{
		{{0, 1}, {0, 1}}, // node 0
		{{0, 1}, {0, 1}}, // node 1: added=0
		{{2, 3}, {2, 3}}, // node 2: added=4
		{{4, 5}, {4, 5}}, // node 3: added=4
		{{0, 1}, {0, 1}}, // node 4: child of node 2
	}

	added, err := ExpertUnionGrowth(routes)
	if err != nil {
		t.Fatalf("ExpertUnionGrowth: %v", err)
	}
	if !reflect.DeepEqual(added, []int{4, 0, 4, 4, 0}) {
		t.Fatalf("ExpertUnionGrowth = %v, want [4 0 4 4 0]", added)
	}

	// Cost model: Decode = 100us, PerNode = 10us, PerExpert = 15us.
	// Node 1: cost = 10 + 0 = 10 < 0.80 * 100 = 80 -> KEEP
	// Node 2: cost = 10 + 60 = 70 >= 0.40 * 100 = 40 -> PRUNE
	// Node 3: cost = 10 + 60 = 70 >= 0.50 * 100 = 50 -> PRUNE
	// Node 4: parent 2 pruned -> PRUNE
	cost := CostModel{Decode: 100, PerNode: 10, PerExpert: 15}
	probs := []float64{1.0, 0.80, 0.40, 0.50, 0.99}

	pruned, origIDs, err := TruncateTree(tr, routes, probs, cost)
	if err != nil {
		t.Fatalf("TruncateTree: %v", err)
	}
	if !reflect.DeepEqual(origIDs, []int{0, 1}) {
		t.Fatalf("origIDs = %v, want [0 1]", origIDs)
	}
	if pruned.Len() != 2 || !reflect.DeepEqual(pruned.Tokens(), []int32{1, 2}) {
		t.Fatalf("pruned tokens = %v, want [1 2]", pruned.Tokens())
	}

	// Verify linear truncation matches the same cost inequality.
	keepLinear, err := TruncateLinear([]float64{0, 4, 4}, []float64{0.80, 0.50, 0.90}, cost)
	if err != nil {
		t.Fatalf("TruncateLinear: %v", err)
	}
	if keepLinear != 1 {
		t.Fatalf("TruncateLinear = %d, want 1", keepLinear)
	}

	// Verify Spearman rank correlation.
	rho, err := Spearman([]float64{1, 2, 3, 4}, []float64{10, 20, 30, 40})
	if err != nil || math.Abs(rho-1.0) > 1e-12 {
		t.Fatalf("Spearman monotonic = %v, err=%v; want 1.0", rho, err)
	}
	rhoConst, err := Spearman([]float64{0, 0, 0, 0}, []float64{1, 2, 3, 4})
	if err != nil || !math.IsNaN(rhoConst) {
		t.Fatalf("Spearman constant = %v, err=%v; want NaN", rhoConst, err)
	}
}

// TestMutationTurnsRed proves that our verification gates catch real bugs
// rather than vacuously passing: every deliberate mutation below must fail
// its corresponding invariant check.
func TestMutationTurnsRed(t *testing.T) {
	t.Run("mask_sibling_leak_turns_red", func(t *testing.T) {
		tr := buildSampleTree(t)
		mask := tr.BuildCausalMask()
		// Sanity: unmutated mask passes.
		if err := tr.ValidateCausalMask(mask); err != nil {
			t.Fatalf("unmutated mask unexpectedly failed: %v", err)
		}
		// Mutation: allow sibling node 2 to attend to node 1.
		n := tr.Len()
		mask[2*n+1] = true
		if err := tr.ValidateCausalMask(mask); err == nil {
			t.Fatalf("MUTATION ESCAPED: sibling leak in causal mask was not detected")
		}
	})

	t.Run("stochastic_broken_residual_turns_red", func(t *testing.T) {
		p := []float32{0.50, 0.25, 0.15, 0.07, 0.03}
		q := []float32{0.10, 0.45, 0.25, 0.15, 0.05}
		// Sanity: exact verifier has TVD <= 0.01.
		goodTVD := measureFirstTokenTVD(t, p, q, 30000, 1.0, true)
		if goodTVD > 0.015 {
			t.Fatalf("unmutated TVD = %.4f, want <= 0.015", goodTVD)
		}
		// Mutation 1: drop residual subtraction (sample from unsubtracted p on rejection).
		badResidualTVD := measureFirstTokenTVD(t, p, q, 30000, 1.0, false)
		if badResidualTVD <= 0.05 {
			t.Fatalf("MUTATION ESCAPED: dropping residual subtraction produced TVD=%.4f (want > 0.05)", badResidualTVD)
		}
		// Mutation 2: bias acceptance ratio by 0.5x without fixing residual.
		badAcceptTVD := measureFirstTokenTVD(t, p, q, 30000, 0.5, true)
		if badAcceptTVD <= 0.05 {
			t.Fatalf("MUTATION ESCAPED: biasing acceptance ratio produced TVD=%.4f (want > 0.05)", badAcceptTVD)
		}
	})

	t.Run("kv_compaction_dropped_copy_turns_red", func(t *testing.T) {
		const prefixLen = 2
		const stride = 2
		plan, err := PlanKVCompaction(prefixLen, []int{0, 2, 4})
		if err != nil {
			t.Fatal(err)
		}
		// Mutate plan by dropping the last copy (slot 6 -> slot 4).
		mutated := plan
		mutated.Copies = plan.Copies[:len(plan.Copies)-1]

		kv := make([]int, 7*stride)
		for s := 0; s < 7; s++ {
			kv[s*stride] = s
			kv[s*stride+1] = s * 100
		}
		if err := ApplyKVCompaction(kv, stride, mutated); err != nil {
			t.Fatal(err)
		}
		// Slot 4 should hold original slot 6; mutated plan leaves stale slot 4.
		if kv[4*stride] == 6 {
			t.Fatalf("MUTATION ESCAPED: dropped KV copy still matched expected slot 6")
		}
	})

	t.Run("adaptive_zero_expert_cost_turns_red", func(t *testing.T) {
		tr := NewTree(1)
		_, _ = tr.Add(0, 2)
		routes := []LayerRoutes{
			{{0, 1}},
			{{2, 3, 4, 5}}, // 4 new experts
		}
		probs := []float64{1.0, 0.50}
		// Real cost model: 10 + 15*4 = 70 >= 0.50*100 = 50 -> node 1 must be pruned.
		realCost := CostModel{Decode: 100, PerNode: 10, PerExpert: 15}
		prunedReal, _, err := TruncateTree(tr, routes, probs, realCost)
		if err != nil {
			t.Fatal(err)
		}
		if prunedReal.Len() != 1 {
			t.Fatalf("real cost kept %d nodes, want 1", prunedReal.Len())
		}
		// Mutation: ignore expert load cost (PerExpert = 0).
		mutCost := CostModel{Decode: 100, PerNode: 10, PerExpert: 0}
		prunedMut, _, err := TruncateTree(tr, routes, probs, mutCost)
		if err != nil {
			t.Fatal(err)
		}
		if prunedMut.Len() == prunedReal.Len() {
			t.Fatalf("MUTATION ESCAPED: zeroing PerExpert produced identical tree size %d", prunedMut.Len())
		}
	})
}
