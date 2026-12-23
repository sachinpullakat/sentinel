# Phase III decisions

The event-time decision and diagram are in [detection evaluation](DETECTION_EVALUATION.md). The disk acknowledgement and replay diagram is in [failure recovery](FAILURE_RECOVERY_REPORT.md). A fixed-format batch file with directory locking was chosen to avoid another database process. It requires POSIX sync semantics and careful recovery testing. The delivery goroutine now owns SQL, heartbeat writes and policy checks. Disk sync can still block the consumer. An [expiring workload inventory](workload.go) enables node-local evidence without API permissions. Earlier decisions below are historical.

---

# Design decisions

1. eBPF captures short tasks polling could miss. Its visibility extends across the Linux VM.
2. Raw scheduler tracepoints avoid a tracefs dependency. CO-RE relocates selected task_struct fields against BTF. Fork uses argument 1, exec and exit argument 0.
3. A single Linux Go package keeps the ABI, collector and policy path together. Separate CLI modes avoid running the HTTP server with sensor privileges.
4. One shared 1 MiB ring simplifies ordering compared with per-CPU perf buffers. Reservations fail under pressure. Four atomic counters track observed, filtered, reservation failure and submitted records.
5. One reader and one ordered consumer use a 1024-element channel. Drop newest avoids blocking the reader. A blocked stdout can delay shutdown. PostgreSQL replay groups writes in one transaction but issues individual statements.
6. Strict YAML maps event kind to ordered candidates. Kind and optional comm equality combine with count and optional previous kind. Changes require restart.
7. PID plus start_boottime separates reused IDs within a boot. First observed parent is retained. Walk at most 16 edges. Missing ancestors stop the walk. No restart continuity. Fork groups with its parent only if already cached.
8. FIFO eviction bounds process keys at 4096. Each group retains 64 observations. An idle gap above 300 seconds resets state on next use. Older timestamps are retained as evidence but skipped for detection. Cost per event is bounded by 16 links and 64 observations per candidate. Suppression starts at alert time. Risk accumulates emitted severity weights up to 100.
9. PostgreSQL JSONB preserves findings alongside indexed group and sequence. Random replay prefixes separate imports. Imports are deliberately distinct, so retry after ambiguous commit can duplicate data. No automatic retention. Audit and status update share a statement.
10. A future DaemonSet needs per-node boot identity before central grouping. Current collector has no Kubernetes API access.
11. The database and UI never request BPF permissions. A standalone snapshot avoids distributing reader tokens.
12. Limiting comm reduces volume and misses renamed descendants. Short windows and finite histories can miss long sequences.

## Version 1 ABI

72 little-endian bytes. Four u64 values at offsets 0,8,16,24 hold monotonic ns, task and parent boot start ns and current cgroup ID. Six u32 values from offset 32 hold PID, parent PID, current UID, current GID, kind (1 exec, 2 fork, 3 exit) and version. Offset 56 holds comm[16]. Fork credentials and cgroup describe the caller. The child can later change comm or credentials. No argv, environment or file contents. Numeric nanoseconds beyond JavaScript safe integer range can lose precision in the UI.

## Phase II decisions

13. Reuse one raw syscall entry attachment for both selected syscalls. x86-64 argument registers are CO-RE fields. Read a bounded prefix after checking comm. See SENSOR_VALIDATION_MATRIX.md for missed reads.
14. The new agent mode sends Findings directly to PostgreSQL. A 200 ms ticker and BATCH size bound buffering. One SQL statement inserts unique per-run sequence keys and upserts max risk only for newly inserted alerts. Retries reuse the same keys. A new run creates a new identity. No disk spool. At most four attempts with 2 s operation deadlines and 200/400/800 ms backoff. An ambiguous commit is counted unconfirmed. Shutdown limits further attempts after a drain budget.
15. Process state belongs to the consumer. Database work can block it. Drop-newest is deliberate, measured in recovery.log. Heartbeats and policy checks share this consumer. Slow writes may make an attached agent appear stale.
16. The policy table is append-only by version. An authenticated administrator can validate a draft or publish it. The consumer checks for a higher version on startup and after periodic flush. Activation resets correlation and includes version in group IDs. Operators should allow two heartbeat periods for visibility. Replay uses the file policy independently.
17. The SSE endpoint streams the newest 200 kernel records as replaceable snapshots. It sends once per second for five frames, then clients reconnect. This limits connection lifetime but misses intermediate activity under load. The incident list includes recorded imports. The static snapshot never auto-connects.
