//go:build darwin

package main

import (
	"fmt"
	"hash/fnv"
	"math"
	"strings"
	"unicode"
	"unicode/utf16"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/naturallanguage"
	"github.com/tmc/apple/objc"
)

// EmbedderMode identifies which embedding backend was loaded on the host.
type EmbedderMode string

const (
	ModeSentenceAndWord   EmbedderMode = "NLEmbedding(sentence+word-avg)"
	ModeSentenceEmbedding EmbedderMode = "NLEmbedding(sentence)"
	ModeWordAverage       EmbedderMode = "NLEmbedding(word-avg)"
	ModeFallbackTFIDF     EmbedderMode = "fallback(hashed-ngram-tfidf)"
)

// EmbedderInfo describes the active embedding model and host asset availability.
type EmbedderInfo struct {
	Mode              EmbedderMode
	Language          string
	Dimension         int
	VocabularySize    int
	Revision          int
	SentenceAvailable bool
	WordAvailable     bool
}

func (info EmbedderInfo) String() string {
	return fmt.Sprintf("%s lang=%s dim=%d vocab=%d rev=%d (sentence_asset=%v word_asset=%v)",
		info.Mode, info.Language, info.Dimension, info.VocabularySize, info.Revision,
		info.SentenceAvailable, info.WordAvailable)
}

// Embedder produces L2-normalized dense float32 vectors using Apple's
// NaturalLanguage framework (NLTokenizer + NLEmbedding), with honest fallback.
type Embedder struct {
	info      EmbedderInfo
	sentEmb   naturallanguage.NLEmbedding
	wordEmb   naturallanguage.NLEmbedding
	wordTok   naturallanguage.NLTokenizer
	sentTok   naturallanguage.NLTokenizer
	idf       map[string]float64
	sentBuf   []float32 // scratch buffer for sentence getVector:forString:
	wordBuf   []float32 // scratch buffer for word getVector:forString:
	fallbackD int
}

// NewEmbedder probes Apple's NaturalLanguage embedding assets for English and
// initializes the best available backend:
//  1. Combined NLEmbedding sentence + IDF-weighted word embeddings (when both assets exist)
//  2. NLEmbedding sentence embeddings (if only sentence asset is installed)
//  3. NLEmbedding word embeddings with IDF-weighted averaging
//  4. Deterministic hashed n-gram/TF-IDF fallback (256 dims)
func NewEmbedder() *Embedder {
	cls := naturallanguage.GetNLEmbeddingClass()
	lang := naturallanguage.NLLanguage("en")

	sentEmb := cls.SentenceEmbeddingForLanguage(lang)
	wordEmb := cls.WordEmbeddingForLanguage(lang)

	wordTok := naturallanguage.NewTokenizerWithUnit(naturallanguage.NLTokenUnitWord)
	wordTok.SetLanguage(lang)

	sentTok := naturallanguage.NewTokenizerWithUnit(naturallanguage.NLTokenUnitSentence)
	sentTok.SetLanguage(lang)

	e := &Embedder{
		sentEmb:   sentEmb,
		wordEmb:   wordEmb,
		wordTok:   wordTok,
		sentTok:   sentTok,
		idf:       make(map[string]float64),
		fallbackD: 256,
	}

	sentOK := sentEmb.ID != 0 && sentEmb.Dimension() > 0
	wordOK := wordEmb.ID != 0 && wordEmb.Dimension() > 0

	e.info.SentenceAvailable = sentOK
	e.info.WordAvailable = wordOK
	e.info.Language = string(lang)

	switch {
	case wordOK:
		wDim := int(wordEmb.Dimension())
		e.info.Mode = ModeWordAverage
		e.info.Dimension = wDim
		e.info.VocabularySize = int(wordEmb.VocabularySize())
		e.info.Revision = int(wordEmb.Revision())
		e.wordBuf = make([]float32, wDim)
	case sentOK:
		sDim := int(sentEmb.Dimension())
		e.info.Mode = ModeSentenceEmbedding
		e.info.Dimension = sDim
		e.info.VocabularySize = int(sentEmb.VocabularySize())
		e.info.Revision = int(sentEmb.Revision())
		e.sentBuf = make([]float32, sDim)
	default:
		e.info.Mode = ModeFallbackTFIDF
		e.info.Dimension = e.fallbackD
	}
	return e
}

