# Sentinel

**eBPF-powered Linux runtime security engine**

[Open the recorded interactive demo](https://sentinel-runtime-security.vercel.app/) · [Engineering case studies](CASE_STUDIES.md) · [Source](https://github.com/sachinpullakat/sentinel) · [Evidence guide](evidence/README.md)

Sentinel is an eBPF runtime security lab by [Sachin Pullakat](https://github.com/sachinpullakat). It traces selected Linux process, file and network activity, correlates events in Go, and writes findings to PostgreSQL through a bounded disk spool. An authenticated browser view follows evidence from a process to an incident.

**Scope** · Linux x86-64, BTF, authorized isolated workloads named `sentinel-lab`. Only the [specified test path and loopback destinations](SENSOR_VALIDATION_MATRIX.md) are instrumented. The policies flag deliberately benign behavior. This is an open-source release candidate for review, with [production gaps](PHASE_3_COMPLETION_REPORT.md).

[Open the offline investigation locally](public-demo/index.html) · [Engineering report](PHASE_3_COMPLETION_REPORT.md) · [Security](FINAL_SECURITY_REVIEW.md) · [Kubernetes evidence](KUBERNETES_VALIDATION.md)

![Recorded Sentinel investigation](evidence/p3/public-1440.png)

## What the lab demonstrated

| Experiment | Observed result |
|---|---|
| [Stability](evidence/p3/stability.txt) | 450,006 distinct PostgreSQL rows in 30 min 30 s. P95 from kernel timestamp through rule evaluation was 461 µs. |
| [PostgreSQL pause](FAILURE_RECOVERY_REPORT.md) | 132 of 486 retained before buffering, 486 of 486 afterward |
| [Crash recovery](evidence/p3/crash.log) | A replacement process delivered 2,002 records from 66 retained segments |
| [Workload identity](evidence/p3/pods.log) | Two kind nodes sharing one kernel. Each separate workload pod used an administrator-issued, expiring cgroup binding. |
| [Classification](DETECTION_EVALUATION.md) | 34 of 35 scripted scenarios correct. A write outside the lateness bound was missed. |
| [Verification](evidence/p3/local.log) | Race-enabled Go suite with PostgreSQL and Linux eBPF, 78.5% statement coverage |

![Measured recovery and evaluation delay](docs/measurements.svg)

The paced workload does not measure maximum throughput. [Performance analysis](PERFORMANCE_REGRESSION_REPORT.md) reports longer tail delays on the five-minute comparison and explains the measurement boundary.

## Quick start

Open `public-demo/index.html` in a browser for a self-contained recorded session. It has no API client, credentials or control endpoints.

For a fresh lab, use PowerShell 7, Docker Desktop Linux containers on an isolated BTF-enabled amd64 VM and Python 3. Review [host visibility](SECURITY.md) first. The agent needs BPF and PERFMON. Never run these probes against unapproved workloads.

```powershell
docker build -t sentinel-tools -f Dockerfile.tools .
./scripts/verify.ps1 -Sensors
./scripts/load.ps1 myrun 6000 10000 128
```

Choose a fresh output stem. Inspect `evidence/myrun.txt` and `evidence/myrun.log`. The harness removes its disposable database. For live browser verification install Playwright Core with Edge present and run `./scripts/ui.ps1`. [Full runbook](DEMONSTRATION_GUIDE.md) includes interactive startup and failure tests.

## How it works

```mermaid
flowchart LR
    T[Scheduler and syscall entry] --> B[CO-RE lab filters] --> R[Ring buffer]
    R --> Q[Go decoder and queue] --> G[Cgroup and process identity]
    G --> E[Bounded event-time history] --> F[Rules and risk]
    F --> S[Checksummed local batches] --> W[Retry worker]
    W --> P[(PostgreSQL)] --> A[Loopback API] --> U[Investigation UI]
    P -->|commit acknowledged| D[Remove delivered segment]
```

See [design decisions](DESIGN.md), [ordered correlation](DETECTION_EVALUATION.md), [replay guarantees](FAILURE_RECOVERY_REPORT.md), [test coverage](TEST_COVERAGE_REPORT.md) and the [learning guide](LEARNING_GUIDE.md).

## Release

No repository or site has been published. Only `public-demo/` is intended for static hosting. See [release notes](RELEASE.md). Userspace and original documentation use [Apache-2.0](LICENSE). The BPF component uses [GPL-2.0-only](bpf/LICENSE).

## Repository map

The C sensor is in **bpf/**. The root Go package contains the decoder, correlation engine, spool, database writer and loopback API. **rules.yaml** supplies the starter policy. **deploy/** contains the kind lab manifests, **scripts/** contains validation harnesses and **evidence/** contains reviewed records.

```mermaid
flowchart LR
    Admin[Expiring pod inventory] --> DS[DaemonSet]
    DS --> A[Agent on kind control plane]
    DS --> B[Agent on kind worker]
    A --> DB[(PostgreSQL)]
    B --> DB
    DB --> API[API deployment]
```

For the race suite with isolated PostgreSQL and kernel probes run `./scripts/verify.ps1 -Sensors`. Hosted CI uses nonprivileged checks. See the [ordering diagram](DETECTION_EVALUATION.md), [recovery sequence](FAILURE_RECOVERY_REPORT.md), [benchmark commands](DEMONSTRATION_GUIDE.md) and [private disclosure instructions](SECURITY.md).
