# Phase III · follow an acknowledgement

Trace a kernel record through sensor_linux.go, engine.go, live.go and spool.go. Compare the UID and cgroup of a fork caller with the child identity. Calculate the difference between 520,546 decoded and 450,006 acknowledged in [the stability run](evidence/p3/stability.txt) and explain the exclusion counter. Predict which crash points can lose an event, then inspect [the recovery log](evidence/p3/crash.log). Compare a duplicate SQL replay with a repeated real syscall. Explain why an administrator-signed-off inventory can still become stale. The current architecture and measured boundaries supersede earlier exercises.

---

# Trace one process

Start with evidence/kernel.jsonl. A Linux process is an execution context with memory, credentials and threads. fork creates a child. exec replaces the program image. System calls transfer control from userspace to kernel code. A scheduler tracepoint observes a lifecycle transition even if the process disappears before a polling loop wakes up.

Containers share the kernel. Namespaces change what tasks can see, including PID numbering. Cgroups organize resource accounting. The kernel task IDs in this lab can differ from shell-visible IDs. A Kubernetes DaemonSet would schedule an agent on eligible nodes. Matching IDs to pods needs a separate trusted inventory.

Read bpf/lab.c alongside DESIGN.md. The verifier checks pointer use and bounded execution before attachment. BTF describes types. CO-RE adapts field offsets during loading. Maps provide shared kernel state. Ring reservation grants space for a record until submit. Watch how emit returns early when full.

In sensor_linux.go, follow the reader into decode in event.go. The channel separates scheduling of collection and analysis. Only the consumer mutates Engine. A second consumer would require synchronization and ordering. Trace Apply through the recorded test. Draw separate arrows for ancestry and incident membership. Compare the index on kind to a scan of all rules.

In service.go follow replay across commit, then query a timeline. A B-tree on group and ID supports ordered equality lookups but adds write cost. The current snapshot API limits by ID globally. Analyze sampled CPU time in evidence/profile.log. Cumulative time includes callees. Read BENCHMARK_REPORT.md before interpreting a short run. Precision asks how many positives were correct. Recall asks how many labelled positives were found.

## Exercises

1. Change a copied launch rule and predict TestRecorded.
2. Add an exact suppression-boundary test.
3. Exercise missing parents with an isolated fork.
4. Show PID reuse under different start times.
5. Test a parent chain deeper than 16.
6. Reverse two events and measure missed matches.
7. Add tests for duplicate YAML IDs.
8. Fuzz the version and length fields.
9. Compare queue capacities under a delayed consumer.
10. Add an explicit late-event counter.
11. Benchmark 64 rules against one kind.
12. Compare EXPLAIN ANALYZE with and without the timeline index on disposable data.
13. Interrupt replay and verify rollback.
14. Verify a reader cannot resolve an incident.
15. Add a labelled negative sequence and recalculate recall.
16. Document which evidence survives a database restart.
17. Profile history allocations and compare a circular array.

## Phase II lab

Trace scripts/work.c through the x86-64 argument reads in bpf/lab.c. Explain why a connect attempt can be real even if no listener is running. Locate CLOCK_MONOTONIC in live.go and find where database delay is excluded. Compare the queue peak and latency distribution in single.txt and batch.txt. Reconcile 486 generated events with the queue drops and database count in recovery.log. Finally, design a bounded lateness buffer for the false negative in holdout_test.go and write a new independent validation set before changing the implementation.
For a timed walkthrough, use the final section of [interview preparation](INTERVIEW_PREPARATION.md) alongside the [four evidence-backed case studies](CASE_STUDIES.md).
