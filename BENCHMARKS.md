# Measurements

Windows amd64, AMD Ryzen 5 5600H, 12 logical processors, Go 1.27.5. One local run of `go test '-bench=.' ./...` measured **891,117 ns/op** over 1,262 iterations of BenchmarkSquares with 2,000,000 integers. This sequential kernel excludes networking and scheduling. Background load and CPU frequency were uncontrolled. No distributed speedup claim follows.

## Planned study

Compare sequential and local parallel baselines with round robin, weighted round robin, least loaded and resource-aware scheduling on 1, 2, 4 and 8 processes on one host. Replay identical seeded inputs with fixed worker capacities. Warm up once and repeat ten times per configuration. Record hardware, seed, process limits and failures.

Throughput = verified jobs / elapsed seconds. Measure submission-to-verification mean and nearest-rank p50, p95 and p99. Speedup = sequential time / distributed time. Efficiency = speedup / slots. Utilization = busy slot-seconds / available slot-seconds. Sample process CPU and resident memory. Measure recovery from injected worker loss to verified replacement result. Publish raw CSV and JSON with future comparisons.
