# Development and recovery guide

For packaged downloads follow the [quick start](../QUICKSTART.md). For a Linux checkout run `sh scripts/start.sh` and stop with `sh scripts/stop.sh` using the same Go and Node versions as Windows.

### Start on Windows

Install Go 1.27.5, PowerShell 7 and Node.js 22.20 or compatible newer LTS with npm. From a checkout of this repository run

```powershell
./scripts/start.ps1
```

The first run installs the locked frontend dependencies. The script builds the production React application, starts a coordinator and three workers, then checks the workers against its child process handles. Open [the local console](http://127.0.0.1:50880/) and enter the single-use pairing code printed in that terminal. Keep the terminal open. Use Ctrl+C there or run `./scripts/stop.ps1` from the project directory. The launcher owns its children and stores history in `bin/dashboard.db`.

### Demonstrate a failure

1. In **Fault Tolerance**, start a demonstration with an empty queue and at least two idle workers.
2. Once the assignment appears, choose **Interrupt worker** within 20 seconds and confirm.
3. Watch the heartbeat expire and the task move to a different worker. Check the timeline, attempt count and verified sum.

The browser interrupts the first demonstration stream only. No endpoint accepts an OS process ID. The worker computes a real sum and deliberately holds its first reply for 20 seconds to allow manual intervention. The replacement holds its reply for one second so the reassignment is visible. The captured run took 2,566 ms from injection to completion, including that delay. The separate PowerShell recovery script below tests actual process loss.

![Controlled disconnection and recovery timeline](images/recovery.jpg)

<details>
<summary>Explore topology, tasks and worker inspection</summary>

![Interactive cluster topology](images/topology.jpg)
![Task manager showing verified jobs](images/tasks.jpg)
![Worker inspection panel](images/worker.jpg)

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
