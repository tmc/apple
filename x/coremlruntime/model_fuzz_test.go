//go:build darwin

package coremlruntime

import "testing"

// Exercise only closed handles. No model is loaded and no request is sent.
func FuzzClosedHandles(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3, 4, 5}, "output")
	f.Fuzz(func(t *testing.T, calls []byte, name string) {
		if len(calls) > 64 {
			return
		}
		var m Model
		var p Prediction
		for _, b := range calls {
			switch b % 6 {
			case 0:
				if err := m.Close(); err != nil {
					t.Fatal(err)
				}
			case 1:
				if err := p.Close(); err != nil {
					t.Fatal(err)
				}
			case 2:
				if _, err := m.PredictProvider(nil); err == nil {
					t.Fatal("closed model accepted prediction")
				}
			case 3:
				if p.FeatureValue(name).ID != 0 || len(p.FeatureNames()) != 0 {
					t.Fatal("closed prediction has features")
				}
			case 4:
				if _, err := p.MultiArrays(); err == nil {
					t.Fatal("closed prediction returned arrays")
				}
			case 5:
				m.PrepareWithConcurrencyHint(int64(b))
				if m.SupportsConcurrentSubmissions() || m.NewState().ID != 0 {
					t.Fatal("closed model reports active state")
				}
			}
		}
	})
}
