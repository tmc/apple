#include <metal_stdlib>
using namespace metal;

// Mutation flags for TestMutationTurnsRed (0 during normal execution).
constant uint MUTATE_SKIP_SCALAR_GATE    = 1u << 0;
constant uint MUTATE_WRONG_TOPK_ROUTING  = 1u << 1;
constant uint MUTATE_ZERO_ROUTED_WEIGHTS = 1u << 2;
constant uint MUTATE_SKIP_SHARED_EXPERT  = 1u << 3;

struct MoEParams {
    uint hidden_dim;        // H (multiple of 4)
    uint num_experts;       // E (<= 256)
    uint top_k;             // K (<= 32)
    uint moe_inter_dim;     // MI (multiple of 4)
    uint shared_inter_dim;  // SI (multiple of 4)
    uint normalize_topk;    // 0 or 1
    uint num_tgs;           // persistent threadgroup count P
    uint barrier_target;    // monotonic arrival count target for this dispatch
    uint mutation_flags;    // 0 in normal execution
    uint _pad;
};

// simd_dot_f32 computes dot(a[0..n-1], b[0..n-1]) using one 32-lane SIMDgroup
// with coalesced float4 loads. n must be a multiple of 4.
inline float simd_dot_f32(const device float* a, const device float* b, uint n, uint lane) {
    const device float4* a4 = (const device float4*)a;
    const device float4* b4 = (const device float4*)b;
    uint n4 = n >> 2;
    float acc = 0.0f;
    for (uint i = lane; i < n4; i += 32u) {
        float4 va = a4[i];
        float4 vb = b4[i];
        acc = fma(va.x, vb.x, acc);
        acc = fma(va.y, vb.y, acc);
        acc = fma(va.z, vb.z, acc);
        acc = fma(va.w, vb.w, acc);
    }
    return simd_sum(acc);
}

// simd_swiglu_row computes silu(dot(x, w_gate)) * dot(x, w_up) in a single pass
// over x using one 32-lane SIMDgroup.
inline float simd_swiglu_row(
    const device float* x,
    const device float* w_gate,
    const device float* w_up,
    uint n,
    uint lane)
{
    const device float4* x4 = (const device float4*)x;
    const device float4* g4 = (const device float4*)w_gate;
    const device float4* u4 = (const device float4*)w_up;
    uint n4 = n >> 2;
    float acc_g = 0.0f;
    float acc_u = 0.0f;
    for (uint i = lane; i < n4; i += 32u) {
        float4 vx = x4[i];
        float4 vg = g4[i];
        float4 vu = u4[i];
        acc_g = fma(vx.x, vg.x, acc_g);
        acc_g = fma(vx.y, vg.y, acc_g);
        acc_g = fma(vx.z, vg.z, acc_g);
        acc_g = fma(vx.w, vg.w, acc_g);
        acc_u = fma(vx.x, vu.x, acc_u);
        acc_u = fma(vx.y, vu.y, acc_u);
        acc_u = fma(vx.z, vu.z, acc_u);
        acc_u = fma(vx.w, vu.w, acc_u);
    }
    float g = simd_sum(acc_g);
    float u = simd_sum(acc_u);
    float silu_g = g / (1.0f + exp(-g));
    return silu_g * u;
}

// grid_barrier synchronizes all persistent threadgroups using a monotonic
// device-memory arrival counter. Polling uses atomic_fetch_add_explicit(..., 0u)
// to bypass L1 and observe cross-threadgroup writes on Apple9 (M4 Max) without
// requiring coherent(device). Callers must ensure P <= resident GPU TGs.
inline void grid_barrier(device atomic_uint* counter, uint target, uint tid) {
    threadgroup_barrier(mem_flags::mem_device | mem_flags::mem_threadgroup);
    if (tid == 0u) {
        atomic_thread_fence(mem_flags::mem_device, memory_order_seq_cst, thread_scope_device);
        atomic_fetch_add_explicit(counter, 1u, memory_order_relaxed);
        while (atomic_fetch_add_explicit(counter, 0u, memory_order_relaxed) < target) {
        }
        atomic_thread_fence(mem_flags::mem_device, memory_order_seq_cst, thread_scope_device);
    }
    threadgroup_barrier(mem_flags::mem_device | mem_flags::mem_threadgroup);
}

