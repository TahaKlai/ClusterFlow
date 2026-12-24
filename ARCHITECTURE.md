# Execution and recovery

A single coordinator owns scheduling and durable transitions. Its mutex protects the registry, round-robin cursor, partition ownership and result acceptance like a Java synchronized block. Each worker has a one-entry assignment channel, comparable to a bounded BlockingQueue. A separate goroutine performs arithmetic while the stream loop continues sending heartbeats. Context cancellation signals the computation to stop cooperatively.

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

The worker transitions from idle to running and back on acceptance. Stream loss makes it suspect and ineligible for dispatch. Expiry marks it offline and removes it. Reconnection reuses the process ID string generated at startup. A graceful exit relinquishes outstanding work. Cancellation and lease expiry close the affected stream so the worker reconnects.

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

One coordinator and synchronous SQLite writes under the scheduler lock limit throughput. No replication, TLS, automatic history pruning or dead-letter redrive. Events are bounded and volatile. Dead-letter history remains queryable in SQLite. Workers are trusted local processes. Authentication uses shared role credentials and PIDs are self-reported. The demo only terminates handles it created.

## Interview questions

**Why separate leases and heartbeats?** A responsive process can have a stuck computation. A lease limits that attempt independently.

**Why persist before dispatch?** A crash can otherwise leave a running worker with no durable ownership record.

**Why reject an old but correct result?** A replacement may already own the task. Attempt checks prevent both results from changing the aggregate.
