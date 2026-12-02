# Core ML and direct ANE latency

On an M4 Max running macOS 27.2.1 (26B131), Core ML with reused output
backings took 1.6–2.2× as long per call as direct ANE. This corresponds to
37.7–54.9% lower median direct ANE API latency across three trials of one
512-channel FP16 convolution plus ReLU with 2,048 spatial positions.

| Trial | Core ML with output backing (µs) | Direct ANE (µs) | Core ML A/A median shift |
| --- | ---: | ---: | ---: |
| 1 | 367.037 | 228.659 | +2.26% |
| 2 | 356.747 | 218.948 | −0.85% |
| 3 | 557.199 | 251.255 | +18.94% |

Each comparison interleaved 20 batches per arm in ABBA order, with 100
synchronous calls per batch. The A/A control compared identical default
Core ML prediction calls. The backed arm reused an output MLMultiArray and
the direct arm reused its request and IOSurfaces. In a separate interleave,
backed Core ML medians differed from default Core ML by +9.91%, +3.48%,
and −8.79%. The public prediction call still returns an output provider,
whose cost is included in the Core ML measurements.

Separate Instruments runs recorded one ANE prediction interval per call
for default Core ML, backed Core ML, and direct ANE. The CPU-preferred
128-channel control recorded zero ANE intervals.