// ============================================================================
// Persistent MoE Megakernel (single dispatch, 3-stage worker specialization)
// ============================================================================

kernel void persistent_moe_megakernel(
    constant MoEParams& params                     [[buffer(0)]],
    const device float* x                          [[buffer(1)]],
    const device float* w_router                   [[buffer(2)]],
    const device float* w_shared_scalar_gate       [[buffer(3)]],
    const device float* w_shared_gate              [[buffer(4)]],
    const device float* w_shared_up                [[buffer(5)]],
    const device float* w_shared_down              [[buffer(6)]],
    const device float* w_expert_gate              [[buffer(7)]],
    const device float* w_expert_up                [[buffer(8)]],
    const device float* w_expert_down              [[buffer(9)]],
    device uint* topk_idx                          [[buffer(10)]],
    device float* topk_w                           [[buffer(11)]],
    device float* shared_scalar_gate               [[buffer(12)]],
    device float* shared_h                         [[buffer(13)]],
    device float* expert_h                         [[buffer(14)]],
    device float* out                              [[buffer(15)]],
    device atomic_uint* barriers                   [[buffer(16)]],
    uint tg_id                                     [[threadgroup_position_in_grid]],
    uint tid                                       [[thread_position_in_threadgroup]],
    uint simd_id                                   [[simdgroup_index_in_threadgroup]],
    uint lane                                      [[thread_index_in_simdgroup]],
    uint num_simds                                 [[simdgroups_per_threadgroup]])
{
    threadgroup float tg_logits[256];

    const uint H = params.hidden_dim;
    const uint E = params.num_experts;
    const uint K = params.top_k;
    const uint MI = params.moe_inter_dim;
    const uint SI = params.shared_inter_dim;
    const uint P = params.num_tgs;
    const uint mut = params.mutation_flags;

    // ------------------------------------------------------------------------
    // Stage 1: Concurrent worker-group specialization
    //   - WG 0 (tg_id == 0): Router projection + softmax + top-k selection
    //   - WG 1 (tg_id == 1, simd_id == 0): Shared-expert scalar gate
    //   - WG 2 (all remaining SIMDgroups in tg_id >= 1): Shared-expert SwiGLU
    // ------------------------------------------------------------------------
    if (tg_id == 0u) {
        for (uint e = simd_id; e < E; e += num_simds) {
            float logit = simd_dot_f32(x, w_router + e * H, H, lane);
            if (lane == 0u) {
                tg_logits[e] = logit;
            }
        }
        threadgroup_barrier(mem_flags::mem_threadgroup);

        if (tid == 0u) {
            float max_l = tg_logits[0];
            for (uint e = 1u; e < E; e++) {
                max_l = max(max_l, tg_logits[e]);
            }
            float sum_exp = 0.0f;
            for (uint e = 0u; e < E; e++) {
                float p = exp(tg_logits[e] - max_l);
                tg_logits[e] = p;
                sum_exp += p;
            }
            float inv_sum = 1.0f / sum_exp;
            for (uint e = 0u; e < E; e++) {
                tg_logits[e] *= inv_sum;
            }

            float sum_w = 0.0f;
            for (uint slot = 0u; slot < K; slot++) {
                uint best_idx = 0u;
                float best_val = -1.0f;
                for (uint e = 0u; e < E; e++) {
                    if (tg_logits[e] > best_val) {
                        best_val = tg_logits[e];
                        best_idx = e;
                    }
                }
                tg_logits[best_idx] = -2.0f; // mark selected
                uint chosen = (mut & MUTATE_WRONG_TOPK_ROUTING) ? ((best_idx + 1u) % E) : best_idx;
                topk_idx[slot] = chosen;
                topk_w[slot] = best_val;
                sum_w += best_val;
            }
            if (params.normalize_topk != 0u && sum_w > 0.0f) {
                float inv_w = 1.0f / sum_w;
                for (uint slot = 0u; slot < K; slot++) {
                    topk_w[slot] *= inv_w;
                }
            }
            if (mut & MUTATE_ZERO_ROUTED_WEIGHTS) {
                for (uint slot = 0u; slot < K; slot++) {
                    topk_w[slot] = 0.0f;
                }
            }
        }
    } else if (tg_id == 1u && simd_id == 0u) {
        float s = simd_dot_f32(x, w_shared_scalar_gate, H, lane);
        if (lane == 0u) {
            float g = (mut & MUTATE_SKIP_SCALAR_GATE) ? 1.0f : (1.0f / (1.0f + exp(-s)));
            shared_scalar_gate[0] = g;
        }
    } else {
        uint total_shared_workers = (P - 1u) * num_simds - 1u;
        uint worker_id = (tg_id - 1u) * num_simds + simd_id - 1u;
        for (uint j = worker_id; j < SI; j += total_shared_workers) {
            float val = simd_swiglu_row(x, w_shared_gate + j * H, w_shared_up + j * H, H, lane);
            if (lane == 0u) {
                shared_h[j] = val;
            }
        }
    }

    // Grid Barrier 1: all Stage 1 outputs visible to all TGs (64B-aligned slot 0).
    grid_barrier(&barriers[0], params.barrier_target, tid);

    // ------------------------------------------------------------------------
    // Stage 2: Routed Top-K Experts Gate+Up SwiGLU (all P TGs collaborate)
    // ------------------------------------------------------------------------
    const uint total_simds = P * num_simds;
    const uint global_simd = tg_id * num_simds + simd_id;
    const uint total_expert_rows = K * MI;

    for (uint work = global_simd; work < total_expert_rows; work += total_simds) {
        uint slot = work / MI;
        uint j = work - slot * MI;
        uint ex = topk_idx[slot];
        uint off = (ex * MI + j) * H;
        float val = simd_swiglu_row(x, w_expert_gate + off, w_expert_up + off, H, lane);
        if (lane == 0u) {
            expert_h[work] = val;
        }
    }

    // Grid Barrier 2: all routed expert hidden activations visible to all TGs (64B-aligned slot 1).
    grid_barrier(&barriers[16], params.barrier_target, tid);

    // ------------------------------------------------------------------------
    // Stage 3: Fused Down-Projection + Weighted Sum + Scalar-Gated Shared Add
    // ------------------------------------------------------------------------
    const float s_gate = shared_scalar_gate[0];
    for (uint o = global_simd; o < H; o += total_simds) {
        float shared_o = simd_dot_f32(shared_h, w_shared_down + o * SI, SI, lane);
        float routed_o = 0.0f;
        for (uint slot = 0u; slot < K; slot++) {
            uint ex = topk_idx[slot];
            float wk = topk_w[slot];
            uint off = (ex * H + o) * MI;
            float d = simd_dot_f32(expert_h + slot * MI, w_expert_down + off, MI, lane);
            routed_o = fma(wk, d, routed_o);
        }
        if (lane == 0u) {
            if (mut & MUTATE_SKIP_SHARED_EXPERT) {
                shared_o = 0.0f;
            }
            out[o] = fma(s_gate, shared_o, routed_o);
        }
    }
}

