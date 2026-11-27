//go:build darwin

// Command semantic-index demonstrates local hybrid semantic + metadata search
// on macOS without cgo, combining CoreSpotlight (CSSearchableIndex,
// CSSearchableItem, CSSearchableItemAttributeSet) with NaturalLanguage
// (NLTokenizer, NLEmbedding) and fast pure-Go cosine similarity + Okapi BM25
// fusion.
//
// Usage:
//
//	CGO_ENABLED=0 go run ./examples/corespotlight/semantic-index
//	CGO_ENABLED=0 go run ./examples/corespotlight/semantic-index -query "lock-free audio render" -top 5
//	CGO_ENABLED=0 go run ./examples/corespotlight/semantic-index -query "shader cache" -category metal
package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"
	"time"
)

func main() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	query := flag.String("query", "", "run a single hybrid query instead of the full demo suite")
	topK := flag.Int("top", 3, "number of results to display per query")
	category := flag.String("category", "", "optional metadata category filter (metal, ane, rdma, apfs, xpc, audio, security, virtualization, search)")
	skipSpotlight := flag.Bool("skip-spotlight", false, "skip indexing into CoreSpotlight")
	benchIters := flag.Int("iters", 1000, "iterations for query latency benchmark")
	flag.Parse()

	if err := run(*query, *topK, *category, *skipSpotlight, *benchIters); err != nil {
		fmt.Fprintf(os.Stderr, "semantic-index: %v\n", err)
		os.Exit(1)
	}
}

