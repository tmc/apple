package specdecode_test

import (
	"fmt"

	"github.com/tmc/apple/x/metalmoe/specdecode"
)

func Example() {
	// Build a small speculative tree rooted at committed token 1.
	tr := specdecode.NewTree(1)
	c1, _ := tr.Add(0, 2)
	_, _ = tr.Add(0, 3)
	_, _ = tr.Add(c1, 4)

	// Target logits predict 2 after root, 4 after node 1, and 5 after node 3.
	logits := make([][]float32, tr.Len())
	for i := range logits {
		logits[i] = make([]float32, 8)
	}
	logits[0][2] = 10
	logits[1][4] = 10
	logits[3][5] = 10

	res, _ := specdecode.VerifyGreedy(tr, logits)
	plan, _ := specdecode.PlanKVCompaction(16, res.AcceptedNodes)

	fmt.Println("accepted nodes:", res.AcceptedNodes)
	fmt.Println("emitted tokens:", res.EmittedTokens)
	fmt.Println("kv copies:", plan.Copies, "new seq len:", plan.NewSeqLen)
	// Output:
	// accepted nodes: [0 1 3]
	// emitted tokens: [2 4 5]
	// kv copies: [{19 18}] new seq len: 19
}