// ============================================================================
// Baseline Multi-Dispatch Kernels (7 sequential serial dispatches)
// ============================================================================

kernel void baseline_router_logits(
    constant MoEParams& params        [[buffer(0)]],
    const device float* x             [[buffer(1)]],
    const device float* w_router      [[buffer(2)]],
    device float* router_logits       [[buffer(3)]],
    uint tg_id                        [[threadgroup_position_in_grid]],
    uint simd_id                      [[simdgroup_index_in_threadgroup]],
    uint lane                         [[thread_index_in_simdgroup]],
    uint num_simds                    [[simdgroups_per_threadgroup]])
{
    uint e = tg_id * num_simds + simd_id;
    if (e >= params.num_experts) {
        return;
    }
    float v = simd_dot_f32(x, w_router + e * params.hidden_dim, params.hidden_dim, lane);
    if (lane == 0u) {
        router_logits[e] = v;
    }
}

kernel void baseline_router_topk(
    constant MoEParams& params        [[buffer(0)]],
    const device float* router_logits [[buffer(1)]],
    device uint* topk_idx             [[buffer(2)]],
    device float* topk_w              [[buffer(3)]],
    uint tid                          [[thread_position_in_grid]])
{
    if (tid != 0u) {
        return;
    }
    const uint E = params.num_experts;
    const uint K = params.top_k;
    const uint mut = params.mutation_flags;

    float probs[256];
    float max_l = router_logits[0];
    for (uint e = 1u; e < E; e++) {
        max_l = max(max_l, router_logits[e]);
    }
    float sum_exp = 0.0f;
    for (uint e = 0u; e < E; e++) {
        float p = exp(router_logits[e] - max_l);
        probs[e] = p;
        sum_exp += p;
    }
    float inv_sum = 1.0f / sum_exp;
    for (uint e = 0u; e < E; e++) {
        probs[e] *= inv_sum;
    }

    float sum_w = 0.0f;
    for (uint slot = 0u; slot < K; slot++) {
        uint best_idx = 0u;
        float best_val = -1.0f;
        for (uint e = 0u; e < E; e++) {
            if (probs[e] > best_val) {
                best_val = probs[e];
                best_idx = e;
            }
        }
        probs[best_idx] = -2.0f;
        uint chosen = (mut & MUTATE_WRONG_TOPK_ROUTING) ? ((best_idx + 1u) % E) : best_idx;
        topk_idx[slot] = chosen;
        topk_w[slot] = best_val;
        sum_w += best_val;
    }
    if (params.normalize_topk != 0u && sum_w > 0.0f) {
        float inv_w = 1.0f / sum_w;
        for (uint slot = 0u; slot < K; slot++) {
            topk_w[slot] *= inv_w;
        }
    }
    if (mut & MUTATE_ZERO_ROUTED_WEIGHTS) {
        for (uint slot = 0u; slot < K; slot++) {
            topk_w[slot] = 0.0f;
        }
    }
}

