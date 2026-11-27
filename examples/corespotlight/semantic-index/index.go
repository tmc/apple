//go:build darwin

package main

import (
	"math"
	"sort"
	"strings"
)

// SearchOptions controls hybrid scoring weights and optional metadata filters.
type SearchOptions struct {
	TopK           int
	Category       string
	SemanticWeight float64
	BM25Weight     float64
	RecencyWeight  float64
}

// DefaultSearchOptions returns balanced weights for hybrid semantic + lexical +
// recency ranking.
func DefaultSearchOptions(topK int) SearchOptions {
	return SearchOptions{
		TopK:           topK,
		SemanticWeight: 0.70,
		BM25Weight:     0.25,
		RecencyWeight:  0.05,
	}
}

// SearchResult is a ranked hit with its score decomposition.
type SearchResult struct {
	Doc           Document
	Score         float64
	SemanticScore float64
	BM25Score     float64
	RecencyScore  float64
}

// HybridIndex stores contiguous L2-normalized document embeddings alongside an
// Okapi BM25 inverted index and metadata attributes.
type HybridIndex struct {
	embedder *Embedder
	docs     []Document
	dim      int
	vectors  []float32 // flat N x dim row-major matrix (mean-centered & L2-normalized)
	centroid []float32 // corpus mean vector subtracted for isotropy (All-but-the-Top)
	recency  []float64 // precomputed exponential recency score per document

	// BM25 structures
	postings map[string][]posting
	docLens  []int
	avgDL    float64
	docIDF   map[string]float64
}

type posting struct {
	docIdx int
	tf     int
}

// NewHybridIndex tokenizes and embeds docs into a flat vector matrix and BM25
// inverted index.
func NewHybridIndex(emb *Embedder, docs []Document) *HybridIndex {
	lexTexts := make([]string, len(docs))
	semTexts := make([]string, len(docs))
	for i, d := range docs {
		lexTexts[i] = docLexicalText(d)
		semTexts[i] = docSemanticText(d)
	}
	emb.FitIDF(lexTexts)

	dim := emb.Info().Dimension
	idx := &HybridIndex{
		embedder: emb,
		docs:     append([]Document(nil), docs...),
		dim:      dim,
		vectors:  make([]float32, len(docs)*dim),
		centroid: make([]float32, dim),
		recency:  make([]float64, len(docs)),
		postings: make(map[string][]posting),
		docLens:  make([]int, len(docs)),
		docIDF:   make(map[string]float64),
	}

	var totalLen int
	for i, d := range docs {
		vec := emb.Embed(semTexts[i])
		copy(idx.vectors[i*dim:(i+1)*dim], vec)
		for j := 0; j < dim; j++ {
			idx.centroid[j] += vec[j]
		}
		idx.recency[i] = math.Exp(-float64(d.UpdatedAgoDays) * math.Ln2 / 30.0)

		toks := emb.TokenizeWords(lexTexts[i])
		idx.docLens[i] = len(toks)
		totalLen += len(toks)

		tf := make(map[string]int, len(toks))
		for _, t := range toks {
			if isStopword(t) {
				continue
			}
			tf[t]++
		}
		for term, count := range tf {
			idx.postings[term] = append(idx.postings[term], posting{docIdx: i, tf: count})
		}
	}

	// Mean-center document vectors around the corpus centroid (common-mean
	// removal improves cosine isotropy for both word-average and sentence
	// embeddings on domain-specific corpora).
	if len(docs) > 1 {
		invN := float32(1.0 / float64(len(docs)))
		for j := 0; j < dim; j++ {
			idx.centroid[j] *= invN
		}
		for i := range docs {
			row := idx.vectors[i*dim : (i+1)*dim]
			for j := 0; j < dim; j++ {
				row[j] -= idx.centroid[j]
			}
			l2NormalizeInPlace(row)
		}
	}

	if len(docs) > 0 {
		idx.avgDL = float64(totalLen) / float64(len(docs))
	}
	n := float64(len(docs))
	for term, list := range idx.postings {
		df := float64(len(list))
		idx.docIDF[term] = math.Log((n-df+0.5)/(df+0.5) + 1.0)
	}
	return idx
}

func docLexicalText(d Document) string {
	return d.Title + ". " + d.Summary + " " + d.Body + " " + strings.Join(d.Tags, " ")
}

func docSemanticText(d Document) string {
	// Repeating the title gives headline concepts 2x weight in dense embeddings.
	return d.Title + ". " + d.Title + ". " + d.Summary + " " + d.Body
}

// Search runs hybrid semantic + BM25 + recency retrieval.
func (idx *HybridIndex) Search(query string, opts SearchOptions) []SearchResult {
	qVec := idx.embedder.Embed(query)
	qToks := idx.embedder.TokenizeWords(query)
	return idx.SearchWithVector(qVec, qToks, opts)
}

