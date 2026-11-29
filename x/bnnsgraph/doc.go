//go:build darwin

// Package bnnsgraph wraps Apple Accelerate's BNNSGraph C API for executing
// compiled CoreML (.mlmodelc) graphs on CPU and AMX without cgo.
//
// BNNSGraph compiles an .mlmodelc bundle into an immutable [Graph], then creates
// a mutable [Context] for execution. Passing a caller-owned, page-aligned
// workspace slice to [Context.Execute] runs inference with zero heap allocations
// per step.
//
// Arguments to [Context.Execute] are ordered with outputs before inputs, matching
// [Graph.ArgumentNames] and [Graph.ArgumentPosition].
//
// Basic usage:
//
//	g, err := bnnsgraph.CompileFromFile(mlmodelcPath, nil)
//	if err != nil {
//		return err
//	}
//	defer g.Close()
//
//	ctx, err := g.NewContext()
//	if err != nil {
//		return err
//	}
//	defer ctx.Close()
//
//	ws := bnnsgraph.NewWorkspace(ctx.WorkspaceSize())
//	args := []bnnsgraph.Argument{
//		bnnsgraph.Float32Arg(out),
//		bnnsgraph.Float32Arg(in),
//	}
//	if err := ctx.Execute(args, ws); err != nil {
//		return err
//	}
//
// Requires macOS 15 or later.
package bnnsgraph