kernel void baseline_shared_scalar_gate(
    constant MoEParams& params              [[buffer(0)]],
    const device float* x                   [[buffer(1)]],
    const device float* w_shared_scalar     [[buffer(2)]],
    device float* shared_scalar_gate        [[buffer(3)]],
    uint lane                               [[thread_index_in_simdgroup]])
{
    float s = simd_dot_f32(x, w_shared_scalar, params.hidden_dim, lane);
    if (lane == 0u) {
        float g = (params.mutation_flags & MUTATE_SKIP_SCALAR_GATE) ? 1.0f : (1.0f / (1.0f + exp(-s)));
        shared_scalar_gate[0] = g;
    }
}

kernel void baseline_shared_gate_up(
    constant MoEParams& params        [[buffer(0)]],
    const device float* x             [[buffer(1)]],
    const device float* w_shared_gate [[buffer(2)]],
    const device float* w_shared_up   [[buffer(3)]],
    device float* shared_h            [[buffer(4)]],
    uint tg_id                        [[threadgroup_position_in_grid]],
    uint simd_id                      [[simdgroup_index_in_threadgroup]],
    uint lane                         [[thread_index_in_simdgroup]],
    uint num_simds                    [[simdgroups_per_threadgroup]])
{
    uint j = tg_id * num_simds + simd_id;
    if (j >= params.shared_inter_dim) {
        return;
    }
    float val = simd_swiglu_row(x, w_shared_gate + j * params.hidden_dim, w_shared_up + j * params.hidden_dim, params.hidden_dim, lane);
    if (lane == 0u) {
        shared_h[j] = val;
    }
}