func run(adHocQuery string, topK int, category string, skipSpotlight bool, benchIters int) error {
	t0 := time.Now()
	emb := NewEmbedder()
	loadDur := time.Since(t0)

	docs := defaultCorpus()

	t1 := time.Now()
	idx := NewHybridIndex(emb, docs)
	indexDur := time.Since(t1)

	fmt.Printf("semantic-index (zero-cgo CoreSpotlight + NaturalLanguage hybrid search)\n")
	fmt.Printf("embedder:  %s (loaded in %v)\n", emb.Info(), loadDur.Round(time.Microsecond))
	fmt.Printf("corpus:    %d documents, %d-dim unit vectors (embedded+indexed in %v)\n",
		len(docs), emb.Info().Dimension, indexDur.Round(time.Microsecond))

	// Index into a scoped CoreSpotlight domain and guarantee cleanup on exit.
	if !skipSpotlight {
		domainID := fmt.Sprintf("dev.tmc.apple.examples.corespotlight.semantic-index.%d", os.Getpid())
		sess, err := OpenSpotlightSession(domainID)
		if err != nil {
			return err
		}
		if !sess.Available() {
			fmt.Printf("spotlight: unavailable on this host (skipping CSSearchableIndex)\n")
		} else {
			ts := time.Now()
			count, err := sess.IndexDocuments(docs)
			if err != nil {
				return err
			}
			csIndexDur := time.Since(ts)
			defer func() {
				tc := time.Now()
				if err := sess.Cleanup(); err != nil {
					fmt.Fprintf(os.Stderr, "spotlight cleanup error: %v\n", err)
					return
				}
				fmt.Printf("spotlight: cleaned up domain %s in %v\n",
					sess.DomainID(), time.Since(tc).Round(time.Microsecond))
			}()
			fmt.Printf("spotlight: indexed %d CSSearchableItem records in domain %s (%v)\n",
				count, sess.DomainID(), csIndexDur.Round(time.Microsecond))
		}
	}

	if adHocQuery != "" {
		opts := DefaultSearchOptions(topK)
		opts.Category = category
		t := time.Now()
		results := idx.Search(adHocQuery, opts)
		dur := time.Since(t)
		fmt.Printf("\nquery: %q (category=%q, %v)\n", adHocQuery, category, dur.Round(time.Microsecond))
		printResults(results)
		return nil
	}

	// Evaluate zero-keyword-overlap semantic recall: BM25 vs Semantic vs Hybrid.
	evals := defaultEvalQueries()
	docByID := make(map[string]Document, len(docs))
	for _, d := range docs {
		docByID[d.ID] = d
	}

	fmt.Printf("\nzero-keyword-overlap semantic recall (%d queries):\n", len(evals))
	var bm25Top1, bm25Top3 int
	var semTop1, semTop3 int
	var hybTop1, hybTop3 int

	for _, eq := range evals {
		target := docByID[eq.TargetID]
		overlap := ContentTokenOverlap(emb, eq.Query, target)

		bm25Res := idx.Search(eq.Query, SearchOptions{TopK: 3, BM25Weight: 1.0})
		semRes := idx.Search(eq.Query, SearchOptions{TopK: 3, SemanticWeight: 1.0})
		hybRes := idx.Search(eq.Query, DefaultSearchOptions(3))

		bRank := findRank(bm25Res, eq.TargetID)
		sRank := findRank(semRes, eq.TargetID)
		hRank := findRank(hybRes, eq.TargetID)

		if bRank == 1 {
			bm25Top1++
		}
		if bRank > 0 && bRank <= 3 {
			bm25Top3++
		}
		if sRank == 1 {
			semTop1++
		}
		if sRank > 0 && sRank <= 3 {
			semTop3++
		}
		if hRank == 1 {
			hybTop1++
		}
		if hRank > 0 && hRank <= 3 {
			hybTop3++
		}

		fmt.Printf("  %-52q overlap=%d  bm25=%-4s sem=%-4s hyb=%-4s top1=%s (cos=%.3f)\n",
			eq.Query, overlap, fmtRank(bRank), fmtRank(sRank), fmtRank(hRank),
			hybRes[0].Doc.ID, hybRes[0].SemanticScore)
	}

	fmt.Printf("\nrecall summary (%d zero-overlap queries):\n", len(evals))
	fmt.Printf("  BM25-only:     Top-1=%d/%d  Top-3=%d/%d\n", bm25Top1, len(evals), bm25Top3, len(evals))
	fmt.Printf("  Semantic-only: Top-1=%d/%d  Top-3=%d/%d\n", semTop1, len(evals), semTop3, len(evals))
	fmt.Printf("  Hybrid fusion: Top-1=%d/%d  Top-3=%d/%d\n", hybTop1, len(evals), hybTop3, len(evals))

	// Demonstrate hybrid metadata-filtered search.
	fmt.Printf("\nhybrid search example (query=%q):\n", "zero copy tensor memory sharing on apple silicon")
	printResults(idx.Search("zero copy tensor memory sharing on apple silicon", DefaultSearchOptions(topK)))

	// Latency benchmark: pre-embedded cosine+BM25 scan vs end-to-end hybrid query.
	if benchIters > 0 {
		sampleQ := "zero copy tensor memory sharing on apple silicon"
		qVec := emb.Embed(sampleQ)
		qToks := emb.TokenizeWords(sampleQ)
		opts := DefaultSearchOptions(topK)

		tScan := time.Now()
		for i := 0; i < benchIters; i++ {
			_ = idx.SearchWithVector(qVec, qToks, opts)
		}
		scanPerOp := float64(time.Since(tScan).Nanoseconds()) / float64(benchIters) / 1000.0

		e2eIters := 10
		if benchIters < e2eIters {
			e2eIters = benchIters
		}
		tE2E := time.Now()
		for i := 0; i < e2eIters; i++ {
			_ = idx.Search(sampleQ, opts)
		}
		e2ePerOp := float64(time.Since(tE2E).Nanoseconds()) / float64(e2eIters) / 1000.0

		fmt.Printf("\nlatency benchmark (%d docs, %d-dim):\n", len(docs), emb.Info().Dimension)
		fmt.Printf("  vector+BM25 scan (%d iters):       %.2f µs/query\n", benchIters, scanPerOp)
		fmt.Printf("  end-to-end hybrid (%d iters):      %.2f µs/query\n", e2eIters, e2ePerOp)
	}
	return nil
}

func printResults(results []SearchResult) {
	for i, r := range results {
		fmt.Printf("  %d. %-28s [%s] score=%.3f (sem=%.3f bm25=%.2f rec=%.2f) — %s\n",
			i+1, r.Doc.ID, r.Doc.Category, r.Score, r.SemanticScore, r.BM25Score, r.RecencyScore, r.Doc.Title)
	}
}

func findRank(results []SearchResult, targetID string) int {
	for i, r := range results {
		if r.Doc.ID == targetID {
			return i + 1
		}
	}
	return 0
}

func fmtRank(rank int) string {
	if rank == 0 {
		return "miss"
	}
	return fmt.Sprintf("#%d", rank)
}
