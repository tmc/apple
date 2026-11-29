//go:build darwin

package main

import (
	"testing"
	"time"
)

func TestProfiles(t *testing.T) {
	for _, p := range defaultProfiles() {
		t.Run(p.Name, func(t *testing.T) {
			res, err := runProfile(p, 1*time.Second)
			if err != nil {
				t.Fatalf("runProfile(%s): %v", p.Name, err)
			}
			t.Logf("%s: packets=%d ratio=%.2fx snr=%.2fdB lag=%d lat/20ms=%v rtf=%.5f",
				p.Name, res.Packets, res.Ratio, res.SNRDB, res.LagFrames, res.Per20msLatency, res.RTF)

			if res.SNRDB <= 25.0 {
				t.Errorf("SNR %.2f dB <= 25.0 dB", res.SNRDB)
			}
			if res.Ratio < 8.0 {
				t.Errorf("compression ratio %.2fx < 8.0x", res.Ratio)
			}
			if res.Per20msLatency >= time.Millisecond {
				t.Errorf("per-20ms latency %v >= 1ms", res.Per20msLatency)
			}
			if res.RTF >= 0.05 {
				t.Errorf("RTF %.5f >= 0.05", res.RTF)
			}
		})
	}
}
