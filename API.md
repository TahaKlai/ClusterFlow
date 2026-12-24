# Local API and configuration

Use HTTP on 127.0.0.1:50880 with Authorization set to Bearer followed by a space and CF_API_TOKEN. Requests use query parameters and empty bodies. Maximum request URI length is 1024 bytes. Browsers must use the same origin.

| Route | Response |
|---|---|
| GET /health, GET /ready | Public liveness and database plus worker readiness |
| POST /jobs?n=2000000&parts=3 | 202 with ID or 429 when full |
| GET /jobs | Active and recent jobs with attempt history and rejected result count |
| DELETE /jobs/{id} | Cancel active job, 204 or 409 |
| GET /history | SQLite history, newest submissions first, 25 per page. Optional id, state and offset |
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

Durations accept 20–600000 ms. Keep expiry comfortably above heartbeat interval. The synchronous POST /squares route retains a five-second wait and requires enough idle workers. Use /jobs for recovery experiments. Both accept 1 ≤ parts ≤ min(n,32) and n ≤ 2000000. The cluster supports 32 single-slot workers.

## Dashboard mode

The launcher enables static hosting and local pairing with CF_PAIR, a random startup value independent of the worker and API credentials. POST /pair uses X-Pair and issues an HttpOnly SameSite Strict session cookie scoped to this coordinator lifetime. Pairing attempts are limited to one per second. Browser REST calls require X-ClusterFlow set to dashboard and the session cookie. A paired WebSocket requires the exact local origin. Do not share the pairing code. Only use the console on a trusted local machine.

POST /demonstrations creates a single-partition demonstration when at least two workers are idle and there is no other active job. POST /demonstrations/{id}/interrupt closes the assigned gRPC stream only after computation starts on attempt one and a spare is available. Both require authentication and return 409 on a guard failure. The launcher sets a 25-second lease and a 45-second job deadline.

Metrics include Started and Throughput, an array of counts for the latest complete seconds in ascending order, ending just before At rounded down to the second. Registrations include Registered. The browser receives health updates every 250 ms, reloads job data on sequence changes and reconciles on reconnect.
