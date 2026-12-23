# Current engineering status

[Phase III completion report](PHASE_3_COMPLETION_REPORT.md) supersedes the phase-specific baseline below. See [measured performance](PERFORMANCE_REGRESSION_REPORT.md), [failure recovery](FAILURE_RECOVERY_REPORT.md), [Kubernetes](KUBERNETES_VALIDATION.md) and [release review](FINAL_SECURITY_REVIEW.md). Earlier results remain for comparison.

---

# Sentinel engineering report

The following is the Phase I baseline. See [Phase II results and outstanding gates](PHASE_2_COMPLETION_REPORT.md) for the current state.

**Partially complete.** The lab path works end to end on Docker Desktop WSL2. The current system is a process-policy prototype. It cannot provide general workload monitoring. No public release, remote repository or service was created.

## Reproduction and evidence

Run ./scripts/lab.ps1 in PowerShell 7 from the project root as described in README.md. This exact wrapper ran successfully. Open demo.html locally. For a persistent database and API see README.md. The wrapper uses a temporary database and removes its container.

| Area | Status | Evidence and limits |
|---|---|---|
| Linux build, attachment, decode | COMPLETE AND VERIFIED | evidence/lab.log, probe.log and latest.jsonl under evidence. Raw sched_process_exec, sched_process_fork and sched_process_exit. 16 callbacks, 12 filtered, four emitted, zero failed reservations or queue drops in this small run. |
| Controlled correlation and replay | COMPLETE AND VERIFIED | evidence/kernel.jsonl, upgraded.log and integration.log. One exec, two forks and one exit. Three alerts, one incident, risk 100, OPEN to RESOLVED with note. |
| PostgreSQL and API | PARTIALLY IMPLEMENTED | schema.sql, service.go and scripts/integration.sh. Transactional import and role checks. No continuous delivery, migrations beyond initial creation, retention, retries, cursor pagination or database outage tests. |
| Lab detection evaluation | COMPLETE AND VERIFIED | DETECTION_EVALUATION.md, evidence/upgraded.log. Six synthetic controls, three positive and three negative, all matched. |
| Ancestry, rules and reliability | PARTIALLY IMPLEMENTED | engine.go and engine_test.go. FIFO bounds, PID reuse, queue overflow, invalid rules, simple threshold and sequence. Late events skipped. No durable cache, hot reload, worker tuning or failure campaign. |
| Dashboard | PARTIALLY IMPLEMENTED | index.html, demo.html and evidence/p3/public-1440.png. Playwright Edge opened the offline incident and filtered forks on an earlier capture. No live stream, full management screens or browser test of authenticated mode. |
| Performance | PARTIALLY IMPLEMENTED | BENCHMARK_REPORT.md, evidence/bench.log, profile.log and optimized.log. Formatting optimization cut median synthetic Apply cost 33.1% on Go 1.25. No sustained live overhead, tail latency or ingestion benchmarks. |
| CI | IMPLEMENTED BUT UNVERIFIED | .github/workflows/test.yml has no hosted run. |
| Kubernetes validation | BLOCKED | kubectl config current-context returned no current context. No node coverage claims. |
| Additional sensing and infrastructure | NOT IMPLEMENTED | Network, file and credential probes, runtime identity enrichment, Kubernetes manifests, remote transport, Next.js, Prometheus and Grafana remain outstanding. |

## Verification record

Environment commands included git init, wsl -l -v, docker version, docker info, kubectl config current-context and a disposable Alpine check. See ENVIRONMENT.md. The Linux image ran make sensor, gofmt -w *.go, go vet ./..., go test -race -cover -v, go test -run ^$ -bench . -benchmem -count 3, go test -run ^$ -bench Apply -cpuprofile /tmp/cpu -o /tmp/test and go tool pprof -top -cum -nodecount=18 /tmp/test /tmp/cpu. Vet and performance measurements preceded the dependency upgrade. The final race suite passed with 31.9% Go statement coverage (evidence/upgraded.log). Fuzz seeds ran without an extended campaign. External integration runs are outside coverage. The first BPF load failed on an unresolved memcmp, corrected by explicit byte comparisons. A shell line ending error was corrected before the final lab.

## Security and release gates

The first govulncheck v1.1.4 run reported 14 reachable vulnerabilities (evidence/vuln.log). After upgrading the Docker toolchain to Go 1.26.12, cilium/ebpf to 0.22.0, pgx to 5.9.2 and x/text to 0.41.0, go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./... reported zero reachable findings and one module advisory (evidence/rescan.log). Use the Docker toolchain, since go.mod permits older versions. A limited PowerShell pattern search found zero selected private key headers, AWS access IDs or classic GitHub tokens (evidence/pattern-check.log). This is not exhaustive. No image scan or SBOM.

Only the short-lived sensor needs BPF and PERFMON. Name filtering cannot isolate a tenant. Never expose the local HTTP service remotely. See SECURITY.md for trust assumptions and DESIGN.md for the architecture and ABI. The in-memory grouping can miss siblings if parent exec was absent. A renamed child may lack an exit event. The snapshot reads only the latest 200 rows per endpoint. Replaying twice creates two runs. Fixed sleeps may race startup on slow systems.

Prioritize reliable batched ingestion, stronger workload scoping, late-event tests and a measured load campaign before extending deployment. No production readiness claim. Recommended portfolio wording in RESUME_BULLETS.md is limited to observed lab outcomes.
