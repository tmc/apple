package specdecode

import (
	"errors"
	"fmt"
)

// Node is one candidate token in a speculative [Tree].
//
// Nodes are stored in topological order: ID equals the node's index in
// Tree.Nodes, the root has ID 0 and Parent -1, and every non-root node
// satisfies 0 <= Parent < ID.
type Node struct {
	ID     int
	Token  int32
	Parent int
	Depth  int
}

// Tree holds a rooted candidate token tree for single-pass verification.
// The zero value is not usable; construct one with [NewTree].
type Tree struct {
	Nodes    []Node
	children [][]int
}

// NewTree returns a new speculative tree rooted at rootToken (the last
// committed token whose target logits will verify its depth-1 children).
func NewTree(rootToken int32) *Tree {
	return &Tree{
		Nodes: []Node{{
			ID:     0,
			Token:  rootToken,
			Parent: -1,
			Depth:  0,
		}},
		children: [][]int{nil},
	}
}

// Add appends a child candidate token under parentID and returns the new
// node's ID.
func (t *Tree) Add(parentID int, token int32) (int, error) {
	if t == nil || len(t.Nodes) == 0 {
		return -1, errors.New("specdecode: tree is not initialized")
	}
	if parentID < 0 || parentID >= len(t.Nodes) {
		return -1, fmt.Errorf("specdecode: parent %d out of range [0,%d)", parentID, len(t.Nodes))
	}
	id := len(t.Nodes)
	parent := t.Nodes[parentID]
	t.Nodes = append(t.Nodes, Node{
		ID:     id,
		Token:  token,
		Parent: parentID,
		Depth:  parent.Depth + 1,
	})
	t.children = append(t.children, nil)
	t.children[parentID] = append(t.children[parentID], id)
	return id, nil
}

// Len returns the number of nodes in the tree, including the root.
func (t *Tree) Len() int {
	if t == nil {
		return 0
	}
	return len(t.Nodes)
}

// MaxDepth returns the maximum depth of any node in the tree (0 for root-only).
func (t *Tree) MaxDepth() int {
	if t == nil {
		return 0
	}
	maxD := 0
	for _, n := range t.Nodes {
		if n.Depth > maxD {
			maxD = n.Depth
		}
	}
	return maxD
}

// Children returns the direct child node IDs of id, or nil if id is invalid or
// has no children.
func (t *Tree) Children(id int) []int {
	if t == nil || id < 0 || id >= len(t.children) {
		return nil
	}
	return t.children[id]
}

// Tokens returns the token IDs of all nodes in topological order.
func (t *Tree) Tokens() []int32 {
	if t == nil {
		return nil
	}
	out := make([]int32, len(t.Nodes))
	for i, n := range t.Nodes {
		out[i] = n.Token
	}
	return out
}

// Positions returns the RoPE sequence position for each node when the KV cache
// already holds prefixLen committed tokens before the root.
func (t *Tree) Positions(prefixLen int) []int {
	if t == nil {
		return nil
	}
	pos := make([]int, len(t.Nodes))
	for i, n := range t.Nodes {
		pos[i] = prefixLen + n.Depth
	}
	return pos
}

// PathToRoot returns the node IDs from the root (0) down to id, inclusive.
func (t *Tree) PathToRoot(id int) ([]int, error) {
	if t == nil || id < 0 || id >= len(t.Nodes) {
		return nil, fmt.Errorf("specdecode: node %d out of range", id)
	}
	path := make([]int, 0, t.Nodes[id].Depth+1)
	for cur := id; cur != -1; cur = t.Nodes[cur].Parent {
		path = append(path, cur)
	}
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return path, nil
}

// BuildCausalMask returns the flat row-major N×N boolean attention mask for
// the tree, where mask[i*N+j] is true iff node j is an ancestor of node i or
// j == i.
func (t *Tree) BuildCausalMask() []bool {
	n := t.Len()
	mask := make([]bool, n*n)
	for i := 0; i < n; i++ {
		for cur := i; cur != -1; cur = t.Nodes[cur].Parent {
			mask[i*n+cur] = true
		}
	}
	return mask
}

