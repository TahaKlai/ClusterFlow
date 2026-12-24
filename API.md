# Local API and configuration

Use HTTP on 127.0.0.1:50880 with Authorization set to Bearer followed by a space and CF_API_TOKEN. Requests use query parameters and empty bodies. Maximum request URI length is 1024 bytes. Browsers must use the same origin.

| Route | Response |
|---|---|
| GET /health, GET /ready | Public liveness and database plus worker readiness |
| POST /jobs?n=2000000&parts=3 | 202 with ID or 429 when full |
| GET /jobs | Active and recent jobs with attempt history and rejected result count |
| DELETE /jobs/{id} | Cancel active job, 204 or 409 |
| GET /history | SQLite history, newest submissions first, 25 per page. Optional id, state, search, order and offset |
| GET /history?state=dead_letter | Exhausted jobs and failure records |
| GET /workers | Current worker IDs, PIDs, state, assigned task and last heartbeat |
| GET /metrics | Worker registry, job and partition counts and recent events |
| WS /events | Send the raw API key as the first text frame within three seconds |

WebSocket snapshots arrive every 250 ms with incremental Events. Up to 16 streams share a 128-event window. Sequence resets on coordinator restart. Refetch history after gaps and reconnects. Metrics count active jobs and the recent in-memory window. Rejected is process-local. Use SumDecimal for exact aggregate display in JavaScript. Partial sums require a lossless JSON parser.

Standalone coordinators require distinct CF_API_TOKEN and CF_WORKER_TOKEN values of at least 24 characters. Workers need only CF_WORKER_TOKEN. Generate independent random values outside source control. CF_DB defaults to clusterflow.db for standalone use and bin/demo.db for scripts. Keep ports 50551 and 50880 private.

| Variable | Default | Meaning |
|---|---:|---|
| CF_HEARTBEAT_MS | 300 | Worker interval |
| CF_EXPIRY_MS | 1500 | Coordinator silence threshold |
| CF_LEASE_MS | 5000 | Per-attempt limit |
| CF_BACKOFF_MS | 100 | Initial retry delay |
| CF_TIMEOUT_MS | 30000 | Job deadline including queueing |
| CF_RETRIES | 3 | Additional attempts per partition, 0–10 |
| CF_QUEUE | 128 | Active jobs including running work, 1–512 |

Durations accept 20–600000 ms. Keep expiry comfortably above heartbeat interval. The synchronous POST /squares route retains a five-second wait and requires enough free slots. Use /jobs for recovery experiments. Both accept 1 ≤ parts ≤ min(n,32) and n ≤ 2000000. The cluster supports up to 32 workers with 1–8 slots each. Standalone CF_CAPACITY defaults to 1, dashboard workers to 2. CF_WEIGHT defaults to capacity and accepts 1–16.

## Workloads and scheduling

Use the existing authenticated POST /jobs route. The optional priority parameter accepts 0–5. The seed defaults to 42 and accepts an unsigned 32-bit integer.

| kind | n | parts | Additional parameters |
|---|---|---|---|
| omitted | 1–2,000,000 | 1–32 | Sum of squares |
| matrix | 1–192 | 1–32 rows or row groups | seed |
| pi | 1–2,000,000 | 1–32 | seed |
| integrate | 1–2,000,000 | 1–32 | Fixed-point midpoint rule |
| sort | 1–32,768 | 1–32 | seed |
| mandelbrot | 64–512 in multiples of 4 | exactly 16 | iterations 8–255, visual=1 enables result holds |

Use GET /history?id=ID to retrieve stored partial output. Matrix and sorted-run data use base64-encoded little-endian uint32 values. Fractal tiles use one byte per pixel. POST /demonstrations/{id}/interrupt also supports a paced render's first tile while an alternative worker is available and the target stream holds no unrelated work.

POST /strategy?mode=weighted accepts round_robin, weighted, least_loaded, resource or priority. Add worker, capacity and weight together to change one worker's allocation. The active mode is published as Strategy in metrics. Registration overrides reset on reconnect. Inspect Jobs[].History[].Decision for placement explanations.

## Isolated experiments

