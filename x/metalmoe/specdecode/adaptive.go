package specdecode

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

// LayerRoutes holds the routed expert IDs selected by one tree node across all
// MoE layers: LayerRoutes[layer] lists the top-k expert IDs in that layer.
type LayerRoutes [][]int32

// CostModel parameterizes the verify-vs-decode latency tradeoff for an MoE
// model on unified memory. All times must be non-negative and in the same unit
// (for example, microseconds per forward pass).
type CostModel struct {
	// Decode is the time of one ordinary (non-speculative) decode step.
	Decode float64
	// PerNode is the marginal verify time of one additional tree node excluding
	// newly loaded experts (attention, norms, dense projections, shared expert).
	PerNode float64
	// PerExpert is the marginal verify time of one additional distinct routed
	// expert loaded from memory, summed over layers.
	PerExpert float64
}

func (c CostModel) check() error {
	for _, v := range []float64{c.Decode, c.PerNode, c.PerExpert} {
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
			return errors.New("specdecode: cost model values must be finite and non-negative")
		}
	}
	return nil
}

// ExpertUnionGrowth reports how many newly distinct (layer, expert) pairs each
// node introduces beyond the union already required by earlier nodes 0..i-1.
// The total unique experts loaded by the first n nodes is the sum of added[:n].
func ExpertUnionGrowth(nodes []LayerRoutes) ([]int, error) {
	if len(nodes) == 0 {
		return nil, nil
	}
	layers := len(nodes[0])
	seen := make([]map[int32]bool, layers)
	for l := range seen {
		seen[l] = make(map[int32]bool)
	}
	added := make([]int, len(nodes))
	for i, node := range nodes {
		if len(node) != layers {
			return nil, fmt.Errorf("specdecode: node %d has %d layers, want %d", i, len(node), layers)
		}
		for l, ids := range node {
			for _, id := range ids {
				if id < 0 {
					return nil, fmt.Errorf("specdecode: node %d layer %d: negative expert %d", i, l, id)
				}
				if !seen[l][id] {
					seen[l][id] = true
					added[i]++
				}
			}
		}
	}
	return added, nil
}

// TruncateLinear returns the longest prefix of a linear draft sequence whose
// every row pays for itself:
//
//	PerNode + PerExpert*added[j] < accept[j]*Decode
//
// where added[j] is the predicted number of new distinct experts row j adds
// and accept[j] is the probability that rows 0..j are all accepted.
func TruncateLinear(added, accept []float64, cost CostModel) (int, error) {
	if len(added) != len(accept) {
		return 0, fmt.Errorf("specdecode: %d added counts != %d acceptance values", len(added), len(accept))
	}
	if err := cost.check(); err != nil {
		return 0, err
	}
	for j := range added {
		if math.IsNaN(added[j]) || added[j] < 0 {
			return 0, fmt.Errorf("specdecode: invalid added count %v at index %d", added[j], j)
		}
		if math.IsNaN(accept[j]) || accept[j] < 0 || accept[j] > 1 {
			return 0, fmt.Errorf("specdecode: invalid acceptance %v at index %d", accept[j], j)
		}
		if !(cost.PerNode+cost.PerExpert*added[j] < accept[j]*cost.Decode) {
			return j, nil
		}
	}
	return len(added), nil
}