// SearchWithVector scores all documents against a pre-embedded query vector and
// pre-tokenized query terms, separating embedding latency from index scan latency.
func (idx *HybridIndex) SearchWithVector(qVec []float32, qToks []string, opts SearchOptions) []SearchResult {
	n := len(idx.docs)
	if n == 0 {
		return nil
	}
	if opts.TopK <= 0 || opts.TopK > n {
		opts.TopK = n
	}

	// 1. BM25 scores via inverted postings (only when BM25Weight > 0).
	bm25 := make([]float64, n)
	if opts.BM25Weight > 0 {
		const (
			k1 = 1.5
			b  = 0.75
		)
		for qi, tok := range qToks {
			if isStopword(tok) {
				continue
			}
			// Deduplicate small query slices without allocating a map.
			dup := false
			for prev := 0; prev < qi; prev++ {
				if qToks[prev] == tok {
					dup = true
					break
				}
			}
			if dup {
				continue
			}
			idf, ok := idx.docIDF[tok]
			if !ok {
				continue
			}
			for _, p := range idx.postings[tok] {
				tf := float64(p.tf)
				dl := float64(idx.docLens[p.docIdx])
				denom := tf + k1*(1.0-b+b*(dl/idx.avgDL))
				bm25[p.docIdx] += idf * (tf * (k1 + 1.0)) / denom
			}
		}
	}

	// Center query vector against the corpus centroid to match indexed rows.
	var centeredQ []float32
	if opts.SemanticWeight > 0 && len(qVec) == idx.dim {
		if len(idx.docs) > 1 {
			centeredQ = make([]float32, idx.dim)
			for j := 0; j < idx.dim; j++ {
				centeredQ[j] = qVec[j] - idx.centroid[j]
			}
			l2NormalizeInPlace(centeredQ)
		} else {
			centeredQ = qVec
		}
	}

	// 2. Semantic cosine similarity + precomputed recency + weighted fusion.
	results := make([]SearchResult, 0, n)
	for i, doc := range idx.docs {
		if opts.Category != "" && !strings.EqualFold(doc.Category, opts.Category) {
			continue
		}
		var cos float64
		if opts.SemanticWeight > 0 && len(centeredQ) == idx.dim {
			row := idx.vectors[i*idx.dim : (i+1)*idx.dim]
			cos = float64(dot32(centeredQ, row))
			if cos < 0 {
				cos = 0
			}
		}

		// Smooth saturation prevents a single incidental token hit from
		// receiving a full 1.0 lexical score.
		var lexNorm float64
		if bm25[i] > 0 {
			lexNorm = bm25[i] / (bm25[i] + 5.0)
		}

		recency := idx.recency[i]
		score := opts.SemanticWeight*cos + opts.BM25Weight*lexNorm + opts.RecencyWeight*recency
		results = append(results, SearchResult{
			Doc:           doc,
			Score:         score,
			SemanticScore: cos,
			BM25Score:     bm25[i],
			RecencyScore:  recency,
		})
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].Score != results[j].Score {
			return results[i].Score > results[j].Score
		}
		return results[i].Doc.ID < results[j].Doc.ID
	})

	if len(results) > opts.TopK {
		results = results[:opts.TopK]
	}
	return results
}

// dot32 computes the inner product of two equal-length L2-normalized float32
// slices using 4-way unrolling for fast pure-Go cosine similarity.
func dot32(a, b []float32) float32 {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	var s0, s1, s2, s3 float32
	i := 0
	for ; i+3 < n; i += 4 {
		s0 += a[i] * b[i]
		s1 += a[i+1] * b[i+1]
		s2 += a[i+2] * b[i+2]
		s3 += a[i+3] * b[i+3]
	}
	sum := (s0 + s1) + (s2 + s3)
	for ; i < n; i++ {
		sum += a[i] * b[i]
	}
	return sum
}

// ContentTokenOverlap returns the number of non-stopword tokens shared between
// query and doc.
func ContentTokenOverlap(emb *Embedder, query string, doc Document) int {
	docSet := make(map[string]struct{})
	for _, t := range emb.TokenizeWords(docLexicalText(doc)) {
		if !isStopword(t) {
			docSet[t] = struct{}{}
		}
	}
	var overlap int
	seen := make(map[string]struct{})
	for _, t := range emb.TokenizeWords(query) {
		if isStopword(t) {
			continue
		}
		if _, dup := seen[t]; dup {
			continue
		}
		seen[t] = struct{}{}
		if _, ok := docSet[t]; ok {
			overlap++
		}
	}
	return overlap
}
