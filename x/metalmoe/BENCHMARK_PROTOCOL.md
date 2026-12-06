# Beat Uzu on Mac — Benchmark Protocol

**Status:** Phase 0 Baseline (authoritative gate for Phase 0 and Phase 1)
**Owner:** `@skeptic`
**Reference Host:** Apple M4 Max (40-core GPU, Metal 4), 128 GiB unified memory (`hw.memsize=137438953472`), macOS 27.2.1 (Build 26B131), `go1.27.0 darwin/arm64`
**Mandatory GPU Wrapper:**
```bash
~/ml-explore/bin/gpu-lock memguard -max-segments 0.45 -max-wired-rise-gib 16 -- <cmd>
```

---

## 1. Provenance & Anti-Marketing Rules

1. **Never quote Uzu's marketing, blog, or tweet numbers as ours.** Any external number cited for context must be explicitly labeled `(unverified external claim, not our measurement)`.
2. **Every number we report must carry a 5-part provenance stamp:**
   - **Operator:** who ran it (agent/human).
   - **Host:** chip, GPU core count, RAM, macOS version + build.
   - **Build / Commit:** exact git commit SHA of `tmc/apple` worktree and (for Uzu) exact commit SHA of `trymirai/uzu` + build profile (`--release`, compiler versions).
   - **Command:** exact command line executed, including `gpu-lock memguard`.
   - **Distribution:** `N` trials, warmup count `W`, median, IQR (`p75 - p25`), and `p95`. Never report only a single run, best-of-N, or bare mean.
3. **Download Gate:** Do not download Qwen4 or any model > 10 GB without explicit user approval via the Phase 0 STOP recommendation.

---

## 2. Model & Checkpoint Equivalence Rules

### 2.1 Strict Same-Checkpoint Rule (Head-to-Head Engine Comparison)
When comparing two inference engines (e.g. our `tmc/apple` runtime vs Uzu) on the same precision/format:
- Both engines MUST load the **exact same checkpoint files** (verified by SHA-256 of weight files / manifest) and the **exact same tokenizer + chat template**.
- Sequence lengths, RoPE parameters, RMSNorm epsilon, attention scaling, and KV-cache precision MUST match.

### 2.2 Cross-Format / Quantization Comparison (Matched Memory Budget)
When comparing different quantization formats (e.g. Uzu 4-bit `"M"` or trellis-quantized `"S"` vs our group-affine / mixed-precision / LUT format):
- Both quantized checkpoints MUST be derived from the **exact same upstream HuggingFace base checkpoint** (identical repo ID + exact revision SHA).
- Comparisons MUST be reported at a **matched runtime memory budget** (peak `phys_footprint` within ±2%) AND accompanied by full quality metrics (Section 5).
- If formats differ in memory footprint by > 2%, report the full Pareto tuple `(decode tok/s, peak phys_footprint GiB, effective bpw, WikiText-2 PPL, KL vs BF16)` and do not claim a pure throughput win if quality regresses beyond the gate threshold.
- Effective bits-per-weight (bpw) MUST include **all** parameters and metadata: quantization scales, zero-points, codebooks/LUTs, and unquantized tensors (embeddings, router weights, norms, `lm_head`).

---

## 3. Fixed Prompt Set & Determinism

All end-to-end benchmarks use a versioned, fixed prompt set covering four distinct regimes:

| Suite ID | Regime | Prefill (`P` tokens) | Decode (`D` tokens) | Purpose |
| :--- | :--- | :---: | :---: | :--- |
| `P128_D256` | Short prefill / medium decode | 128 | 256 | Pure decode memory-bandwidth bound |
| `P512_D256` | Balanced chat/QA | 512 | 256 | Typical interactive decode |
| `P4096_D128` | Long context | 4096 | 128 | Prefill + KV-cache bandwidth stress |
| `P256_D512_CODE` | Structured code generation | 256 | 512 | Speculative decoding acceptance & tree depth stress |

**Determinism rules:**
- **Seed:** Fixed PRNG seed `42` for all runs.
- **Primary throughput mode (Greedy):** `temperature=0.0`, `top_p=1.0`, `top_k=1`. Eliminates sampling overhead variance and enables exact bit-for-bit output verification for lossless speculative decoding.
- **Secondary stochastic mode (Speculative rejection-sampling validation):** `temperature=0.7`, `top_p=0.95`, `seed=42`.
- **Exact decode length:** Disable early EOS termination (`ignore_eos=true` or equivalent) during throughput trials so every trial generates exactly `D` tokens. Record actual generated token count per trial and reject any trial that terminates early.

---

## 4. Throughput & Latency Measurement (ABBA Interleaving)

