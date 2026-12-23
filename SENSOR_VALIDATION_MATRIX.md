# Phase III sensor sign-off

[Final TestBPFProof](evidence/p3/local.log) observed exec, exit, both file modes and both connection attempts in the isolated cgroup. Fork is covered by the [preserved lifecycle capture](evidence/kernel.jsonl). [Separate-pod evidence](evidence/p3/pods.log) confirms loopback attempts in registered workload pods. The static path and endpoint restrictions below remain in effect. Both kind nodes shared one kernel.

---

# Linux collection

Docker Desktop WSL2 Linux 6.18.58.1, amd64. Clang BPF object, BTF CO-RE, raw tracepoints, BPF and PERFMON only with all other process capabilities dropped. Kernel records are 72 bytes. offsets 48 and 52 encode kind and version. Version 1 uses extra enum values rather than adding fields.

| Hook | Value and evidence | Limitation |
|---|---|---|
| sched_process_exec | 1, evidence/io.jsonl | Matching leader comm only |
| sched_process_fork | 2, evidence/kernel.jsonl | Fork identity may be lost after rename |
| sched_process_exit | 3, evidence/io.jsonl | Leader exit is not necessarily group exit |
| sys_enter, x86-64 openat 257 | 4 read mode, 5 non-read mode, /tmp/sentinel.test only | Literal pathname, no symlink resolution, flags reduced to access mode |
| sys_enter, x86-64 connect 42 | 6 or 7, IPv4 127.0.0.1 port 19000 or 19001 | Attempts only. Socket type, success, IPv6 and payload unknown |

scripts/work.c issues both kinds of file opens and TCP attempts against closed loopback ports. The monitor infers destination from exact comparisons in bpf/lab.c. No arbitrary address or pathname is transported. The test file is empty. The initial cold user-pointer read missed the first open. Touching the pathname before use made both visible (evidence/io.log and io.jsonl). Nonresident user memory and pointer races remain sources of error. The file probe does not measure successful writes. Filtering before emit means observed counts include all scheduler callbacks and only selected I/O callbacks. They do not count every syscall. A failed attach unwinds existing links. Clean shutdown closes links and flushes the ring. No independent post-detach kernel map inventory was collected.
