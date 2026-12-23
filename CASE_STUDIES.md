# Four engineering decisions in Sentinel

## 1 · Why a queue lost 354 records

The first consumer evaluated each event and waited for PostgreSQL. A database pause filled its 32-slot channel. The ring still delivered all 486 events, but only 132 reached the database. The queue dropped the newest arrivals while the consumer waited. [Before](evidence/final-recovery.log)

The consumer now syncs checksummed files and their directory. A separate writer retries the oldest file and removes it after SQL acknowledgement. Unique event keys make a repeated submission safe. The same pause retained all 486 distinct keys. In a separate crash test, a replacement agent recovered 2,002 keys from 66 segments. [After](evidence/p3/recovery.log) · [Crash test](evidence/p3/crash.log)

The change costs disk writes and time. The default quota is 64 MiB. A full spool rejects new batches, a corrupt head stops delivery, and a crash can still lose a batch in memory. [Acknowledgement boundaries](FAILURE_RECOVERY_REPORT.md)

## 2 · The write that arrived one nanosecond late

A read at time 5 arrived before a write at 4. Discarding every event behind the watermark suppressed a valid alert. [Failing test](evidence/p3/before.log)

The evaluator inserts late observations into a sorted 64-record history and revisits affected targets. It avoids an intentional wait on every event. A FIFO bounds identities at 4,096. This trades complete historical reconstruction for bounded memory. The original regression passes. The expanded suite still missed a write older than the default 5 ms allowance. [Evaluation and results](DETECTION_EVALUATION.md)

## 3 · Where the latency measurement ends

The [C probe](bpf/lab.c) uses scheduler tracepoints and syscall entry to observe matching leaders, a single file path and two loopback ports. Go checks the fixed binary schema delivered through a shared ring. Open and connect events describe attempts. No command line, file content or packet payload is recorded.

During the [stability run](evidence/p3/stability.txt), 520,546 records reached userspace. Cgroup filtering excluded 70,540. The remaining 450,006 matched the distinct SQL count. The P95 of 461 µs ends after rule evaluation and grouping, before the current disk write. The [paced and burst comparisons](PERFORMANCE_REGRESSION_REPORT.md) explain why this cannot predict peak capacity.

## 4 · Which workload produced the connection?

A shared network namespace had made hostname-based attribution unreliable. In the Kubernetes lab an administrator queried container identity and cgroup inodes, then supplied a node-specific inventory with a 15-minute lifetime. The DaemonSet matched one connection attempt from each of two separate test pods. The agents could not list pods themselves. [SQL and inventory](evidence/p3/pods.log) · [Replacement and RBAC](evidence/p3/workloads.log)

Both kind nodes share one kernel. An expired binding requires refresh. Automatic discovery, independent node failures and stale inode reuse need separate validation.