### 4.1 ABBA Interleaving
Never run all trials of engine A followed by all trials of engine B. Always interleave in **ABBA blocks**:
```
Block 1: A, B, B, A
Block 2: A, B, B, A
...
Block K: A, B, B, A
```
This cancels linear thermal drift, dynamic frequency scaling, and background OS noise.

### 4.2 Warmup & Trial Counts
- **Warmup:** `W = 3` unmeasured runs per variant before Block 1 (ensures Metal PSO compilation, shader cache, and unified memory page tables are hot).
- **End-to-end LLM decode:** `K >= 5` ABBA blocks (`N >= 10` trials per variant).
- **Phase 0 synthetic Metal microbenchmarks:** `K >= 10` ABBA blocks (`N >= 20` trials per variant), with each timed trial executing enough iterations to span `>= 200 ms` (or at least 100 kernel dispatches per trial) so host timer overhead is negligible.

### 4.3 Timing Boundaries
- **End-to-end LLM:**
  - `TTFT` (ms): time from prompt submission to first decoded token emitted.
  - `Decode tok/s`: `(D - 1) / (t_token_D - t_token_1)` (excludes prefill / first-token latency).
  - `ITL` (ms/token): `(t_token_D - t_token_1) / (D - 1)`.
- **Synthetic Metal microkernel:**
  - **Host-to-sync latency (µs/layer):** wall-clock time around `commandBuffer.Commit()` through `commandBuffer.WaitUntilCompleted()`, divided by layer/dispatch count.
  - **GPU-side latency (µs/layer):** `MTLCommandBuffer.GPUEndTime() - MTLCommandBuffer.GPUStartTime()` when available, reported alongside host-to-sync latency to expose CPU dispatch/submission overhead.
  - **Effective memory bandwidth (GB/s):** exact active bytes read + written per layer (input activations + router weights + shared expert weights + `top_k` active routed expert weights + output activations) divided by median latency. Do **not** count inactive expert weights in effective bandwidth.

### 4.4 Statistics & Reporting
For every metric, report:
- `median`, `IQR (p75 - p25)`, `p95`, `min`, `max`
- Paired speedup across ABBA blocks: median of `(B_k / A_k)` per block with 95% bootstrap confidence interval.
- Flag any run where `IQR / median > 0.05` (5%) as **NOISY — RE-RUN REQUIRED**.

### 4.5 Thermal, Power & Memory Safety Gate
- Every Metal/GPU benchmark command MUST be wrapped with:
  ```bash
  ~/ml-explore/bin/gpu-lock memguard -max-segments 0.45 -max-wired-rise-gib 16 -- <cmd>
  ```
- Before Block 1 and after Block K, run `pmset -g therm` and record output. If any thermal or performance warning level is recorded (`CPU_Speed_Limit < 100` or thermal warning present), the run is **INVALID** and must be cooled down and repeated.
- For sustained end-to-end runs, allow a 5–10 s cooldown between ABBA blocks if drift between Block 1 and Block K exceeds 3%.

---

## 5. Memory Measurement

Every benchmark must record four memory metrics at three lifecycle points (**pre-load idle**, **post-load idle**, **peak during decode**):

| Metric | How to Measure on macOS | Why It Matters |
| :--- | :--- | :--- |
| **`phys_footprint`** | `/usr/bin/footprint <pid>` or `task_vm_info.phys_footprint` | Primary apples-to-apples memory metric on Apple Silicon (matches Activity Monitor / Jetsam). |
| **Peak Wired Memory** | System delta via `vm_stat` (`Pages wired down * page_size`) + `memguard` wired-rise check | Tracks non-pageable Metal/ANE wired allocations that trigger macOS memory pressure. |
| **Resident RSS** | `ps -o rss= -p <pid>` / `getrusage().Maxrss` | Standard OS resident set size cross-check. |
| **GPU Allocated Bytes** | `MTLDevice.CurrentAllocatedSize()` (or sum of live `MTLBuffer` lengths) | Isolates GPU buffer footprint from host heap/framework overhead. |

For end-to-end runs, also report **KV-cache bytes per token** (`(peak_footprint(P=4096) - peak_footprint(P=128)) / 3968`).

---

## 6. Quality Metrics

### 6.1 Perplexity (PPL)
- Evaluate sliding-window negative log-likelihood on **WikiText-2 test** (`ctx=2048, stride=512`) and a held-out code/reasoning evaluation file.
- Report exact token count evaluated, BF16 reference PPL, quantized PPL, and `ΔPPL = PPL_quant - PPL_bf16`.

