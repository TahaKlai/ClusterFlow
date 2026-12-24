# Explaining ClusterFlow in an interview

## Thirty seconds

I built ClusterFlow to explore what happens when a worker disappears halfway through a calculation. A Go coordinator divides work across independent processes, records progress in SQLite and retries unfinished partitions. The React dashboard lets you disconnect a worker while it renders a fractal and see the affected tiles move. I also compared scheduling policies across 22,920 timed jobs on one host. Small jobs sometimes ran faster sequentially.

## Two minutes

Start with the picture. A Mandelbrot image has sixteen tiles. Each tile has an explicit position and deterministic inputs, so another worker can reproduce it. The coordinator assigns tiles over long-lived gRPC streams. A worker has a fixed number of slots. Choosing a process with two idle slots can be useful, but slots alone tell us little about how quickly it will finish a particular tile.

A lost connection raises a question. Did the worker stop, or is its answer just late? The coordinator cannot always tell. It stops assigning work to a suspect worker and waits for heartbeat expiry. A task also has a lease, so a worker that still sends heartbeats cannot hold one task indefinitely. After a bounded delay the scheduler can try again. Each attempt has an identity. A late answer has to match the current assignment, the worker, the attempt and the time bounds. Once accepted, that partition leaves the running state. This allows repeated computation while preventing two contributions to the final image.

The dashboard combines REST snapshots with WebSocket updates. I can show the retry, inspect the assignment history and compare the finished image with the sequential kernel. Restarting the coordinator restores committed progress from SQLite. There is still an outage while the coordinator is down.

For performance, I varied worker counts, configured slots, task sizes and placement. I kept SQLite outside timed scheduling batches. In one eight-worker matrix condition, Least Loaded processed about 439 jobs per second. Resource-Aware had a slightly higher median paired speedup. With five repetitions and shared hardware, I would repeat the experiment on separate hosts before recommending a policy for a deployment.

## Architecture to draw

Draw a browser above one coordinator, SQLite beside it and three worker processes below. Label the top edge REST and WebSocket. Label the lower edges bidirectional gRPC. Inside the coordinator draw a bounded job list, a policy and worker slots. Follow one tile from submission to verification and then repeat the explanation with a lost stream.

Go goroutines let each stream receive messages while other streams, timers and HTTP handlers make progress. Channels carry tasks and signal cancellation or completion. The scheduler mutex protects decisions spanning several objects, such as reserving a worker slot and changing a partition's attempt. A channel alone would not make two separate state updates atomic.

## Twenty questions to rehearse

1. **Why independent processes?** They let me kill a worker without stopping the coordinator. All processes still compete for the same machine's CPU and memory.
2. **Why Go?** Goroutines, cancellation contexts, typed channels and the race detector fit a service with concurrent network streams and timers.
3. **What is a goroutine?** A unit of execution scheduled by Go. Several can make progress while waiting for I/O. CPU parallelism depends on available processors and runtime settings.
4. **How do channels help?** A worker inbox separates assignment decisions from stream writes. Closing a job completion channel wakes waiters without polling.
5. **What must the mutex protect?** The assignment, slot reservation, retry count and job state must agree. Two handlers must never reserve the same slot at once.
6. **Why bidirectional gRPC?** One typed connection carries assignments and cancellations downstream and heartbeats, starts and results upstream. Reconnection requires fresh registration.
7. **How does the UI recover missed events?** It refetches current jobs and history on reconnect. The in-memory event window is finite, so an event feed alone cannot reconstruct every past state.
8. **Heartbeat or lease?** A heartbeat measures recent worker contact. A lease bounds a particular assignment. A responsive worker can still have a stuck computation.
9. **What happens on failure?** A suspect worker receives no new work. Expiry releases its slots and moves eligible partitions into backoff. Retries use increasing delays and a finite budget.
10. **What does at-least-once mean here?** Work can run multiple times after ambiguous failures. Progress depends on available workers, retry budget and deadlines. Canceled or exhausted work need not finish.
11. **Can two results be counted?** The scheduler checks the current worker, running slot, task ID, attempt and time limits under the lock. Acceptance removes the slot, so a duplicate cannot contribute again.
12. **Would this work for sending payments?** Replaying a numerical kernel is safe. External effects would need their own durable idempotency key and transaction protocol.
13. **What survives a restart?** SQLite retains job snapshots, accepted outputs and attempt history. Running assignments are charged as interruptions. Workers reconnect and live metrics start over.
14. **What limits overload?** The job cap, per-worker capacity, workload bounds, stream limit and timeouts constrain demand. A full submission queue returns HTTP 429.
15. **When choose Round Robin?** Similar tasks and workers make simple rotation attractive. Smooth Weighted Round Robin biases turns toward configured weights when workers remain eligible.
16. **Least Loaded or Resource-Aware?** Least Loaded compares free fractions. Resource-Aware also considers measured processing rates by workload after enough samples. Changing input costs can make old rates misleading.
17. **How does priority work?** Waiting adds one priority point per two seconds. The queue orders jobs by that score and uses Least Loaded for placement. Running tasks are never preempted.
18. **How did you benchmark?** I used 24 verified jobs per batch, five timed repetitions per aggregate row and corresponding sequential baselines. The published 955 batches include the baselines.
19. **Why do the winners differ?** The ratio uses a different serial time for each repetition. Median serial-to-parallel ratio and median elapsed time can therefore choose different policies. The [five pairs](../BENCHMARKS.md#checking-the-paired-rankings) demonstrate it.
20. **What would you change next?** Measure separate machines, vary network delays and time durable writes. I would want evidence of the actual bottleneck before redesigning coordination.

## CV bullets

- Built a distributed computing platform in Go, gRPC, React and TypeScript supporting six numerical workloads and live monitoring.
- Implemented heartbeat detection, execution leases, bounded retries and SQLite restart recovery with stale and duplicate result rejection.
- Evaluated five scheduling policies across 41 single-host conditions and 22,920 timed jobs, publishing raw results, analysis scripts and limitations.
