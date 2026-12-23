# Sentinel · selected engineering outcomes

## Three bullets

- Built a Go and eBPF runtime monitor for Linux process, file-open and loopback connection events. Persisted 450,006 distinct events in a 30-minute Docker lab with 461 µs P95 from kernel timestamp through rule evaluation. [Run](evidence/p3/stability.txt)
- Corrected late-event correlation and added checksummed disk buffering, improving retention from 132/486 to 486/486 during a PostgreSQL pause and recovering 2,002 records after forced agent termination. [Regression](evidence/p3/local.log) · [Recovery](FAILURE_RECOVERY_REPORT.md)
- Validated a Kubernetes DaemonSet on two shared-kernel kind nodes, matching alerts to separate pods using administrator-supplied cgroup bindings. Reached 78.5% Go statement coverage in race-enabled lab tests. [Pods](evidence/p3/pods.log) · [Tests](evidence/p3/local-functions.log)

## Two bullets

- Built a Linux eBPF and Go monitor that persisted 450,006 process, file and loopback network records during a controlled stability run. [Benchmark](evidence/p3/stability.txt)
- Recovered 2,002 buffered events after an agent crash and verified workload attribution on two kind nodes sharing one Linux kernel. [Crash](evidence/p3/crash.log) · [Cluster](KUBERNETES_VALIDATION.md)

Use this AI-assisted project wording only for work personally understood and reproducible.
