# Project status

## v0.1.0 · Release qualification and portfolio

The [qualification report](docs/QUALIFICATION.md) records a 21-job pilot, 594-job bounded run, write rejection, legacy upgrade, simultaneous failures and process restart. The measured kill-to-completion interval was 2,569 ms in the Windows process drill. The [candidate workflow](https://github.com/TahaKlai/ClusterFlow/actions/runs/51660255925) tests ZIPs from clean Windows and Linux checkouts. [Latest workflow results](https://github.com/TahaKlai/ClusterFlow/actions/workflows/go.yml) cover subsequent pushes.

Use the [release page](https://github.com/TahaKlai/ClusterFlow/releases/tag/v0.1.0) for unsigned packages, checksums and a 73-second real dashboard demonstration. The [quick start](QUICKSTART.md), [operator guide](docs/OPERATIONS.md) and [interview guide](docs/INTERVIEW_GUIDE.md) cover installation, recovery and design trade-offs. Full-history queries now run in SQLite. Retention is opt-in and the launcher uses single-use pairing and expiring sessions.

The original 955 measurement batches remain unchanged. See [paired timings](BENCHMARKS.md#checking-the-paired-rankings) for the eight-worker comparison. Shared hardware, five repetitions, in-memory scheduling studies, a single coordinator and plaintext launcher traffic limit what this release demonstrates.

## Historical milestones

### Phase 6 · Scheduling and research

Published core changes include 4a37c74 (worker slots), 56c2ab9 (policies), 43dbf6d (workloads), dca0dfe (study runner), 0bc2400 (dashboard) and 119a01e (verification and reports). [GitHub Actions](https://github.com/TahaKlai/ClusterFlow/actions/runs/51657325726) passed Linux race testing, Go checks, data regeneration, an isolated study, the earlier recovery demos, TypeScript, lint, build and Chrome tests.

Run ./scripts/start.ps1 and pair at http://127.0.0.1:50880/. In Workload Laboratory choose Mandelbrot for 16 worker-computed tiles. Enable pacing and interrupt tile 1 to see recovery. Scheduling Strategies changes live policy, slot limits and weights. Research Laboratory starts an independent study or loads the published data. Stop with ./scripts/stop.ps1.

Local tests covered six simultaneous network assignments, independent leases and cancellation, multiple interrupted tasks, numerical verification, queue aging and placement. Three browser workflows passed including tile recovery, exact image verification, study cancellation and CSV/JSON downloads. Five Phase 6 screenshots are committed. No new package installation or Docker images. Workspace growth was approximately 32 MB including the study binary, reports, Git data and screenshots, excluding shared caches.

See [BENCHMARKS.md](BENCHMARKS.md) for 955 timed batches, all 41 conditions and limitations. Results are single-host observations. Configured slot heterogeneity differs from physically independent machines. Normal dashboard timing includes persistence, whereas research timing isolates authenticated gRPC and in-memory scheduling.

## Phase 5 · React console

Run ./scripts/start.ps1, open http://127.0.0.1:50880/ and pair using the code in the terminal. Stop with ./scripts/stop.ps1 or Ctrl+C. The Go coordinator serves the production bundle. No Docker or separate Vite server is required.

Eight pages cover monitoring, topology, workers, jobs, experiments, recovery, history and settings. The dashboard uses local session authentication. Standalone bearer API access and worker metadata authentication remain available. Browser failure injection interrupts a single demonstration stream. The process-loss script remains separate.

Local checks passed for Go formatting, build, vet, Go tests, TypeScript, ESLint, production bundling and two Playwright tests in installed Chrome. Checked 1440×1000, 1280×760 and 390×844. Confirmed startup readiness, shutdown, keyboard interaction, cancellation, failure recovery, exact sum, reconnection and invalid inputs. [CI](https://github.com/TahaKlai/ClusterFlow/actions/runs/51650646385) verified Linux race detection and both browser tests. Five real screenshots are under docs/images. The workspace grew by approximately 223 MB including local npm dependencies and generated assets, excluding shared caches.

Limitations include one workload and Round Robin, recent-window worker history, page-local history search and sorting, local-only plaintext transport and a finite event buffer. The browser never receives the worker or bearer API keys. Next phase is scheduling research and additional workloads. Release and profile work remain deferred.

## Phases 3 and 4

[Fault recovery](https://github.com/TahaKlai/ClusterFlow/commit/082146b) and [SQLite plus authenticated API](https://github.com/TahaKlai/ClusterFlow/commit/a64710c) are implemented. Local formatting, compilation, vet, repeated Go tests, WebSocket delivery and the original process demo passed. The worker-loss demo verified a replacement sum after 2,604 ms with SQLite. The coordinator restart demo recovered the same job ID on attempt two. See [measurements](BENCHMARKS.md), [API](API.md) and [Linux checks](https://github.com/TahaKlai/ClusterFlow/actions/runs/51647949092).

Run ./scripts/recovery.ps1 or ./scripts/recovery.ps1 -RestartCoordinator from PowerShell 7. The workspace grew by approximately 23.6 MB, excluding shared caches. No Docker or dashboard work. Next phase is the React dashboard.

## Original distributed execution milestone · 0ba926b

Three Windows worker processes (3276, 21020, 21436) computed disjoint ranges through 2,000,000. The coordinator verified 2666668666667000000. The demo stopped all four children. Run `./scripts/demo.ps1 -KeepRunning` to repeat with fresh IDs.

Local checks passed for formatting, vet, unit tests, TCP integration, concurrent submissions, the process demo and the sequential benchmark. Windows lacks cgo support in the installed toolchain. Check [Linux CI](https://github.com/TahaKlai/ClusterFlow/actions/workflows/go.yml) for race results.

The original directory was empty. Windows has Node 22.20.0, Git 2.56.0, Docker CLI 28.4.0 with engine offline, 12 logical CPUs and about 19.9 GiB RAM. Initial SSD space was 73.43 GiB. Project-local Go and protocol tools occupy 281 MB and compiled binaries 36 MB, excluding shared caches. No containers required.

The original three-process demo remains a regression check.

[Linux run 51646465229](https://github.com/TahaKlai/ClusterFlow/actions/runs/51646465229) passed including race detection and the independent-process demo.