// TruncateTree prunes a speculative [Tree] for an MoE target model so that
// only nodes whose marginal benefit exceeds their marginal expert-load cost
// are retained.
//
// Root node 0 is always retained. Each subsequent node i (in topological order)
// is retained iff its parent was retained and:
//
//	cost.PerNode + cost.PerExpert*float64(added_i) < nodeAcceptProb[i]*cost.Decode
//
// where added_i is the number of new distinct (layer, expert) pairs that node i
// adds to the union of already-retained nodes.
//
// It returns the compacted pruned tree and origIDs, where origIDs[newID] is
// the node's ID in the input tree t.
func TruncateTree(t *Tree, routes []LayerRoutes, nodeAcceptProb []float64, cost CostModel) (*Tree, []int, error) {
	if t == nil || t.Len() == 0 {
		return nil, nil, errors.New("specdecode: empty tree")
	}
	if len(routes) != t.Len() {
		return nil, nil, fmt.Errorf("specdecode: got %d route rows, want %d", len(routes), t.Len())
	}
	if len(nodeAcceptProb) != t.Len() {
		return nil, nil, fmt.Errorf("specdecode: got %d acceptance probs, want %d", len(nodeAcceptProb), t.Len())
	}
	if err := cost.check(); err != nil {
		return nil, nil, err
	}

	layers := len(routes[0])
	seen := make([]map[int32]bool, layers)
	for l := range seen {
		seen[l] = make(map[int32]bool)
	}

	// Register root's experts into the active union.
	for l, ids := range routes[0] {
		for _, id := range ids {
			if id < 0 {
				return nil, nil, fmt.Errorf("specdecode: node 0 layer %d: negative expert %d", l, id)
			}
			seen[l][id] = true
		}
	}

	pruned := NewTree(t.Nodes[0].Token)
	origIDs := []int{0}
	oldToNew := make([]int, t.Len())
	for i := range oldToNew {
		oldToNew[i] = -1
	}
	oldToNew[0] = 0

	for i := 1; i < t.Len(); i++ {
		if len(routes[i]) != layers {
			return nil, nil, fmt.Errorf("specdecode: node %d has %d layers, want %d", i, len(routes[i]), layers)
		}
		p := nodeAcceptProb[i]
		if math.IsNaN(p) || p < 0 || p > 1 {
			return nil, nil, fmt.Errorf("specdecode: invalid acceptance prob %v at node %d", p, i)
		}

		parentNew := oldToNew[t.Nodes[i].Parent]
		if parentNew < 0 {
			continue
		}

		// Count how many distinct (layer, expert) pairs node i would add
		// beyond already-retained nodes (handling duplicates within node i).
		added := 0
		var pending [][2]int32
		for l, ids := range routes[i] {
			for _, id := range ids {
				if id < 0 {
					return nil, nil, fmt.Errorf("specdecode: node %d layer %d: negative expert %d", i, l, id)
				}
				if !seen[l][id] {
					seen[l][id] = true
					pending = append(pending, [2]int32{int32(l), id})
					added++
				}
			}
		}

		marginalCost := cost.PerNode + cost.PerExpert*float64(added)
		marginalBenefit := p * cost.Decode
		if !(marginalCost < marginalBenefit) {
			// Roll back seen entries for rejected node.
			for _, pair := range pending {
				delete(seen[pair[0]], pair[1])
			}
			continue
		}

		newID, err := pruned.Add(parentNew, t.Nodes[i].Token)
		if err != nil {
			return nil, nil, err
		}
		oldToNew[i] = newID
		origIDs = append(origIDs, i)
	}

	return pruned, origIDs, nil
}

// Spearman computes the Spearman rank correlation between x and y.
// If either slice is constant (zero variance in ranks), it returns NaN.
func Spearman(x, y []float64) (float64, error) {
	if len(x) != len(y) {
		return math.NaN(), fmt.Errorf("specdecode: spearman length mismatch %d != %d", len(x), len(y))
	}
	if len(x) < 2 {
		return math.NaN(), nil
	}
	rx := fractionalRanks(x)
	ry := fractionalRanks(y)
	return pearson(rx, ry), nil
}

func fractionalRanks(x []float64) []float64 {
	idx := make([]int, len(x))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool { return x[idx[a]] < x[idx[b]] })
	r := make([]float64, len(x))
	for i := 0; i < len(idx); {
		j := i
		for j+1 < len(idx) && x[idx[j+1]] == x[idx[i]] {
			j++
		}
		avg := float64(i+j)/2 + 1
		for k := i; k <= j; k++ {
			r[idx[k]] = avg
		}
		i = j + 1
	}
	return r
}

func pearson(x, y []float64) float64 {
	n := float64(len(x))
	var mx, my float64
	for i := range x {
		mx += x[i]
		my += y[i]
	}
	mx /= n
	my /= n
	var sxy, sxx, syy float64
	for i := range x {
		dx, dy := x[i]-mx, y[i]-my
		sxy += dx * dy
		sxx += dx * dx
		syy += dy * dy
	}
	if sxx == 0 || syy == 0 {
		return math.NaN()
	}
	return sxy / math.Sqrt(sxx*syy)
}
