# Roadmap

- [x] Local Go toolchain, public repository and gRPC registration
- [x] Concurrent range execution, round robin and verified aggregation
- [x] Heartbeats, leases, stale-result fencing, retry budgets and failure tests
- [x] SQLite recovery, job API, cancellation, authentication and WebSocket events
- [x] React dashboard, topology and controlled failure laboratory
- [x] Additional numerical workloads, scheduling strategies and repeatable experiments
- [x] Bounded reliability tests, history maintenance and cross-platform package checks
- [x] Portfolio documentation, demonstration and interview preparation

## After v0.1.0

- Compare multi-host results against the single-host baseline with separate network and storage measurements.
- Investigate replicated coordination and fencing before supporting failover across coordinators.
- Measure history query latency on larger datasets before adding indexed search or cursor pagination.
- Explore per-worker identities, certificate rotation and release signing.