kernel void baseline_shared_down(
    constant MoEParams& params        [[buffer(0)]],
    const device float* shared_h      [[buffer(1)]],
    const device float* w_shared_down [[buffer(2)]],
    device float* shared_out          [[buffer(3)]],
    uint tg_id                        [[threadgroup_position_in_grid]],
    uint simd_id                      [[simdgroup_index_in_threadgroup]],
    uint lane                         [[thread_index_in_simdgroup]],
    uint num_simds                    [[simdgroups_per_threadgroup]])
{
    uint o = tg_id * num_simds + simd_id;
    if (o >= params.hidden_dim) {
        return;
    }
    float v = simd_dot_f32(shared_h, w_shared_down + o * params.shared_inter_dim, params.shared_inter_dim, lane);
    if (lane == 0u) {
        shared_out[o] = v;
    }
}

kernel void baseline_experts_gate_up(
    constant MoEParams& params        [[buffer(0)]],
    const device float* x             [[buffer(1)]],
    const device uint* topk_idx       [[buffer(2)]],
    const device float* w_expert_gate [[buffer(3)]],
    const device float* w_expert_up   [[buffer(4)]],
    device float* expert_h            [[buffer(5)]],
    uint tg_id                        [[threadgroup_position_in_grid]],
    uint simd_id                      [[simdgroup_index_in_threadgroup]],
    uint lane                         [[thread_index_in_simdgroup]],
    uint num_simds                    [[simdgroups_per_threadgroup]])
{
    uint work = tg_id * num_simds + simd_id;
    const uint MI = params.moe_inter_dim;
    if (work >= params.top_k * MI) {
        return;
    }
    uint slot = work / MI;
    uint j = work - slot * MI;
    uint ex = topk_idx[slot];
    uint off = (ex * MI + j) * params.hidden_dim;
    float val = simd_swiglu_row(x, w_expert_gate + off, w_expert_up + off, params.hidden_dim, lane);
    if (lane == 0u) {
        expert_h[work] = val;
    }
}

kernel void baseline_experts_down_combine(
    constant MoEParams& params              [[buffer(0)]],
    const device float* expert_h            [[buffer(1)]],
    const device uint* topk_idx             [[buffer(2)]],
    const device float* topk_w              [[buffer(3)]],
    const device float* w_expert_down       [[buffer(4)]],
    const device float* shared_out          [[buffer(5)]],
    const device float* shared_scalar_gate  [[buffer(6)]],
    device float* out                       [[buffer(7)]],
    uint tg_id                              [[threadgroup_position_in_grid]],
    uint simd_id                            [[simdgroup_index_in_threadgroup]],
    uint lane                               [[thread_index_in_simdgroup]],
    uint num_simds                          [[simdgroups_per_threadgroup]])
{
    uint o = tg_id * num_simds + simd_id;
    const uint H = params.hidden_dim;
    if (o >= H) {
        return;
    }
    const uint MI = params.moe_inter_dim;
    float routed_o = 0.0f;
    for (uint slot = 0u; slot < params.top_k; slot++) {
        uint ex = topk_idx[slot];
        float wk = topk_w[slot];
        uint off = (ex * H + o) * MI;
        float d = simd_dot_f32(expert_h + slot * MI, w_expert_down + off, MI, lane);
        routed_o = fma(wk, d, routed_o);
    }
    if (lane == 0u) {
        float shared_o = (params.mutation_flags & MUTATE_SKIP_SHARED_EXPERT) ? 0.0f : shared_out[o];
        out[o] = fma(shared_scalar_gate[0], shared_o, routed_o);
    }
}
