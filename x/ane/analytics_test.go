//go:build darwin

package ane

import (
	"math"
	"testing"

	"github.com/tmc/apple/foundation"
	pe "github.com/tmc/apple/private/espresso"
)

func TestParseAnalyticsEmptyBuffer(t *testing.T) {
	if _, err := ParseAnalytics(nil); err == nil {
		t.Fatal("ParseAnalytics(nil) = nil error, want error")
	}
	if _, err := ParseAnalytics([]byte{}); err == nil {
		t.Fatal("ParseAnalytics([]) = nil error, want error")
	}
}

func TestParseAnalyticsUsesInputBuffer(t *testing.T) {
	// A 1-byte buffer is too small for any valid analytics header.
	tiny, err := ParseAnalytics([]byte{0xff})
	if err != nil {
		t.Fatalf("ParseAnalytics(tiny): %v", err)
	}
	if got := tiny.BufferSize(); got != 1 {
		t.Errorf("tiny.BufferSize() = %d, want 1", got)
	}
	if tiny.Populate() {
		t.Errorf("tiny.Populate() = true, want false")
	}

	// A 128-byte zeroed buffer preserves its length and produces no groups.
	buf := make([]byte, 128)
	a, err := ParseAnalytics(buf)
	if err != nil {
		t.Fatalf("ParseAnalytics: %v", err)
	}
	if got := a.BufferSize(); got != len(buf) {
		t.Errorf("BufferSize() = %d, want %d", got, len(buf))
	}
	_ = a.Populate()
	if groups := a.Groups(); len(groups) != 0 {
		t.Errorf("Groups() on zeroed buffer = %v, want empty", groups)
	}
}

func TestAnalyticsGroupsProcedureHierarchy(t *testing.T) {
	if err := EnsureEspressoLoaded(); err != nil {
		t.Fatalf("EnsureEspressoLoaded: %v", err)
	}

	layer := pe.NewANEAnalyticsLayerWithNameWeight(
		foundation.NewStringWithString("conv0"),
		foundation.GetNSNumberClass().NumberWithDouble(1.5),
	)
	if layer.GetID() == 0 {
		t.Fatal("failed to construct _ANEAnalyticsLayer")
	}
	defer layer.Release()

	layers := foundation.NewNSMutableArray()
	defer layers.Release()
	layers.AddObject(layer)

	tasks := foundation.NewNSMutableArray()
	defer tasks.Release()

	grp := pe.NewANEAnalyticsGroupWithIDLayersTasks(
		foundation.GetNSNumberClass().NumberWithInt(7),
		layers,
		tasks,
	)
	if grp.GetID() == 0 {
		t.Fatal("failed to construct _ANEAnalyticsGroup")
	}
	defer grp.Release()

	grps := foundation.NewNSMutableArray()
	defer grps.Release()
	grps.AddObject(grp)

	metrics := foundation.NewNSMutableDictionary()
	defer metrics.Release()

	proc := pe.NewANEAnalyticsProcedureWithGroupsProcedureMetricsIndentifier(
		grps,
		metrics,
		foundation.NewStringWithString("main"),
	)
	if proc.GetID() == 0 {
		t.Fatal("failed to construct _ANEAnalyticsProcedure")
	}
	defer proc.Release()

	procs := foundation.NewNSMutableArray()
	defer procs.Release()
	procs.AddObject(proc)

	raw := pe.NewANECompilerAnalyticsWithBuffer(foundation.NewDataFromBytes(make([]byte, 64)))
	if raw.GetID() == 0 {
		t.Fatal("failed to allocate _ANECompilerAnalytics")
	}
	defer raw.Release()
	raw.SetProcedureAnalytics(procs)

	a := ParseAnalyticsFromObj(raw)
	got := a.Groups()
	if len(got) != 1 {
		t.Fatalf("len(Groups()) = %d, want 1", len(got))
	}
	if got[0].GroupID != 7 {
		t.Errorf("GroupID = %d, want 7", got[0].GroupID)
	}
	if len(got[0].Layers) != 1 {
		t.Fatalf("len(Layers) = %d, want 1", len(got[0].Layers))
	}
	if got[0].Layers[0].Name != "conv0" {
		t.Errorf("Layer.Name = %q, want %q", got[0].Layers[0].Name, "conv0")
	}
	if math.Abs(got[0].Layers[0].Weight-1.5) > 1e-6 {
		t.Errorf("Layer.Weight = %v, want 1.5", got[0].Layers[0].Weight)
	}
}
