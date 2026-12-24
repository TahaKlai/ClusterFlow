# Measurements

Windows amd64, AMD Ryzen 5 5600H, 12 logical processors, Go 1.27.5. One local run of `go test '-bench=.' ./...` measured **891,117 ns/op** over 1,262 iterations of BenchmarkSquares with 2,000,000 integers. This sequential kernel excludes networking and scheduling. Background load and CPU frequency were uncontrolled. No distributed speedup claim follows.

## Worker-loss demonstration

Two individual Windows observations on the same laptop, each with three local worker processes and one partition of 2,000,000 integers.

| Build | Kill to observed verified result |
|---|---:|
| 082146b before persistence | 2,564 ms |
| a64710c with SQLite | 2,604 ms |

Run ./scripts/recovery.ps1. Each worker repeats the full arithmetic kernel 1,800 times per assignment to create a measurable interruption window. It signals computing after the first pass and deliberately sends the final result twice. The script kills only its assigned child, then checks heartbeat expiry, a different PID on attempt two, one acceptance and an increased rejection counter. A sequential PowerShell loop independently confirms 2666668666667000000.

The stopwatch includes termination, remaining heartbeat grace, backoff, recomputation and polling. It excludes the sequential check. Heartbeats every 200 ms, expiry 1,200 ms, initial backoff 100 ms, lease 15 s, deadline 45 s. These are demonstrations, insufficient to estimate persistence overhead or a latency distribution.

## Planned study

Compare sequential and local parallel baselines with round robin, weighted round robin, least loaded and resource-aware scheduling on 1, 2, 4 and 8 processes on one host. Replay identical seeded inputs with fixed worker capacities. Warm up once and repeat ten times per configuration. Record hardware, seed, process limits and failures.

Throughput = verified jobs / elapsed seconds. Measure submission-to-verification mean and nearest-rank p50, p95 and p99. Speedup = sequential time / distributed time. Efficiency = speedup / slots. Utilization = busy slot-seconds / available slot-seconds. Sample process CPU and resident memory. Measure recovery from injected worker loss to verified replacement result. Publish raw CSV and JSON with future comparisons.