POST /studies?workers=4&profile=varied&scenario=mixed&mode=all&reps=5 starts one isolated experiment at a time. Workers range from 1 to 8 and repetitions from 2 to 8. Profiles are equal or varied. Select a single mode or all. Scenarios include small, large, mixed, uneven, priority, failure, squares, matrix, pi, integrate, sort and mandelbrot. Failure needs two or more workers. Dashboard experiments time out after four minutes. Build coordinator and worker in the same directory. Worker addresses use an ephemeral loopback port. SQLite retains study results separately from jobs.

GET /studies returns current progress and up to 12 recent reports. DELETE /studies cancels the running experiment. GET /study-data serves the committed JSON data when present. These routes require existing browser session or bearer authentication.

## Dashboard mode

The launcher enables static hosting and local pairing with CF_PAIR, a random startup value independent of the worker and API credentials. POST /pair uses X-Pair and issues an HttpOnly SameSite Strict session cookie valid for eight hours at most, invalidated on restart. Pairing attempts are limited to one per second. Browser REST calls require X-ClusterFlow set to dashboard and the session cookie. A paired WebSocket requires the exact local origin. Do not share the pairing code. Only use the console on a trusted local machine.

POST /demonstrations creates a single-partition demonstration when at least two workers are idle and there is no other active job. POST /demonstrations/{id}/interrupt closes the assigned gRPC stream only after computation starts on attempt one and a spare is available. Both require authentication and return 409 on a guard failure. The launcher sets a 25-second lease and a 45-second job deadline.

Metrics include Started and Throughput, an array of counts for the latest complete seconds in ascending order, ending just before At rounded down to the second. Registrations include Registered. The browser receives health updates every 250 ms, reloads job data on sequence changes and reconciles on reconnect.

## History administration

GET /history filters by exact id and state, then by case-insensitive substring of job ID, task number or assigned worker ID with search (128 bytes maximum). Use order=Oldest, Largest (input N) or Newest. SQLite sorts before applying the 25-row page offset. New submissions can shift pages. Broad searches scan JSON and have a three-second request context. GET /storage returns logical SQLite file bytes including reusable pages, excluding journals.

History is unlimited by default. Back up the closed database before opting in. Setting CF_HISTORY_KEEP to a nonnegative integer enables a check every minute. This keeps the newest N terminal jobs by submission order. Zero removes all terminal jobs, including dead letters. Active jobs, study rows and the published benchmark files are outside the deletion scope. Deletion frees pages for reuse and may leave the file length unchanged.

For a one-time administrative cleanup, DELETE /history?keep=1000&confirm=prune requires the API bearer credential. A paired browser session alone cannot authorize cleanup. The response contains the number deleted. The launcher keeps this credential private. For administrative use start the binaries with your own secrets. Do not paste credentials into URLs or commit them.

## Pairing and transport

The launcher creates fresh role secrets and prints a single-use pairing code valid for ten minutes. Keep terminal output private. Restart and use the new code if the session expires or the cookie is lost. A paired stream rechecks expiry before sending each snapshot. Browser credentials use HttpOnly and SameSite Strict with Secure on HTTPS. Workers share one role credential. The authenticated dashboard operator can submit jobs, change placement and trigger the restricted failure demonstration.

Both listeners stay on IPv4 loopback. The default launcher uses plaintext and refuses TLS environment settings. For optional server-authenticated TLS, run the binaries directly from the project root after building. Supply distinct random CF_WORKER_TOKEN and CF_API_TOKEN values of at least 24 characters to the coordinator. Set CF_TLS_CERT to a PEM chain with an IP subject alternative name for 127.0.0.1, CF_TLS_KEY to its private key file, CF_DB to a writable path and optionally CF_PAIR to a fresh random code of at least 16 characters. Launch bin/coordinator. In a separate environment give bin/worker only the matching worker token and CF_TLS_CA pointing to its trusted PEM CA. Repeat for additional workers. Use https://127.0.0.1:50880/ with a browser that trusts the CA. The console selects WSS automatically. Missing or invalid keys fail startup. Keep private files outside the checkout. Research pools still use isolated plaintext loopback streams. There is no mutual TLS or individual worker identity management.
