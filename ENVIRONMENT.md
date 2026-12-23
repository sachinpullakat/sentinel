# Phase III environment update

A temporary two-node kind cluster ran on Docker Desktop using a project-specific kubeconfig. [Node evidence](evidence/p3/nodes.log) and [cleanup](evidence/p3/cleanup.log) supersede the initial environment table below. Independent physical kernels were not tested.

---

Windows build 26300, Intel model 197, 14 logical CPUs, 16.58 GB RAM. Docker Desktop 29.10.2, WSL2 docker-desktop only, kernel 6.18.58.1. kubectl lacks context. No native Go, Clang or psql on PATH. See verified checks below.

| Capability | Status |
|---|---|
| Linux x86-64 BTF, raw scheduler tracepoints, ring buffer | Supported and observed in evidence/probe.log and latest.jsonl |
| BPF and PERFMON | Requires explicit container capability grants |
| Default container tracefs events directory | Unavailable in initial Alpine check |
| Linux build and PostgreSQL | Supported via Docker, evidence/lab.log and integration.log |
| Kubernetes | Requires configuration, no current context |
| Other VMs and multi-node | Not tested |
| Native Windows capture | Unsupported |
