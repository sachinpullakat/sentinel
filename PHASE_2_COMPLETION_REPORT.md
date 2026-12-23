# Phase II review · partial completion

The original replay path remains available. The new agent writes kernel events continuously to PostgreSQL. All measurements are local. See DEMONSTRATION_GUIDE.md for exact commands. Nothing was published.

| Acceptance gate | Status | Evidence or gap |
|---|---|---|
| 1 Process lifecycle | COMPLETE AND VERIFIED | evidence/kernel.jsonl, io.jsonl and phase.log, lab leaders only |
| 2 Network attempts | COMPLETE AND VERIFIED | evidence/io.jsonl and confirmed.txt, two literal IPv4 endpoints only |
| 3 File attempts | COMPLETE AND VERIFIED | Same evidence, one compiled path, access mode only. See SENSOR_VALIDATION_MATRIX.md for cold-page misses |
| 4 Continuous ingestion | PARTIALLY IMPLEMENTED | live.go, evidence/confirmed.log and recovery.log. Bounded loss without durable offline buffering |
| 5 Original rule and correlation engine | PARTIALLY IMPLEMENTED | engine.go, policy.go and evidence/phase.log. Missed late event |
| 6 PostgreSQL persistence | COMPLETE AND VERIFIED | evidence/confirmed.txt and TestLabDB. Distinct keys, batch tail, replay and status audit checked. Temporary validation databases intentionally removed |
| 7 Controlled evaluation | COMPLETE AND VERIFIED | DETECTION_EVALUATION.md reports all outcomes including one miss |
| 8 Sustained kernel runs | COMPLETE AND VERIFIED | BENCHMARK_REPORT.md and evidence/confirmed.txt. No production capacity inference |
| 9 Tests | PARTIALLY IMPLEMENTED | TEST_COVERAGE_REPORT.md. Race, database, browser and fuzz checks exercised. Direct kernel branches outside coverage |
| 10 Backend-connected UI | PARTIALLY IMPLEMENTED | evidence/p3/public-1440.png, ui.log, offline.png and browser.log. SSE, incident expansion, current workload metadata, filtering and health. Policy API tested separately. No full workload inventory or browser status editor |
| 11 Kubernetes | BLOCKED | Five manifests validated in evidence/kube.log. No cluster context. KUBERNETES_VALIDATION.md documents remediation |
| 12 Security audit | PARTIALLY IMPLEMENTED | SECURITY.md and evidence/phase-scan.log. No independent penetration test, image audit or complete secret scan |
| 13 Reproduction | PARTIALLY IMPLEMENTED | DEMONSTRATION_GUIDE.md and scripts. Local Docker runs verified in stages. Fresh-machine reproduction outstanding |
| Hosted CI | IMPLEMENTED BUT UNVERIFIED | .github/workflows/test.yml. No hosted execution |
| Cross-pod runtime lookup | NOT IMPLEMENTED | No CRI inventory or Kubernetes client. Own cgroup only |

## Independent review and continuation checkpoint

1. Comm is mutable and globally visible. Enforce an explicit cgroup allowlist before increasing scope.
2. Cold user memory can defeat pathname observation. Track read failures and evaluate a kernel-resident path source in the lab.
3. Late events can silently miss policy matches. Add a bounded reorder stage, late counters and a new independent validation set.
4. No persistent spool. Size a bounded disk queue and test ambiguous database commits across process death.
5. Database pauses saturate the channel. Separate heartbeat and ingestion scheduling and instrument queue occupancy continuously.
6. Agent schema ownership is excessive. Separate migrations and create least-privilege roles with independent credentials.
7. No cross-pod attribution. Validate runtime metadata with workload churn on a dedicated cluster. Docker hostname attribution was incorrect under shared networking. The fixed launcher passes Docker's returned ID. evidence/ui.log verifies the matching ID.
8. Policy changes reset active correlation. Add version history, rollback and per-user audit before shared use.
9. The 200-row SSE window misses intervening records. Implement keyset pagination, resumable stream cursors and complete incident timelines.
10. Current measurements are paced, single-process, low replication. Repeat randomized paired runs, profile PostgreSQL waits and include node-wide CPU, network partitions, agent and API restarts. No TCP outage or multi-node claim.

Start with scripts/verify.ps1, check evidence/phase.log, and run scripts/load.ps1 next 6000 10000 128. Only run one named lab producer at a time. Use fresh output names. The five-minute benchmark was run before the final policy and attribution fixes. Keep historical labels separate from verified Docker identity.

## Final verification addendum

After fixing attribution, evidence/finalrun.txt matched the full Docker ID across 24,002 distinct keys. P95 was 350 µs. evidence/final-recovery.log confirms one retry and 354 queue drops during an intentional database pause. scripts/restart.sh ran inside the same network-isolated test setup as scripts/load.sh with a fresh PostgreSQL database. It restarted the agent and API and issued half the workload with the API stopped. evidence/restart.log shows two independent runs with 84 commits each and both inactive after shutdown. Abrupt process death, restart during an uncommitted batch and actual network partitions remain unverified.
