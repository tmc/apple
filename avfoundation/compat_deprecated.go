// Copyright 2026 The apple Authors. All rights reserved.

// Deprecated method names retained for compatibility. Run "go fix ./..." to
// rewrite callers to the current names.

package avfoundation

import "context"

// FinishWritingSync is the former name of [AVAssetWriter.FinishWriting].
//
// Deprecated: use [AVAssetWriter.FinishWriting].
//
//go:fix inline
func (a AVAssetWriter) FinishWritingSync(ctx context.Context) error {
	return a.FinishWriting(ctx)
}
