# Execution and recovery

A single coordinator owns scheduling and durable transitions. Its mutex protects the registry, round-robin cursor, partition ownership and result acceptance like a Java synchronized block. Each worker has a bounded outbound command channel, comparable to a Java BlockingQueue. One goroutine per occupied execution slot performs arithmetic while the stream loop continues sending heartbeats. Context cancellation signals the computation to stop cooperatively.

## Capacity and scheduling

```mermaid
flowchart LR
 A[API request] --> Q{Queue discipline}
 Q --> F[FIFO]
 Q --> P[Stable priority plus aging]
 F --> E[Find eligible workers]
 P --> E
 E --> S{Placement policy}
 S --> RR[Cyclic]
 S --> WR[Weighted credits]
 S --> LL[Normalized load]
 S --> RA[Capacity and rate]
 RR & WR & LL & RA --> L[Persist lease and decision]
 L --> G[Authenticated worker stream]
 G --> X[Slot A]
 G --> Y[Slot B]
 G --> H[Heartbeat loop]
 X & Y --> R[Single stream sender]
```

Workers advertise 1–8 physical execution slots. Each slot runs a goroutine and owns a child context. One sender serializes messages to gRPC. The client joins a canceled goroutine before reusing its slot. The coordinator keeps a task-to-assignment map under its registry mutex, with a distinct lease per entry. Cancellation targets an attempt and leaves the other jobs intact. An unresponsive stream makes every outstanding assignment eligible for retry after expiry. Capacity and weight are independent. Capacity enforces a hard ceiling. Weight expresses a scheduling preference among eligible workers.

The dashboard launcher uses two slots per worker by default. Standalone workers default to one. A runtime capacity reduction cannot displace current reservations or exceed the registered maximum. Changing policy resets rotation and credit state. Settings are volatile. Each assignment records policy, worker, time, free slots before dispatch, effective priority, selection score, reason and measured selection cost. The recorded Task field on a worker is the first active ID for older API clients. Tasks lists every active ID.

| Policy | Placement rule | Complexity | Uses and limitations |
|---|---|---|---|
| Round Robin | Scan from the cursor, then advance after selection | O(W) | Similar tasks. Ignores processor speed. |
| Smooth Weighted Round Robin | Add configured weights to eligible credits, choose the highest, subtract the sum of eligible weights | O(W) | Known capacity differences. A busy worker misses turns, so the ratio is conditional. |
| Least Loaded | Maximize free slots / capacity, rotating ties | O(W) | Bursty queues. Does not estimate remaining duration. |
| Resource-Aware | Maximize free slots × worker rate / mean observed eligible rate | O(W) | Persistent speed differences. Uses free slots alone before three observations. Different input costs can bias rates. |
| Priority with aging | Order by base priority + floor(wait seconds / 2), then use Least Loaded | O(J log J) stable ordering per pass plus O(W) per placement under typical sort behavior | Urgent jobs. Non-preemptive and bounded by job deadlines. |

W counts workers and J counts retained jobs. Placement uses O(W) temporary candidates, with at most eight reservations inspected per worker. Ties use a cyclic scan from the cursor. Priority ordering uses Go's stable sort, which can require O(J log² J) swaps. Equal scores retain submission order. Aging lets an old low-priority job outrank newly arriving higher-priority jobs. It cannot guarantee service if all slots stay unavailable. Rate observations are units per nanosecond of kernel execution, by worker and workload type, updated with 25% new and 75% previous rate. Deliberately paced demonstrations are excluded. Unit cost varies even within a type.

## Partitioning and aggregation

```mermaid
sequenceDiagram
    participant UI as Laboratory
    participant C as Coordinator
    participant W as Worker pool
    participant DB as SQLite
    UI->>C: Bounded workload, seed and priority
    C->>DB: Job and partition ranges
    par Separate slots
        C->>W: Task 1, attempt 1, lease
        W->>C: Partial result
    and
        C->>W: Task 2, attempt 1, lease
        W->>C: Partial result
    end
    C->>DB: Accepted partitions with worker IDs
    C-->>UI: Events trigger progress and tile fetch
    C->>C: Aggregate in partition order
    C->>C: Compare with sequential computation
    C->>DB: Verification and timings
    C-->>UI: Completed or dead-letter status
```

| Kernel | Partition unit | Aggregation and validation |
|---|---|---|
| Sum of squares | Integer range | Check closed-form range sums before accepting them. |
| Matrix product | Rows of two implicit seeded square matrices | Concatenate row-major uint32 products and compare every entry. |
| Monte Carlo π | Indexed point range | Sum circle hits and compute 4 × hits / samples. |
| Integration | Midpoint intervals on [0,1] | Sum 4/(1+x²) rounded to 10 decimal places per interval and divide by interval count. |
| Sorting | Disjoint subsequences of seeded uint32 input | Sort runs, merge pairs in a balanced tree and compare with a full sequential sort. |
| Mandelbrot | 4 × 4 row-major tile grid | Concatenate escape-count bytes in tile order and compare each byte with a single sequential pass. |

