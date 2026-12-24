# ClusterFlow v0.1.0

Initial educational and research release by Taha Klai. Run three independent workers, explore five scheduling policies and verify six computational workloads in a React dashboard. Watch a distributed Mandelbrot rendering, interrupt a worker stream and inspect heartbeat recovery. SQLite stores snapshots and execution history.

Download the ZIP for Windows or Linux x86_64. Check SHA256SUMS and read QUICKSTART.md. Requires Node.js 22.20 or newer LTS. The compiled dashboard and Go binaries are included. Both packages are unsigned.

The included single-host dataset covers 22,920 timed jobs. Results depend on workload and hardware. Scheduling batches omit SQLite. Demonstration delays are intentional.

Use on trusted loopback only. The launcher uses plaintext connections. A single coordinator can interrupt availability. Retries can repeat computation. At most one valid result per partition is accepted. Back up history before upgrades. History cleanup is opt-in. No production availability or security certification is implied.

[Qualification and limitations](https://github.com/TahaKlai/ClusterFlow/blob/v0.1.0/docs/QUALIFICATION.md) · [Experiments](https://github.com/TahaKlai/ClusterFlow/blob/v0.1.0/BENCHMARKS.md)
