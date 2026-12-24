<img src="frontend/public/logo.svg" width="76" alt="ClusterFlow">

# ClusterFlow

[![Go CI](https://github.com/TahaKlai/ClusterFlow/actions/workflows/go.yml/badge.svg)](https://github.com/TahaKlai/ClusterFlow/actions/workflows/go.yml)
![Go](https://img.shields.io/badge/Go-1.27.5-007d9c)
![Transport](https://img.shields.io/badge/gRPC-Protobuf-254765)

ClusterFlow distributes numerical jobs across independent Go worker processes. A React console shows slot utilization, placement decisions and heartbeat recovery. SQLite preserves assignment history and accepted partitions across coordinator restarts.

## Watch distributed rendering

![A verified 512-pixel Mandelbrot image computed by three workers](docs/images/mandelbrot.jpg)

Start the console below. Open **Workload Laboratory**, choose **Mandelbrot renderer** and run the workload. Every square is computed by a worker. The colored labels show which worker returned each tile. Enable pacing and confirm **Interrupt tile 1** during the eight-second window to disconnect that worker's stream. A retry mark identifies recomputed tiles. Disable pacing when comparing render times. [View a recovered image](docs/images/tile-recovery.jpg).

## Scheduling research

Compare Round Robin, smooth Weighted Round Robin, Least Loaded and Resource-Aware placement in **Scheduling Strategies**. Priority mode orders jobs with aging and uses Least Loaded placement. **Research Laboratory** launches a separate local pool, supports cancellation and exports CSV or JSON. The published dataset contains 955 timed batches of 24 verified jobs across 41 conditions on a single laptop.

| Four workers, five slots | Lowest distributed median | Serial batch | Distributed batch |
|---|---|---:|---:|
| Uniform matrix products | Round Robin | 261.60 ms | 76.44 ms |
| Mixed kernels | Least Loaded | 83.77 ms | 28.60 ms |
| Uneven matrix dimensions | Weighted Round Robin | 113.70 ms | 35.46 ms |

For small tasks with one worker, sequential execution was faster. In the priority comparison on five slots, mean urgent-job latency fell from 9.66 to 2.79 ms at the median across runs, with a 1 ms increase in batch completion time. Near-ties and changes in ranking make a single default winner hard to justify.

[Study and reproduction commands](BENCHMARKS.md) · [All conditions](benchmarks/conditions.md) · [Scheduling controls](docs/images/scheduling.jpg) · [Research Laboratory](docs/images/research.jpg)

![Measured throughput, latency distribution and utilization](docs/images/scaling.jpg)

## Live dashboard

![Overview with measured task throughput and three connected workers](docs/images/overview.jpg)

### Start on Windows

Install Go 1.27.5, PowerShell 7 and Node.js 22.20 or compatible newer LTS with npm. From a checkout of this repository run

```powershell
./scripts/start.ps1
```

The first run installs the locked frontend dependencies. The script builds the production React application, starts a coordinator and three workers, then checks the workers against its child process handles. Open [the local console](http://127.0.0.1:50880/) and enter the pairing code printed in that terminal. Keep the terminal open. Use Ctrl+C there or run `./scripts/stop.ps1` from the project directory. The launcher owns its children and stores history in `bin/dashboard.db`.

### Demonstrate a failure

1. In **Fault Tolerance**, start a demonstration with an empty queue and at least two idle workers.
2. Once the assignment appears, choose **Interrupt worker** within 20 seconds and confirm.
3. Watch the heartbeat expire and the task move to a different worker. Check the timeline, attempt count and verified sum.

The browser interrupts the first demonstration stream only. No endpoint accepts an OS process ID. The worker computes a real sum and deliberately holds its first reply for 20 seconds to allow manual intervention. The replacement holds its reply for one second so the reassignment is visible. The captured run took 2,566 ms from injection to completion, including that delay. The separate PowerShell recovery script below tests actual process loss.

![Controlled disconnection and recovery timeline](docs/images/recovery.jpg)

<details>
<summary>Explore topology, tasks and worker inspection</summary>

![Interactive cluster topology](docs/images/topology.jpg)
![Task manager showing verified jobs](docs/images/tasks.jpg)
![Worker inspection panel](docs/images/worker.jpg)

</details>

React and TypeScript render the console. React Flow displays assignments and results, Recharts plots accepted partitions per second, and TanStack Query reconciles REST snapshots with WebSocket events. Task counts cover active and recent jobs. SQLite history is paginated separately. Offline workers reflect disconnects observed by the current console. The throughput window covers up to 60 full seconds since coordinator startup. Success rate excludes canceled and unfinished partitions.

### Browser checks

With ports 50551 and 50880 free and Chrome installed, run the following in PowerShell from the root. Tests launch isolated clusters with temporary databases. Set CF_SCREENSHOTS to 1 to refresh the original console screenshots or CF_PHASE6 to 1 for the research and rendering captures.

```powershell
npm --prefix frontend ci
npm --prefix frontend run lint
npm --prefix frontend run build
New-Item -ItemType Directory -Force bin
go build -o bin/ ./cmd/...
npm --prefix frontend test
```

## Run the command-line experiment

Install Go 1.27.5 and PowerShell 7. Generated Go bindings are committed. From a terminal with Git available, run

```powershell
git clone https://github.com/TahaKlai/ClusterFlow.git
cd ClusterFlow
./scripts/demo.ps1 -KeepRunning
```

The script builds the project executables, starts one coordinator and three workers, compares their process IDs with the registry and checks the sum of squares from 1 through 2,000,000. Expect **2666668666667000000** and **Verified = true**. Press Enter to stop those four processes. Omit `-KeepRunning` for a one-shot check.

## Failure demonstrations

Run separately with the previous cluster stopped.

```powershell
./scripts/recovery.ps1
./scripts/recovery.ps1 -RestartCoordinator
```

The first command kills an active child worker and verifies heartbeat recovery, duplicate rejection and the sequential result. The second restarts the coordinator during execution and checks that the original job completes on attempt two.

## API

The scripts generate temporary keys by default. For interactive access, set CF_API_TOKEN to the same private random value in both terminals before launching the demo. From the second PowerShell terminal run

```powershell
$headers = @{ Authorization = "Bearer $env:CF_API_TOKEN" }
Invoke-RestMethod -Headers $headers http://127.0.0.1:50880/workers
Invoke-RestMethod -Headers $headers -Method Post 'http://127.0.0.1:50880/squares?n=10001&parts=3'
```

GET /workers returns ID, PID, capacity and busy state. POST /squares accepts an empty body with 1 ≤ parts ≤ min(n, 32) and n ≤ 2,000,000. Responses include inclusive ranges and integer sums in partition order. Preserve 64-bit integers when parsing JSON. Invalid inputs return 400, insufficient slots 503, broken assignments 502 and deadline expiry 504.

## Design

```mermaid
flowchart LR
    CLI -->|HTTP| C[Coordinator]
    C <-->|gRPC stream| A[Worker A]
    C <-->|gRPC stream| B[Worker B]
    C <-->|gRPC stream| D[Worker C]
```

Go provides lightweight concurrent stream handlers. Protobuf makes registration and results explicit. Round robin scans at most W workers per placement and skips workers without a free slot. It suits equal-capacity workers but ignores differences in processor speed.

Both listeners bind to IPv4 loopback. Workers and API clients authenticate separately over plaintext local connections. Read the [API and configuration guide](API.md) for asynchronous jobs, history and WebSocket events. Keep ports 50551 and 50880 private. See [architecture](ARCHITECTURE.md), [measurements](BENCHMARKS.md) and [roadmap](ROADMAP.md).

## Verify

```powershell
go fmt ./...
go vet ./...
go test ./...
go test -race ./...
go test '-bench=.' ./...
./scripts/demo.ps1
```

Race detection requires a supported cgo toolchain. The Linux workflow includes this check. Network tests exercise real TCP streams within a test process. The demo separately checks independent OS processes.

Built by [Taha Klai](https://github.com/TahaKlai).
