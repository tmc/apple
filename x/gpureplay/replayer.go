package gpureplay

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// SystemReplayerAppPath is the standard macOS system path for the headless Metal replayer.
const SystemReplayerAppPath = "/System/Library/CoreServices/MTLReplayer.app/Contents/MacOS/MTLReplayer"

var replayerPath = SystemReplayerAppPath

var (
	// ErrReplayerUnavailable indicates MTLReplayer is not present on this system.
	ErrReplayerUnavailable = errors.New("gpureplay: MTLReplayer executable not found")
	// ErrInvalidCapturePath indicates the provided capture bundle does not exist or is invalid.
	ErrInvalidCapturePath = errors.New("gpureplay: invalid .gputrace capture bundle")
)

// Options configures replay execution.
type Options struct {
	// OutputDirectory sets the destination directory for profiler output.
	OutputDirectory string
	// Timeout specifies the maximum duration to wait for replay completion.
	Timeout time.Duration
	// KeepRawPayload preserves intermediate .gpuprofiler_raw files.
	KeepRawPayload bool
}

// Available checks if the system MTLReplayer binary exists and is executable.
func Available() error {
	info, err := os.Stat(replayerPath)
	if err != nil || info.IsDir() {
		return fmt.Errorf("%w at %s", ErrReplayerUnavailable, replayerPath)
	}
	return nil
}

// Replay executes headless GPU replay on the given capturePath bundle and returns a parsed ReplayReport.
func Replay(ctx context.Context, capturePath string, opts Options) (*ReplayReport, error) {
	if err := Available(); err != nil {
		return nil, err
	}

	captureInfo, err := os.Stat(capturePath)
	if err != nil || !captureInfo.IsDir() {
		return nil, fmt.Errorf("%w: %s", ErrInvalidCapturePath, capturePath)
	}

	outDir := opts.OutputDirectory
	createdTempDir := false
	if outDir == "" {
		outDir, err = os.MkdirTemp("", "gpureplay_*")
		if err != nil {
			return nil, fmt.Errorf("gpureplay: create temp output dir: %w", err)
		}
		createdTempDir = true
	} else if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, fmt.Errorf("gpureplay: create output dir: %w", err)
	}
	if createdTempDir && !opts.KeepRawPayload {
		defer os.RemoveAll(outDir)
	}

	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}

	ctxTimeout, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(ctxTimeout, replayerPath,
		"-include-profiling-data",
		"-capture-path", capturePath,
		"-output", outDir,
	)

	outBytes, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("gpureplay: replay command failed (%w): %s", err, string(outBytes))
	}

	rawPath := outDir
	if createdTempDir && !opts.KeepRawPayload {
		rawPath = ""
	}
	report := &ReplayReport{
		RawOutputPath: rawPath,
		KernelTimings: parseReplayOutput(string(outBytes)),
	}
	for _, kt := range report.KernelTimings {
		report.TotalGPUActiveTime += kt.Duration
	}

	return report, nil
}

// parseReplayOutput extracts kernel/dispatch entries from MTLReplayer text output.
// If a line contains a parseable duration token (such as "1.25ms" or "420us"),
// that duration is recorded; otherwise Duration is left zero (unmeasured).
func parseReplayOutput(output string) []KernelTiming {
	var timings []KernelTiming
	for _, line := range strings.Split(output, "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.Contains(trimmed, "kernel:") && !strings.Contains(trimmed, "dispatch:") {
			continue
		}
		dur := parseDurationFromLine(trimmed)
		timings = append(timings, KernelTiming{
			Name:            trimmed,
			Duration:        dur,
			DispatchCount:   1,
			AverageDuration: dur,
		})
	}
	return timings
}

func parseDurationFromLine(line string) time.Duration {
	for _, field := range strings.Fields(line) {
		tok := strings.Trim(field, ",;()[]")
		if _, after, ok := strings.Cut(tok, "="); ok {
			tok = after
		}
		if d, err := time.ParseDuration(tok); err == nil && d > 0 {
			return d
		}
	}
	return 0
}
