# Project status

Working distributed execution milestone · implementation 0ba926b

Three Windows worker processes (3276, 21020, 21436) computed disjoint ranges through 2,000,000. The coordinator verified 2666668666667000000. The demo stopped all four children. Run `./scripts/demo.ps1 -KeepRunning` to repeat with fresh IDs.

Local checks passed for formatting, vet, unit tests, TCP integration, concurrent submissions, the process demo and the sequential benchmark. Windows lacks cgo support in the installed toolchain. Check [Linux CI](https://github.com/TahaKlai/ClusterFlow/actions/workflows/go.yml) for race results.

The original directory was empty. Windows has Node 22.20.0, Git 2.56.0, Docker CLI 28.4.0 with engine offline, 12 logical CPUs and about 19.9 GiB RAM. Initial SSD space was 73.43 GiB. Project-local Go and protocol tools occupy 281 MB and compiled binaries 36 MB, excluding shared caches. No containers required.

Next implement heartbeat expiry and attempt IDs before automatic reassignment. Preserve the verified three-process demo as a regression check.

[Linux run 51646465229](https://github.com/TahaKlai/ClusterFlow/actions/runs/51646465229) passed including race detection and the independent-process demo.
