package specdecode

import (
	"errors"
	"fmt"
	"math"
	"math/rand"
)

// VerifyResult is the outcome of verifying a candidate [Tree] against the
// target model's output distributions.
type VerifyResult struct {
	// AcceptedNodes lists the accepted node IDs from root (0) to the deepest
	// accepted node. Its length is always at least 1 (the root).
	AcceptedNodes []int

	// AcceptedDraftTokens lists the accepted draft tokens (depth >= 1) in
	// root-to-leaf order. Length is len(AcceptedNodes) - 1.
	AcceptedDraftTokens []int32

	// BonusToken is the extra token sampled from the target distribution (or
	// residual distribution on rejection) at the last accepted node.
	BonusToken int32

	// EmittedTokens is append(AcceptedDraftTokens, BonusToken), giving all
	// newly generated tokens from this verification step.
	EmittedTokens []int32
}

// VerifyGreedy verifies t greedily against targetLogits, where targetLogits[u]
// contains the target model's vocabulary logits after evaluating node u.
//
// Starting at root 0, if any direct child of the current node matches
// argmax(targetLogits[cur]), that child is accepted and verification continues
// from it; otherwise verification stops and argmax(targetLogits[cur]) is
// emitted as BonusToken.
func VerifyGreedy(t *Tree, targetLogits [][]float32) (VerifyResult, error) {
	if t == nil || t.Len() == 0 {
		return VerifyResult{}, errors.New("specdecode: empty tree")
	}
	if len(targetLogits) < t.Len() {
		return VerifyResult{}, fmt.Errorf("specdecode: got %d target logit rows, need %d", len(targetLogits), t.Len())
	}
	for i := 0; i < t.Len(); i++ {
		if len(targetLogits[i]) == 0 {
			return VerifyResult{}, fmt.Errorf("specdecode: empty target logits at node %d", i)
		}
	}

	acceptedNodes := []int{0}
	var acceptedDraft []int32

	cur := 0
	var bonus int32
	for {
		pred := argmax(targetLogits[cur])
		matched := -1
		for _, childID := range t.Children(cur) {
			if t.Nodes[childID].Token == pred {
				matched = childID
				break
			}
		}
		if matched == -1 {
			bonus = pred
			break
		}
		acceptedNodes = append(acceptedNodes, matched)
		acceptedDraft = append(acceptedDraft, pred)
		cur = matched
	}

	emitted := make([]int32, len(acceptedDraft)+1)
	copy(emitted, acceptedDraft)
	emitted[len(acceptedDraft)] = bonus

	return VerifyResult{
		AcceptedNodes:       acceptedNodes,
		AcceptedDraftTokens: acceptedDraft,
		BonusToken:          bonus,
		EmittedTokens:       emitted,
	}, nil
}

// VerifyStochastic performs lossless tree rejection sampling against target
// and draft probability distributions.
//
// targetProbs[u] and draftProbs[u] are probability distributions over the
// vocabulary at node u. At each node u, children are tested sequentially:
//
//   - Child c with token x is accepted with probability min(1, p(x) / q(x)).
//   - On acceptance, verification descends to c.
//   - On rejection, the residual target distribution p'(y) = norm(max(0, p(y) - q(y)))
//     replaces p before testing the next sibling. If no sibling is accepted,
//     BonusToken is sampled from the final residual p'.
//
// Because min(p(y), q(y)) + max(0, p(y) - q(y)) == p(y) at every sibling step,
// the emitted token distribution at every position is mathematically identical
// to sampling directly from targetProbs.
//
// A nil rng uses a deterministic midpoint draw (0.5), useful for unit tests.
func VerifyStochastic(t *Tree, targetProbs, draftProbs [][]float32, rng *rand.Rand) (VerifyResult, error) {
	return verifyStochasticInternal(t, targetProbs, draftProbs, rng, 1.0, true)
}

