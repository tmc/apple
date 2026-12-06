// Package specdecode implements tree-based speculative decoding primitives
// for Apple Silicon MoE inference.
//
// It provides five composable building blocks with no external dependencies:
//
//   - [Tree]: topological candidate token tree with RoPE position IDs and
//     causal attention masks (boolean, float32 additive bias, and uint64 bitmask).
//   - [VerifyGreedy] and [VerifyStochastic]: single-pass tree verification,
//     including lossless multi-branch rejection sampling that preserves the
//     exact target model distribution.
//   - [PlanKVCompaction] and [ApplyKVCompaction]: in-place-safe KV-cache
//     compaction schedules for committing the accepted tree path.
//   - [ExpertUnionGrowth] and [TruncateTree]: adaptive MoE draft truncation
//     that prunes tree nodes whose marginal expert-load cost exceeds their
//     expected decode savings.
//
// Basic usage:
//
//	tr := specdecode.NewTree(rootToken)
//	c1, _ := tr.Add(0, tokA)
//	_, _ = tr.Add(c1, tokB)
//	mask := tr.BuildBitmask()
//	res, _ := specdecode.VerifyGreedy(tr, targetLogits)
//	plan, _ := specdecode.PlanKVCompaction(prefixLen, res.AcceptedNodes)
package specdecode
