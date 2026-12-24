# Scheduling on a single host

**How do scheduling strategies influence throughput, latency, distribution and recovery when worker capacities differ?**

This engineering study uses independent Go processes on one laptop. They share processors, memory, cooling and the loopback network. These measurements cannot predict performance across physical machines. This is a reproducible project report with no peer review.

[All 41 conditions with variability](benchmarks/conditions.md) · [955 batch records](benchmarks/runs.json) · [191 aggregate rows](benchmarks/summary.csv) · [Experiment code](internal/research/study.go)

![Measured speedup for equal-capacity processes](benchmarks/scaling.svg)

### Research summary

I evaluated four placement policies and a separate priority queue using reproducible, verified jobs. Task size and available parallelism usually mattered more than placement. With one worker the median Monte Carlo batch took 5.02 ms under Round Robin versus 1.55 ms sequentially. With eight workers and ten slots, Least Loaded reached 4.80× median paired speedup on matrix multiplication. The best placement changed with the input distribution. Prioritizing urgent jobs improved their response time at a small cost to overall completion time in the four-worker varied profile.

## Hypotheses and controls

1. For small kernels, stream transport, serialization and queue management can cost more than parallelism saves.
2. Capacity weighting or measured rates should help heterogeneous workers when the coordinator has a choice of eligible workers. A saturated pool may offer only one available slot.
3. Prioritization should improve urgent response time. Heartbeat expiry should account for most of the recovery interval.

### Environment

Windows amd64, AMD Ryzen 5 5600H, 12 logical processors, approximately 19.9 GiB RAM, Go 1.27.5. About 1.94 GiB RAM was free immediately before the full run. One cluster ran at a time. Workers used GOMAXPROCS equal to their slot counts. No containers. Elapsed intervals use QueryPerformanceCounter on Windows and Go monotonic time on other systems. UTC offsets and wall-clock timestamps are excluded from interval calculations.

A separate four-worker varied matrix run sampled the study process and its direct worker children ten times. Across about 1.34 s, these processes consumed 6.34 CPU-seconds, equivalent to 4.74 logical cores on average. The maximum sampled sum of working sets was 110.48 MiB. Shared pages may count more than once. This is one aggregate observation, not a per-algorithm comparison or a memory high-water mark. Reproduce with `./scripts/sample-resources.ps1` after building.

### Reproduction

Run from the repository root using PowerShell 7 with Go on PATH. If using the local SDK, first run `$env:PATH = "$PWD\.tools\go\bin;$env:PATH"`. Keep output in bin to preserve the published data. The large command below runs the full study.

```powershell
New-Item -ItemType Directory -Force bin
go build -o bin/ ./cmd/...
./bin/study.exe -workers 2 -profiles varied -cases small,large -reps 2 > bin/pilot.json
./bin/study.exe -workers 1,2,4,8 -profiles equal,varied -cases small,large,mixed,uneven,priority,failure -reps 5 > bin/repeat.json
node scripts/report.mjs
```

The last command checks the committed JSON and regenerates its CSV, condition tables and chart. To analyze a fresh full run use `node scripts/report.mjs bin/repeat.json` in a separate checkout because this overwrites the generated summaries. On Linux use ./bin/study. The worker executable must be its sibling. In the UI, Research Laboratory starts a separate pool on a dynamic loopback port. Its experiments are independent of the live dashboard cluster.

The pilot took approximately 0.24 s for small jobs and 2.06 s for large ones including setup and warm-ups. The full study took about 2½ minutes here. Go timing and software versions can change the results. The original data was collected before the later parent-pipe cleanup and presentation-mode changes. The benchmark does not enable presentation pacing.

## Experimental design

Each batch submits 24 independent jobs at a common barrier. Job i uses seed 42 + i, starting at zero. Each reported condition includes one discarded warm-up per mode and five timed batches per mode. The serial baseline runs first, and distributed modes rotate their starting position each repetition. The policy cursor and credits reset between batches. Per-workload resource estimates carry over within an ordinary scenario and pool. Failure trials use fresh processes, so their measurements begin cold.

Each worker has one slot in the equal profile. The varied profile repeats [1, 2, 1, 1] in registration order. Two, four and eight workers thus supply three, five and ten slots. Weight equals capacity here. A one-worker varied profile is redundant and recovery needs a spare. The runs comprise 205 sequential and 750 distributed batches, or 22,920 timed jobs including serial baselines. Ordinary batches have no artificial delay.

| Scenario | Inputs per job | Purpose |
|---|---|---|
| Small | 20,000 deterministic Monte Carlo points | Dispatch overhead |
| Large | Dense 128 × 128 integer product | Compute-intensive work |
| Mixed | Cycle large, small, 16,384-value sort, 500,000 midpoint intervals | Different kernels |
| Uneven | Matrix sides 40, 56, 152, 80, 96, 48, repeated | Unequal task times |
| Priority | Mixed with every fourth job marked priority 5 | Compare FIFO and aging with identical Least Loaded placement |
| Failure | Mixed, disconnect the worker processing the first matrix result | Retry and detection under real stream loss |

