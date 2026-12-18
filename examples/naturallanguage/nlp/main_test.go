package main

import (
	"runtime"
	"testing"

	"github.com/tmc/apple/naturallanguage"
)

func TestTokenRanges(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	got := enumerateTags("🍏 apple tree", naturallanguage.NLTagSchemes.TokenType,
		naturallanguage.NLTokenUnitWord, int(naturallanguage.NLTaggerOmitWhitespace))
	// The emoji occupies two UTF-16 code units. The last word must
	// still be included in full, even when it ends at the input boundary.
	if len(got) < 2 {
		t.Fatalf("missing words: %+v", got)
	}
	apple, tree := got[len(got)-2], got[len(got)-1]
	if apple.Text != "apple" || apple.Start != 3 || apple.Len != 5 ||
		tree.Text != "tree" || tree.Start != 9 || tree.Len != 4 {
		t.Errorf("unexpected tokens: %+v", got)
	}
}
