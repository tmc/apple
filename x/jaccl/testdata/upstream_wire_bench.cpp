#include <algorithm>
#include <chrono>
#include <cctype>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <exception>
#include <memory>
#include <numeric>
#include <sstream>
#include <stdexcept>
#include <string>
#include <thread>
#include <vector>

#ifdef __APPLE__
#include <pthread/qos.h>
#endif

#include "jaccl/jaccl.h"
#include "jaccl/types.h"

namespace {

struct BenchSize {
  const char* name;
  std::size_t bytes;
  int iters;
  int warmup;
};

constexpr BenchSize kAllSizes[] = {
    // Decode latency band
    {"4KiB", 4ULL << 10, 200, 10},
    {"8KiB", 8ULL << 10, 200, 10},
    {"16KiB", 16ULL << 10, 200, 10},
    {"64KiB", 64ULL << 10, 200, 10},
    {"256KiB", 256ULL << 10, 100, 10},
    // Prefill / training bandwidth band
    {"512KiB", 512ULL << 10, 50, 5},
    {"1MiB", 1ULL << 20, 50, 5},
    {"2MiB", 2ULL << 20, 50, 5},
    {"4MiB", 4ULL << 20, 30, 5},
    {"16MiB", 16ULL << 20, 15, 5},
    {"64MiB", 64ULL << 20, 8, 5},
};

struct BenchDType {
  const char* name;
  jaccl::Dtype dtype;
};

constexpr BenchDType kAllDTypes[] = {
    {"float32", jaccl::Float32},
    {"bfloat16", jaccl::BFloat16},
    {"float16", jaccl::Float16},
};

std::string to_lower(std::string s) {
  for (char& c : s) {
    c = static_cast<char>(std::tolower(static_cast<unsigned char>(c)));
  }
  return s;
}

std::string trim(const std::string& s) {
  std::size_t b = 0;
  while (b < s.size() && std::isspace(static_cast<unsigned char>(s[b]))) {
    ++b;
  }
  std::size_t e = s.size();
  while (e > b && std::isspace(static_cast<unsigned char>(s[e - 1]))) {
    --e;
  }
  return s.substr(b, e - b);
}

std::string env_string(const char* name) {
  const char* v = std::getenv(name);
  return v ? trim(v) : std::string();
}

int env_positive_int(const char* name, const char* fallback_name = nullptr) {
  for (const char* key : {name, fallback_name}) {
    if (!key) {
      continue;
    }
    const std::string raw = env_string(key);
    if (raw.empty()) {
      continue;
    }
    try {
      int n = std::stoi(raw);
      if (n > 0) {
        return n;
      }
    } catch (...) {
    }
  }
  return 0;
}

std::vector<std::string> split_csv(const std::string& raw) {
  std::vector<std::string> out;
  std::stringstream ss(raw);
  std::string item;
  while (std::getline(ss, item, ',')) {
    item = trim(item);
    if (!item.empty()) {
      out.push_back(item);
    }
  }
  return out;
}

std::vector<BenchSize> parse_sizes(const std::string& raw) {
  if (raw.empty()) {
    return std::vector<BenchSize>(std::begin(kAllSizes), std::end(kAllSizes));
  }
  std::vector<BenchSize> out;
  for (const std::string& tok : split_csv(raw)) {
    const std::string want = to_lower(tok);
    bool found = false;
    for (const auto& sz : kAllSizes) {
      if (to_lower(sz.name) == want) {
        out.push_back(sz);
        found = true;
        break;
      }
    }
    if (!found) {
      throw std::runtime_error("unknown JACCL_BENCH_SIZES entry: " + tok);
    }
  }
  if (out.empty()) {
    throw std::runtime_error("JACCL_BENCH_SIZES produced empty set");
  }
  return out;
}

std::vector<BenchDType> parse_dtypes(const std::string& raw) {
  if (raw.empty()) {
    return std::vector<BenchDType>(std::begin(kAllDTypes), std::end(kAllDTypes));
  }
  std::vector<BenchDType> out;
  for (const std::string& tok : split_csv(raw)) {
    const std::string want = to_lower(tok);
    bool found = false;
    for (const auto& dt : kAllDTypes) {
      if (to_lower(dt.name) == want) {
        out.push_back(dt);
        found = true;
        break;
      }
    }
    if (!found) {
      throw std::runtime_error("unknown JACCL_BENCH_DTYPES entry: " + tok);
    }
  }
  if (out.empty()) {
    throw std::runtime_error("JACCL_BENCH_DTYPES produced empty set");
  }
  return out;
}

const char* bench_op_title(const std::string& op) {
  if (op == "allmax") {
    return "AllMax";
  }
  if (op == "allmin") {
    return "AllMin";
  }
  if (op == "allgather") {
    return "AllGather";
  }
  return "AllSum";
}

struct AlignedBuffer {
  void* ptr = nullptr;
  std::size_t size = 0;

