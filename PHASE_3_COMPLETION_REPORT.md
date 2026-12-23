# Sentinel · Phase III completion review

**Validated for a controlled local portfolio demonstration. Production readiness remains unverified.** At the Phase III checkpoint the project was local. See the README for subsequent publication. Run the static page directly from [public-demo](public-demo/index.html). Only that folder is prepared for static hosting.

## Acceptance record

| Requirement | Status | Observation |
|---|---|---|
| Genuine process, file and network sensing | COMPLETE AND VERIFIED | [Final sensor suite](evidence/p3/local.log) and [fork fixture](evidence/kernel.jsonl) confirm the lab scope. [Sensor limits](SENSOR_VALIDATION_MATRIX.md). |
| Continuous ingestion | COMPLETE AND VERIFIED | [Long run](evidence/p3/stability.txt) reconciles 450,006 distinct SQL rows in 1,829.867 seconds with no measured queue or ring loss. |
| Custom detection and correlation | COMPLETE AND VERIFIED | [Tests](evidence/p3/local.log) cover ancestry, suppression, windows and workload isolation. |
| Supported out-of-order scenarios | COMPLETE AND VERIFIED | The [old failure](evidence/p3/before.log) now passes. Late events beyond the 5 ms default remain evidence-only. |
| Bounded durable buffering and recovery | COMPLETE AND VERIFIED | [Recovery](FAILURE_RECOVERY_REPORT.md) improved retention from 132/486 to 486/486. A new process delivered 2,002 records from 66 segments after forced termination. Persistent volume required for container removal. |
| Kernel benchmarks | COMPLETE AND VERIFIED | [Timing and resource analysis](PERFORMANCE_REGRESSION_REPORT.md) covers paced runs, concurrency, CPU, memory, disk and bursts. Capacity ceiling and isolated cost decomposition remain unmeasured. |
| Independent positive and negative scenarios | COMPLETE AND VERIFIED | [V3 evaluation](DETECTION_EVALUATION.md) recorded TP 19, FP 0, TN 15 and FN 1. Same-author scenario set. |
| Authenticated dashboard | COMPLETE AND VERIFIED | [Live test](evidence/p3/live-browser.log) verifies stream, timeline, lineage, container, spool and search. Outage UI behavior was not directly tested. |
| Kubernetes lab deployment | COMPLETE AND VERIFIED | [Two Ready kind agents](evidence/p3/resources.log), [replacement](evidence/p3/workloads.log) and [foreign pod evidence](evidence/p3/pods.log). Shared kernel and 15-minute administrator-issued bindings. [Cleanup](evidence/p3/cleanup.log). |
| Automated testing | COMPLETE AND VERIFIED | [Race suite](evidence/p3/local.log) and [coverage](evidence/p3/local-functions.log) show 78.5% statement coverage in sentinel. Final gated run had no skips. |
| Security review | COMPLETE AND VERIFIED | [Review](FINAL_SECURITY_REVIEW.md), [module scan](evidence/p3/release-scan.log) and [redacted secret scan](evidence/p3/secrets.log). Non-exhaustive. |
| Documentation and release package | COMPLETE AND VERIFIED | [README](README.md), [runbook](DEMONSTRATION_GUIDE.md), [license](LICENSE), [BPF license](bpf/LICENSE), [release notes](RELEASE.md). |
| Recorded static demo | COMPLETE AND VERIFIED | [Offline browser check](evidence/p3/static-browser.log) and [screenshot](evidence/p3/public-1440.png). No live credentials or API client. |
| Hosted CI and Vercel hosting | IMPLEMENTED BUT UNVERIFIED | Historical checkpoint. See the current README and GitHub Actions for publication status. |
| Full factorial cost analysis | PARTIALLY IMPLEMENTED | [Benchmarks](PERFORMANCE_REGRESSION_REPORT.md) compare historical, ordered and combined results. No isolated spool-only experiment. |
| Automatic workload discovery and node-loss durability | NOT IMPLEMENTED | The deployment requires fresh trusted inventory and uses emptyDir. |
| Independent physical-kernel validation | BLOCKED | Both kind nodes run on Docker Desktop. Repeat on separate owned Linux VMs with BTF and compatible permissions. |

## Performance interpretation

[Stability evidence](evidence/p3/stability.txt) records 150.688 / 461.099 / 3,983.141 µs P50/P95/P99 from the kernel clock through rule evaluation. Average generation was about 246 records/s under explicit pacing. SQL persistence and UI rendering occur later. [The five-minute comparison](PERFORMANCE_REGRESSION_REPORT.md) also shows a regression from 407 to 642 µs P95. The agent uses more CPU under the combined design. Neither experiment determines maximum throughput.

## Reproduction

PowerShell 7 on an authorized Docker Desktop amd64 Linux lab with Python 3, Node and Edge. The checkpoint retained the Docker image. Final verification ran the following script and browser commands with Playwright Core available through NODE_PATH. For a new checkout, build the image and install the local browser dependency first.

```powershell
docker build -t sentinel-tools -f Dockerfile.tools .
npm install --no-save --no-package-lock playwright-core
./scripts/verify.ps1 -Sensors
node scripts/browser.cjs
./scripts/ui.ps1
```

The [verification script](scripts/verify.ps1) runs make sensor, formatting, go vet, race tests with PostgreSQL, go tool cover and builds. Additional commands included go mod verify, go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./... and Gitleaks dir with redaction. The original stability script completed before checkpoint recovery. No rerun was needed. See [Kubernetes commands](KUBERNETES_VALIDATION.md) and [recovery commands](FAILURE_RECOVERY_REPORT.md). Historical failures and corrective actions remain in [the verification record](TEST_COVERAGE_REPORT.md).

## Release decision

The project is ready for owner review as a lab demonstration. Review licensing, retained operational identifiers and the one module-level advisory before publication. Real deployment also requires durable node storage, robust enrollment, tenant isolation, authenticated remote transport, policy continuity and retention controls. The [principal review](FINAL_SECURITY_REVIEW.md) prioritizes these gaps. Use the [three- or two-bullet resume version](RESUME_BULLETS.md) with the measured scope intact.
