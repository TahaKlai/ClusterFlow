<img src="logo.svg" width="76" alt="ClusterFlow">

# ClusterFlow

[![Go CI](https://github.com/TahaKlai/ClusterFlow/actions/workflows/go.yml/badge.svg)](https://github.com/TahaKlai/ClusterFlow/actions/workflows/go.yml)
![Go](https://img.shields.io/badge/Go-1.27.5-007d9c)
![Transport](https://img.shields.io/badge/gRPC-Protobuf-254765)

How can a caller check that a distributed computation produced the right answer? ClusterFlow divides an integer range among independent Go processes, collects partial sums over TCP and checks each one against an analytical reference. This first milestone runs on one trusted host.

## Run the experiment

Install Go 1.27.5 and PowerShell 7. Generated Go bindings are committed. From a terminal with Git available, run

```powershell
git clone https://github.com/TahaKlai/ClusterFlow.git
cd ClusterFlow
./scripts/demo.ps1 -KeepRunning
```

The script builds two executables, starts one coordinator and three workers, compares their process IDs with the registry and checks the sum of squares from 1 through 2,000,000. Expect **2666668666667000000** and **Verified = true**. Press Enter to stop those four processes. Omit `-KeepRunning` for a one-shot check.

While running, use another PowerShell terminal to inspect or submit work.

```powershell
Invoke-RestMethod http://127.0.0.1:50880/workers
Invoke-RestMethod -Method Post 'http://127.0.0.1:50880/squares?n=10001&parts=3'
```

GET /workers returns ID, PID, capacity and busy state. POST /squares accepts an empty body with 1 ≤ parts ≤ min(n, 32) and n ≤ 2,000,000. Responses include inclusive ranges and integer sums in completion order. Preserve 64-bit integers when parsing JSON. Invalid inputs return 400, insufficient slots 503, broken assignments 502 and deadline expiry 504.

## Design

```mermaid
flowchart LR
    CLI -->|HTTP| C[Coordinator]
    C <-->|gRPC stream| A[Worker A]
    C <-->|gRPC stream| B[Worker B]
    C <-->|gRPC stream| D[Worker C]
```

Go provides lightweight concurrent stream handlers. Protobuf makes registration and results explicit. Round robin scans at most W workers per request and skips busy slots. It suits equal-capacity workers but ignores differences in processor speed.

Both listeners bind to IPv4 loopback. Local processes are trusted. There is no authentication, durable history or retry yet. Keep ports 50551 and 50880 private. See [architecture](ARCHITECTURE.md), [measurements](BENCHMARKS.md) and [roadmap](ROADMAP.md).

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
