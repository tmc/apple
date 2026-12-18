//go:build darwin

package main

import (
	"context"
	"os/exec"
	"testing"
	"time"
)

func TestVoiceAgentPipelineSynthetic(t *testing.T) {
	cfg := pipelineConfig{
		SampleRate:   24000,
		FrameSize:    128,
		BitRate:      64000,
		PrimaryCodec: "opus",
		Workgroup:    true,
		SynthOnly:    true,
		Locale:       "en-US",
	}

	rep, err := runPipeline(context.Background(), cfg)
	if err != nil {
		t.Fatalf("runPipeline(synth): %v", err)
	}

	verifyPipelineReport(t, rep, 5.0, 20.0)
}

func TestVoiceAgentPipelineWithSay(t *testing.T) {
	if _, err := exec.LookPath("say"); err != nil {
		t.Skip("macOS say not available")
	}
	cfg := pipelineConfig{
		SampleRate:   24000,
		FrameSize:    128,
		BitRate:      64000,
		PrimaryCodec: "opus",
		Workgroup:    true,
		SynthOnly:    false,
		Locale:       "en-US",
	}

	rep, err := runPipeline(context.Background(), cfg)
	if err != nil {
		t.Fatalf("runPipeline(say): %v", err)
	}
	t.Logf("sources: assistant=%s user=%s", rep.AssistantSource, rep.UserSource)

	verifyPipelineReport(t, rep, 5.0, 18.0)
}

func verifyPipelineReport(t *testing.T, rep pipelineReport, minOpusSNRDB, minAACSNRDB float64) {
	t.Helper()

	if !rep.AudioHost.VoiceProcessingIOAvailable {
		t.Error("expected VoiceProcessingIO AudioUnit to be available")
	}
	if !rep.AudioHost.WorkgroupAvailable {
		t.Error("expected x/workgroup to be available")
	}
	if rep.ASRHost.Locale == "" {
		t.Error("expected non-empty ASR locale from ondeviceasr.Probe")
	}

	if rep.PCMBridge.SampleCount == 0 {
		t.Error("expected PCMBridge.SampleCount > 0")
	}
	if rep.PCMBridge.SampleRate != 24000 {
		t.Errorf("PCMBridge.SampleRate = %.0f, want 24000", rep.PCMBridge.SampleRate)
	}
	if rep.PCMBridge.MaxAbsError != 0 {
		t.Errorf("PCMBridge.MaxAbsError = %v, want 0", rep.PCMBridge.MaxAbsError)
	}

	if len(rep.Codecs) != 2 {
		t.Fatalf("len(Codecs) = %d, want 2 (Opus and AAC)", len(rep.Codecs))
	}
	for _, c := range rep.Codecs {
		if c.Packets == 0 {
			t.Errorf("%s: expected Packets > 0", c.Codec)
		}
		if c.CompressionX < 8.0 {
			t.Errorf("%s: compression ratio = %.2fx, want >= 8.0x", c.Codec, c.CompressionX)
		}
		minSNR := minOpusSNRDB
		if c.Codec.String() == "AAC" {
			minSNR = minAACSNRDB
		}
		if c.SNRDB < minSNR {
			t.Errorf("%s: aligned SNR = %.2f dB, want >= %.2f dB (lag=%d)", c.Codec, c.SNRDB, minSNR, c.AlignLagFrames)
		}
		if c.AvgFrameUs <= 0 {
			t.Errorf("%s: expected AvgFrameUs > 0", c.Codec)
		}
		t.Logf("codec=%s ratio=%.2fx snr=%.2fdB lag=%d frame_p50=%.1fus frame_p95=%.1fus",
			c.Codec, c.CompressionX, c.SNRDB, c.AlignLagFrames, c.P50FrameUs, c.P95FrameUs)
	}

	for _, r := range []bargeInRun{rep.EnergyBargeIn, rep.KeywordBargeIn} {
		if !r.Stats.WorkgroupActive {
			t.Errorf("%s: expected WorkgroupActive=true", r.Label)
		}
		if r.Stats.RenderCallbacks == 0 {
			t.Errorf("%s: expected RenderCallbacks > 0", r.Label)
		}
		if r.Stats.PlaybackUnderruns != 0 {
			t.Errorf("%s: PlaybackUnderruns = %d, want 0", r.Label, r.Stats.PlaybackUnderruns)
		}
		if r.Stats.PlaybackOverruns != 0 {
			t.Errorf("%s: PlaybackOverruns = %d, want 0", r.Label, r.Stats.PlaybackOverruns)
		}
		// Both test inputs use 24 kHz audio.
		want := uint64(24000 * 100 / 1000)
		if r.Event.Reason == "energy" {
			want = 24000 * 120 / 1000
		}
		if r.CapturedSamples < want {
			t.Errorf("%s: captured %d samples before interruption, want at least %d", r.Label, r.CapturedSamples, want)
		}
		if r.PreBargeInRMS <= 0.005 {
			t.Errorf("%s: PreBargeInRMS = %.4f, want > 0.005", r.Label, r.PreBargeInRMS)
		}
		if r.PostFlushRMS != 0 {
			t.Errorf("%s: PostFlushRMS = %.6f, want 0 (silence)", r.Label, r.PostFlushRMS)
		}
		if r.Event.FlushLatency > 100*time.Millisecond {
			t.Errorf("%s: FlushLatency = %v, want <= 100ms", r.Label, r.Event.FlushLatency)
		}
		t.Logf("%s: reason=%s flush=%v underruns=%d callbacks=%d preRMS=%.3f postRMS=%.3f",
			r.Label, r.Event.Reason, r.Event.FlushLatency.Round(time.Microsecond),
			r.Stats.PlaybackUnderruns, r.Stats.RenderCallbacks, r.PreBargeInRMS, r.PostFlushRMS)
	}

	if rep.EnergyBargeIn.Event.Reason != "energy" {
		t.Errorf("EnergyBargeIn.Event.Reason = %q, want energy", rep.EnergyBargeIn.Event.Reason)
	}
	if rep.KeywordBargeIn.Event.Reason != "keyword" || rep.KeywordBargeIn.Event.Keyword != "stop" {
		t.Errorf("KeywordBargeIn.Event = %+v, want reason=keyword keyword=stop", rep.KeywordBargeIn.Event)
	}
}
