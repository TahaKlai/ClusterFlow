# ClusterFlow v0.1.0

Use a trusted local machine with Node.js 22.20 or newer LTS. Compare the ZIP with SHA256SUMS using Get-FileHash or sha256sum before extracting to a new writable directory. The packages are unsigned. On Linux use `unzip ClusterFlow-v0.1.0-linux-x86_64.zip -d clusterflow` to preserve executable permissions. If another extractor dropped them, run `chmod +x bin/coordinator bin/worker` in the extracted directory.

From the extracted directory use PowerShell 7 on Windows with `./scripts/start.ps1`, or Linux with `sh scripts/start.sh`. Both also support `node scripts/cluster.mjs`. No npm install, Go toolchain or frontend compilation is required.

Keep the terminal open. Visit http://127.0.0.1:50880/ and enter the printed code within ten minutes. The code works once. Restart to pair again. Sessions expire after eight hours or a restart.

Open Workload Laboratory and choose Mandelbrot. Run with pacing to watch the image fill in. Then open Fault Tolerance, start a demonstration and interrupt the worker when prompted. Inspect the timeline for a retry and verified sum.

Stop with Ctrl+C or use a second terminal in this directory with `./scripts/stop.ps1` or `sh scripts/stop.sh`. The launcher waits for its own children. Keep bin/dashboard.db for future sessions. Back up the stopped database before upgrading. Never share your pairing code or database.

The launcher rejects TLS settings. Configure TLS with direct binary startup as described in the API guide. The launcher uses plaintext loopback HTTP and gRPC on ports 50880 and 50551. Leave them private. If startup fails, check port availability, Node version and directory write access. See https://github.com/TahaKlai/ClusterFlow/blob/v0.1.0/API.md for configuration.