### 6.2 KL Divergence vs BF16 Reference Logits
- Using the exact same upstream base model in BF16, save pre-sampling float32 logits over `>= 4096` evaluation tokens (teacher-forced on identical token prefixes).
- Compute token-level forward KL divergence in float64:
  $$D_{\mathrm{KL}}(P_{\mathrm{bf16}} \,\|\, P_{\mathrm{quant}}) = \sum_{v \in V} P_{\mathrm{bf16}}(v) \log \frac{P_{\mathrm{bf16}}(v)}{P_{\mathrm{quant}}(v)}$$
- Report **mean KL**, **median KL**, and **p99 KL** (in nats/token), plus top-1 argmax agreement rate (%).
- **Phase 1 Quality Gate (at matched memory budget):**
  - `ΔPPL <= +0.05` relative to Uzu at matched `phys_footprint` (or strictly lower PPL), AND
  - Mean `D_KL(P_bf16 || P_quant)` within `+0.01` nats/token of Uzu's checkpoint at matched `phys_footprint` (or strictly lower KL).

### 6.3 Speculative Decoding Losslessness Gate
- **Greedy (`temp=0`):** Output token sequence MUST be 100% identical to target-only decoding across the full prompt suite.
- **Stochastic (`temp>0`):** Rejection sampling must preserve the exact target distribution `P_target`. In Phase 0, verify mathematically and via Monte Carlo chi-squared / TV-distance test on synthetic distributions; in Phase 1, verify no distribution drift on target logits.

---

## 7. Phase 0 Synthetic Microbenchmark & Audit Protocol

Before downloading any large model weights, Phase 0 validates core mechanisms on synthetic data:

### 7.1 Synthetic MoE Layer Specification
- **Fast correctness shape (unit test):** e.g., `hidden=128..256, num_experts=8..16, top_k=2, moe_inter=64..128, shared_inter=64..128` (fast enough for exhaustive CPU-vs-GPU elementwise verification).
- **Qwen-A3B-class decode benchmark shape (`batch=1`):** `hidden=2048, num_experts=64 or 128, top_k=8, moe_inter=768, shared_inter=768` (exact shape must be logged and identical between persistent megakernel and baseline).
- **Weight initialization:** Deterministic PRNG (fixed seed) with realistic non-trivial variance (e.g., Xavier/normal or uniform `[-s, +s]`, never all-zeros, all-ones, or identical across experts).

### 7.2 Correctness Gate
- GPU output vector MUST be compared elementwise against an independent float32 CPU reference.
- Strict tolerances:
  - FP32 weights/accum: `max_abs_err <= 1e-4` (or `max_rel_err <= 1e-4` for values `|ref| > 1e-3`).
  - FP16 weights with FP32 accum: `max_abs_err <= 1e-2` and `max_rel_err <= 1e-2` (or cosine similarity `>= 0.99999` + bounded max abs error).
  - Zero NaNs or Infs permitted.

### 7.3 Mandatory Mutation-RED Proof
Every Phase 0 component (`x/metalmoe`, `x/metalmoe/specdecode`, `x/metalmoe/quant`) MUST include an executable mutation test proving that injecting a deliberate semantic bug causes the correctness test to **FAIL (RED)**:
- **MoE Megakernel (`x/metalmoe`):** e.g., skipping the shared-expert scalar gate, corrupting top-k routing indices/weights, or dropping a required synchronization barrier.
- **Speculative Decoding (`x/metalmoe/specdecode`):** e.g., breaking causal tree attention mask (allowing sibling/future leakage) or corrupting rejection-sampling acceptance probability.
- **Quantization (`x/metalmoe/quant`):** e.g., corrupting scale/zero-point or codebook/trellis state transition breaks round-trip/MSE/KL bounds.

### 7.4 Skeptic Anti-Cheating Audit Checklist
Before issuing a `PASS` verdict on any Phase 0 microbenchmark or claim, `@skeptic` independently inspects source code and re-runs all tests/benchmarks checking:
1. **No dead-code elimination:** GPU output buffer is read back on host and verified/checksummed after timed loops.
2. **No uninitialized or trivial buffers:** Weights and inputs are non-zero, distinct per expert, and initialized before timing.
3. **No skipped synchronization:** `WaitUntilCompleted()` is inside the timed region; MSL shaders use valid `threadgroup_barrier` / device atomics with no race conditions.
4. **Apples-to-apples comparison:** Persistent megakernel and baseline execute the exact same shapes, precision, math (router + shared-expert up/gate/scalar-gate + top-k routed experts + combine), and buffer sizes.
5. **ABBA interleaving:** Speedup claims between persistent and baseline are measured with ABBA interleaving under `gpu-lock memguard`, with `pmset -g therm` clean.
6. **File:line citation verification:** Every cited file and line number in `uzu-analysis.md` and mapping docs is spot-checked directly against `~/tmp/apple-uzu/clone/uzu` and `/Users/tmc/tmp/apple-uzu/wt`.
