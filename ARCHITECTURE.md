# Execution model

The coordinator owns the registry and scheduler. Embedding the small HTTP adapter and scheduling policy keeps reservation atomic without a second service transaction. Each worker creates a random ID at startup and reuses it on reconnect. Its PID is self-reported.

A worker moves from disconnected to idle to busy and back to idle after a validated result. A broken stream removes the worker. Jobs move from submitted to rejected or assigned, then verified, failed or timed out. Each request reserves all slots under one mutex. A one-entry channel per worker transfers ownership to its stream goroutine. Each stream permits one outstanding task. IDs increase within a coordinator lifetime.

For partition i starting at zero, the inclusive endpoints are floor(i n / p) + 1 and floor((i + 1) n / p). The worker loops over the integers. The coordinator checks S(last) − S(first − 1), where S(k) = k(k+1)(2k+1)/6. Even the numerator fits uint64 at the input cap. This verifies arithmetic, without proving worker identity.

## Failure semantics

```mermaid
sequenceDiagram
    participant Client
    participant Coordinator
    participant Worker
    Worker->>Coordinator: Register
    Coordinator->>Worker: Assigned range
    Worker--xCoordinator: Stream breaks
    Coordinator->>Client: Fail pending request
    Worker->>Coordinator: Reconnect if still alive
```

One dispatch attempt per partition. No replay or exactly-once guarantee. A lost response leaves execution uncertain. A five-second HTTP context bounds caller waiting. Assigned work may finish after cancellation. A silent worker can occupy a slot until disconnect. The demo force-stops only children it started. Standalone binaries handle Ctrl+C.

## Interview notes

**Why lock the registry?** Two requests could otherwise reserve the same idle worker. A Go mutex protects the check and update like a Java synchronized block.

**Why use a buffered result channel?** Like a bounded Java BlockingQueue, it holds one reply per assignment even after the caller times out. A goroutine is a runtime-scheduled concurrent function. Blocking its send forever would leak that goroutine.

**Why pass context?** It carries cooperative cancellation and deadlines across calls. Like checking Java interruption, code must observe cancellation. The generated CoordinatorClient interface abstracts RPC calls independently of connection setup.