// BuildAdditiveMask returns the flat row-major N×(prefixLen+N) float32
// additive attention bias for Metal SDPA kernels. All prefix positions
// [0, prefixLen) and all ancestor/self tree positions receive 0; non-ancestor
// tree positions receive negInf.
func (t *Tree) BuildAdditiveMask(prefixLen int, negInf float32) ([]float32, error) {
	if prefixLen < 0 {
		return nil, fmt.Errorf("specdecode: negative prefix length %d", prefixLen)
	}
	n := t.Len()
	cols := prefixLen + n
	mask := make([]float32, n*cols)
	causal := t.BuildCausalMask()
	for i := 0; i < n; i++ {
		rowOff := i * cols
		// Prefix positions [0, prefixLen) are already 0.
		for j := 0; j < n; j++ {
			if !causal[i*n+j] {
				mask[rowOff+prefixLen+j] = negInf
			}
		}
	}
	return mask, nil
}

// BuildBitmask returns a compact 1-bit-per-key causal mask for trees with at
// most 64 nodes. Bit j of mask[i] is 1 iff node j is an ancestor of node i or
// j == i. This representation fits in a single uint64 register per query row
// inside a Metal tree-attention kernel.
func (t *Tree) BuildBitmask() ([]uint64, error) {
	n := t.Len()
	if n > 64 {
		return nil, fmt.Errorf("specdecode: tree has %d nodes, bitmask supports at most 64", n)
	}
	bits := make([]uint64, n)
	for i := 0; i < n; i++ {
		var row uint64
		for cur := i; cur != -1; cur = t.Nodes[cur].Parent {
			row |= 1 << uint(cur)
		}
		bits[i] = row
	}
	return bits, nil
}

// ValidateCausalMask checks that mask is a valid N×N causal tree mask for t.
// It returns an error if any ancestor/self bit is missing or any non-ancestor
// bit is set.
func (t *Tree) ValidateCausalMask(mask []bool) error {
	n := t.Len()
	if len(mask) != n*n {
		return fmt.Errorf("specdecode: mask length %d != %d*%d", len(mask), n, n)
	}
	want := t.BuildCausalMask()
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			got := mask[i*n+j]
			exp := want[i*n+j]
			if got != exp {
				return fmt.Errorf("specdecode: mask[%d][%d] = %v, want %v", i, j, got, exp)
			}
		}
	}
	return nil
}

// TrieInterval is one node of a DFS pre-order linearized tree, matching Uzu's
// zero-mask-matrix representation (TrieNode { trie_start, trie_end, height, parent }).
//
// In DFS pre-order, the subtree rooted at node k occupies the contiguous index
// range [Start, End]. Therefore query q attends to key k iff:
//
//	intervals[k].Start <= q && q <= intervals[k].End
//
// This eliminates N×N attention mask buffers and scales beyond 64 nodes.
type TrieInterval struct {
	Start  int
	End    int
	Height int
	Parent int
	OrigID int
	Token  int32
}

// Attends reports whether query index q may attend to key index k under the
// DFS pre-order interval encoding.
func Attends(intervals []TrieInterval, q, k int) bool {
	return q >= intervals[k].Start && q <= intervals[k].End
}

// LinearizeDFS returns the tree in DFS pre-order as [TrieInterval] entries.
func (t *Tree) LinearizeDFS() []TrieInterval {
	n := t.Len()
	if n == 0 {
		return nil
	}
	out := make([]TrieInterval, 0, n)
	var visit func(origID, parentDFS int)
	visit = func(origID, parentDFS int) {
		dfsIdx := len(out)
		node := t.Nodes[origID]
		out = append(out, TrieInterval{
			Start:  dfsIdx,
			End:    dfsIdx,
			Height: node.Depth,
			Parent: parentDFS,
			OrigID: origID,
			Token:  node.Token,
		})
		for _, childID := range t.children[origID] {
			visit(childID, dfsIdx)
		}
		out[dfsIdx].End = len(out) - 1
	}
	visit(0, -1)
	return out
}