Seeded kernels derive values from a counter-based SplitMix64 sequence. No worker-local randomness changes results on retry. All kernels observe cancellation at bounded work intervals or between bounded sort operations. New kernels validate payload length on receipt, then verify the aggregate against the unpartitioned kernel. This detects partition and transport errors but shared arithmetic bugs can survive. Numerical tests also check convergence towards π. At most two ordinary sequential verification passes run concurrently. A verification mismatch dead-letters the job. Summary snapshots omit large byte arrays. A history lookup by ID retrieves the persisted bytes for canvas rendering. The study runner supplies an existing reference to keep an extra sequential pass outside timed execution.

## Worker communication

```mermaid
sequenceDiagram
    participant W as Worker
    participant C as Coordinator
    W->>C: Join with worker credential, ID and PID
    loop While connected
        W->>C: Heartbeat
    end
    W->>C: Leaving on graceful shutdown
    C->>C: Remove registration and retry interrupted work
```

The worker transitions from idle to running on its first reservation and back to idle when the last slot is released. Stream loss makes it suspect and ineligible for dispatch. Expiry marks it offline and removes it. Reconnection reuses the process ID string generated at startup. A graceful exit relinquishes outstanding work. Slot-aware workers receive cancellation by task ID and attempt, preserving their other assignments. A legacy single-slot registration without cancellation support loses the stream on cancellation.

## Task execution

```mermaid
sequenceDiagram
    participant API
    participant C as Coordinator
    participant DB as SQLite
    participant W as Worker
    API->>C: Submit n and partition count
    C->>DB: Persist queued job
    C->>DB: Persist assignment and attempt
    C->>W: Range, task ID and attempt
    W->>C: Partial sum
    C->>C: Check ownership, lease, attempt and arithmetic
    C->>DB: Save accepted partition and aggregate together
    C-->>API: Publish metrics and events
```

Partition i of p covers floor(i n / p) + 1 through floor((i + 1) n / p). Check each sum against S(last) − S(first − 1), where S(k) = k(k+1)(2k+1)/6. At the input cap even the numerator fits uint64.

Partitions move from queued to running, then completed or backoff. A retry waits base × 2^(attempt − 1) before becoming eligible. Exhaustion dead-letters the job. Cancellation and deadline expiry terminate unfinished partitions. Accepted partitions remain intact. Job state stays running while partitions retry.

## Failure recovery

```mermaid
sequenceDiagram
    participant A as Worker A
    participant C as Coordinator
    participant B as Worker B
    C->>A: Attempt 1
    A--xC: Heartbeats stop
    C->>C: Expire heartbeat and persist backoff
    C->>B: Attempt 2
    B->>C: Valid result
    C->>C: Persist once
    B->>C: Replay result
    C->>C: Reject duplicate
```

At-least-once delivery permits repeated execution after a lost response. Here retries are bounded, so cancellation, deadlines, unavailable workers and exhausted attempts can prevent completion. Only a current stream with a matching task and attempt inside its lease can contribute. A partition is accepted at most once. This does not guarantee exactly-once execution or deduplicate separate HTTP submissions.

SQLite stores a job snapshot and its chronological history in one atomic row update per transition. On restart the coordinator restores active jobs, preserves accepted sums and charges interrupted assignments against the retry budget. A crash between acceptance and final completion is reconciled from partition state. A write failure stops the coordinator to avoid serving uncommitted progress.

## Trade-offs

One coordinator and synchronous SQLite writes under the scheduler lock limit throughput. There is no replication or dead-letter redrive. TLS for direct launches and terminal history pruning are opt-in. See [configuration](API.md). Events are bounded and volatile. Dead-letter history remains queryable in SQLite. Workers are trusted local processes. Authentication uses shared role credentials and PIDs are self-reported. The demo only terminates handles it created.

## Interview questions

**Why separate leases and heartbeats?** A responsive process can have a stuck computation. A lease limits that attempt independently.

**Why persist before dispatch?** A crash can otherwise leave a running worker with no durable ownership record.

**Why reject an old but correct result?** A replacement may already own the task. Attempt checks prevent both results from changing the aggregate.

## Storage and shutdown boundaries

The version-zero snapshot schema upgrades transactionally to version one by adding a state index and ensuring both tables exist. A newer unknown version is refused. The coordinator serializes mutations under its scheduler lock and limits the SQLite pool to one connection. Failure to write a job closes a failure channel. Dispatch stops and the main loop closes listeners and returns an error. Recovery reads the last committed snapshot. Study write failures are reported separately.

The managed launcher closes stdin pipes to signal cancellation, waits for child exits and uses a bounded fallback for an unresponsive process. Work still in flight may require a retry after restart. The launcher never searches the operating system for processes by name.