  AlignedBuffer(std::size_t bytes, std::size_t align = 64) : size(bytes) {
    std::size_t alloc_size = ((bytes + align - 1) / align) * align;
    if (alloc_size == 0) {
      alloc_size = align;
    }
    ptr = std::aligned_alloc(align, alloc_size);
    if (!ptr) {
      throw std::bad_alloc();
    }
    std::memset(ptr, 0, bytes);
  }
  ~AlignedBuffer() {
    std::free(ptr);
  }
  AlignedBuffer(const AlignedBuffer&) = delete;
  AlignedBuffer& operator=(const AlignedBuffer&) = delete;
};

template <typename T>
void fill_typed(void* buf, std::size_t bytes, float val) {
  T* p = static_cast<T*>(buf);
  const std::size_t count = bytes / sizeof(T);
  const T encoded = static_cast<T>(val);
  std::fill(p, p + count, encoded);
}

void fill_buffer(void* buf, std::size_t bytes, jaccl::Dtype dtype, float val) {
  switch (dtype) {
    case jaccl::Float32:
      fill_typed<float>(buf, bytes, val);
      break;
    case jaccl::BFloat16:
      fill_typed<jaccl::bfloat16_t>(buf, bytes, val);
      break;
    case jaccl::Float16:
      fill_typed<jaccl::float16_t>(buf, bytes, val);
      break;
    default:
      throw std::runtime_error("unsupported dtype");
  }
}

template <typename T>
T expected_reduce_val(const std::string& op, int ranks) {
  if (op == "allmax") {
    return static_cast<T>(static_cast<float>(ranks) + 0.25f);
  }
  if (op == "allmin") {
    return static_cast<T>(1.25f);
  }
  T acc = static_cast<T>(0.0f);
  for (int r = 0; r < ranks; ++r) {
    acc = acc + static_cast<T>(static_cast<float>(r + 1) + 0.25f);
  }
  return acc;
}

template <typename T>
void verify_uniform_typed(const void* buf, std::size_t bytes, T want, const char* label) {
  const T* p = static_cast<const T*>(buf);
  const std::size_t count = bytes / sizeof(T);
  for (std::size_t i = 0; i < count; ++i) {
    if (std::memcmp(&p[i], &want, sizeof(T)) != 0) {
      std::ostringstream oss;
      oss << label << " mismatch at elem " << i
          << ": got=" << static_cast<float>(p[i])
          << " want=" << static_cast<float>(want);
      throw std::runtime_error(oss.str());
    }
  }
}

void verify_dst(
    const std::string& op,
    const void* dst,
    std::size_t payload_bytes,
    jaccl::Dtype dtype,
    int ranks) {
  if (op == "allgather") {
    const auto* base = static_cast<const std::uint8_t*>(dst);
    for (int r = 0; r < ranks; ++r) {
      const float want = static_cast<float>(r + 1) + 0.25f;
      const void* seg = base + static_cast<std::size_t>(r) * payload_bytes;
      switch (dtype) {
        case jaccl::Float32:
          verify_uniform_typed<float>(seg, payload_bytes, want, "allgather/float32");
          break;
        case jaccl::BFloat16:
          verify_uniform_typed<jaccl::bfloat16_t>(
              seg, payload_bytes, static_cast<jaccl::bfloat16_t>(want), "allgather/bfloat16");
          break;
        case jaccl::Float16:
          verify_uniform_typed<jaccl::float16_t>(
              seg, payload_bytes, static_cast<jaccl::float16_t>(want), "allgather/float16");
          break;
        default:
          throw std::runtime_error("unsupported dtype");
      }
    }
    return;
  }

  switch (dtype) {
    case jaccl::Float32:
      verify_uniform_typed<float>(
          dst, payload_bytes, expected_reduce_val<float>(op, ranks), "float32");
      break;
    case jaccl::BFloat16:
      verify_uniform_typed<jaccl::bfloat16_t>(
          dst, payload_bytes, expected_reduce_val<jaccl::bfloat16_t>(op, ranks), "bfloat16");
      break;
    case jaccl::Float16:
      verify_uniform_typed<jaccl::float16_t>(
          dst, payload_bytes, expected_reduce_val<jaccl::float16_t>(op, ranks), "float16");
      break;
    default:
      throw std::runtime_error("unsupported dtype");
  }
}

void run_collective(
    jaccl::Group& group,
    const std::string& op,
    const void* src,
    void* dst,
    std::size_t payload_bytes,
    jaccl::Dtype dtype) {
  if (op == "allsum") {
    group.all_sum(src, dst, payload_bytes, dtype);
  } else if (op == "allmax") {
    group.all_max(src, dst, payload_bytes, dtype);
  } else if (op == "allmin") {
    group.all_min(src, dst, payload_bytes, dtype);
  } else if (op == "allgather") {
    group.all_gather(src, dst, payload_bytes);
  } else {
    throw std::runtime_error("unsupported JACCL_BENCH_OP: " + op);
  }
}

// Identical integer index estimator to Go wire_bench_test.go:
// idx = min(N-1, (N * p) / 100)
std::int64_t percentile_ns(const std::vector<std::int64_t>& sorted, int p) {
  const std::size_t n = sorted.size();
  if (n == 0) {
    return 0;
  }
  std::size_t idx = (n * static_cast<std::size_t>(p)) / 100;
  if (idx >= n) {
    idx = n - 1;
  }
  return sorted[idx];
}

int detect_procs() {
  int p = env_positive_int("GOMAXPROCS");
  if (p > 0) {
    return p;
  }
  unsigned int hc = std::thread::hardware_concurrency();
  return hc > 0 ? static_cast<int>(hc) : 1;
}

} // namespace

