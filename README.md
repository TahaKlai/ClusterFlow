<img src="frontend/public/logo.svg" width="68" alt="ClusterFlow logo">

# ClusterFlow

[![Build and qualification](https://github.com/TahaKlai/ClusterFlow/actions/workflows/go.yml/badge.svg?branch=main)](https://github.com/TahaKlai/ClusterFlow/actions/workflows/go.yml)
[![Latest release](https://img.shields.io/github/v/release/TahaKlai/ClusterFlow)](https://github.com/TahaKlai/ClusterFlow/releases/latest)
![Go and gRPC](https://img.shields.io/badge/Go-gRPC-007d9c)
![React and TypeScript](https://img.shields.io/badge/React-TypeScript-315bb5)

**Watch a worker fail halfway through a calculation. Follow its unfinished work to another process and verify the answer.** ClusterFlow is a distributed computing lab with a Go coordinator, independent workers and an interactive React console.

[Watch the 73-second demo](https://github.com/TahaKlai/ClusterFlow/releases/download/v0.1.0/ClusterFlow.mp4) · [Windows x86_64](https://github.com/TahaKlai/ClusterFlow/releases/download/v0.1.0/ClusterFlow-v0.1.0-windows-x86_64.zip) · [Linux x86_64](https://github.com/TahaKlai/ClusterFlow/releases/download/v0.1.0/ClusterFlow-v0.1.0-linux-x86_64.zip) · [SHA-256](https://github.com/TahaKlai/ClusterFlow/releases/download/v0.1.0/SHA256SUMS)

![Live overview with three workers, topology and measured throughput](docs/images/overview.jpg)

## Try it locally

Install Node.js 22.20 or newer LTS. Verify and extract the unsigned package using the [quick start](QUICKSTART.md). From its root run

```sh
node scripts/cluster.mjs
```

Enter the single-use terminal code at [127.0.0.1:50880](http://127.0.0.1:50880/) within ten minutes. Ctrl+C stops the cluster. The launcher uses plaintext loopback and stores history in bin/dashboard.db.

For a **source build**, install Go 1.27.5 and npm as well. Clone and run the launcher for your platform.

```sh
git clone https://github.com/TahaKlai/ClusterFlow.git
cd ClusterFlow
sh scripts/start.sh
```

On Windows use PowerShell 7 and `./scripts/start.ps1` in place of the shell script. [Build, test and recovery commands](docs/OPERATIONS.md)

## Follow a computation

In **Workload Laboratory**, run Mandelbrot with presentation pacing. Interrupt tile 1 and watch the retry markers. The scheduler reassigns unfinished tiles, and the coordinator checks the assembled image against a sequential render. Disable pacing for timing comparisons.

| Interactive topology | Distributed Mandelbrot |
|---|---|
| ![Coordinator and worker links](docs/images/topology.jpg) | ![Verified image with tile owners](docs/images/mandelbrot.jpg) |
| **Fault recovery** | **Research laboratory** |
| ![Heartbeat and reassignment timeline](docs/images/recovery.jpg) | ![Recorded policy comparison](docs/images/research.jpg) |

The six workloads partition different kinds of data. Sum of squares splits integer ranges, matrix multiplication distributes rows, Monte Carlo π counts seeded samples, numerical integration combines midpoint sums, parallel sort merges sorted chunks and Mandelbrot assembles sixteen tiles.

## Architecture

```mermaid
flowchart LR
  UI[React + TypeScript] <-->|REST and WebSocket| C[Go coordinator]
  C <-->|Job snapshots| DB[(SQLite)]
  C <-->|gRPC| A[Worker 1]
  C <-->|gRPC| B[Worker 2]
  C <-->|gRPC| D[Worker 3]
```

The hard part is distinguishing a failed computation from a late reply. An expired lease permits another attempt. Matching the worker, partition, attempt and deadline under one lock prevents double counting. A restart restores committed partitions from SQLite.

```mermaid
sequenceDiagram
    participant C as Coordinator
    participant A as Worker 1
    participant B as Worker 2
    C->>A: Tile 1, attempt 1
    A-->>C: Computing
    Note over C,A: Heartbeat expires
    C->>B: Tile 1, attempt 2 after backoff
    B-->>C: Computed tile
    C->>C: Persist accepted partition
    A-->>C: Possible late reply
    C->>C: Reject obsolete attempt
```

[Architecture and delivery guarantees](ARCHITECTURE.md) · [API, retention and optional TLS](API.md)

## What did scheduling change?

The published [raw measurements](benchmarks/runs.json) cover **22,920 timed jobs** in 955 batches across 41 single-host conditions. Each of 191 rows summarizes five repetitions. Here is one condition, large matrix products on eight workers with ten configured slots.

| Policy | Decision | Median batch | Median paired speedup |
|---|---|---:|---:|
| Sequential baseline | One serial run | 267.889 ms | 1.00× |
| Round Robin | Rotate eligible workers | 56.240 ms | 4.76× |
| Weighted Round Robin | Favor configured capacity | 55.778 ms | 4.75× |
| Least Loaded | Compare free fractions | 54.651 ms | 4.80× |
| Resource-Aware | Combine free slots and observed rates | 54.808 ms | 4.89× |

Least Loaded reached 439.15 jobs/s. Resource-Aware led on paired speedup because each repetition had its own serial baseline. The two median times differ by only 0.157 ms. The fifth policy, **priority with aging**, was tested separately for urgent-job latency.

Small jobs expose coordination and serialization costs. One worker took 5.02 ms under Round Robin for a Monte Carlo batch that took 1.55 ms sequentially. Workers shared hardware, capacity differences were configured and timed scheduling experiments excluded SQLite. These observations cannot predict multi-host scaling.

[Method and paired measurements](BENCHMARKS.md) · [All conditions](benchmarks/conditions.md) · [Qualification](docs/QUALIFICATION.md)

## Boundaries and next steps

A single coordinator limits availability. Synchronous database writes compete with scheduling. Retries can repeat computation, so kernels must tolerate replay. The next experiments should measure network delay and durable writes on separate hosts. [Roadmap](ROADMAP.md) · [Interview guide](docs/INTERVIEW_GUIDE.md)

Built by [Taha Klai](https://github.com/TahaKlai).