These published cases deliberately use **one partition per job** so the scheduler sees 24 independently placeable tasks. The application also partitions individual jobs. The optional Mandelbrot study uses 16 tiles per job. The headless runner uses the same coordinator and authenticated streaming protocol, with in-memory state to isolate scheduling. Timed parallel execution includes admission, placement, transport, computation, aggregation and comparison with an already computed serial reference. Pool startup, database writes, REST requests and browser rendering are outside the timed interval. The normal application separately recomputes its reference for each numerical job.

In the failure scenario the first task computes a result and deliberately holds its reply. Its started event triggers a real gRPC interruption before acceptance. The coordinator uses 75 ms heartbeats, 450 ms silence expiry and 50 ms initial backoff. The replacement returns without a deliberate hold. Additional outstanding slots on the interrupted worker also expire. Failure scenarios measure the cost of losing that assignment, including the selected worker's other work. The sequential control experiences no interruption. This differs from the browser's paced demonstration and the separate process-kill experiment.

## Metrics

- Throughput = 24 verified jobs / batch seconds. Latency starts at common batch submission and ends at completion. Serial job latency includes the preceding serial jobs. Initial queue time ends at first assignment. Pick overhead measures successful candidate construction and placement, excluding queue sort, locks, dispatch and failed scans.
- Speedup = baseline time / parallel time for corresponding repetition numbers. Efficiency = speedup / configured processing slots. Report the median of paired ratios. A ratio of median times can differ.
- Slot utilization = summed reservation durations / (configured slots × elapsed time). This includes transport and interrupted reservations until expiry. The denominator retains lost slots. It differs from CPU utilization.
- For worker i let xᵢ = accepted partitions / configured capacity. Jain’s index = (Σxᵢ)² / (W × Σxᵢ²). One is equal normalized counts. Counts do not measure the cost of heterogeneous kernels.
- Detection spans injection to heartbeat expiry. Recovery spans injection to verified completion of the affected job. Batch completion may occur later. HighMS is the mean latency of the six urgent jobs within a priority batch.
- The tables report median elapsed time ± median absolute deviation (MAD). Mean and nearest-rank P50, P95 and P99 pool 120 job observations per condition and mode. P99 is descriptive and sensitive to one or two jobs. Runs share resources and observations are correlated. The dashboard hides P99 below 100 samples. Zero in a raw field that cannot apply, such as serial worker fairness, means unavailable.
- RR, WRR, LL and RA denote Round Robin, smooth Weighted Round Robin, Least Loaded and Resource-Aware. [Policy definitions and complexity](ARCHITECTURE.md) describe scoring and queue order.

## Results

### Four varied workers, five slots

| Scenario | Serial ms | RR ms | WRR ms | LL ms | RA ms | Lowest distributed median |
|---|---:|---:|---:|---:|---:|---|
| Small | 1.61 | 1.59 | 1.58 | 1.52 | 1.60 | LL |
| Large | 261.60 | 76.44 | 86.30 | 85.73 | 81.31 | RR |
| Mixed | 83.77 | 28.81 | 31.18 | 28.60 | 29.00 | LL |
| Uneven | 113.70 | 39.18 | 35.46 | 39.24 | 36.62 | WRR |
| Controlled loss | 82.21 clean | 490.31 | 510.60 | 490.70 | 503.02 | RR |

![Throughput, latency and utilization in the research dashboard](docs/images/scaling.jpg)

### Interpretation across the full matrix

- **Small.** Sequential won for one and two processes and four equal workers. With eight equal workers LL needed 1.01 ms, versus 1.55 ms sequentially. At four varied workers the difference between LL and WRR was only 0.05 ms, comparable to LL's 0.06 ms MAD. The transport overhead is visible even when arithmetic is cheap.
- **Large.** RR delivered 313.99 jobs/s and 3.42× paired speedup with four varied workers. All four policies had 0.992 median normalized fairness. There is little evidence for a fairness explanation of that gap. With eight equal workers RA led at 63.12 ms, while with ten slots LL reached 54.65 ms, 439.15 jobs/s and 48% efficiency. RA's 54.81 ms in the latter case is too close to claim superiority for LL. Larger kernels amortize dispatch, while CPU contention limits scaling.
- **Mixed.** LL and RR differed by 0.20 ms at four varied workers, well within run variability. WRR led at two and eight varied workers and eight equal workers. The varying kernel types reduce the value of past timings. At four varied workers RA recorded 0.843 normalized fairness versus RR's 0.912. A higher assignment rate for faster operations can lower count fairness.
- **Uneven.** WRR recorded the lowest median in each varied configuration. At four varied workers its utilization was 82.7% versus RR's 78.0%. This is consistent with better use of the extra slot, although matrix cost also depends strongly on size. LL led at four and eight equal workers. Scores based on rows per second cannot completely capture cubic cost.
- **Priority.** Keeping LL placement fixed at four varied workers, priority reduced median batch-mean urgent latency from 9.66 to 2.79 ms, while batch completion rose from 26.92 to 27.92 ms. Prioritization changed who waited. Jobs completed too quickly to measure the two-second aging increment. A deterministic test separately checks starvation prevention.
- **Failure.** At four varied workers RR had the shortest overall batch, but LL's affected-job recovery was 477.76 ms versus RR's 477.81 ms, effectively tied. WRR and RA initially select a two-slot worker here. Losing that stream can interrupt a second task and reduce surviving capacity. Their median P95 job latencies were 509.47 and 500.44 ms versus RR's 28.33 ms. Detection accounted for 406.13 ms of RR's recovery. Heartbeat phase and the chosen victim confound policy effects. See [every tested condition](benchmarks/conditions.md) and [aggregate metrics](benchmarks/summary.csv).