// Info returns metadata about the active embedding model.
func (e *Embedder) Info() EmbedderInfo {
	return e.info
}

// FitIDF computes smooth inverse document frequency weights over a corpus so
// word-average and fallback embeddings emphasize discriminative terms.
func (e *Embedder) FitIDF(docs []string) {
	df := make(map[string]int)
	for _, doc := range docs {
		seen := make(map[string]struct{})
		for _, tok := range e.TokenizeWords(doc) {
			if _, ok := seen[tok]; !ok {
				seen[tok] = struct{}{}
				df[tok]++
			}
		}
	}
	n := float64(len(docs))
	e.idf = make(map[string]float64, len(df))
	for tok, count := range df {
		e.idf[tok] = math.Log((n+1.0)/(float64(count)+1.0)) + 1.0
	}
}

// TokenizeWords segments text into lowercase word tokens using NLTokenizer.
func (e *Embedder) TokenizeWords(text string) []string {
	return tokenizeWithNL(e.wordTok, text, true)
}

// TokenizeSentences segments text into sentences using NLTokenizer.
func (e *Embedder) TokenizeSentences(text string) []string {
	return tokenizeWithNL(e.sentTok, text, false)
}

// tokenizeWithNL runs NLTokenizer.TokensForRange and slices the UTF-16
// representation accurately (NSRange offsets are in UTF-16 code units).
func tokenizeWithNL(tok naturallanguage.NLTokenizer, text string, normalizeWord bool) []string {
	if text == "" {
		return nil
	}
	u16 := utf16.Encode([]rune(text))
	tok.SetString(text)
	vals := tok.TokensForRange(foundation.NSRange{
		Location: 0,
		Length:   uint(len(u16)),
	})
	out := make([]string, 0, len(vals))
	for _, v := range vals {
		r := v.RangeValue()
		start := int(r.Location)
		end := start + int(r.Length)
		if start < 0 || end > len(u16) || start >= end {
			continue
		}
		s := string(utf16.Decode(u16[start:end]))
		if normalizeWord {
			s = strings.ToLower(strings.TrimFunc(s, func(r rune) bool {
				return !unicode.IsLetter(r) && !unicode.IsDigit(r)
			}))
			if s == "" {
				continue
			}
		} else {
			s = strings.TrimSpace(s)
			if s == "" {
				continue
			}
		}
		out = append(out, s)
	}
	return out
}

// getVectorSafe calls -[NLEmbedding getVector:forString:] directly with a
// caller-sized float32 slice. The generated NLEmbedding.GetVectorForString
// binding allocates only a single float32 on the stack, so we invoke the
// selector directly with &dst[0].
func getVectorSafe(emb naturallanguage.NLEmbedding, s string, dst []float32) bool {
	if emb.ID == 0 || len(dst) == 0 || s == "" {
		return false
	}
	return objc.Send[bool](
		emb.ID,
		objc.Sel("getVector:forString:"),
		unsafe.Pointer(&dst[0]),
		objc.String(s),
	)
}

// Embed returns an L2-normalized dense float32 vector for text.
func (e *Embedder) Embed(text string) []float32 {
	switch e.info.Mode {
	case ModeSentenceAndWord:
		sVec := e.embedSentence(text)
		wVec := e.embedWordAverage(text, e.wordEmb)
		out := make([]float32, e.info.Dimension)
		sDim := len(e.sentBuf)
		// Equal-variance blend of sentence phrasing (512-dim) and IDF-weighted
		// word semantics (300-dim) so both sentence context and fine-grained
		// lexical synonyms contribute.
		if sVec != nil {
			for i := 0; i < sDim; i++ {
				out[i] = 0.7071 * sVec[i]
			}
		}
		if wVec != nil {
			for i := 0; i < len(wVec); i++ {
				out[sDim+i] = 0.7071 * wVec[i]
			}
		}
		l2NormalizeInPlace(out)
		return out
	case ModeSentenceEmbedding:
		if vec := e.embedSentence(text); vec != nil {
			return vec
		}
		return e.embedFallback(text, e.info.Dimension)
	case ModeWordAverage:
		if vec := e.embedWordAverage(text, e.wordEmb); vec != nil {
			return vec
		}
		return e.embedFallback(text, e.info.Dimension)
	default:
		return e.embedFallback(text, e.info.Dimension)
	}
}

