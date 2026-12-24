# Roadmap

- [x] Local Go toolchain, public repository and gRPC registration
- [x] Concurrent range execution, round robin and verified aggregation
- [x] Heartbeats, leases, stale-result fencing, retry budgets and failure tests
- [x] SQLite recovery, job API, cancellation, authentication and WebSocket events
- [x] React dashboard, topology and controlled failure laboratory
- [x] Additional numerical workloads, scheduling strategies and repeatable experiments
- [ ] Release qualification, clean install checks, signed-off artifacts and v0.1.0
- [ ] Profile integration with verified results

## Phase 7 candidate checks

- Exercise upgrades and clean installs on Windows and Linux, including SQLite restart tests and limited free disk.
- Soak-test concurrent cancellations, long queues, reconnect storms, slow viewers and history retention.
- Check API payload compatibility and credential handling, verify signed-off build artifacts and checksums, then decide whether to release v0.1.0.