int main() {
  try {
#ifdef __APPLE__
    if (to_lower(env_string("JACCL_BENCH_QOS")) == "user_interactive") {
      pthread_set_qos_class_self_np(QOS_CLASS_USER_INTERACTIVE, 0);
    }
#endif
    std::string op = to_lower(env_string("JACCL_BENCH_OP"));
    if (op.empty()) {
      op = "allsum";
    }
    std::string topo = to_lower(env_string("JACCL_BENCH_TOPO"));
    if (topo.empty()) {
      topo = (env_string("JACCL_RING") == "1" || env_string("MLX_JACCL_RING") == "1")
          ? "ring"
          : "mesh";
    } else if (topo != "ring") {
      topo = "mesh";
    }

    const auto sizes = parse_sizes(env_string("JACCL_BENCH_SIZES"));
    const auto dtypes = parse_dtypes(env_string("JACCL_BENCH_DTYPES"));
    const int iter_override = env_positive_int("JACCL_BENCH_ITERS", "JACCL_WIRE_BENCH_ITERS");
    const int warmup_override = env_positive_int("JACCL_BENCH_WARMUP");

    jaccl::Config cfg = jaccl::Config::from_env();
    if (topo == "ring") {
      cfg.prefer_ring(true);
    }
    std::shared_ptr<jaccl::Group> group = jaccl::init(cfg, /* strict= */ true);
    const int rank = group->rank();
    const int ranks = group->size();
    if (ranks < 2 || rank < 0 || rank >= ranks) {
      std::fprintf(stderr, "upstream_wire_bench requires valid ranks (rank=%d size=%d)\n", rank, ranks);
      return 2;
    }

    const int procs = detect_procs();
    if (rank == 0) {
      std::printf("goos: darwin\ngoarch: arm64\npkg: github.com/tmc/apple/x/jaccl\n");
      std::fflush(stdout);
    }

    // Untimed throwaway pre-sweep (64 KiB float32 x 500 ops) so neither CPU DVFS
    // nor the Thunderbolt RDMA link starts the first timed cell cold.
    {
      constexpr std::size_t kPreBytes = 64u << 10;
      constexpr int kPreIters = 500;
      AlignedBuffer pre_src(kPreBytes, 64);
      AlignedBuffer pre_dst(kPreBytes, 64);
      fill_buffer(pre_src.ptr, kPreBytes, jaccl::Float32, static_cast<float>(rank + 1) + 0.25f);
      for (int i = 0; i < kPreIters; ++i) {
        run_collective(*group, "allsum", pre_src.ptr, pre_dst.ptr, kPreBytes, jaccl::Float32);
      }
      group->barrier();
    }

    for (const auto& dt : dtypes) {
      for (const auto& sz : sizes) {
        const int iters = iter_override > 0 ? iter_override : sz.iters;
        const int warmup = warmup_override > 0 ? warmup_override : sz.warmup;

        AlignedBuffer src(sz.bytes, 64);
        const std::size_t dst_bytes =
            (op == "allgather") ? sz.bytes * static_cast<std::size_t>(ranks) : sz.bytes;
        AlignedBuffer dst(dst_bytes, 64);
        fill_buffer(src.ptr, sz.bytes, dt.dtype, static_cast<float>(rank + 1) + 0.25f);

        // Warmup and pre-barrier stay strictly outside timing.
        for (int w = 0; w < warmup; ++w) {
          run_collective(*group, op, src.ptr, dst.ptr, sz.bytes, dt.dtype);
        }
        group->barrier();

        std::vector<std::int64_t> samples(static_cast<std::size_t>(iters));
        for (int i = 0; i < iters; ++i) {
          const auto t0 = std::chrono::steady_clock::now();
          run_collective(*group, op, src.ptr, dst.ptr, sz.bytes, dt.dtype);
          const auto t1 = std::chrono::steady_clock::now();
          samples[static_cast<std::size_t>(i)] =
              std::chrono::duration_cast<std::chrono::nanoseconds>(t1 - t0).count();
        }

        // Post-barrier and verification stay outside timing.
        group->barrier();
        verify_dst(op, dst.ptr, sz.bytes, dt.dtype, ranks);

        std::int64_t sum_ns = 0;
        for (std::int64_t ns : samples) {
          sum_ns += ns;
        }
        const std::int64_t mean_ns = sum_ns / static_cast<std::int64_t>(iters);
        std::vector<std::int64_t> sorted = samples;
        std::sort(sorted.begin(), sorted.end());
        const std::int64_t p50_ns = percentile_ns(sorted, 50);
        const std::int64_t p95_ns = percentile_ns(sorted, 95);
        const std::int64_t p99_ns = percentile_ns(sorted, 99);
        const std::int64_t max_ns = sorted.back();

        double busbw = 0.0;
        if (p50_ns > 0 && ranks >= 2) {
          const double p50_sec = static_cast<double>(p50_ns) / 1e9;
          const double algbw = static_cast<double>(sz.bytes) / p50_sec;
          busbw = algbw * (2.0 * static_cast<double>(ranks - 1) / static_cast<double>(ranks)) / 1e9;
        }

        if (rank == 0) {
          std::printf(
              "BenchmarkWire%s/topo=%s/dtype=%s/size=%s/ranks=%d-%d %d %lld ns/op %lld p50-ns/op %lld p95-ns/op %lld p99-ns/op %lld max-ns/op %.3f busbw-GB/s 0.00 allocs/op\n",
              bench_op_title(op),
              topo.c_str(),
              dt.name,
              sz.name,
              ranks,
              procs,
              iters,
              static_cast<long long>(mean_ns),
              static_cast<long long>(p50_ns),
              static_cast<long long>(p95_ns),
              static_cast<long long>(p99_ns),
              static_cast<long long>(max_ns),
              busbw);
          std::fflush(stdout);
        }
      }
    }

    group.reset();
    return 0;
  } catch (const std::exception& err) {
    std::fprintf(stderr, "upstream_wire_bench: %s\n", err.what());
    return 1;
  }
}