// verifyStochasticInternal exposes mutation hooks for internal testing only:
// acceptScale != 1.0 biases acceptance probability; useResidual == false skips
// residual subtraction on rejection.
func verifyStochasticInternal(
	t *Tree,
	targetProbs, draftProbs [][]float32,
	rng *rand.Rand,
	acceptScale float64,
	useResidual bool,
) (VerifyResult, error) {
	if t == nil || t.Len() == 0 {
		return VerifyResult{}, errors.New("specdecode: empty tree")
	}
	if len(targetProbs) < t.Len() {
		return VerifyResult{}, fmt.Errorf("specdecode: got %d target prob rows, need %d", len(targetProbs), t.Len())
	}
	if len(draftProbs) < t.Len() {
		return VerifyResult{}, fmt.Errorf("specdecode: got %d draft prob rows, need %d", len(draftProbs), t.Len())
	}

	acceptedNodes := []int{0}
	var acceptedDraft []int32

	cur := 0
	var bonus int32
	for {
		pOrig := targetProbs[cur]
		qOrig := draftProbs[cur]
		if len(pOrig) == 0 {
			return VerifyResult{}, fmt.Errorf("specdecode: empty target probs at node %d", cur)
		}
		children := t.Children(cur)
		if len(children) == 0 {
			tok, err := sampleCategorical(pOrig, rng)
			if err != nil {
				return VerifyResult{}, fmt.Errorf("specdecode: node %d bonus: %w", cur, err)
			}
			bonus = tok
			break
		}

		// Copy target distribution so residual updates do not mutate caller slices.
		pCurr := make([]float64, len(pOrig))
		var pSum float64
		for i, v := range pOrig {
			if v > 0 {
				pCurr[i] = float64(v)
				pSum += float64(v)
			}
		}
		if pSum <= 0 {
			return VerifyResult{}, fmt.Errorf("specdecode: zero-mass target probs at node %d", cur)
		}
		for i := range pCurr {
			pCurr[i] /= pSum
		}

		// Normalize draft distribution once for this node.
		qCurr := make([]float64, len(pOrig))
		var qSum float64
		for i := 0; i < len(qOrig) && i < len(qCurr); i++ {
			if qOrig[i] > 0 {
				qCurr[i] = float64(qOrig[i])
				qSum += float64(qOrig[i])
			}
		}
		if qSum > 0 {
			for i := range qCurr {
				qCurr[i] /= qSum
			}
		}

		acceptedChild := -1
		for _, childID := range children {
			tok := int(t.Nodes[childID].Token)
			if tok < 0 || tok >= len(pCurr) {
				return VerifyResult{}, fmt.Errorf("specdecode: node %d token %d out of vocab range [0,%d)", childID, tok, len(pCurr))
			}

			px := pCurr[tok]
			qx := qCurr[tok]
			var acceptProb float64
			switch {
			case qx > 0:
				acceptProb = px / qx
			case px > 0:
				acceptProb = 1.0
			}
			acceptProb *= acceptScale
			if acceptProb > 1.0 {
				acceptProb = 1.0
			}

			if drawUniform(rng) < acceptProb {
				acceptedChild = childID
				break
			}

			// Rejected: update pCurr to normalized max(0, pCurr - qCurr).
			if useResidual {
				var remSum float64
				for i := range pCurr {
					d := pCurr[i] - qCurr[i]
					if d > 0 {
						pCurr[i] = d
						remSum += d
					} else {
						pCurr[i] = 0
					}
				}
				if remSum > 0 {
					for i := range pCurr {
						pCurr[i] /= remSum
					}
				} else {
					// Degenerate case (e.g., pCurr == qCurr): restore pOrig
					// normalized so bonus sampling still has valid mass.
					for i, v := range pOrig {
						if v > 0 {
							pCurr[i] = float64(v) / pSum
						} else {
							pCurr[i] = 0
						}
					}
				}
			}
		}

		if acceptedChild != -1 {
			acceptedNodes = append(acceptedNodes, acceptedChild)
			acceptedDraft = append(acceptedDraft, t.Nodes[acceptedChild].Token)
			cur = acceptedChild
			continue
		}

		tok, err := sampleCategorical64(pCurr, rng)
		if err != nil {
			return VerifyResult{}, fmt.Errorf("specdecode: node %d residual: %w", cur, err)
		}
		bonus = tok
		break
	}

	emitted := make([]int32, len(acceptedDraft)+1)
	copy(emitted, acceptedDraft)
	emitted[len(acceptedDraft)] = bonus

	return VerifyResult{
		AcceptedNodes:       acceptedNodes,
		AcceptedDraftTokens: acceptedDraft,
		BonusToken:          bonus,
		EmittedTokens:       emitted,
	}, nil
}

func argmax(logits []float32) int32 {
	bestIdx := 0
	bestVal := logits[0]
	for i := 1; i < len(logits); i++ {
		if logits[i] > bestVal {
			bestVal = logits[i]
			bestIdx = i
		}
	}
	return int32(bestIdx)
}

func drawUniform(rng *rand.Rand) float64 {
	if rng == nil {
		return 0.5
	}
	return rng.Float64()
}

func sampleCategorical(probs []float32, rng *rand.Rand) (int32, error) {
	p64 := make([]float64, len(probs))
	var sum float64
	for i, v := range probs {
		if v > 0 {
			p64[i] = float64(v)
			sum += float64(v)
		}
	}
	if sum <= 0 || math.IsNaN(sum) {
		return -1, errors.New("distribution has no positive probability mass")
	}
	for i := range p64 {
		p64[i] /= sum
	}
	return sampleCategorical64(p64, rng)
}

func sampleCategorical64(probs []float64, rng *rand.Rand) (int32, error) {
	var sum float64
	for _, p := range probs {
		if p > 0 {
			sum += p
		}
	}
	if sum <= 0 || math.IsNaN(sum) {
		return -1, errors.New("distribution has no positive probability mass")
	}
	r := drawUniform(rng) * sum
	var cum float64
	lastPos := -1
	for i, p := range probs {
		if p <= 0 {
			continue
		}
		lastPos = i
		cum += p
		if r < cum {
			return int32(i), nil
		}
	}
	if lastPos < 0 {
		return -1, errors.New("distribution has no positive probability mass")
	}
	return int32(lastPos), nil
}