### Threats to validity and next experiments

A single eligible worker gives every policy the same placement choice. Differences at one worker reflect timing noise and policy cost. Equal-capacity workers have identical weights. Saturation can leave only one free slot even in a large pool. Five repetitions, a shared thermal budget, concurrent development activity, fixed registration order, serial-first timing, prior rate samples and OS scheduling all limit inference. The raw minimum is not a statistical finding.

In a separate unpaced 512 × 512 render with 180 iterations, the dashboard recorded **199.3 ms distributed versus 25.5 ms sequential**. SQLite snapshots, 16 result transfers and coordination made this small visual example slower. This single observation illustrates why a visual demonstration cannot establish speedup.

For a follow-up, randomize policy and victim order in balanced blocks, measure longer sustained queues, isolate transport and storage costs, collect per-process resource traces, and repeat across physical hosts with controlled bandwidth and independent CPU speeds. Test assignment fairness in units of estimated work as well as task counts.

## Earlier measurements

Windows amd64, AMD Ryzen 5 5600H, 12 logical processors, Go 1.27.5. One local run of `go test '-bench=.' ./...` measured **891,117 ns/op** over 1,262 iterations of BenchmarkSquares with 2,000,000 integers. This sequential kernel excludes networking and scheduling. Background load and CPU frequency were uncontrolled. No distributed speedup claim follows.

### Worker-loss demonstration

Two individual Windows observations on the same laptop, each with three local worker processes and one partition of 2,000,000 integers.

| Build | Kill to observed verified result |
|---|---:|
| 082146b before persistence | 2,564 ms |
| a64710c with SQLite | 2,604 ms |

Run ./scripts/recovery.ps1. Each worker repeats the full arithmetic kernel 1,800 times per assignment to create a measurable interruption window. It signals computing after the first pass and deliberately sends the final result twice. The script kills only its assigned child, then checks heartbeat expiry, a different PID on attempt two, one acceptance and an increased rejection counter. A sequential PowerShell loop independently confirms 2666668666667000000.

The stopwatch includes termination, remaining heartbeat grace, backoff, recomputation and polling. It excludes the sequential check. Heartbeats every 200 ms, expiry 1,200 ms, initial backoff 100 ms, lease 15 s, deadline 45 s. These are demonstrations, insufficient to estimate persistence overhead or a latency distribution.

## Checking the paired rankings

Run `node scripts/check-data.mjs` on the preserved raw rows. It checks 41 conditions, 191 groups of five distinct repetitions, 955 batches and 24 latency observations per batch. The six available kernels are described in [architecture](ARCHITECTURE.md). The experimental scenarios sample a subset of those kernels.

For the large matrix case with eight varied workers and ten slots, these are the corresponding batch times in milliseconds. Ratios use the serial time from the same repetition.

| Run | Serial | Resource-Aware | Least Loaded | Serial / RA | Serial / LL |
|---:|---:|---:|---:|---:|---:|
| 1 | 265.0102 | 53.8373 | 56.0706 | 4.9224 | 4.7264 |
| 2 | 262.3240 | 53.7010 | 54.6510 | 4.8849 | 4.8000 |
| 3 | 269.5025 | 59.5565 | 57.0508 | 4.5252 | 4.7239 |
| 4 | 271.8988 | 55.5658 | 53.0990 | 4.8933 | 5.1206 |
| 5 | 267.8886 | 54.8080 | 54.0826 | 4.8878 | 4.9533 |

The median RA ratio comes from run 5 and the median LL ratio comes from run 2. The latter has a faster serial baseline, so even a shorter LL time produces a smaller speedup. Taking the median after division preserves the pairing. Dividing two independent medians discards it. With a fixed batch of 24 jobs, throughput uses the same numerator every time. LL therefore leads on median throughput (439.15 jobs/s) and elapsed time (54.651 ms), while RA leads on median paired speedup (4.89× versus 4.80×). The 0.157 ms median time difference is smaller than either policy's median absolute deviation. Five runs on shared hardware provide little basis for choosing a universal winner.
