//go:build darwin

package main

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"testing"

	"github.com/tmc/apple/naturallanguage"
)

func TestNLTokenizer(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	emb := NewEmbedder()
	words := emb.TokenizeWords("Zero-Copy IOSurface tensors — Apple Silicon!")
	want := []string{"zero", "copy", "iosurface", "tensors", "apple", "silicon"}
	if len(words) != len(want) {
		t.Fatalf("TokenizeWords got %v (%d), want %v (%d)", words, len(words), want, len(want))
	}
	for i := range want {
		if words[i] != want[i] {
			t.Errorf("token[%d] = %q, want %q", i, words[i], want[i])
		}
	}

	sents := emb.TokenizeSentences("First sentence here. Second sentence follows!")
	if len(sents) != 2 {
		t.Fatalf("TokenizeSentences got %v, want 2 sentences", sents)
	}
}

func TestNLEmbeddingGetVectorMatchesNSNumber(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	cls := naturallanguage.GetNLEmbeddingClass()
	emb := cls.WordEmbeddingForLanguage("en")
	if emb.ID == 0 {
		t.Skip("English word embedding asset not installed on host")
	}
	dim := int(emb.Dimension())
	if dim == 0 {
		t.Fatal("word embedding dimension is 0")
	}

	fast := make([]float32, dim)
	if !getVectorSafe(emb, "memory", fast) {
		t.Fatal("getVectorSafe returned false for common word 'memory'")
	}
	boxed := emb.VectorForString("memory")
	if len(boxed) != dim {
		t.Fatalf("VectorForString len=%d, want %d", len(boxed), dim)
	}
	for i := 0; i < dim; i++ {
		want := float32(boxed[i].DoubleValue())
		if diff := math.Abs(float64(fast[i] - want)); diff > 1e-5 {
			t.Fatalf("dim %d mismatch: getVectorSafe=%v VectorForString=%v (diff=%v)", i, fast[i], want, diff)
		}
	}
}

func TestZeroKeywordOverlapSemanticRecall(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	emb := NewEmbedder()
	info := emb.Info()
	t.Logf("loaded embedder: %s", info)

	docs := defaultCorpus()
	idx := NewHybridIndex(emb, docs)
	evals := defaultEvalQueries()

	docByID := make(map[string]Document, len(docs))
	for _, d := range docs {
		docByID[d.ID] = d
	}

	var bm25Top1, bm25Top3 int
	var semTop1, semTop3 int
	var hybTop1, hybTop3 int

	for _, eq := range evals {
		target, ok := docByID[eq.TargetID]
		if !ok {
			t.Fatalf("unknown target ID %q", eq.TargetID)
		}
		overlap := ContentTokenOverlap(emb, eq.Query, target)
		if overlap != 0 {
			t.Errorf("eval query %q shares %d content token(s) with target %q; want 0",
				eq.Query, overlap, eq.TargetID)
		}

		bm25Res := idx.Search(eq.Query, SearchOptions{TopK: 3, BM25Weight: 1.0})
		semRes := idx.Search(eq.Query, SearchOptions{TopK: 3, SemanticWeight: 1.0})
		hybRes := idx.Search(eq.Query, DefaultSearchOptions(3))

		// Verify BM25 score on the target is strictly 0.
		for _, r := range bm25Res {
			if r.Doc.ID == eq.TargetID && r.BM25Score > 0 {
				t.Errorf("query %q had nonzero BM25 score %.3f on target %q", eq.Query, r.BM25Score, eq.TargetID)
			}
		}

		if r := findRank(bm25Res, eq.TargetID); r == 1 {
			bm25Top1++
		} else if r > 0 && r <= 3 {
			bm25Top3++
		}
		if r := findRank(semRes, eq.TargetID); r == 1 {
			semTop1++
			semTop3++
		} else if r > 0 && r <= 3 {
			semTop3++
		}
		if r := findRank(hybRes, eq.TargetID); r == 1 {
			hybTop1++
			hybTop3++
		} else if r > 0 && r <= 3 {
			hybTop3++
		}

		t.Logf("query=%q target=%s semRank=%s hybRank=%s top1=%s (cos=%.3f)",
			eq.Query, eq.TargetID,
			fmtRank(findRank(semRes, eq.TargetID)),
			fmtRank(findRank(hybRes, eq.TargetID)),
			hybRes[0].Doc.ID, hybRes[0].SemanticScore)
	}

	t.Logf("recall: BM25 Top-1=%d/%d Top-3=%d/%d | Semantic Top-1=%d/%d Top-3=%d/%d | Hybrid Top-1=%d/%d Top-3=%d/%d",
		bm25Top1, len(evals), bm25Top3, len(evals),
		semTop1, len(evals), semTop3, len(evals),
		hybTop1, len(evals), hybTop3, len(evals))

	if info.Mode != ModeFallbackTFIDF {
		if semTop1 < len(evals)/2 {
			t.Errorf("semantic Top-1 recall too low: %d/%d (want >= %d)", semTop1, len(evals), len(evals)/2)
		}
		if hybTop3 < len(evals)*3/4 {
			t.Errorf("hybrid Top-3 recall too low: %d/%d (want >= %d)", hybTop3, len(evals), len(evals)*3/4)
		}
	}
}

func TestHybridFusionAndMetadataFilter(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	emb := NewEmbedder()
	idx := NewHybridIndex(emb, defaultCorpus())

	opts := DefaultSearchOptions(5)
	opts.Category = "metal"
	results := idx.Search("zero copy shared memory buffers", opts)
	if len(results) == 0 {
		t.Fatal("expected results for metal category filter")
	}
	for _, r := range results {
		if r.Doc.Category != "metal" {
			t.Errorf("result %q has category %q, want metal", r.Doc.ID, r.Doc.Category)
		}
	}
	if results[0].Doc.ID != "metal-unified-memory" {
		t.Errorf("top-1 for metal memory query = %q, want metal-unified-memory", results[0].Doc.ID)
	}
}

func TestCoreSpotlightScopedIndexAndCleanup(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	domainID := fmt.Sprintf("dev.tmc.apple.examples.corespotlight.semantic-index.test.%d", os.Getpid())
	sess, err := OpenSpotlightSession(domainID)
	if err != nil {
		t.Fatalf("OpenSpotlightSession: %v", err)
	}
	if !sess.Available() {
		t.Skip("CoreSpotlight indexing not available on this host")
	}

	docs := defaultCorpus()[:3]
	n, err := sess.IndexDocuments(docs)
	if err != nil {
		t.Fatalf("IndexDocuments: %v", err)
	}
	if n != len(docs) {
		t.Fatalf("indexed %d items, want %d", n, len(docs))
	}
	if err := sess.Cleanup(); err != nil {
		t.Fatalf("Cleanup: %v", err)
	}
}

func BenchmarkVectorBM25Scan(b *testing.B) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	emb := NewEmbedder()
	idx := NewHybridIndex(emb, defaultCorpus())
	q := "zero copy tensor memory sharing on apple silicon"
	qVec := emb.Embed(q)
	qToks := emb.TokenizeWords(q)
	opts := DefaultSearchOptions(5)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = idx.SearchWithVector(qVec, qToks, opts)
	}
}
