#include <metal_stdlib>
using namespace metal;

// Mutation flags for TestMutationTurnsRed (0 during normal execution).
constant uint MUTATE_SKIP_SCALAR_GATE    = 1u << 0;
constant uint MUTATE_WRONG_TOPK_ROUTING  = 1u << 1;
constant uint MUTATE_ZERO_ROUTED_WEIGHTS = 1u << 2;
constant uint MUTATE_SKIP_SHARED_EXPERT  = 1u << 3;
constant uint MUTATE_CORRUPT_T4_DECODE   = 1u << 4;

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

// simd_dot_f32_2rows computes two adjacent dot products dot(a, b0) and dot(a, b1)
// in a single pass over a, halving activation loads and doubling FMA ILP.
inline float2 simd_dot_f32_2rows(
    const device float* a,
    const device float* b0,
    const device float* b1,
    uint n,
    uint lane)
{
    const device float4* a4 = (const device float4*)a;
    const device float4* b04 = (const device float4*)b0;
    const device float4* b14 = (const device float4*)b1;
    uint n4 = n >> 2;
    float acc0 = 0.0f;
    float acc1 = 0.0f;
    for (uint i = lane; i < n4; i += 32u) {
        float4 va = a4[i];
        float4 vb0 = b04[i];
        float4 vb1 = b14[i];
        acc0 = fma(va.x, vb0.x, acc0);
        acc0 = fma(va.y, vb0.y, acc0);
        acc0 = fma(va.z, vb0.z, acc0);
        acc0 = fma(va.w, vb0.w, acc0);
        acc1 = fma(va.x, vb1.x, acc1);
        acc1 = fma(va.y, vb1.y, acc1);
        acc1 = fma(va.z, vb1.z, acc1);
        acc1 = fma(va.w, vb1.w, acc1);
    }
    return float2(simd_sum(acc0), simd_sum(acc1));
}

// simd_swiglu_2rows computes SwiGLU for two adjacent output rows in a single
// pass over x, halving x loads and hiding DRAM latency across 4 FMA chains.
inline float2 simd_swiglu_2rows(
    const device float* x,
    const device float* g0,
    const device float* u0,
    const device float* g1,
    const device float* u1,
    uint n,
    uint lane)
{
    const device float4* x4 = (const device float4*)x;
    const device float4* g04 = (const device float4*)g0;
    const device float4* u04 = (const device float4*)u0;
    const device float4* g14 = (const device float4*)g1;
    const device float4* u14 = (const device float4*)u1;
    uint n4 = n >> 2;
    float ag0 = 0.0f, au0 = 0.0f;
    float ag1 = 0.0f, au1 = 0.0f;
    for (uint i = lane; i < n4; i += 32u) {
        float4 vx = x4[i];
        float4 vg0 = g04[i];
        float4 vu0 = u04[i];
        float4 vg1 = g14[i];
        float4 vu1 = u14[i];
        ag0 = fma(vx.x, vg0.x, ag0);
        ag0 = fma(vx.y, vg0.y, ag0);
        ag0 = fma(vx.z, vg0.z, ag0);
        ag0 = fma(vx.w, vg0.w, ag0);
        au0 = fma(vx.x, vu0.x, au0);
        au0 = fma(vx.y, vu0.y, au0);
        au0 = fma(vx.z, vu0.z, au0);
        au0 = fma(vx.w, vu0.w, au0);
        ag1 = fma(vx.x, vg1.x, ag1);
        ag1 = fma(vx.y, vg1.y, ag1);
        ag1 = fma(vx.z, vg1.z, ag1);
        ag1 = fma(vx.w, vg1.w, ag1);
        au1 = fma(vx.x, vu1.x, au1);
        au1 = fma(vx.y, vu1.y, au1);
        au1 = fma(vx.z, vu1.z, au1);
        au1 = fma(vx.w, vu1.w, au1);
    }
    float fg0 = simd_sum(ag0);
    float fu0 = simd_sum(au0);
    float fg1 = simd_sum(ag1);
    float fu1 = simd_sum(au1);
    float s0 = (fg0 / (1.0f + exp(-fg0))) * fu0;
    float s1 = (fg1 / (1.0f + exp(-fg1))) * fu1;
    return float2(s0, s1);
}

// 64B-aligned barrier / queue counter offsets (in uint32 elements).
constant uint BAR_ROUTER_DONE  = 0u;
constant uint BAR_ROUTER_READY = 16u;
constant uint BAR_SCALAR_READY = 32u;
constant uint BAR_UP_QUEUE     = 48u;
constant uint BAR_DOWN_QUEUE   = 64u;
constant uint BAR_SLOT_BASE    = 80u; // slot s at 80 + s*16 (s in 0..K, K = shared)

// simd_publish flushes prior device writes from this SIMDgroup and increments
// the 64B-aligned arrival counter with release semantics.
// Note: macOS 27.2.1 GPUCompiler 32023 runtime compiler declares only
// memory_order_relaxed and memory_order_seq_cst in <metal/metal_types>, so
// device-scope fences use memory_order_seq_cst paired with relaxed atomics.
inline void simd_publish(device atomic_uint* counter, uint delta, uint lane) {
    simdgroup_barrier(mem_flags::mem_device);
    if (lane == 0u) {
        atomic_thread_fence(mem_flags::mem_device, memory_order_seq_cst, thread_scope_device);
        atomic_fetch_add_explicit(counter, delta, memory_order_relaxed);
    }
}

// simd_wait spins lane 0 on an L1-bypassing atomic RMW until counter >= expected,
// then issues a device acquire fence so subsequent reads observe producer writes.
inline void simd_wait(device atomic_uint* counter, uint expected, uint lane) {
    if (lane == 0u) {
        while (atomic_fetch_add_explicit(counter, 0u, memory_order_relaxed) < expected) {
        }
        atomic_thread_fence(mem_flags::mem_device, memory_order_seq_cst, thread_scope_device);
    }
    simdgroup_barrier(mem_flags::mem_device);
}

// atomic_publish_store flushes prior device writes and publishes an L2-visible
// signal via atomic_fetch_add_explicit (on Apple9, relaxed stores without RMW
// can remain in L1 without coherent(device), whereas atomic RMW hits L2/SLC).
inline void atomic_publish_store(device atomic_uint* counter, uint val) {
    atomic_thread_fence(mem_flags::mem_device, memory_order_seq_cst, thread_scope_device);
    atomic_fetch_add_explicit(counter, val, memory_order_relaxed);
}

// atomic_arrive_add flushes prior device writes, adds delta, and ensures
// subsequent reads by the last arriver observe all prior producers' writes.
inline uint atomic_arrive_add(device atomic_uint* counter, uint delta) {
    atomic_thread_fence(mem_flags::mem_device, memory_order_seq_cst, thread_scope_device);
    uint prev = atomic_fetch_add_explicit(counter, delta, memory_order_relaxed);
    atomic_thread_fence(mem_flags::mem_device, memory_order_seq_cst, thread_scope_device);
    return prev + delta;
}

// steal_simd_work atomically claims a chunk of `step` work items for this SIMDgroup.
inline uint steal_simd_work(device atomic_uint* queue, uint step, uint lane) {
    uint next = (lane == 0u) ? atomic_fetch_add_explicit(queue, step, memory_order_relaxed) : 0u;
    return simd_broadcast_first(next);
}

