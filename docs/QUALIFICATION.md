# v0.1.0 release qualification

Scope is a trusted, local research and teaching environment. The baseline is 351aca6. All development checks used isolated databases. Existing user history and the benchmark inputs were left intact.

## Reliability observations

On Windows amd64, TestBoundedLoad started a real loopback gRPC server, three worker streams and a temporary SQLite file. Three bursts each added and disconnected eight clients with reused IDs. Each subsequent wave submitted three two-part jobs concurrently, then paused 200 ms. Every result had to verify and the persisted completion count had to match. The durations below include setup and teardown.

| Run | Elapsed | Jobs verified | Unexpected failures | Go heap bytes before / sampled peak / after | Goroutines before / sampled peak / after | SQLite bytes | SQL connections after close |
|---|---:|---:|---:|---|---|---:|---:|
| Pilot | 2.40 s | 21 | 0 | 1,442,344 / 2,233,144 / 1,166,720 | 2 / 41 / 2 | 65,536 | 0 |
| Bounded run | 60.60 s | 594 | 0 | 1,604,384 / 3,022,744 / 1,511,416 | 2 / 42 / 2 | 1,273,856 | 0 |

Initial and final heap readings followed garbage collection. Peaks sample the submission loop, excluding startup bursts. These are Go heap observations in the test process. They omit other processes, native allocations and unsampled peaks. No locking error, persistent goroutine increase or retained SQL connection appeared in these runs. This short run cannot rule out slow leaks, hours-long stability issues or saturation under sustained load. The harness caps the load interval at 120 seconds.

Reproduce from PowerShell, starting with the pilot.

```powershell
$env:CF_STRESS_SECONDS = '2'
go test -v -count=1 -run TestBoundedLoad ./internal/cluster
$env:CF_STRESS_SECONDS = '60'
go test -v -count=1 -run TestBoundedLoad ./internal/cluster
Remove-Item Env:CF_STRESS_SECONDS
```

## Fault and storage checks

- The process-loss drill killed one active child worker. Heartbeat expiry led to a second attempt on another PID. The sum was 2666668666667000000 and replay was rejected. Kill to observed completion measured **2,569 ms** in one Windows run, including detection, backoff, repeated calculation and polling.
- A separate coordinator restart during active work recovered the same job from SQLite and verified attempt two. Deterministic tests expire two workers holding four slots in the same scheduler tick and race twenty cancellation requests. One cancellation succeeds.
- Tests cover queue saturation, stale and duplicate replies, lease exhaustion, worker authentication and reconnection. Sixteen authenticated WebSocket readers deliberately consume no messages. A seventeenth gets HTTP 429 while health remains responsive. The test demonstrates admission control over a short window. It does not force every operating system's TCP buffers to fill.
- A temporary legacy schema with 31 terminal jobs and a study upgraded without losing data. Retention kept two terminal jobs, an active job and the study. SQLite query-only mode simulated a rejected write. The coordinator signaled failure and refused acknowledgement. Physical disk exhaustion and power loss were not induced.
- An isolated TLS test launched direct binaries with a temporary loopback certificate, authenticated a worker and verified a sum through HTTPS. Launcher traffic and internal research pools remain plaintext. Go module verification and locked npm installation check dependency integrity. This is not a security audit.

## Browser and release gates

The ordinary Go suite has 21 passing tests plus one opt-in load test. Package jobs enable that test. Four Chrome workflows cover authentication, keyboard controls, empty and invalid states, reconnect, responsive topology down to 390 px, worker inspection, cancellation, 27-job history search and sorting, fractal recovery, scheduling controls, charts and exports. Browser checks are functional coverage, not a formal accessibility assessment. Vite warns about large chunks and a compiler directive. Bundle splitting remains future work.

The [workflow](../.github/workflows/go.yml) uses read-only repository permissions. Fresh Windows and Ubuntu checkouts install locked dependencies, build, run the browser suite, create native archives and verify checksums. A separate smoke test starts each extracted archive with its shipped launcher, pairs Chrome, interrupts a computation, verifies the retry, stops the cluster, restarts it and checks persisted history before stopping again. Linux also runs the race detector and process recovery scripts. The first Linux package attempt exposed an extractor that discarded executable bits. The corrected check uses unzip and asserts both modes before startup.

## Rebuilding and checking a candidate

Use an amd64 checkout with Go 1.27.5, Node 22.20 or newer LTS, npm, Python 3.11+ and Chrome. Use PowerShell 7 on Windows. Run on each target OS from a fresh working tree.

```sh
go mod download
go mod verify
go vet ./...
go test ./...
node scripts/check-data.mjs
node scripts/report.mjs
git diff --exit-code -- benchmarks
npm --prefix frontend ci
npm --prefix frontend run lint
npm --prefix frontend run build
python scripts/package.py
```

Extract the resulting ZIP to a new bin/extracted directory using unzip on Linux or Expand-Archive on Windows. Run `node frontend/package-smoke.mjs bin/extracted` with the default ports free. Packaging uses a file allowlist, fixed ZIP timestamps, trimmed Go paths and dependency notices. Toolchain and compression versions can affect bytes. Compare published downloads against SHA256SUMS. No code signature is provided.

For the video, build the normal bin executables and frontend as described in [operations](OPERATIONS.md). With Chrome and FFmpeg available, run `node frontend/record.mjs`. The script records the paired viewport at eight frames per second, adds captions and writes bin/ClusterFlow.mp4. Frame pacing is for presentation. Use event timestamps for measurements.
