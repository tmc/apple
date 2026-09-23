// Copyright 2026 The apple Authors. All rights reserved.

// Deprecated constructor names retained for compatibility with v0.6.18 and
// earlier. Run "go fix ./..." to rewrite callers to the current names.
// These wrappers are removed in v0.7.0.

package skylight

import (
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objectivec"
)

// NewGCoreUIRendererWithRendererName is the pre-v0.6.19 name of NewPKGCoreUIRendererWithRendererName.
//
// Deprecated: use NewPKGCoreUIRendererWithRendererName.
//
//go:fix inline
func NewGCoreUIRendererWithRendererName(name objectivec.IObject) PKGCoreUIRenderer {
	return NewPKGCoreUIRendererWithRendererName(name)
}

// NewGCoreUITransactionWithThemeUseAX is the pre-v0.6.19 name of NewPKGCoreUITransactionWithThemeUseAX.
//
// Deprecated: use NewPKGCoreUITransactionWithThemeUseAX.
//
//go:fix inline
func NewGCoreUITransactionWithThemeUseAX(theme uint32, ax bool) PKGCoreUITransaction {
	return NewPKGCoreUITransactionWithThemeUseAX(theme, ax)
}

// NewGSystemStatusIndicatorsShimWithWindowSize is the pre-v0.6.19 name of NewPKGSystemStatusIndicatorsShimWithWindowSize.
//
// Deprecated: use NewPKGSystemStatusIndicatorsShimWithWindowSize.
//
//go:fix inline
func NewGSystemStatusIndicatorsShimWithWindowSize(size corefoundation.CGSize) PKGSystemStatusIndicatorsShim {
	return NewPKGSystemStatusIndicatorsShimWithWindowSize(size)
}

// NewXConnectionBoxWithCGXConnection is the pre-v0.6.19 name of NewCGXConnectionBoxWithCGXConnection.
//
// Deprecated: use NewCGXConnectionBoxWithCGXConnection.
//
//go:fix inline
func NewXConnectionBoxWithCGXConnection(cGXConnection *CGXConnection) CGXConnectionBox {
	return NewCGXConnectionBoxWithCGXConnection(cGXConnection)
}