// ============================================================================
// Persistent MoE Megakernel (P=160, per-slot arrival counters + work-stealing)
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
    device float* router_logits                    [[buffer(10)]],
    device uint* topk_idx                          [[buffer(11)]],
    device float* topk_w                           [[buffer(12)]],
    device float* shared_scalar_gate               [[buffer(13)]],
    device float* shared_h                         [[buffer(14)]],
    device float* expert_h                         [[buffer(15)]],
    device float* out                              [[buffer(16)]],
    device atomic_uint* barriers                   [[buffer(17)]],
    uint tg_id                                     [[threadgroup_position_in_grid]],
    uint tid                                       [[thread_position_in_threadgroup]],
    uint simd_id                                   [[simdgroup_index_in_threadgroup]],
    uint lane                                      [[thread_index_in_simdgroup]],
    uint num_simds                                 [[simdgroups_per_threadgroup]])
{
    const uint H = params.hidden_dim;
    const uint E = params.num_experts;
    const uint K = params.top_k;
    const uint MI = params.moe_inter_dim;
    const uint SI = params.shared_inter_dim;
    const uint P = params.num_tgs;
    const uint mut = params.mutation_flags;

    const uint route_tgs = min(max(1u, (E + num_simds - 1u) / num_simds), P / 2u);
    const uint shared_chunks = SI >> 1; // 2 rows per chunk (SI is a multiple of 4)

    // ------------------------------------------------------------------------
    // Stage 1: Concurrent worker-group specialization (ZERO global barrier!)
    //   - TGs [0 .. route_tgs-1]: parallel router projection; last arriving TG
    //     computes softmax + top-k and publishes BAR_ROUTER_READY.
    //   - TG route_tgs, SG 0: shared-expert scalar gate -> BAR_SCALAR_READY.
    //   - Remaining SGs in TGs [route_tgs .. P-1]: shared-expert gate+up SwiGLU
    //     -> publishes BAR_SLOT_BASE + K*16.
    // ------------------------------------------------------------------------
    if (tg_id < route_tgs) {
        const uint route_simds = route_tgs * num_simds;
        const uint r_sid = tg_id * num_simds + simd_id;
        for (uint e = r_sid; e < E; e += route_simds) {
            float logit = simd_dot_f32(x, w_router + e * H, H, lane);
            if (lane == 0u) {
                router_logits[e] = logit;
            }
        }
        threadgroup_barrier(mem_flags::mem_device);
        if (tid == 0u) {
            uint arrived = atomic_arrive_add(&barriers[BAR_ROUTER_DONE], 1u);
            if (arrived == route_tgs) {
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
                atomic_publish_store(&barriers[BAR_ROUTER_READY], 1u);
            }
        }
    } else if (tg_id == route_tgs && simd_id == 0u) {
        float s = simd_dot_f32(x, w_shared_scalar_gate, H, lane);
        if (lane == 0u) {
            float g = (mut & MUTATE_SKIP_SCALAR_GATE) ? 1.0f : (1.0f / (1.0f + exp(-s)));
            shared_scalar_gate[0] = g;
        }
        simd_publish(&barriers[BAR_SCALAR_READY], 1u, lane);
    } else {
        uint total_shared_workers = (P - route_tgs) * num_simds - 1u;
        uint worker_id = (tg_id - route_tgs) * num_simds + simd_id - 1u;
        uint done_count = 0u;
        for (uint c = worker_id; c < shared_chunks; c += total_shared_workers) {
            uint j0 = c << 1;
            uint off0 = j0 * H;
            float2 vals = simd_swiglu_2rows(
                x,
                w_shared_gate + off0, w_shared_up + off0,
                w_shared_gate + off0 + H, w_shared_up + off0 + H,
                H, lane);
            if (lane == 0u) {
                shared_h[j0] = vals.x;
                shared_h[j0 + 1u] = vals.y;
            }
            done_count++;
        }
        if (done_count > 0u) {
            simd_publish(&barriers[BAR_SLOT_BASE + K * 16u], done_count, lane);
        }
    }

    // Wait only for router top-k to be published (no global barrier waiting on shared_h!).
    simd_wait(&barriers[BAR_ROUTER_READY], 1u, lane);

    // ------------------------------------------------------------------------
    // Stage 2: Dynamic work-stealing Routed Top-K Experts Gate+Up SwiGLU
    //   Slots complete in order 0..K-1; each chunk batch publishes once to its
    //   slot counter so Stage 3 down-projection overlaps with Stage 2 tail.
    // ------------------------------------------------------------------------
    const uint chunks_per_slot = MI >> 1; // 2 rows per chunk
    const uint up_step = ((chunks_per_slot & 3u) == 0u && chunks_per_slot >= 16u) ? 4u : 1u;
    const uint total_up_chunks = K * chunks_per_slot;
    for (;;) {
        uint c0 = steal_simd_work(&barriers[BAR_UP_QUEUE], up_step, lane);
        if (c0 >= total_up_chunks) {
            break;
        }
        uint slot = c0 / chunks_per_slot;
        uint ex = topk_idx[slot];
        uint slot_base = c0 - slot * chunks_per_slot;
        for (uint u = 0u; u < up_step; u++) {
            uint j0 = (slot_base + u) << 1;
            uint off0 = (ex * MI + j0) * H;
            float2 vals = simd_swiglu_2rows(
                x,
                w_expert_gate + off0, w_expert_up + off0,
                w_expert_gate + off0 + H, w_expert_up + off0 + H,
                H, lane);
            if (lane == 0u) {
                uint h_off = slot * MI + j0;
                expert_h[h_off] = vals.x;
                expert_h[h_off + 1u] = vals.y;
            }
        }
        simd_publish(&barriers[BAR_SLOT_BASE + slot * 16u], up_step, lane);
    }

    // ------------------------------------------------------------------------
    // Stage 3: Work-stealing Fused Down-Projection + Weighted Sum + Shared Add
    //   Starts immediately as each SG exits Stage 2, waiting per-slot only if
    //   that slot's up+gate is not yet complete.
    // ------------------------------------------------------------------------
    const uint total_down_chunks = H >> 1; // 2 output rows per chunk
    uint ready_mask = 0u;                  // bit s set once slot s is verified ready
    bool scalar_ready = false;
    float s_gate = 0.0f;

    for (;;) {
        uint dc = steal_simd_work(&barriers[BAR_DOWN_QUEUE], 1u, lane);
        if (dc >= total_down_chunks) {
            break;
        }
        uint o0 = dc << 1;

        // Shared expert down-projection first (already ready from Stage 1).
        if ((ready_mask & (1u << K)) == 0u) {
            simd_wait(&barriers[BAR_SLOT_BASE + K * 16u], shared_chunks, lane);
            ready_mask |= (1u << K);
        }
        if (!scalar_ready) {
            simd_wait(&barriers[BAR_SCALAR_READY], 1u, lane);
            s_gate = shared_scalar_gate[0];
            scalar_ready = true;
        }
        float2 shared_o = simd_dot_f32_2rows(
            shared_h,
            w_shared_down + o0 * SI,
            w_shared_down + (o0 + 1u) * SI,
            SI, lane);

        float2 routed_o = float2(0.0f);
        for (uint slot = 0u; slot < K; slot++) {
            if ((ready_mask & (1u << slot)) == 0u) {
                simd_wait(&barriers[BAR_SLOT_BASE + slot * 16u], chunks_per_slot, lane);
                ready_mask |= (1u << slot);
            }
            uint ex = topk_idx[slot];
            float wk = topk_w[slot];
            uint off0 = (ex * H + o0) * MI;
            float2 d = simd_dot_f32_2rows(
                expert_h + slot * MI,
                w_expert_down + off0,
                w_expert_down + off0 + MI,
                MI, lane);
            routed_o = fma(float2(wk), d, routed_o);
        }

        if (lane == 0u) {
            if (mut & MUTATE_SKIP_SHARED_EXPERT) {
                shared_o = float2(0.0f);
            }
            float2 res = fma(float2(s_gate), shared_o, routed_o);
            out[o0] = res.x;
            out[o0 + 1u] = res.y;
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


// ============================================================================
// Phase 1 Quantized MoE Megakernels & Baselines:
//   1. Mirai-M: 4-bit U4 (g=64/g=32, asymmetric, BF16 scales, U4 ZP) + H32
//      using zero-LUT unpack_u4_to_bf16_plus128 bit-twiddle.
//   2. Mirai-S: QTIP Gaussian Trellis (Tape-2, zero-LUT algebraic hash codebook,
//      V2/V4, per-expert T in [3..10]) + Kronecker Hadamard (H_(dim/32) x H_32).
// ============================================================================

constant uint QFLAG_HAS_X_SIGNS           = 1u << 0;
constant uint QFLAG_HAS_SHARED_DOWN_SIGNS = 1u << 1;
constant uint QFLAG_HAS_EXPERT_DOWN_SIGNS = 1u << 2;
constant uint QFLAG_TRELLIS_FUSED_UP_GATE = 1u << 3;

constant uint BAR_XROT_READY = 16u * 39u; // after 33 slots (80 + 33*16 = 608 -> 624)
// Per-slot rotation-done flags for quantized kernels (slot s at 640 + s*16):
constant uint BAR_SLOT_ROT_BASE = 640u;
// Per-output-block arrival counters for deterministic down-projection reduction:
constant uint BAR_DOWN_ARR_BASE = 1216u;

struct QuantMoEParams {
    uint hidden_dim;
    uint num_experts;
    uint top_k;
    uint moe_inter_dim;
    uint shared_inter_dim;
    uint normalize_topk;
    uint num_tgs;
    uint group_size;     // Mirai-M: 64 or 32; Mirai-S: vector_width (2 or 4)
    uint mutation_flags;
    uint flags;
    uint restart_cols;   // Mirai-S: 0 or 64
    float cb_up_scale;
    float cb_up_off0;
    float cb_up_off1;
    float cb_up_off2;
    float cb_up_off3;
    float cb_dn_scale;
    float cb_dn_off0;
    float cb_dn_off1;
    float cb_dn_off2;
    float cb_dn_off3;
    uint _pad0;
    uint _pad1;
    uint _pad2;
};

// Scratch layout offsets (in float32 elements):
constant uint SCR_ROUTER_LOGITS = 0u;   // [256]
constant uint SCR_TOPK_IDX      = 256u; // [32] uint
constant uint SCR_TOPK_W        = 288u; // [32] float
constant uint SCR_SCALAR_GATE   = 320u; // [16] float
constant uint SCR_X_ROT         = 336u; // [H] float

// ----------------------------------------------------------------------------
// Hadamard-32 and Kronecker Hadamard (H_(dim/32) x H_32) helpers
// ----------------------------------------------------------------------------

inline void simd_hadamard32_inplace(device float* buf, const device int* signs, uint dim, uint has_signs, uint lane) {
    const float inv_sqrt32 = 0.17677669529663687f;
    for (uint base = 0u; base < dim; base += 32u) {
        float v = buf[base + lane];
        if (has_signs != 0u) {
            v *= float(signs[base + lane]);
        }
        for (ushort stride = 1u; stride < 32u; stride <<= 1) {
            float o = simd_shuffle_xor(v, stride);
            v = ((lane & stride) != 0u) ? (o - v) : (v + o);
        }
        buf[base + lane] = v * inv_sqrt32;
    }
}

inline void tg_hadamard32_copy(
    const device float* in,
    const device int* signs,
    device float* out,
    uint dim,
    uint has_signs,
    uint simd_id,
    uint num_simds,
    uint lane)
{
    const float inv_sqrt32 = 0.17677669529663687f;
    uint blocks = dim >> 5;
    for (uint b = simd_id; b < blocks; b += num_simds) {
        uint idx = (b << 5) + lane;
        float v = in[idx];
        if (has_signs != 0u) {
            v *= float(signs[idx]);
        }
        for (ushort stride = 1u; stride < 32u; stride <<= 1) {
            float o = simd_shuffle_xor(v, stride);
            v = ((lane & stride) != 0u) ? (o - v) : (v + o);
        }
        out[idx] = v * inv_sqrt32;
    }
}

// tg_kronecker_rotate_4sg computes (H_(dim/32) x H_32)(signs * in) -> out
// using 4 SIMDgroups and <= 4 KiB of TGM (power-of-two dim in [64, 2048]).
inline void tg_kronecker_rotate_4sg(
    const device float* in,
    const device int* signs,
    device float* out,
    threadgroup float* tgm,
    uint dim,
    uint has_signs,
    uint sg,
    uint lane)
{
    const uint blocks = dim >> 5;
    const float inv_sqrt32 = 0.17677669529663687f;
    const float inv_sqrt_blocks = rsqrt(float(blocks));
    const uint sub = min(blocks, 32u);
    const uint halves = blocks / sub; // 1 for dim <= 1024, 2 for dim == 2048

    for (uint h = 0u; h < halves; h++) {
        if (h > 0u) {
            threadgroup_barrier(mem_flags::mem_threadgroup);
        }
        for (uint b = sg; b < sub; b += 4u) {
            uint idx = (b << 5) + lane;
            float v = in[idx];
            if (has_signs != 0u) {
                v *= float(signs[idx]);
            }
            if (halves == 2u) {
                uint idx2 = ((b + 32u) << 5) + lane;
                float v2 = in[idx2];
                if (has_signs != 0u) {
                    v2 *= float(signs[idx2]);
                }
                v = (h == 0u) ? (v + v2) : (v - v2);
            }
            for (ushort stride = 1u; stride < 32u; stride <<= 1) {
                float o = simd_shuffle_xor(v, stride);
                v = ((lane & stride) != 0u) ? (o - v) : (v + o);
            }
            tgm[b * 32u + (lane ^ b)] = v * inv_sqrt32;
        }
        threadgroup_barrier(mem_flags::mem_threadgroup);

        for (uint col = sg; col < 32u; col += 4u) {
            float v = (lane < sub) ? tgm[lane * 32u + (col ^ lane)] : 0.0f;
            for (ushort stride = 1u; stride < sub; stride <<= 1) {
                float o = simd_shuffle_xor(v, stride);
                v = ((lane & stride) != 0u) ? (o - v) : (v + o);
            }
            if (lane < sub) {
                out[((h * 32u + lane) << 5) + col] = v * inv_sqrt_blocks;
            }
        }
    }
}

// simd_kronecker_rotate_inplace computes (H_(dim/32) x H_32)(signs * buf) in-place
// using a single SIMDgroup and a 512-float TGM slice (power-of-two dim in [32, 512]).
inline void simd_kronecker_rotate_inplace(
    device float* buf,
    const device int* signs,
    threadgroup float* sg_tgm,
    uint dim,
    uint has_signs,
    uint lane)
{
    const uint blocks = dim >> 5;
    const float inv_sqrt32 = 0.17677669529663687f;
    const float inv_sqrt_blocks = rsqrt(float(blocks));

    for (uint b = 0u; b < blocks; b++) {
        uint idx = (b << 5) + lane;
        float v = buf[idx];
        if (has_signs != 0u) {
            v *= float(signs[idx]);
        }
        for (ushort stride = 1u; stride < 32u; stride <<= 1) {
            float o = simd_shuffle_xor(v, stride);
            v = ((lane & stride) != 0u) ? (o - v) : (v + o);
        }
        sg_tgm[b * 32u + lane] = v * inv_sqrt32;
    }
    if (blocks <= 1u) {
        buf[lane] = sg_tgm[lane];
        return;
    }
    for (uint col = 0u; col < 32u; col++) {
        float v = (lane < blocks) ? sg_tgm[lane * 32u + col] : 0.0f;
        for (ushort stride = 1u; stride < blocks; stride <<= 1) {
            float o = simd_shuffle_xor(v, stride);
            v = ((lane & stride) != 0u) ? (o - v) : (v + o);
        }
        if (lane < blocks) {
            buf[(lane << 5) + col] = v * inv_sqrt_blocks;
        }
    }
}

// ----------------------------------------------------------------------------
// Mirai-M: Zero-LUT U4 -> BF16+128 bit-twiddle dequant-GEMV
// ----------------------------------------------------------------------------

// At 128 in BF16 (0x4300), each mantissa increment is exactly 1.0 (0..15 -> 128..143).
inline uint4 unpack_u4_to_bf16_plus128(uint w) {
    constexpr uint BIAS = 0x43004300u;
    uint p01 = ((w & 0x0000000Fu) | ((w & 0x000000F0u) << 12u)) | BIAS;
    uint p23 = (((w >> 8u) & 0x0000000Fu) | ((w & 0x0000F000u) << 4u)) | BIAS;
    uint p45 = (((w >> 16u) & 0x0000000Fu) | ((w >> 4u) & 0x000F0000u)) | BIAS;
    uint p67 = ((w >> 24u) & 0x0000000Fu) | ((w >> 12u) & 0x000F0000u) | BIAS;
    return uint4(p01, p23, p45, p67);
}

inline float dot_u4_word_bf16(float4 x0, float4 x1, uint w) {
    uint4 p = unpack_u4_to_bf16_plus128(w);
    bfloat2 b01 = as_type<bfloat2>(p.x);
    bfloat2 b23 = as_type<bfloat2>(p.y);
    bfloat2 b45 = as_type<bfloat2>(p.z);
    bfloat2 b67 = as_type<bfloat2>(p.w);
    return dot(x0, float4(float(b01.x), float(b01.y), float(b23.x), float(b23.y))) +
           dot(x1, float4(float(b45.x), float(b45.y), float(b67.x), float(b67.y)));
}

inline float2 simd_swiglu_u4_2rows(
    const device float* x_rot,
    const device uint* gw, const device bfloat* gs, const device uchar* gz,
    const device uint* uw, const device bfloat* us, const device uchar* uz,
    uint row0,
    uint cols,
    uint group_size,
    uint lane)
{
    const device float4* x4 = (const device float4*)x_rot;
    const uint words_per_row = cols >> 3;
    const uint words_per_group = group_size >> 3;
    const uint num_groups = cols / group_size;
    const uint zp_stride = (num_groups + 1u) >> 1;

    const device uint* gw0 = gw + row0 * words_per_row;
    const device uint* gw1 = gw0 + words_per_row;
    const device bfloat* gs0 = gs + row0 * num_groups;
    const device bfloat* gs1 = gs0 + num_groups;
    const device uchar* gz0 = gz + row0 * zp_stride;
    const device uchar* gz1 = gz0 + zp_stride;

    const device uint* uw0 = uw + row0 * words_per_row;
    const device uint* uw1 = uw0 + words_per_row;
    const device bfloat* us0 = us + row0 * num_groups;
    const device bfloat* us1 = us0 + num_groups;
    const device uchar* uz0 = uz + row0 * zp_stride;
    const device uchar* uz1 = uz0 + zp_stride;

    float ag0 = 0.0f, au0 = 0.0f, ag1 = 0.0f, au1 = 0.0f;
    for (uint wi = lane; wi < words_per_row; wi += 32u) {
        uint g = wi / words_per_group;
        uint zb = g >> 1;
        uint zshift = (g & 1u) << 2;

        float4 x0 = x4[wi * 2u];
        float4 x1 = x4[wi * 2u + 1u];
        float sx = (x0.x + x0.y + x0.z + x0.w) + (x1.x + x1.y + x1.z + x1.w);

        float z_g0 = 128.0f + float((uint(gz0[zb]) >> zshift) & 0xFu);
        float z_u0 = 128.0f + float((uint(uz0[zb]) >> zshift) & 0xFu);
        float z_g1 = 128.0f + float((uint(gz1[zb]) >> zshift) & 0xFu);
        float z_u1 = 128.0f + float((uint(uz1[zb]) >> zshift) & 0xFu);

        ag0 = fma(float(gs0[g]), fma(-z_g0, sx, dot_u4_word_bf16(x0, x1, gw0[wi])), ag0);
        au0 = fma(float(us0[g]), fma(-z_u0, sx, dot_u4_word_bf16(x0, x1, uw0[wi])), au0);
        ag1 = fma(float(gs1[g]), fma(-z_g1, sx, dot_u4_word_bf16(x0, x1, gw1[wi])), ag1);
        au1 = fma(float(us1[g]), fma(-z_u1, sx, dot_u4_word_bf16(x0, x1, uw1[wi])), au1);
    }
    float fg0 = simd_sum(ag0), fu0 = simd_sum(au0);
    float fg1 = simd_sum(ag1), fu1 = simd_sum(au1);
    return float2((fg0 / (1.0f + exp(-fg0))) * fu0, (fg1 / (1.0f + exp(-fg1))) * fu1);
}

inline float2 simd_dot_u4_2rows(
    const device float* h_rot,
    const device uint* w, const device bfloat* s, const device uchar* z,
    uint row0,
    uint cols,
    uint group_size,
    uint lane)
{
    const device float4* x4 = (const device float4*)h_rot;
    const uint words_per_row = cols >> 3;
    const uint words_per_group = group_size >> 3;
    const uint num_groups = cols / group_size;
    const uint zp_stride = (num_groups + 1u) >> 1;

    const device uint* w0 = w + row0 * words_per_row;
    const device uint* w1 = w0 + words_per_row;
    const device bfloat* s0 = s + row0 * num_groups;
    const device bfloat* s1 = s0 + num_groups;
    const device uchar* z0 = z + row0 * zp_stride;
    const device uchar* z1 = z0 + zp_stride;

    float a0 = 0.0f, a1 = 0.0f;
    for (uint wi = lane; wi < words_per_row; wi += 32u) {
        uint g = wi / words_per_group;
        uint zb = g >> 1;
        uint zshift = (g & 1u) << 2;

        float4 x0 = x4[wi * 2u];
        float4 x1 = x4[wi * 2u + 1u];
        float sx = (x0.x + x0.y + x0.z + x0.w) + (x1.x + x1.y + x1.z + x1.w);

        float z_0 = 128.0f + float((uint(z0[zb]) >> zshift) & 0xFu);
        float z_1 = 128.0f + float((uint(z1[zb]) >> zshift) & 0xFu);

        a0 = fma(float(s0[g]), fma(-z_0, sx, dot_u4_word_bf16(x0, x1, w0[wi])), a0);
        a1 = fma(float(s1[g]), fma(-z_1, sx, dot_u4_word_bf16(x0, x1, w1[wi])), a1);
    }
    return float2(simd_sum(a0), simd_sum(a1));
}

// ----------------------------------------------------------------------------
// Mirai-S: Zero-LUT QTIP Gaussian Trellis hash codebook decoder
// ----------------------------------------------------------------------------

constant uint TRELLIS_HASH_MUL  = 0xCFCCB83Fu;
constant uint TRELLIS_HASH_INC  = 0x584B4AA3u;
constant uint TRELLIS_HASH_AVAL = 0x85EBCA6Bu;

inline uint trellis_hash_no_fold(uint state) {
    uint h = state * TRELLIS_HASH_MUL + TRELLIS_HASH_INC;
    h ^= h >> 16u;
    return h * TRELLIS_HASH_AVAL;
}

inline uint trellis_biased_weights(uint hash_bytes) {
    uint n = hash_bytes - 3u * ((hash_bytes >> 2u) & 0x33333333u);
    uint b = (n + (n >> 4u)) & 0x0F0F0F0Fu;
    uint d = ((hash_bytes & 0x0F0F0F0Fu) * 3u) & 0x0F0F0F0Fu;
    return (b << 3u) + d;
}

inline uint trellis_state_pair_weights_v2(uint s0, uint s1) {
    uint h0 = trellis_hash_no_fold(s0);
    uint h1 = trellis_hash_no_fold(s1);
    uint lo = insert_bits(h0, h1, 16u, 16u);
    uint hi = insert_bits(h1, h0 >> 16u, 0u, 16u);
    return trellis_biased_weights(lo ^ hi);
}

inline uint trellis_state_weights_v4(uint s) {
    uint h = trellis_hash_no_fold(s);
    return trellis_biased_weights(h ^ (h >> 16u));
}

inline uint trellis_row_bytes(uint cols, uint vec_w, uint t_bits, uint restart_cols) {
    if (restart_cols == 0u) {
        uint bits = 16u + (cols / vec_w - 1u) * t_bits;
        return (bits + 7u) >> 3;
    }
    uint blk_bits = 16u + (restart_cols / vec_w - 1u) * t_bits;
    uint stream_bytes = ((cols / restart_cols) * blk_bits + 7u) >> 3;
    return ((stream_bytes + 15u) >> 4) << 4;
}

inline uint trellis_read_u32_at(const device uchar* codes_base, uint abs_byte, uint bit_off) {
    const device uint* wptr = (const device uint*)codes_base;
    uint wi = abs_byte >> 2;
    uint shift = ((abs_byte & 3u) << 3) + bit_off;
    uint r0 = wptr[wi];
    if (shift == 0u) {
        return r0;
    }
    uint r1 = wptr[wi + 1u];
    return (r0 >> shift) | (r1 << (32u - shift));
}

// Decode 4 biased weights (bytes 0..3) for columns [col .. col+3] and accumulate
// into dot_w using exact half+1024 bit-twiddle (1024 + 54 = 1078.0h).
inline float trellis_fma4(uint bw, float4 xv, float acc) {
    half2 even = as_type<half2>((bw & 0x00FF00FFu) | 0x64006400u) - half2(1078.0h);
    half2 odd  = as_type<half2>(((bw >> 8u) & 0x00FF00FFu) | 0x64006400u) - half2(1078.0h);
    acc = fma(float(even.x), xv.x, acc);
    acc = fma(float(odd.x),  xv.y, acc);
    acc = fma(float(even.y), xv.z, acc);
    return fma(float(odd.y), xv.w, acc);
}

inline uint trellis_decode_quad(
    const device uchar* codes_base,
    uint row_byte_off,
    uint col,
    uint cols,
    uint vec_w,
    uint t_bits,
    uint restart_cols)
{
    uint blk_cols = (restart_cols != 0u) ? restart_cols : cols;
    uint blk = (restart_cols != 0u) ? (col / blk_cols) : 0u;
    uint col_in_blk = col - blk * blk_cols;
    uint blk_bits = 16u + (blk_cols / vec_w - 1u) * t_bits;
    uint bit_base = blk * blk_bits;

    if (vec_w == 2u) {
        uint si = col_in_blk >> 1;
        uint bit1 = bit_base + blk_bits - 16u - (si + 1u) * t_bits;
        if (t_bits <= 16u) {
            uint w = trellis_read_u32_at(codes_base, row_byte_off + (bit1 >> 3), bit1 & 7u);
            uint s1 = w & 0xFFFFu;
            uint s0 = (t_bits <= 16u && (bit1 & 7u) + t_bits + 16u <= 32u)
                ? ((w >> t_bits) & 0xFFFFu)
                : (trellis_read_u32_at(codes_base, row_byte_off + ((bit1 + t_bits) >> 3), (bit1 + t_bits) & 7u) & 0xFFFFu);
            return trellis_state_pair_weights_v2(s0, s1);
        }
    }
    uint si = col_in_blk >> 2;
    uint bit0 = bit_base + blk_bits - 16u - si * t_bits;
    uint s = trellis_read_u32_at(codes_base, row_byte_off + (bit0 >> 3), bit0 & 7u) & 0xFFFFu;
    return trellis_state_weights_v4(s);
}

inline float simd_dot_trellis_row(
    const device float* x_rot,
    const device uchar* codes,
    const device float* row_scales,
    uint2 meta,
    uint ex,
    uint rows_per_ex,
    uint row,
    uint cols,
    uint vec_w,
    uint restart_cols,
    float cb_scale,
    float4 cb_offsets,
    uint lane)
{
    const uint t_bits = meta.y;
    const uint r_bytes = trellis_row_bytes(cols, vec_w, t_bits, restart_cols);
    const uint row_off = meta.x + row * r_bytes;
    const device float4* x4 = (const device float4*)x_rot;

    float acc_w = 0.0f;
    float4 acc_x = float4(0.0f);
    for (uint col = lane * 4u; col < cols; col += 128u) {
        float4 xv = x4[col >> 2];
        uint bw = trellis_decode_quad(codes, row_off, col, cols, vec_w, t_bits, restart_cols);
        acc_w = trellis_fma4(bw, xv, acc_w);
        acc_x += xv;
    }
    float dot_w = simd_sum(acc_w);
    float4 col_sums = float4(simd_sum(acc_x.x), simd_sum(acc_x.y), simd_sum(acc_x.z), simd_sum(acc_x.w));
    float rs = row_scales[ex * rows_per_ex + row];
    return rs * (cb_scale * dot_w + dot(cb_offsets, col_sums));
}

inline float2 simd_dot_trellis_2rows(
    const device float* x_rot,
    const device uchar* codes,
    const device float* row_scales,
    uint2 meta,
    uint ex,
    uint rows_per_ex,
    uint row0,
    uint cols,
    uint vec_w,
    uint restart_cols,
    float cb_scale,
    float4 cb_offsets,
    uint lane)
{
    const uint t_bits = meta.y;
    const uint r_bytes = trellis_row_bytes(cols, vec_w, t_bits, restart_cols);
    const uint off0 = meta.x + row0 * r_bytes;
    const uint off1 = off0 + r_bytes;
    const device float4* x4 = (const device float4*)x_rot;

    float acc0 = 0.0f, acc1 = 0.0f;
    float4 acc_x = float4(0.0f);
    for (uint col = lane * 4u; col < cols; col += 128u) {
        float4 xv = x4[col >> 2];
        uint bw0 = trellis_decode_quad(codes, off0, col, cols, vec_w, t_bits, restart_cols);
        uint bw1 = trellis_decode_quad(codes, off1, col, cols, vec_w, t_bits, restart_cols);
        acc0 = trellis_fma4(bw0, xv, acc0);
        acc1 = trellis_fma4(bw1, xv, acc1);
        acc_x += xv;
    }
    float4 col_sums = float4(simd_sum(acc_x.x), simd_sum(acc_x.y), simd_sum(acc_x.z), simd_sum(acc_x.w));
    float off_dot = dot(cb_offsets, col_sums);
    float rs0 = row_scales[ex * rows_per_ex + row0];
    float rs1 = row_scales[ex * rows_per_ex + row0 + 1u];
    return float2(rs0 * (cb_scale * simd_sum(acc0) + off_dot), rs1 * (cb_scale * simd_sum(acc1) + off_dot));
}

inline float simd_swiglu_trellis_row(
    const device float* x_rot,
    const device uchar* g_codes, const device float* g_scales, uint2 g_meta,
    const device uchar* u_codes, const device float* u_scales, uint2 u_meta,
    uint ex,
    uint rows_per_ex,
    uint g_row,
    uint u_row,
    uint cols,
    uint vec_w,
    uint restart_cols,
    float cb_scale,
    float4 cb_offsets,
    uint lane)
{
    const uint gt = g_meta.y;
    const uint ut = u_meta.y;
    const uint gr_bytes = trellis_row_bytes(cols, vec_w, gt, restart_cols);
    const uint ur_bytes = trellis_row_bytes(cols, vec_w, ut, restart_cols);
    const uint g_off = g_meta.x + g_row * gr_bytes;
    const uint u_off = u_meta.x + u_row * ur_bytes;
    const device float4* x4 = (const device float4*)x_rot;

    float acc_g = 0.0f, acc_u = 0.0f;
    float4 acc_x = float4(0.0f);
    for (uint col = lane * 4u; col < cols; col += 128u) {
        float4 xv = x4[col >> 2];
        uint bwg = trellis_decode_quad(g_codes, g_off, col, cols, vec_w, gt, restart_cols);
        uint bwu = trellis_decode_quad(u_codes, u_off, col, cols, vec_w, ut, restart_cols);
        acc_g = trellis_fma4(bwg, xv, acc_g);
        acc_u = trellis_fma4(bwu, xv, acc_u);
        acc_x += xv;
    }
    float4 col_sums = float4(simd_sum(acc_x.x), simd_sum(acc_x.y), simd_sum(acc_x.z), simd_sum(acc_x.w));
    float off_dot = dot(cb_offsets, col_sums);
    float gs = g_scales[ex * rows_per_ex + g_row];
    float us = u_scales[ex * rows_per_ex + u_row];
    float g = gs * (cb_scale * simd_sum(acc_g) + off_dot);
    float u = us * (cb_scale * simd_sum(acc_u) + off_dot);
    return (g / (1.0f + exp(-g))) * u;
}

inline float2 simd_swiglu_trellis_2rows(
    const device float* x_rot,
    const device uchar* g_codes, const device float* g_scales, uint2 g_meta,
    const device uchar* u_codes, const device float* u_scales, uint2 u_meta,
    uint ex,
    uint rows_per_ex,
    uint g_row0,
    uint u_row0,
    uint cols,
    uint vec_w,
    uint restart_cols,
    float cb_scale,
    float4 cb_offsets,
    uint lane)
{
    const uint gt = g_meta.y;
    const uint ut = u_meta.y;
    const uint gr_bytes = trellis_row_bytes(cols, vec_w, gt, restart_cols);
    const uint ur_bytes = trellis_row_bytes(cols, vec_w, ut, restart_cols);
    const uint g_off0 = g_meta.x + g_row0 * gr_bytes;
    const uint u_off0 = u_meta.x + u_row0 * ur_bytes;
    const device float4* x4 = (const device float4*)x_rot;

    float ag0 = 0.0f, au0 = 0.0f, ag1 = 0.0f, au1 = 0.0f;
    float4 acc_x = float4(0.0f);
    for (uint col = lane * 4u; col < cols; col += 128u) {
        float4 xv = x4[col >> 2];
        ag0 = trellis_fma4(trellis_decode_quad(g_codes, g_off0, col, cols, vec_w, gt, restart_cols), xv, ag0);
        au0 = trellis_fma4(trellis_decode_quad(u_codes, u_off0, col, cols, vec_w, ut, restart_cols), xv, au0);
        ag1 = trellis_fma4(trellis_decode_quad(g_codes, g_off0 + gr_bytes, col, cols, vec_w, gt, restart_cols), xv, ag1);
        au1 = trellis_fma4(trellis_decode_quad(u_codes, u_off0 + ur_bytes, col, cols, vec_w, ut, restart_cols), xv, au1);
        acc_x += xv;
    }
    float4 col_sums = float4(simd_sum(acc_x.x), simd_sum(acc_x.y), simd_sum(acc_x.z), simd_sum(acc_x.w));
    float off_dot = dot(cb_offsets, col_sums);
    uint base_s = ex * rows_per_ex;
    float g0 = g_scales[base_s + g_row0] * (cb_scale * simd_sum(ag0) + off_dot);
    float u0 = u_scales[base_s + u_row0] * (cb_scale * simd_sum(au0) + off_dot);
    float g1 = g_scales[base_s + g_row0 + 1u] * (cb_scale * simd_sum(ag1) + off_dot);
    float u1 = u_scales[base_s + u_row0 + 1u] * (cb_scale * simd_sum(au1) + off_dot);
    return float2((g0 / (1.0f + exp(-g0))) * u0, (g1 / (1.0f + exp(-g1))) * u1);
}

// Shared helper: router softmax + top-K on router_logits[0..E-1]
inline void router_softmax_topk(
    device float* router_logits,
    device uint* topk_idx,
    device float* topk_w,
    uint E,
    uint K,
    uint normalize_topk,
    uint mut)
{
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
    if (normalize_topk != 0u && sum_w > 0.0f) {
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

// ============================================================================
// Persistent Mirai-M (U4 + H32) MoE Megakernel (P=160, work-stealing)
// ============================================================================

kernel void persistent_moe_u4_megakernel(
    constant QuantMoEParams& params          [[buffer(0)]],
    const device float* x                    [[buffer(1)]],
    const device float* w_router             [[buffer(2)]],
    const device float* w_shared_scalar_gate [[buffer(3)]],
    const device uint* sg_w                  [[buffer(4)]],
    const device bfloat* sg_s                [[buffer(5)]],
    const device uchar* sg_z                 [[buffer(6)]],
    const device uint* su_w                  [[buffer(7)]],
    const device bfloat* su_s                [[buffer(8)]],
    const device uchar* su_z                 [[buffer(9)]],
    const device uint* sd_w                  [[buffer(10)]],
    const device bfloat* sd_s                [[buffer(11)]],
    const device uchar* sd_z                 [[buffer(12)]],
    const device uint* eg_w                  [[buffer(13)]],
    const device bfloat* eg_s                [[buffer(14)]],
    const device uchar* eg_z                 [[buffer(15)]],
    const device uint* eu_w                  [[buffer(16)]],
    const device bfloat* eu_s                [[buffer(17)]],
    const device uchar* eu_z                 [[buffer(18)]],
    const device uint* ed_w                  [[buffer(19)]],
    const device bfloat* ed_s                [[buffer(20)]],
    const device uchar* ed_z                 [[buffer(21)]],
    const device int* signs_x                [[buffer(22)]],
    const device int* signs_sd               [[buffer(23)]],
    const device int* signs_ed               [[buffer(24)]],
    device float* scratch                    [[buffer(25)]],
    device float* out                        [[buffer(26)]],
    device atomic_uint* barriers             [[buffer(27)]],
    uint tg_id                               [[threadgroup_position_in_grid]],
    uint tid                                 [[thread_position_in_threadgroup]],
    uint simd_id                             [[simdgroup_index_in_threadgroup]],
    uint lane                                [[thread_index_in_simdgroup]],
    uint num_simds                           [[simdgroups_per_threadgroup]])
{
    const uint H = params.hidden_dim;
    const uint E = params.num_experts;
    const uint K = params.top_k;
    const uint MI = params.moe_inter_dim;
    const uint SI = params.shared_inter_dim;
    const uint P = params.num_tgs;
    const uint G = params.group_size;
    const uint mut = params.mutation_flags;
    const uint has_x_signs = params.flags & QFLAG_HAS_X_SIGNS;
    const uint has_sd_signs = params.flags & QFLAG_HAS_SHARED_DOWN_SIGNS;
    const uint has_ed_signs = params.flags & QFLAG_HAS_EXPERT_DOWN_SIGNS;

    device float* router_logits      = scratch + SCR_ROUTER_LOGITS;
    device uint* topk_idx            = (device uint*)(scratch + SCR_TOPK_IDX);
    device float* topk_w             = scratch + SCR_TOPK_W;
    device float* shared_scalar_gate = scratch + SCR_SCALAR_GATE;
    device float* x_rot              = scratch + SCR_X_ROT;
    device float* shared_h           = scratch + SCR_X_ROT + H;
    device float* expert_h           = scratch + SCR_X_ROT + H + SI;

    const uint route_tgs = min(max(1u, (E + num_simds - 1u) / num_simds), max(1u, P / 2u - 1u));
    const uint rot_tg = route_tgs;
    const uint shared_chunks = SI >> 1;

    // Stage 1: Concurrent router + H32(x) + scalar gate + shared gate/up
    if (tg_id < route_tgs) {
        const uint route_simds = route_tgs * num_simds;
        const uint r_sid = tg_id * num_simds + simd_id;
        for (uint e = r_sid; e < E; e += route_simds) {
            float logit = simd_dot_f32(x, w_router + e * H, H, lane);
            if (lane == 0u) {
                router_logits[e] = logit;
            }
        }
        threadgroup_barrier(mem_flags::mem_device);
        if (tid == 0u) {
            uint arrived = atomic_arrive_add(&barriers[BAR_ROUTER_DONE], 1u);
            if (arrived == route_tgs) {
                router_softmax_topk(router_logits, topk_idx, topk_w, E, K, params.normalize_topk, mut);
                atomic_publish_store(&barriers[BAR_ROUTER_READY], 1u);
            }
        }
    } else if (tg_id == rot_tg) {
        // Rotate x -> x_rot with H32 (or copy if no signs) and compute scalar gate.
        if (has_x_signs != 0u) {
            tg_hadamard32_copy(x, signs_x, x_rot, H, 1u, simd_id, num_simds, lane);
        } else {
            for (uint i = tid; i < H; i += num_simds * 32u) {
                x_rot[i] = x[i];
            }
        }
        threadgroup_barrier(mem_flags::mem_device);
        if (tid == 0u) {
            atomic_publish_store(&barriers[BAR_XROT_READY], 1u);
        }
        if (simd_id == 0u) {
            float s = simd_dot_f32(x, w_shared_scalar_gate, H, lane);
            if (lane == 0u) {
                shared_scalar_gate[0] = (mut & MUTATE_SKIP_SCALAR_GATE) ? 1.0f : (1.0f / (1.0f + exp(-s)));
            }
            simd_publish(&barriers[BAR_SCALAR_READY], 1u, lane);
        }
    } else {
        // Wait for x_rot (ready in <0.5 us) then compute shared gate+up.
        simd_wait(&barriers[BAR_XROT_READY], 1u, lane);
        uint total_shared_workers = (P - rot_tg - 1u) * num_simds;
        uint worker_id = (tg_id - rot_tg - 1u) * num_simds + simd_id;
        uint done_count = 0u;
        for (uint c = worker_id; c < shared_chunks; c += total_shared_workers) {
            uint j0 = c << 1;
            float2 vals = simd_swiglu_u4_2rows(x_rot, sg_w, sg_s, sg_z, su_w, su_s, su_z, j0, H, G, lane);
            if (lane == 0u) {
                shared_h[j0] = vals.x;
                shared_h[j0 + 1u] = vals.y;
            }
            done_count++;
        }
        if (done_count > 0u) {
            simdgroup_barrier(mem_flags::mem_device);
            bool is_last = false;
            if (lane == 0u) {
                is_last = atomic_arrive_add(&barriers[BAR_SLOT_BASE + K * 16u], done_count) == shared_chunks;
            }
            if (simd_broadcast_first(uint(is_last)) != 0u) {
                if (has_sd_signs != 0u) {
                    simd_hadamard32_inplace(shared_h, signs_sd, SI, 1u, lane);
                }
                simd_publish(&barriers[BAR_SLOT_ROT_BASE + K * 16u], 1u, lane);
            }
        }
    }

    simd_wait(&barriers[BAR_ROUTER_READY], 1u, lane);
    simd_wait(&barriers[BAR_XROT_READY], 1u, lane);

    // Stage 2: Work-stealing Routed Experts U4 Gate+Up SwiGLU (chunked step=4)
    const uint chunks_per_slot = MI >> 1;
    const uint up_step = ((chunks_per_slot & 3u) == 0u && chunks_per_slot >= 16u) ? 4u : 1u;
    const uint total_up_chunks = K * chunks_per_slot;
    for (;;) {
        uint c0 = steal_simd_work(&barriers[BAR_UP_QUEUE], up_step, lane);
        if (c0 >= total_up_chunks) {
            break;
        }
        uint slot = c0 / chunks_per_slot;
        uint ex = topk_idx[slot];
        uint slot_base = c0 - slot * chunks_per_slot;
        for (uint u = 0u; u < up_step; u++) {
            uint j0 = (slot_base + u) << 1;
            float2 vals = simd_swiglu_u4_2rows(x_rot, eg_w, eg_s, eg_z, eu_w, eu_s, eu_z, ex * MI + j0, H, G, lane);
            if (lane == 0u) {
                uint h_off = slot * MI + j0;
                expert_h[h_off] = vals.x;
                expert_h[h_off + 1u] = vals.y;
            }
        }
        simdgroup_barrier(mem_flags::mem_device);
        bool is_last = false;
        if (lane == 0u) {
            is_last = atomic_arrive_add(&barriers[BAR_SLOT_BASE + slot * 16u], up_step) == chunks_per_slot;
        }
        if (simd_broadcast_first(uint(is_last)) != 0u) {
            if (has_ed_signs != 0u) {
                simd_hadamard32_inplace(expert_h + slot * MI, signs_ed, MI, 1u, lane);
            }
            simd_publish(&barriers[BAR_SLOT_ROT_BASE + slot * 16u], 1u, lane);
        }
    }

    // Stage 3: Work-stealing Fused U4 Down-Projection + Weighted Sum + Shared Add
    const uint total_down_chunks = H >> 1;
    uint ready_mask = 0u;
    bool scalar_ready = false;
    float s_gate = 0.0f;
    for (;;) {
        uint dc = steal_simd_work(&barriers[BAR_DOWN_QUEUE], 1u, lane);
        if (dc >= total_down_chunks) {
            break;
        }
        uint o0 = dc << 1;
        if ((ready_mask & (1u << K)) == 0u) {
            simd_wait(&barriers[BAR_SLOT_ROT_BASE + K * 16u], 1u, lane);
            ready_mask |= (1u << K);
        }
        if (!scalar_ready) {
            simd_wait(&barriers[BAR_SCALAR_READY], 1u, lane);
            s_gate = shared_scalar_gate[0];
            scalar_ready = true;
        }
        float2 shared_o = simd_dot_u4_2rows(shared_h, sd_w, sd_s, sd_z, o0, SI, G, lane);
        float2 routed_o = float2(0.0f);
        for (uint slot = 0u; slot < K; slot++) {
            if ((ready_mask & (1u << slot)) == 0u) {
                simd_wait(&barriers[BAR_SLOT_ROT_BASE + slot * 16u], 1u, lane);
                ready_mask |= (1u << slot);
            }
            uint ex = topk_idx[slot];
            float wk = topk_w[slot];
            float2 d = simd_dot_u4_2rows(expert_h + slot * MI, ed_w, ed_s, ed_z, ex * H + o0, MI, G, lane);
            routed_o = fma(float2(wk), d, routed_o);
        }
        if (lane == 0u) {
            if (mut & MUTATE_SKIP_SHARED_EXPERT) {
                shared_o = float2(0.0f);
            }
            float2 res = fma(float2(s_gate), shared_o, routed_o);
            out[o0] = res.x;
            out[o0 + 1u] = res.y;
        }
    }
}

// ============================================================================
// Phase 2 Mirai-S Fast Trellis Helpers (16-col window, 2 KiB TGM, 16 rows/SG)
// ============================================================================

inline uint trellis_store_permuted(uint col) {
    return (col & ~3u) | ((col & 1u) << 1u) | ((col >> 1u) & 1u);
}

inline ushort2 trellis_lane_cell(uint lane) {
    return ushort2(((lane & 16u) >> 2u) + ((lane >> 1u) & 3u), ((lane & 8u) >> 2u) + (lane & 1u));
}

inline uint2 trellis_load_t4(const device uint* words, uint word_idx, uint bit_off, uint mut_xor) {
    uint r0 = words[word_idx];
    uint r1 = words[word_idx + 1u];
    uint w0 = (bit_off ? ((r0 >> 16u) | (r1 << 16u)) : r0) ^ mut_xor;
    return uint2(w0, r1 >> bit_off);
}

inline uint2 trellis_decode_t4_half(uint2 raw, uint half_idx) {
    if (half_idx == 0u) {
        uint s7 = ((raw.x >> 28u) | (raw.y << 4u)) & 0xFFFFu;
        uint s6 = ((raw.x >> 24u) | (raw.y << 8u)) & 0xFFFFu;
        uint s5 = ((raw.x >> 20u) | (raw.y << 12u)) & 0xFFFFu;
        uint s4 = (raw.x >> 16u) & 0xFFFFu;
        return uint2(trellis_state_pair_weights_v2(s7, s6), trellis_state_pair_weights_v2(s5, s4));
    }
    uint s3 = (raw.x >> 12u) & 0xFFFFu;
    uint s2 = (raw.x >> 8u) & 0xFFFFu;
    uint s1 = (raw.x >> 4u) & 0xFFFFu;
    uint s0 = raw.x & 0xFFFFu;
    return uint2(trellis_state_pair_weights_v2(s3, s2), trellis_state_pair_weights_v2(s1, s0));
}

inline uint3 trellis_load_general(const device uint* words, uint word_idx, uint bit_off, uint t_bits) {
    uint r0 = words[word_idx];
    uint r1 = words[word_idx + 1u];
    uint r2 = words[word_idx + 2u];
    uint r3 = (t_bits >= 9u) ? words[word_idx + 3u] : 0u;
    uint w0 = (r0 >> bit_off) | ((r1 << 1u) << (31u - bit_off));
    uint w1 = (r1 >> bit_off) | ((r2 << 1u) << (31u - bit_off));
    uint w2 = (r2 >> bit_off) | ((r3 << 1u) << (31u - bit_off));
    return uint3(w0, w1, w2);
}

inline uint2 trellis_decode_t10_half(uint3 raw, uint half_idx) {
    if (half_idx == 0u) {
        uint s7 = (raw.z >> 6u) & 0xFFFFu;
        uint s6 = ((raw.y >> 28u) | (raw.z << 4u)) & 0xFFFFu;
        uint s5 = ((raw.y >> 18u) | (raw.z << 14u)) & 0xFFFFu;
        uint s4 = (raw.y >> 8u) & 0xFFFFu;
        return uint2(trellis_state_pair_weights_v2(s7, s6), trellis_state_pair_weights_v2(s5, s4));
    }
    uint s3 = ((raw.x >> 30u) | (raw.y << 2u)) & 0xFFFFu;
    uint s2 = ((raw.x >> 20u) | (raw.y << 12u)) & 0xFFFFu;
    uint s1 = (raw.x >> 10u) & 0xFFFFu;
    uint s0 = raw.x & 0xFFFFu;
    return uint2(trellis_state_pair_weights_v2(s3, s2), trellis_state_pair_weights_v2(s1, s0));
}

inline uint trellis_state_field(uint w0, uint w1, uint w2, uint first_bit) {
    uint word = first_bit >> 5u;
    uint bit = first_bit & 31u;
    uint lo = (word == 0u) ? w0 : ((word == 1u) ? w1 : w2);
    uint val = lo >> bit;
    if (bit + 16u > 32u) {
        uint hi = (word == 0u) ? w1 : w2;
        val |= hi << (32u - bit);
    }
    return val & 0xFFFFu;
}

inline uint2 trellis_decode_general_half(uint3 raw, uint half_idx, uint T) {
    if (half_idx == 0u) {
        uint s7 = trellis_state_field(raw.x, raw.y, raw.z, 7u * T);
        uint s6 = trellis_state_field(raw.x, raw.y, raw.z, 6u * T);
        uint s5 = trellis_state_field(raw.x, raw.y, raw.z, 5u * T);
        uint s4 = trellis_state_field(raw.x, raw.y, raw.z, 4u * T);
        return uint2(trellis_state_pair_weights_v2(s7, s6), trellis_state_pair_weights_v2(s5, s4));
    }
    uint s3 = trellis_state_field(raw.x, raw.y, raw.z, 3u * T);
    uint s2 = trellis_state_field(raw.x, raw.y, raw.z, 2u * T);
    uint s1 = trellis_state_field(raw.x, raw.y, raw.z, 1u * T);
    uint s0 = raw.x & 0xFFFFu;
    return uint2(trellis_state_pair_weights_v2(s3, s2), trellis_state_pair_weights_v2(s1, s0));
}

// Fused accumulate of 8 biased weights shifted by +128 (exact BF16 via | 0x43004300u)
// against 8 permuted half activations (cols 0,2,1,3 and 4,6,5,7).
inline float trellis_fma8_shifted_f16(uint low, uint high, half4 x_lo, half4 x_hi, float acc) {
    bfloat2 e0 = as_type<bfloat2>((low & 0x00FF00FFu) | 0x43004300u);
    bfloat2 o0 = as_type<bfloat2>(((low >> 8u) & 0x00FF00FFu) | 0x43004300u);
    acc = fma(float(e0.x), float(x_lo.x), acc);
    acc = fma(float(e0.y), float(x_lo.y), acc);
    acc = fma(float(o0.x), float(x_lo.z), acc);
    acc = fma(float(o0.y), float(x_lo.w), acc);
    bfloat2 e1 = as_type<bfloat2>((high & 0x00FF00FFu) | 0x43004300u);
    bfloat2 o1 = as_type<bfloat2>(((high >> 8u) & 0x00FF00FFu) | 0x43004300u);
    acc = fma(float(e1.x), float(x_hi.x), acc);
    acc = fma(float(e1.y), float(x_hi.y), acc);
    acc = fma(float(o1.x), float(x_hi.z), acc);
    return fma(float(o1.y), float(x_hi.w), acc);
}

// Cooperative 4-SG Kronecker rotation (H_(dim/32) x H_32)(signs * in) -> permuted half out + sums[4]
// using ONLY 512 floats (2 KiB) of threadgroup memory with XOR swizzle (zero bank conflicts).
// Factors H_64 = H_4 x H_16 (4 passes) for dim == 2048, H_32 = H_2 x H_16 (2 passes) for dim == 1024,
// and 1 pass (safe in-place) for dim <= 512.
template <typename InPtr>
inline void tg_kronecker_rotate_f16_2kib_4sg(
    InPtr in,
    const device int* signs,
    device half* out,
    device float* sums,
    threadgroup float* tgm,
    uint dim,
    uint has_signs,
    uint sg,
    uint lane)
{
    const uint blocks = dim >> 5u;
    if (has_signs == 0u) {
        float sg_sum = 0.0f;
        for (uint col = sg; col < 32u; col += 4u) {
            uint col_perm = trellis_store_permuted(col);
            for (uint b = lane; b < blocks; b += 32u) {
                half hv = half(in[(b << 5u) + col]);
                out[(b << 5u) + col_perm] = hv;
                sg_sum += float(hv);
            }
        }
        sg_sum = simd_sum(sg_sum);
        if (lane == 0u) {
            sums[sg] = sg_sum;
        }
        return;
    }

    const float inv_sqrt32 = 0.17677669529663687f;
    const float inv_sqrt_blocks = rsqrt(float(blocks));
    const uint sub = min(blocks, 16u);
    const uint passes = blocks / sub; // 1 for dim <= 512, 2 for 1024, 4 for 2048
    float sg_sum = 0.0f;

    for (uint p = 0u; p < passes; p++) {
        if (p > 0u) {
            threadgroup_barrier(mem_flags::mem_threadgroup);
        }
        for (uint b = sg; b < sub; b += 4u) {
            uint i0 = (b << 5u) + lane;
            float v = float(in[i0]) * float(signs[i0]);
            if (passes == 2u) {
                uint i1 = ((b + 16u) << 5u) + lane;
                float v1 = float(in[i1]) * float(signs[i1]);
                v = (p == 0u) ? (v + v1) : (v - v1);
            } else if (passes == 4u) {
                uint i1 = ((b + 16u) << 5u) + lane;
                uint i2 = ((b + 32u) << 5u) + lane;
                uint i3 = ((b + 48u) << 5u) + lane;
                float v1 = float(in[i1]) * float(signs[i1]);
                float v2 = float(in[i2]) * float(signs[i2]);
                float v3 = float(in[i3]) * float(signs[i3]);
                float a0 = v + v1;
                float a1 = v - v1;
                float b0 = v2 + v3;
                float b1 = v2 - v3;
                v = (p == 0u) ? (a0 + b0) : ((p == 1u) ? (a1 + b1) : ((p == 2u) ? (a0 - b0) : (a1 - b1)));
            }
            for (ushort stride = 1u; stride < 32u; stride <<= 1) {
                float o = simd_shuffle_xor(v, stride);
                v = ((lane & stride) != 0u) ? (o - v) : (v + o);
            }
            tgm[b * 32u + (lane ^ b)] = v * inv_sqrt32;
        }
        threadgroup_barrier(mem_flags::mem_threadgroup);

        for (uint col = sg; col < 32u; col += 4u) {
            uint col_perm = trellis_store_permuted(col);
            float v = (lane < sub) ? tgm[lane * 32u + (col ^ lane)] : 0.0f;
            for (ushort stride = 1u; stride < sub; stride <<= 1) {
                float o = simd_shuffle_xor(v, stride);
                v = ((lane & stride) != 0u) ? (o - v) : (v + o);
            }
            half hv = half(v * inv_sqrt_blocks);
            if (lane < sub) {
                out[((p * sub + lane) << 5u) + col_perm] = hv;
            }
            sg_sum += simd_sum((lane < sub) ? float(hv) : 0.0f);
        }
    }
    if (lane == 0u) {
        sums[sg] = sg_sum;
    }
}

// 16-row-per-SIMDgroup Trellis projection (4 K-lanes per output row, 2 rows per lane).
// Writes 16 output floats to tgm_dst[0..15].
inline void project_trellis_16rows(
    const device uint4* x_pkts,
    const device float* col_sums_ptr,
    const device uchar* codes,
    const device float* row_scales,
    uint2 meta,
    uint row_scale_base,
    uint row0,
    uint in_dim,
    float cb_scale,
    float4 cb_offsets,
    uint mut,
    threadgroup float* tgm_dst,
    uint lane)
{
    const ushort2 cell = trellis_lane_cell(lane);
    const uint T = meta.y;
    const uint r_bytes = (16u + (in_dim / 2u - 1u) * T + 7u) >> 3u;
    const uint col0_bytes = ((in_dim / 2u - uint(cell.y) * 8u - 8u) * T) >> 3u;
    const uint byte0 = meta.x + (row0 + uint(cell.x)) * r_bytes + col0_bytes;
    const uint byte1 = byte0 + 8u * r_bytes;
    uint word0 = byte0 >> 2u;
    uint word1 = byte1 >> 2u;
    const uint bit_off = (byte0 & 3u) * 8u;
    const device uint* words = reinterpret_cast<const device uint*>(codes);

    float2 acc = float2(0.0f);
    const uint groups = in_dim >> 6u;
    const uint pkt_lane = uint(cell.y) * 2u;

    if (T == 4u) {
        const uint mut_xor = (mut & MUTATE_CORRUPT_T4_DECODE) ? 1u : 0u;
        for (uint g = 0u; g < groups; g++, word0 -= 4u, word1 -= 4u) {
            uint2 raw0 = trellis_load_t4(words, word0, bit_off, mut_xor);
            uint2 raw1 = trellis_load_t4(words, word1, bit_off, mut_xor);
            uint pkt_base = g * 8u + pkt_lane;
            uint4 a0 = x_pkts[pkt_base];
            uint2 w0 = trellis_decode_t4_half(raw0, 0u);
            uint2 w1 = trellis_decode_t4_half(raw1, 0u);
            acc.x = trellis_fma8_shifted_f16(w0.x, w0.y, as_type<half4>(a0.xy), as_type<half4>(a0.zw), acc.x);
            acc.y = trellis_fma8_shifted_f16(w1.x, w1.y, as_type<half4>(a0.xy), as_type<half4>(a0.zw), acc.y);
            uint4 a1 = x_pkts[pkt_base + 1u];
            uint2 w2 = trellis_decode_t4_half(raw0, 1u);
            uint2 w3 = trellis_decode_t4_half(raw1, 1u);
            acc.x = trellis_fma8_shifted_f16(w2.x, w2.y, as_type<half4>(a1.xy), as_type<half4>(a1.zw), acc.x);
            acc.y = trellis_fma8_shifted_f16(w3.x, w3.y, as_type<half4>(a1.xy), as_type<half4>(a1.zw), acc.y);
        }
    } else if (T == 10u) {
        for (uint g = 0u; g < groups; g++, word0 -= 10u, word1 -= 10u) {
            uint3 raw0 = trellis_load_general(words, word0, bit_off, 10u);
            uint3 raw1 = trellis_load_general(words, word1, bit_off, 10u);
            uint pkt_base = g * 8u + pkt_lane;
            uint4 a0 = x_pkts[pkt_base];
            uint2 w0 = trellis_decode_t10_half(raw0, 0u);
            uint2 w1 = trellis_decode_t10_half(raw1, 0u);
            acc.x = trellis_fma8_shifted_f16(w0.x, w0.y, as_type<half4>(a0.xy), as_type<half4>(a0.zw), acc.x);
            acc.y = trellis_fma8_shifted_f16(w1.x, w1.y, as_type<half4>(a0.xy), as_type<half4>(a0.zw), acc.y);
            uint4 a1 = x_pkts[pkt_base + 1u];
            uint2 w2 = trellis_decode_t10_half(raw0, 1u);
            uint2 w3 = trellis_decode_t10_half(raw1, 1u);
            acc.x = trellis_fma8_shifted_f16(w2.x, w2.y, as_type<half4>(a1.xy), as_type<half4>(a1.zw), acc.x);
            acc.y = trellis_fma8_shifted_f16(w3.x, w3.y, as_type<half4>(a1.xy), as_type<half4>(a1.zw), acc.y);
        }
    } else {
        for (uint g = 0u; g < groups; g++, word0 -= T, word1 -= T) {
            uint3 raw0 = trellis_load_general(words, word0, bit_off, T);
            uint3 raw1 = trellis_load_general(words, word1, bit_off, T);
            uint pkt_base = g * 8u + pkt_lane;
            uint4 a0 = x_pkts[pkt_base];
            uint2 w0 = trellis_decode_general_half(raw0, 0u, T);
            uint2 w1 = trellis_decode_general_half(raw1, 0u, T);
            acc.x = trellis_fma8_shifted_f16(w0.x, w0.y, as_type<half4>(a0.xy), as_type<half4>(a0.zw), acc.x);
            acc.y = trellis_fma8_shifted_f16(w1.x, w1.y, as_type<half4>(a0.xy), as_type<half4>(a0.zw), acc.y);
            uint4 a1 = x_pkts[pkt_base + 1u];
            uint2 w2 = trellis_decode_general_half(raw0, 1u, T);
            uint2 w3 = trellis_decode_general_half(raw1, 1u, T);
            acc.x = trellis_fma8_shifted_f16(w2.x, w2.y, as_type<half4>(a1.xy), as_type<half4>(a1.zw), acc.x);
            acc.y = trellis_fma8_shifted_f16(w3.x, w3.y, as_type<half4>(a1.xy), as_type<half4>(a1.zw), acc.y);
        }
    }

    acc += simd_shuffle_xor(acc, 1u);
    acc += simd_shuffle_xor(acc, 8u);
    if (cell.y == 0u) {
        float4 csums = *reinterpret_cast<const device float4*>(col_sums_ptr);
        float4 bias = cb_offsets / cb_scale - 182.0f; // 54 (WEIGHT_BIAS) + 128 (BF16 offset)
        float corr = dot(bias, csums);
        float rs0 = row_scales[row_scale_base + row0 + uint(cell.x)] * cb_scale;
        float rs1 = row_scales[row_scale_base + row0 + uint(cell.x) + 8u] * cb_scale;
        tgm_dst[cell.x] = rs0 * (acc.x + corr);
        tgm_dst[cell.x + 8u] = rs1 * (acc.y + corr);
    }
}

// Parallel 32-lane SIMD router softmax + deterministic top-K (E <= 256).
inline void simd_router_softmax_topk(
    device float* router_logits,
    device uint* topk_idx,
    device float* topk_w,
    uint E,
    uint K,
    uint normalize_topk,
    uint mut,
    uint lane)
{
    float vals[8];
    float local_max = -FLT_MAX;
    for (uint i = 0u; i < 8u; i++) {
        uint e = lane + i * 32u;
        if (e < E) {
            float v = router_logits[e];
            vals[i] = v;
            local_max = max(local_max, v);
        } else {
            vals[i] = -2.0f;
        }
    }
    float max_l = simd_max(local_max);
    float local_sum = 0.0f;
    for (uint i = 0u; i < 8u; i++) {
        uint e = lane + i * 32u;
        if (e < E) {
            float p = exp(vals[i] - max_l);
            vals[i] = p;
            local_sum += p;
        }
    }
    float inv_sum = 1.0f / simd_sum(local_sum);
    for (uint i = 0u; i < 8u; i++) {
        uint e = lane + i * 32u;
        if (e < E) {
            vals[i] *= inv_sum;
        }
    }

    float sum_w = 0.0f;
    for (uint slot = 0u; slot < K; slot++) {
        float best_v = -1.0f;
        uint best_e = 0xFFFFFFFFu;
        for (uint i = 0u; i < 8u; i++) {
            uint e = lane + i * 32u;
            if (e < E && vals[i] > best_v) {
                best_v = vals[i];
                best_e = e;
            }
        }
        float global_best = simd_max(best_v);
        uint cand_e = (best_v == global_best) ? best_e : 0xFFFFFFFFu;
        uint winner_e = simd_min(cand_e);
        if (winner_e == best_e) {
            for (uint i = 0u; i < 8u; i++) {
                if (lane + i * 32u == winner_e) {
                    vals[i] = -2.0f;
                }
            }
        }
        if (lane == 0u) {
            uint chosen = (mut & MUTATE_WRONG_TOPK_ROUTING) ? ((winner_e + 1u) % E) : winner_e;
            topk_idx[slot] = chosen;
            topk_w[slot] = global_best;
            sum_w += global_best;
        }
    }
    if (lane == 0u) {
        if (normalize_topk != 0u && sum_w > 0.0f) {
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
}

// ============================================================================
// Persistent Mirai-S (QTIP Trellis + Kronecker Hadamard) MoE Megakernel
// Phase 2: 2 KiB TGM, 16-col load_t4/t10 window, 16 rows/SG, single-wave
//          down-projection with deterministic per-slot reduction.
// ============================================================================

kernel void persistent_moe_trellis_megakernel(
    constant QuantMoEParams& params          [[buffer(0)]],
    const device float* x                    [[buffer(1)]],
    const device float* w_router             [[buffer(2)]],
    const device float* w_shared_scalar_gate [[buffer(3)]],
    const device uchar* sg_codes             [[buffer(4)]],
    const device float* sg_scales            [[buffer(5)]],
    const device uint2* sg_meta              [[buffer(6)]],
    const device uchar* su_codes             [[buffer(7)]],
    const device float* su_scales            [[buffer(8)]],
    const device uint2* su_meta              [[buffer(9)]],
    const device uchar* sd_codes             [[buffer(10)]],
    const device float* sd_scales            [[buffer(11)]],
    const device uint2* sd_meta              [[buffer(12)]],
    const device uchar* eg_codes             [[buffer(13)]],
    const device float* eg_scales            [[buffer(14)]],
    const device uint2* eg_meta              [[buffer(15)]],
    const device uchar* eu_codes             [[buffer(16)]],
    const device float* eu_scales            [[buffer(17)]],
    const device uint2* eu_meta              [[buffer(18)]],
    const device uchar* ed_codes             [[buffer(19)]],
    const device float* ed_scales            [[buffer(20)]],
    const device uint2* ed_meta              [[buffer(21)]],
    const device int* signs_x                [[buffer(22)]],
    const device int* signs_sd               [[buffer(23)]],
    const device int* signs_ed               [[buffer(24)]],
    device float* scratch                    [[buffer(25)]],
    device float* out                        [[buffer(26)]],
    device atomic_uint* barriers             [[buffer(27)]],
    uint tg_id                               [[threadgroup_position_in_grid]],
    uint tid                                 [[thread_position_in_threadgroup]],
    uint simd_id                             [[simdgroup_index_in_threadgroup]],
    uint lane                                [[thread_index_in_simdgroup]],
    uint num_simds                           [[simdgroups_per_threadgroup]])
{
    // 512 floats = 2 KiB TGM total (4x smaller than Phase 1's 8 KiB) for max Apple9 occupancy.
    threadgroup float tgm[512];

    const uint H = params.hidden_dim;
    const uint E = params.num_experts;
    const uint K = params.top_k;
    const uint MI = params.moe_inter_dim;
    const uint SI = params.shared_inter_dim;
    const uint P = params.num_tgs;
    const uint mut = params.mutation_flags;
    const uint has_x_signs = params.flags & QFLAG_HAS_X_SIGNS;
    const uint has_sd_signs = params.flags & QFLAG_HAS_SHARED_DOWN_SIGNS;
    const uint has_ed_signs = params.flags & QFLAG_HAS_EXPERT_DOWN_SIGNS;
    const bool fused_up_gate = (params.flags & QFLAG_TRELLIS_FUSED_UP_GATE) != 0u;
    const float4 cb_up_off = float4(params.cb_up_off0, params.cb_up_off1, params.cb_up_off2, params.cb_up_off3);
    const float4 cb_dn_off = float4(params.cb_dn_off0, params.cb_dn_off1, params.cb_dn_off2, params.cb_dn_off3);

    device float* router_logits      = scratch + SCR_ROUTER_LOGITS;
    device uint* topk_idx            = (device uint*)(scratch + SCR_TOPK_IDX);
    device float* topk_w             = scratch + SCR_TOPK_W;
    device float* shared_scalar_gate = scratch + SCR_SCALAR_GATE;
    device half* x_rot               = (device half*)(scratch + SCR_X_ROT);
    device half* shared_h            = (device half*)(scratch + SCR_X_ROT + H);
    device half* expert_h            = (device half*)(scratch + SCR_X_ROT + H + SI);
    const uint tail_off              = SCR_X_ROT + H + SI + K * MI;
    device float* x_rot_sums         = scratch + tail_off;
    device float* hidden_sums        = scratch + tail_off + 16u;
    device float* down_accum         = scratch + tail_off + 16u + (K + 1u) * 16u;

    const device uint4* x_rot_pkts   = reinterpret_cast<const device uint4*>(x_rot);
    const uint shared_blocks         = SI >> 5u;
    const uint routed_blocks_per_ex  = MI >> 5u;
    const uint s_rows_per_ex         = fused_up_gate ? (2u * SI) : SI;
    const uint e_rows_per_ex         = fused_up_gate ? (2u * MI) : MI;

    const uint route_tgs = min(max(1u, (E + num_simds - 1u) / num_simds), max(1u, P / 2u - 1u));
    const uint rot_tg = route_tgs;
    const uint early_shared = (P >= route_tgs + 1u + shared_blocks) ? shared_blocks : 0u;
    const uint shared_tg_start = P - early_shared;

    // ------------------------------------------------------------------------
    // Stage 1: Concurrent router + 2 KiB Kronecker(x) + scalar gate + early shared gate/up
    //   Slot 0 = shared expert, slots 1..K = routed experts 0..K-1.
    // ------------------------------------------------------------------------
    if (tg_id < route_tgs) {
        const uint route_simds = route_tgs * num_simds;
        const uint r_sid = tg_id * num_simds + simd_id;
        for (uint e = r_sid; e < E; e += route_simds) {
            float logit = simd_dot_f32(x, w_router + e * H, H, lane);
            if (lane == 0u) {
                router_logits[e] = logit;
            }
        }
        threadgroup_barrier(mem_flags::mem_device);
        if (simd_id == 0u) {
            bool is_last = false;
            if (lane == 0u) {
                is_last = atomic_arrive_add(&barriers[BAR_ROUTER_DONE], 1u) == route_tgs;
            }
            if (simd_broadcast_first(uint(is_last)) != 0u) {
                simd_router_softmax_topk(router_logits, topk_idx, topk_w, E, K, params.normalize_topk, mut, lane);
                simd_publish(&barriers[BAR_ROUTER_READY], 1u, lane);
            }
        }
    } else if (tg_id == rot_tg) {
        tg_kronecker_rotate_f16_2kib_4sg(x, signs_x, x_rot, x_rot_sums, tgm, H, has_x_signs, simd_id, lane);
        threadgroup_barrier(mem_flags::mem_device);
        if (tid == 0u) {
            atomic_publish_store(&barriers[BAR_XROT_READY], 1u);
        }
        if (simd_id == 0u) {
            float s = simd_dot_f32(x, w_shared_scalar_gate, H, lane);
            if (lane == 0u) {
                shared_scalar_gate[0] = (mut & MUTATE_SKIP_SCALAR_GATE) ? 1.0f : (1.0f / (1.0f + exp(-s)));
            }
            simd_publish(&barriers[BAR_SCALAR_READY], 1u, lane);
        }
    } else if (early_shared > 0u && tg_id >= shared_tg_start) {
        simd_wait(&barriers[BAR_XROT_READY], 1u, lane);
        uint h_block = (tg_id - shared_tg_start) << 5u;
        bool is_gate = (simd_id >= 2u);
        uint r0 = h_block + ((simd_id & 1u) << 4u);
        uint mat_row0 = is_gate ? (fused_up_gate ? (SI + r0) : r0) : r0;
        project_trellis_16rows(
            x_rot_pkts, x_rot_sums,
            is_gate ? sg_codes : su_codes,
            is_gate ? sg_scales : su_scales,
            is_gate ? sg_meta[0] : su_meta[0],
            0u, mat_row0, H, params.cb_up_scale, cb_up_off, mut,
            tgm + simd_id * 16u, lane);
        threadgroup_barrier(mem_flags::mem_threadgroup);
        if (simd_id == 0u) {
            float u = tgm[lane];
            float g = tgm[32u + lane];
            shared_h[h_block + lane] = half((g / (1.0f + exp(-g))) * u);
        }
        threadgroup_barrier(mem_flags::mem_device | mem_flags::mem_threadgroup);
        if (tid == 0u) {
            tgm[0] = as_type<float>(atomic_arrive_add(&barriers[BAR_SLOT_BASE], 1u));
        }
        threadgroup_barrier(mem_flags::mem_threadgroup);
        bool last_shared = as_type<uint>(tgm[0]) == shared_blocks;
        threadgroup_barrier(mem_flags::mem_threadgroup);
        if (last_shared) {
            tg_kronecker_rotate_f16_2kib_4sg(
                shared_h, signs_sd, shared_h, hidden_sums, tgm, SI, has_sd_signs, simd_id, lane);
            threadgroup_barrier(mem_flags::mem_device);
            if (tid == 0u) {
                atomic_publish_store(&barriers[BAR_SLOT_ROT_BASE], 1u);
            }
        }
    }

    simd_wait(&barriers[BAR_ROUTER_READY], 1u, lane);
    simd_wait(&barriers[BAR_XROT_READY], 1u, lane);

    // ------------------------------------------------------------------------
    // Stage 2: Static-assigned Gate+Up SwiGLU (1 TG = 32 hidden dims = 4 SGs x 16 rows)
    //   Last TG finishing a slot cooperatively rotates that slot's h in-place
    //   using all 4 SGs + 2 KiB TGM, then publishes slot-ready.
    // ------------------------------------------------------------------------
    const uint rem_shared = (early_shared == 0u) ? shared_blocks : 0u;
    const uint routed_up_blocks = K * routed_blocks_per_ex;
    const uint stage2_blocks = rem_shared + routed_up_blocks;

    for (uint b = tg_id; b < stage2_blocks; b += P) {
        if (b < rem_shared) {
            uint h_block = b << 5u;
            bool is_gate = (simd_id >= 2u);
            uint r0 = h_block + ((simd_id & 1u) << 4u);
            uint mat_row0 = is_gate ? (fused_up_gate ? (SI + r0) : r0) : r0;
            project_trellis_16rows(
                x_rot_pkts, x_rot_sums,
                is_gate ? sg_codes : su_codes,
                is_gate ? sg_scales : su_scales,
                is_gate ? sg_meta[0] : su_meta[0],
                0u, mat_row0, H, params.cb_up_scale, cb_up_off, mut,
                tgm + simd_id * 16u, lane);
            threadgroup_barrier(mem_flags::mem_threadgroup);
            if (simd_id == 0u) {
                float u = tgm[lane];
                float g = tgm[32u + lane];
                shared_h[h_block + lane] = half((g / (1.0f + exp(-g))) * u);
            }
            threadgroup_barrier(mem_flags::mem_device | mem_flags::mem_threadgroup);
            if (tid == 0u) {
                tgm[0] = as_type<float>(atomic_arrive_add(&barriers[BAR_SLOT_BASE], 1u));
            }
            threadgroup_barrier(mem_flags::mem_threadgroup);
            bool last_shared = as_type<uint>(tgm[0]) == shared_blocks;
            threadgroup_barrier(mem_flags::mem_threadgroup);
            if (last_shared) {
                tg_kronecker_rotate_f16_2kib_4sg(
                    shared_h, signs_sd, shared_h, hidden_sums, tgm, SI, has_sd_signs, simd_id, lane);
                threadgroup_barrier(mem_flags::mem_device);
                if (tid == 0u) {
                    atomic_publish_store(&barriers[BAR_SLOT_ROT_BASE], 1u);
                }
            }
        } else {
            uint rb = b - rem_shared;
            uint rslot = rb / routed_blocks_per_ex; // 0..K-1
            uint slot = rslot + 1u;                 // 1..K
            uint h_block = (rb - rslot * routed_blocks_per_ex) << 5u;
            uint ex = topk_idx[rslot];
            bool is_gate = (simd_id >= 2u);
            uint r0 = h_block + ((simd_id & 1u) << 4u);
            uint mat_row0 = is_gate ? (fused_up_gate ? (MI + r0) : r0) : r0;
            project_trellis_16rows(
                x_rot_pkts, x_rot_sums,
                is_gate ? eg_codes : eu_codes,
                is_gate ? eg_scales : eu_scales,
                is_gate ? eg_meta[ex] : eu_meta[ex],
                ex * e_rows_per_ex, mat_row0, H, params.cb_up_scale, cb_up_off, mut,
                tgm + simd_id * 16u, lane);
            threadgroup_barrier(mem_flags::mem_threadgroup);
            if (simd_id == 0u) {
                float u = tgm[lane];
                float g = tgm[32u + lane];
                expert_h[rslot * MI + h_block + lane] = half((g / (1.0f + exp(-g))) * u);
            }
            threadgroup_barrier(mem_flags::mem_device | mem_flags::mem_threadgroup);
            if (tid == 0u) {
                tgm[0] = as_type<float>(atomic_arrive_add(&barriers[BAR_SLOT_BASE + slot * 16u], 1u));
            }
            threadgroup_barrier(mem_flags::mem_threadgroup);
            bool last_slot = as_type<uint>(tgm[0]) == routed_blocks_per_ex;
            threadgroup_barrier(mem_flags::mem_threadgroup);
            if (last_slot) {
                device half* slot_h = expert_h + rslot * MI;
                tg_kronecker_rotate_f16_2kib_4sg(
                    slot_h, signs_ed, slot_h, hidden_sums + slot * 4u, tgm, MI, has_ed_signs, simd_id, lane);
                threadgroup_barrier(mem_flags::mem_device);
                if (tid == 0u) {
                    atomic_publish_store(&barriers[BAR_SLOT_ROT_BASE + slot * 16u], 1u);
                }
            }
        }
    }

    // Ensure all 4 SGs are done with Stage 2 TGM before Stage 3 uses private 32-float SG slices.
    threadgroup_barrier(mem_flags::mem_threadgroup);

    // ------------------------------------------------------------------------
    // Stage 3: Single-wave Down-Projection (1 SG = 32 output rows of 1 slot)
    //   TGs that finished Stage 2 earliest take slot 0 (shared) first.
    //   Deterministic slot-order reduction by the last arriving slot per block.
    // ------------------------------------------------------------------------
    const uint active = K + 1u;
    const uint model_blocks = H >> 5u;
    const uint total_down = active * model_blocks;
    const uint total_sgs = P * num_simds;
    const uint down_worker = (tg_id + P - (stage2_blocks % P)) % P;
    const uint sg_rank = down_worker * num_simds + simd_id;

    uint ready_slot = 0xFFFFFFFFu;
    bool scalar_ready = false;
    float s_gate = 0.0f;
    threadgroup float* sg_out = tgm + simd_id * 32u;

    for (uint d = sg_rank; d < total_down; d += total_sgs) {
        uint slot = d / model_blocks;
        uint block = (d - slot * model_blocks + slot * 7u) % model_blocks;
        uint base = block << 5u;

        if (slot != ready_slot) {
            simd_wait(&barriers[BAR_SLOT_ROT_BASE + slot * 16u], 1u, lane);
            ready_slot = slot;
        }

        float score;
        if (slot == 0u) {
            if (!scalar_ready) {
                simd_wait(&barriers[BAR_SCALAR_READY], 1u, lane);
                s_gate = shared_scalar_gate[0];
                scalar_ready = true;
            }
            score = (mut & MUTATE_SKIP_SHARED_EXPERT) ? 0.0f : s_gate;
            const device uint4* h_pkts = reinterpret_cast<const device uint4*>(shared_h);
            uint2 sdm = sd_meta[0];
            project_trellis_16rows(
                h_pkts, hidden_sums, sd_codes, sd_scales, sdm, 0u, base, SI,
                params.cb_dn_scale, cb_dn_off, mut, sg_out, lane);
            project_trellis_16rows(
                h_pkts, hidden_sums, sd_codes, sd_scales, sdm, 0u, base + 16u, SI,
                params.cb_dn_scale, cb_dn_off, mut, sg_out + 16u, lane);
        } else {
            uint rslot = slot - 1u;
            uint ex = topk_idx[rslot];
            score = topk_w[rslot];
            const device uint4* h_pkts = reinterpret_cast<const device uint4*>(expert_h + rslot * MI);
            uint2 edm = ed_meta[ex];
            project_trellis_16rows(
                h_pkts, hidden_sums + slot * 4u, ed_codes, ed_scales, edm, ex * H, base, MI,
                params.cb_dn_scale, cb_dn_off, mut, sg_out, lane);
            project_trellis_16rows(
                h_pkts, hidden_sums + slot * 4u, ed_codes, ed_scales, edm, ex * H, base + 16u, MI,
                params.cb_dn_scale, cb_dn_off, mut, sg_out + 16u, lane);
        }

        simdgroup_barrier(mem_flags::mem_threadgroup);
        down_accum[slot * H + base + lane] = sg_out[lane] * score;
        simdgroup_barrier(mem_flags::mem_device);

        uint arrived = 0u;
        if (lane == 0u) {
            arrived = atomic_arrive_add(&barriers[BAR_DOWN_ARR_BASE + block * 16u], 1u);
        }
        if (simd_broadcast_first(arrived) == active) {
            float sum = 0.0f;
            for (uint s = 0u; s < active; s++) {
                sum += down_accum[s * H + base + lane];
            }
            out[base + lane] = sum;
        }
    }
}

// ============================================================================
// Baseline Multi-Dispatch Quantized Kernels (for apples-to-apples ABBA)
// ============================================================================

kernel void baseline_quant_rotate_x(
    constant QuantMoEParams& params [[buffer(0)]],
    const device float* x           [[buffer(1)]],
    const device int* signs_x       [[buffer(2)]],
    device float* x_rot             [[buffer(3)]],
    uint tid                        [[thread_position_in_threadgroup]],
    uint simd_id                    [[simdgroup_index_in_threadgroup]],
    uint lane                       [[thread_index_in_simdgroup]],
    uint num_simds                  [[simdgroups_per_threadgroup]])
{
    threadgroup float tgm[1024];
    const uint H = params.hidden_dim;
    const uint has_signs = params.flags & QFLAG_HAS_X_SIGNS;
    if (has_signs == 0u) {
        for (uint i = tid; i < H; i += num_simds * 32u) {
            x_rot[i] = x[i];
        }
        return;
    }
    if (params.group_size >= 32u) {
        tg_hadamard32_copy(x, signs_x, x_rot, H, 1u, simd_id, num_simds, lane);
    } else {
        tg_kronecker_rotate_4sg(x, signs_x, x_rot, tgm, H, 1u, simd_id, lane);
    }
}

kernel void baseline_u4_shared_gate_up(
    constant QuantMoEParams& params [[buffer(0)]],
    const device float* x_rot       [[buffer(1)]],
    const device uint* sg_w         [[buffer(2)]],
    const device bfloat* sg_s       [[buffer(3)]],
    const device uchar* sg_z        [[buffer(4)]],
    const device uint* su_w         [[buffer(5)]],
    const device bfloat* su_s       [[buffer(6)]],
    const device uchar* su_z        [[buffer(7)]],
    device float* shared_h          [[buffer(8)]],
    uint tg_id                      [[threadgroup_position_in_grid]],
    uint simd_id                    [[simdgroup_index_in_threadgroup]],
    uint lane                       [[thread_index_in_simdgroup]],
    uint num_simds                  [[simdgroups_per_threadgroup]])
{
    uint c = tg_id * num_simds + simd_id;
    if ((c << 1) >= params.shared_inter_dim) {
        return;
    }
    uint j0 = c << 1;
    float2 vals = simd_swiglu_u4_2rows(x_rot, sg_w, sg_s, sg_z, su_w, su_s, su_z, j0, params.hidden_dim, params.group_size, lane);
    if (lane == 0u) {
        shared_h[j0] = vals.x;
        shared_h[j0 + 1u] = vals.y;
    }
}

kernel void baseline_u4_experts_gate_up(
    constant QuantMoEParams& params [[buffer(0)]],
    const device float* x_rot       [[buffer(1)]],
    const device uint* topk_idx     [[buffer(2)]],
    const device uint* eg_w         [[buffer(3)]],
    const device bfloat* eg_s       [[buffer(4)]],
    const device uchar* eg_z        [[buffer(5)]],
    const device uint* eu_w         [[buffer(6)]],
    const device bfloat* eu_s       [[buffer(7)]],
    const device uchar* eu_z        [[buffer(8)]],
    device float* expert_h          [[buffer(9)]],
    uint tg_id                      [[threadgroup_position_in_grid]],
    uint simd_id                    [[simdgroup_index_in_threadgroup]],
    uint lane                       [[thread_index_in_simdgroup]],
    uint num_simds                  [[simdgroups_per_threadgroup]])
{
    uint c = tg_id * num_simds + simd_id;
    const uint chunks_per_slot = params.moe_inter_dim >> 1;
    if (c >= params.top_k * chunks_per_slot) {
        return;
    }
    uint slot = c / chunks_per_slot;
    uint j0 = (c - slot * chunks_per_slot) << 1;
    uint ex = topk_idx[slot];
    float2 vals = simd_swiglu_u4_2rows(x_rot, eg_w, eg_s, eg_z, eu_w, eu_s, eu_z, ex * params.moe_inter_dim + j0, params.hidden_dim, params.group_size, lane);
    if (lane == 0u) {
        uint h_off = slot * params.moe_inter_dim + j0;
        expert_h[h_off] = vals.x;
        expert_h[h_off + 1u] = vals.y;
    }
}

kernel void baseline_quant_rotate_h(
    constant QuantMoEParams& params [[buffer(0)]],
    device float* shared_h          [[buffer(1)]],
    device float* expert_h          [[buffer(2)]],
    const device int* signs_sd      [[buffer(3)]],
    const device int* signs_ed      [[buffer(4)]],
    uint tg_id                      [[threadgroup_position_in_grid]],
    uint lane                       [[thread_index_in_simdgroup]])
{
    threadgroup float sg_tgm[512];
    const uint K = params.top_k;
    const bool is_u4 = params.group_size >= 32u;
    if (tg_id == K) {
        if (params.flags & QFLAG_HAS_SHARED_DOWN_SIGNS) {
            if (is_u4) {
                simd_hadamard32_inplace(shared_h, signs_sd, params.shared_inter_dim, 1u, lane);
            } else {
                simd_kronecker_rotate_inplace(shared_h, signs_sd, sg_tgm, params.shared_inter_dim, 1u, lane);
            }
        }
    } else if (tg_id < K) {
        if (params.flags & QFLAG_HAS_EXPERT_DOWN_SIGNS) {
            device float* slot_h = expert_h + tg_id * params.moe_inter_dim;
            if (is_u4) {
                simd_hadamard32_inplace(slot_h, signs_ed, params.moe_inter_dim, 1u, lane);
            } else {
                simd_kronecker_rotate_inplace(slot_h, signs_ed, sg_tgm, params.moe_inter_dim, 1u, lane);
            }
        }
    }
}

kernel void baseline_u4_down_combine(
    constant QuantMoEParams& params        [[buffer(0)]],
    const device float* shared_h           [[buffer(1)]],
    const device float* expert_h           [[buffer(2)]],
    const device uint* topk_idx            [[buffer(3)]],
    const device float* topk_w             [[buffer(4)]],
    const device float* shared_scalar_gate [[buffer(5)]],
    const device uint* sd_w                [[buffer(6)]],
    const device bfloat* sd_s              [[buffer(7)]],
    const device uchar* sd_z               [[buffer(8)]],
    const device uint* ed_w                [[buffer(9)]],
    const device bfloat* ed_s              [[buffer(10)]],
    const device uchar* ed_z               [[buffer(11)]],
    device float* out                      [[buffer(12)]],
    uint tg_id                             [[threadgroup_position_in_grid]],
    uint simd_id                           [[simdgroup_index_in_threadgroup]],
    uint lane                              [[thread_index_in_simdgroup]],
    uint num_simds                         [[simdgroups_per_threadgroup]])
{
    uint dc = tg_id * num_simds + simd_id;
    const uint H = params.hidden_dim;
    if ((dc << 1) >= H) {
        return;
    }
    uint o0 = dc << 1;
    const uint G = params.group_size;
    float2 shared_o = simd_dot_u4_2rows(shared_h, sd_w, sd_s, sd_z, o0, params.shared_inter_dim, G, lane);
    float2 routed_o = float2(0.0f);
    for (uint slot = 0u; slot < params.top_k; slot++) {
        uint ex = topk_idx[slot];
        float wk = topk_w[slot];
        float2 d = simd_dot_u4_2rows(expert_h + slot * params.moe_inter_dim, ed_w, ed_s, ed_z, ex * H + o0, params.moe_inter_dim, G, lane);
        routed_o = fma(float2(wk), d, routed_o);
    }
    if (lane == 0u) {
        if (params.mutation_flags & MUTATE_SKIP_SHARED_EXPERT) {
            shared_o = float2(0.0f);
        }
        float2 res = fma(float2(shared_scalar_gate[0]), shared_o, routed_o);
        out[o0] = res.x;
        out[o0 + 1u] = res.y;
    }
}

kernel void baseline_trellis_shared_gate_up(
    constant QuantMoEParams& params [[buffer(0)]],
    const device float* x_rot       [[buffer(1)]],
    const device uchar* sg_codes    [[buffer(2)]],
    const device float* sg_scales   [[buffer(3)]],
    const device uint2* sg_meta     [[buffer(4)]],
    const device uchar* su_codes    [[buffer(5)]],
    const device float* su_scales   [[buffer(6)]],
    const device uint2* su_meta     [[buffer(7)]],
    device float* shared_h          [[buffer(8)]],
    uint tg_id                      [[threadgroup_position_in_grid]],
    uint simd_id                    [[simdgroup_index_in_threadgroup]],
    uint lane                       [[thread_index_in_simdgroup]],
    uint num_simds                  [[simdgroups_per_threadgroup]])
{
    uint j = tg_id * num_simds + simd_id;
    const uint SI = params.shared_inter_dim;
    if (j >= SI) {
        return;
    }
    const bool fused = (params.flags & QFLAG_TRELLIS_FUSED_UP_GATE) != 0u;
    const uint rows_per_ex = fused ? (2u * SI) : SI;
    const uint g_row = fused ? (SI + j) : j;
    float4 cb_off = float4(params.cb_up_off0, params.cb_up_off1, params.cb_up_off2, params.cb_up_off3);
    float val = simd_swiglu_trellis_row(
        x_rot, sg_codes, sg_scales, sg_meta[0], su_codes, su_scales, su_meta[0],
        0u, rows_per_ex, g_row, j, params.hidden_dim, params.group_size, params.restart_cols,
        params.cb_up_scale, cb_off, lane);
    if (lane == 0u) {
        shared_h[j] = val;
    }
}

kernel void baseline_trellis_experts_gate_up(
    constant QuantMoEParams& params [[buffer(0)]],
    const device float* x_rot       [[buffer(1)]],
    const device uint* topk_idx     [[buffer(2)]],
    const device uchar* eg_codes    [[buffer(3)]],
    const device float* eg_scales   [[buffer(4)]],
    const device uint2* eg_meta     [[buffer(5)]],
    const device uchar* eu_codes    [[buffer(6)]],
    const device float* eu_scales   [[buffer(7)]],
    const device uint2* eu_meta     [[buffer(8)]],
    device float* expert_h          [[buffer(9)]],
    uint tg_id                      [[threadgroup_position_in_grid]],
    uint simd_id                    [[simdgroup_index_in_threadgroup]],
    uint lane                       [[thread_index_in_simdgroup]],
    uint num_simds                  [[simdgroups_per_threadgroup]])
{
    uint w = tg_id * num_simds + simd_id;
    const uint MI = params.moe_inter_dim;
    if (w >= params.top_k * MI) {
        return;
    }
    uint slot = w / MI;
    uint j = w - slot * MI;
    uint ex = topk_idx[slot];
    const bool fused = (params.flags & QFLAG_TRELLIS_FUSED_UP_GATE) != 0u;
    const uint rows_per_ex = fused ? (2u * MI) : MI;
    const uint g_row = fused ? (MI + j) : j;
    float4 cb_off = float4(params.cb_up_off0, params.cb_up_off1, params.cb_up_off2, params.cb_up_off3);
    float val = simd_swiglu_trellis_row(
        x_rot, eg_codes, eg_scales, eg_meta[ex], eu_codes, eu_scales, eu_meta[ex],
        ex, rows_per_ex, g_row, j, params.hidden_dim, params.group_size, params.restart_cols,
        params.cb_up_scale, cb_off, lane);
    if (lane == 0u) {
        expert_h[w] = val;
    }
}

kernel void baseline_trellis_down_combine(
    constant QuantMoEParams& params        [[buffer(0)]],
    const device float* shared_h           [[buffer(1)]],
    const device float* expert_h           [[buffer(2)]],
    const device uint* topk_idx            [[buffer(3)]],
    const device float* topk_w             [[buffer(4)]],
    const device float* shared_scalar_gate [[buffer(5)]],
    const device uchar* sd_codes           [[buffer(6)]],
    const device float* sd_scales          [[buffer(7)]],
    const device uint2* sd_meta            [[buffer(8)]],
    const device uchar* ed_codes           [[buffer(9)]],
    const device float* ed_scales          [[buffer(10)]],
    const device uint2* ed_meta            [[buffer(11)]],
    device float* out                      [[buffer(12)]],
    uint tg_id                             [[threadgroup_position_in_grid]],
    uint simd_id                           [[simdgroup_index_in_threadgroup]],
    uint lane                              [[thread_index_in_simdgroup]],
    uint num_simds                         [[simdgroups_per_threadgroup]])
{
    uint o = tg_id * num_simds + simd_id;
    const uint H = params.hidden_dim;
    if (o >= H) {
        return;
    }
    float4 cb_off = float4(params.cb_dn_off0, params.cb_dn_off1, params.cb_dn_off2, params.cb_dn_off3);
    float shared_o = simd_dot_trellis_row(
        shared_h, sd_codes, sd_scales, sd_meta[0], 0u, H, o, params.shared_inter_dim,
        params.group_size, params.restart_cols, params.cb_dn_scale, cb_off, lane);
    float routed_o = 0.0f;
    for (uint slot = 0u; slot < params.top_k; slot++) {
        uint ex = topk_idx[slot];
        float wk = topk_w[slot];
        float d = simd_dot_trellis_row(
            expert_h + slot * params.moe_inter_dim, ed_codes, ed_scales, ed_meta[ex],
            ex, H, o, params.moe_inter_dim, params.group_size, params.restart_cols,
            params.cb_dn_scale, cb_off, lane);
        routed_o = fma(wk, d, routed_o);
    }
    if (lane == 0u) {
        if (params.mutation_flags & MUTATE_SKIP_SHARED_EXPERT) {
            shared_o = 0.0f;
        }
        out[o] = fma(shared_scalar_gate[0], shared_o, routed_o);
    }
}