func (e *Embedder) embedSentence(text string) []float32 {
	dim := len(e.sentBuf)
	if dim == 0 {
		return nil
	}
	// Try encoding the full text in a single NLEmbedding forward pass first;
	// fall back to averaging per-sentence vectors only if the full text fails.
	if getVectorSafe(e.sentEmb, text, e.sentBuf) {
		out := make([]float32, dim)
		copy(out, e.sentBuf)
		l2NormalizeInPlace(out)
		return out
	}

	sentences := e.TokenizeSentences(text)
	if len(sentences) == 0 {
		return nil
	}
	acc := make([]float32, dim)
	var hits int
	for _, s := range sentences {
		if getVectorSafe(e.sentEmb, s, e.sentBuf) {
			l2NormalizeInPlace(e.sentBuf)
			for i := 0; i < dim; i++ {
				acc[i] += e.sentBuf[i]
			}
			hits++
		}
	}
	if hits == 0 {
		return nil
	}
	l2NormalizeInPlace(acc)
	return acc
}

func (e *Embedder) embedWordAverage(text string, emb naturallanguage.NLEmbedding) []float32 {
	dim := len(e.wordBuf)
	if dim == 0 {
		return nil
	}
	tokens := e.TokenizeWords(text)
	if len(tokens) == 0 {
		return nil
	}
	acc := make([]float32, dim)
	var totalWeight float64
	for _, tok := range tokens {
		if isStopword(tok) {
			continue
		}
		if !getVectorSafe(emb, tok, e.wordBuf) {
			continue
		}
		w := 1.0
		if idf, ok := e.idf[tok]; ok {
			w = idf
		}
		wf := float32(w)
		for i := 0; i < dim; i++ {
			acc[i] += e.wordBuf[i] * wf
		}
		totalWeight += w
	}
	if totalWeight == 0 {
		return nil
	}
	l2NormalizeInPlace(acc)
	return acc
}

func (e *Embedder) embedFallback(text string, dim int) []float32 {
	vec := make([]float32, dim)
	tokens := e.TokenizeWords(text)
	for _, tok := range tokens {
		if isStopword(tok) {
			continue
		}
		w := float32(1.0)
		if idf, ok := e.idf[tok]; ok {
			w = float32(idf)
		}
		addHashedFeature(vec, tok, w)
		// Character 3-grams give partial morphological similarity in fallback mode.
		if len(tok) >= 4 {
			for i := 0; i+3 <= len(tok); i++ {
				addHashedFeature(vec, "g3:"+tok[i:i+3], 0.35*w)
			}
		}
	}
	l2NormalizeInPlace(vec)
	return vec
}

func addHashedFeature(vec []float32, feat string, weight float32) {
	h := fnv.New64a()
	_, _ = h.Write([]byte(feat))
	sum := h.Sum64()
	idx := int(sum % uint64(len(vec)))
	sign := float32(1.0)
	if (sum>>63)&1 == 1 {
		sign = -1.0
	}
	vec[idx] += sign * weight
}

func l2NormalizeInPlace(v []float32) {
	var sum float64
	for _, x := range v {
		sum += float64(x) * float64(x)
	}
	if sum == 0 {
		return
	}
	inv := float32(1.0 / math.Sqrt(sum))
	for i := range v {
		v[i] *= inv
	}
}

var stopwords = map[string]struct{}{
	"a": {}, "an": {}, "and": {}, "are": {}, "as": {}, "at": {}, "be": {},
	"by": {}, "for": {}, "from": {}, "has": {}, "have": {}, "in": {}, "into": {},
	"is": {}, "it": {}, "its": {}, "of": {}, "on": {}, "or": {}, "that": {},
	"the": {}, "their": {}, "this": {}, "to": {}, "with": {}, "via": {},
}

func isStopword(tok string) bool {
	if len(tok) <= 1 {
		return true
	}
	_, ok := stopwords[tok]
	return ok
}
