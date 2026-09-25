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

// NewTtCC8SkyLight39PKGSystemStatusIndicatorsLayerGenerator10MediaLayerWithCoder is the pre-v0.6.20 name of NewMediaLayerWithCoder.
//
// Deprecated: use NewMediaLayerWithCoder.
//
//go:fix inline
func NewTtCC8SkyLight39PKGSystemStatusIndicatorsLayerGenerator10MediaLayerWithCoder(coder objectivec.IObject) MediaLayer {
	return NewMediaLayerWithCoder(coder)
}

// NewTtCC8SkyLight39PKGSystemStatusIndicatorsLayerGenerator10MediaLayerWithLayer is the pre-v0.6.20 name of NewMediaLayerWithLayer.
//
// Deprecated: use NewMediaLayerWithLayer.
//
//go:fix inline
func NewTtCC8SkyLight39PKGSystemStatusIndicatorsLayerGenerator10MediaLayerWithLayer(layer objectivec.IObject) MediaLayer {
	return NewMediaLayerWithLayer(layer)
}

// NewTtCC8SkyLight39PKGSystemStatusIndicatorsLayerGenerator13LocationLayerWithCoder is the pre-v0.6.20 name of NewLocationLayerWithCoder.
//
// Deprecated: use NewLocationLayerWithCoder.
//
//go:fix inline
func NewTtCC8SkyLight39PKGSystemStatusIndicatorsLayerGenerator13LocationLayerWithCoder(coder objectivec.IObject) LocationLayer {
	return NewLocationLayerWithCoder(coder)
}

// NewTtCC8SkyLight39PKGSystemStatusIndicatorsLayerGenerator13LocationLayerWithLayer is the pre-v0.6.20 name of NewLocationLayerWithLayer.
//
// Deprecated: use NewLocationLayerWithLayer.
//
//go:fix inline
func NewTtCC8SkyLight39PKGSystemStatusIndicatorsLayerGenerator13LocationLayerWithLayer(layer objectivec.IObject) LocationLayer {
	return NewLocationLayerWithLayer(layer)
}

// NewTtCC8SkyLight39PKGSystemStatusIndicatorsLayerGenerator14IndicatorLayerWithCoder is the pre-v0.6.20 name of NewIndicatorLayerWithCoder.
//
// Deprecated: use NewIndicatorLayerWithCoder.
//
//go:fix inline
func NewTtCC8SkyLight39PKGSystemStatusIndicatorsLayerGenerator14IndicatorLayerWithCoder(coder objectivec.IObject) IndicatorLayer {
	return NewIndicatorLayerWithCoder(coder)
}

// NewTtCC8SkyLight39PKGSystemStatusIndicatorsLayerGenerator14IndicatorLayerWithLayer is the pre-v0.6.20 name of NewIndicatorLayerWithLayer.
//
// Deprecated: use NewIndicatorLayerWithLayer.
//
//go:fix inline
func NewTtCC8SkyLight39PKGSystemStatusIndicatorsLayerGenerator14IndicatorLayerWithLayer(layer objectivec.IObject) IndicatorLayer {
	return NewIndicatorLayerWithLayer(layer)
}

// NewTtCC8SkyLight39PKGSystemStatusIndicatorsLayerGenerator16SecureMediaLayerWithCoder is the pre-v0.6.20 name of NewSecureMediaLayerWithCoder.
//
// Deprecated: use NewSecureMediaLayerWithCoder.
//
//go:fix inline
func NewTtCC8SkyLight39PKGSystemStatusIndicatorsLayerGenerator16SecureMediaLayerWithCoder(coder objectivec.IObject) SecureMediaLayer {
	return NewSecureMediaLayerWithCoder(coder)
}

// NewTtCC8SkyLight39PKGSystemStatusIndicatorsLayerGenerator16SecureMediaLayerWithLayer is the pre-v0.6.20 name of NewSecureMediaLayerWithLayer.
//
// Deprecated: use NewSecureMediaLayerWithLayer.
//
//go:fix inline
func NewTtCC8SkyLight39PKGSystemStatusIndicatorsLayerGenerator16SecureMediaLayerWithLayer(layer objectivec.IObject) SecureMediaLayer {
	return NewSecureMediaLayerWithLayer(layer)
}
