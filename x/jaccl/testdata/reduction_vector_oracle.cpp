// reduction_vector_oracle reads reduction cases from stdin and writes the
// upstream JACCL SumOp/MaxOp/MinOp results to stdout.
//
// The first output byte is 1 when SumOp<bfloat16_t> uses the native __bf16
// path and 0 when it uses the portable fallback.
//
// Each input case is a dtype byte, an op byte (0=Sum, 1=Max, 2=Min), a
// rank-count byte, a little-endian uint32 element count, and then rank-count
// blocks of element-count values. For each case the oracle writes two blocks:
// rank 0 reduced in place with rank 1, and the rank-major reduction of all
// ranks computed as out = op(r0, r1) followed by out = op(out, rk) for each
// later rank.

#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <vector>

#include "jaccl/group.h"
#include "jaccl/reduction_ops.h"

namespace {

enum : std::uint8_t {
  kUInt8 = 0,
  kInt8 = 1,
  kFloat16 = 2,
  kBFloat16 = 3,
  kFloat32 = 4,
  kComplex64 = 5,
  kInt32 = 6,
  kUInt32 = 7,
  kInt64 = 8,
  kUInt64 = 9,
};

enum : std::uint8_t {
  kSum = 0,
  kMax = 1,
  kMin = 2,
};

bool read_exact(void* data, std::size_t n) {
  return std::fread(data, 1, n, stdin) == n;
}

void write_exact(const void* data, std::size_t n) {
  if (std::fwrite(data, 1, n, stdout) != n) {
    std::perror("write");
    std::exit(1);
  }
}

// Blocks are raw bytes reinterpreted as T, because bfloat16_t has no
// default constructor. operator new storage is aligned for every T here.
template <typename T, template <typename> class Op>
void run_op(std::uint8_t ranks, std::uint32_t n) {
  std::size_t size = std::size_t{n} * sizeof(T);
  std::vector<std::vector<std::uint8_t>> data(
      ranks, std::vector<std::uint8_t>(size));
  for (auto& block : data) {
    if (size != 0 && !read_exact(block.data(), size)) {
      std::fprintf(stderr, "short case input\n");
      std::exit(1);
    }
  }
  auto at = [](std::vector<std::uint8_t>& block) {
    return reinterpret_cast<T*>(block.data());
  };

  std::vector<std::uint8_t> inplace = data[0];
  Op<T>{}(at(data[1]), at(inplace), n);

  std::vector<std::uint8_t> rank_major(size);
  Op<T>{}(at(data[0]), at(data[1]), at(rank_major), n);
  for (std::uint8_t rank = 2; rank < ranks; rank++) {
    Op<T>{}(at(data[rank]), at(rank_major), n);
  }

  write_exact(inplace.data(), size);
  write_exact(rank_major.data(), size);
}

template <typename T>
void run(std::uint8_t op, std::uint8_t ranks, std::uint32_t n) {
  switch (op) {
    case kSum:
      run_op<T, jaccl::SumOp>(ranks, n);
      break;
    case kMax:
      run_op<T, jaccl::MaxOp>(ranks, n);
      break;
    case kMin:
      run_op<T, jaccl::MinOp>(ranks, n);
      break;
    default:
      std::fprintf(stderr, "unknown op %u\n", op);
      std::exit(1);
  }
}

} // namespace

int main() {
  std::uint8_t native_bf16 = jaccl::has_native_bf16_support() ? 1 : 0;
  write_exact(&native_bf16, 1);
  for (;;) {
    std::uint8_t header[7];
    std::size_t got = std::fread(header, 1, sizeof(header), stdin);
    if (got == 0) {
      break;
    }
    if (got != sizeof(header)) {
      std::fprintf(stderr, "short case header\n");
      return 1;
    }
    std::uint8_t dtype = header[0];
    std::uint8_t op = header[1];
    std::uint8_t ranks = header[2];
    std::uint32_t n;
    std::memcpy(&n, header + 3, sizeof(n));
    if (ranks < 2) {
      std::fprintf(stderr, "ranks %u < 2\n", ranks);
      return 1;
    }
    switch (dtype) {
      case kUInt8:
        run<std::uint8_t>(op, ranks, n);
        break;
      case kInt8:
        run<std::int8_t>(op, ranks, n);
        break;
      case kFloat16:
        run<jaccl::float16_t>(op, ranks, n);
        break;
      case kBFloat16:
        run<jaccl::bfloat16_t>(op, ranks, n);
        break;
      case kFloat32:
        run<float>(op, ranks, n);
        break;
      case kComplex64:
        run<jaccl::complex64_t>(op, ranks, n);
        break;
      case kInt32:
        run<std::int32_t>(op, ranks, n);
        break;
      case kUInt32:
        run<std::uint32_t>(op, ranks, n);
        break;
      case kInt64:
        run<std::int64_t>(op, ranks, n);
        break;
      case kUInt64:
        run<std::uint64_t>(op, ranks, n);
        break;
      default:
        std::fprintf(stderr, "unknown dtype %u\n", dtype);
        return 1;
    }
  }
  return 0;
}
