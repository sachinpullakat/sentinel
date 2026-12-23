# Phase III · evidence questions

- **Why can the SQL writer report more commits than its process decoded?** Restart replay can deliver durable records from an earlier run. [Crash log](evidence/p3/crash.log).
- **Where does latency stop?** Immediately after evaluation and group formatting. Disk sync, commit and the browser are later operations. [Timing source](live.go).
- **Why can late prerequisites trigger new alerts?** Sorted insertion revisits affected later records within bounded history. Existing alerts are never withdrawn. [Engine](engine.go).
- **How do two kind nodes differ from two physical hosts?** These containers share a VM kernel. Node-scoped cgroup bindings exclude other workloads. [Cluster review](KUBERNETES_VALIDATION.md).
- **What remains after a pod is deleted?** Committed database rows can remain. The test emptyDir cannot preserve pending segments across pod deletion. [Recovery](FAILURE_RECOVERY_REPORT.md).

Earlier questions describe historical implementation stages. The current source and reports take precedence.

---

# Source review questions

1. **Why trace exec?** It identifies successful image replacement.
2. **Why trace fork separately?** A child can exist without a subsequent exec.
3. **Why might exit be missing?** The child may change comm before exiting.
4. **Which task is read on fork?** The second raw tracepoint argument.
5. **Why read real_parent?** It identifies the kernel parent relationship at observation.
6. **Why filter pid against tgid?** To exclude nonleader threads.
7. **Does leader exit prove group exit?** Other threads may still run.
8. **Why BTF?** It supplies kernel type and field layout information.
9. **What does CO-RE relocate?** Compiled accesses to kernel fields such as start_boottime.
10. **What protects kernel memory?** The verifier constrains allowed reads and helper use.
11. **Why avoid argv?** Arguments can carry secrets.
12. **Why is comm weak attribution?** A process can rename itself.
13. **Where is the schema checked?** A C size assertion and Go length and version checks.
14. **Why little endian?** The lab targets x86-64 Linux.
15. **Why can clocks differ?** Boot time includes suspension while monotonic time excludes it.
16. **How large is the ring?** One MiB.
17. **Why count failed reservations?** No record reaches Go for those events.
18. **Why atomic increments?** Multiple CPUs update shared counters.
19. **How does cancellation wake a reader?** A one-second deadline bounds idle waiting.
20. **What closes the links?** Deferred Close calls in sensor.
21. **Who closes the queue?** The producing goroutine after sensor returns.
22. **What if the queue fills?** enqueue drops the incoming record and increments drops.
23. **Why one consumer?** It serializes mutable policy state.
24. **Can shutdown hang?** A blocked stdout write can stall the consumer.
25. **Why use start time?** It distinguishes successive users of one PID.
26. **What separates database imports?** A random run prefix.
27. **Why cap walks?** Cycles or deep ancestry must terminate.
28. **What happens to missing parents?** Their ID can appear as the last unresolved edge.
29. **What replaces LRU?** FIFO eviction at 4096 observed identities.
30. **Are exits removed immediately?** No, bounded history remains available.
31. **What indexes rules?** A Go map from kind to ordered slices.
32. **What rejects unknown fields?** YAML KnownFields on the decoder.
33. **Why unique IDs?** Suppression timestamps are keyed by ID.
34. **What counts toward burst?** Matching forks in the current group and window.
35. **Is the window inclusive?** An observation exactly at the duration is retained.
36. **What triggers lifecycle?** An exit following an earlier exec within ten seconds.
37. **Can equal timestamps prove ordering?** The previous-kind test requires strictly earlier time.
38. **What happens to late records?** They retain risk but skip evaluation.
39. **How can history truncate a match?** More than 64 observations can evict relevant evidence.
40. **What does suppression change?** It prevents another alert before its interval ends.
41. **Why cap risk?** It bounds additive policy points at 100.
42. **Is risk calibrated?** No statistical calibration was performed.
43. **What identifies an incident?** The run-prefixed correlation group.
44. **What protects replay atomicity?** A PostgreSQL transaction.
45. **Why could retry duplicate data?** Every replay creates a fresh prefix.
46. **Why use JSONB?** It preserves nested rule evidence without many joins.
47. **What helps group lookup?** The composite timeline index.
48. **Why parameterize notes?** Values remain separate from SQL syntax.
49. **What makes status audit atomic?** A data-modifying CTE feeds the audit insert.
50. **Where are permissions checked?** The /v1/ handler checks bearer tokens and HTTP method.
51. **What limits status input?** MaxBytesReader caps the body at 2048 bytes.
52. **Why no public hosting?** The service assumes loopback and lacks TLS and rate limits.
53. **How is the demo isolated?** It embeds recorded evidence locally.
54. **What does a cgroup ID establish?** A kernel grouping at observation time.
55. **Why avoid inferring pods?** There is no trusted runtime mapping.
56. **How would multi-node keys change?** Add node and boot identity before process keys.
57. **What does race testing prove?** Only that executed paths exposed no detected race in that run.
58. **Why profile cumulative cost?** It attributes called work to callers.
59. **What improved formatting?** strconv.AppendUint writes into a local buffer.
60. **Why avoid extrapolating throughput?** The microbenchmark excludes collection, contention and storage.

61. **Why does the file probe miss some calls?** A no-fault user memory read can fail before the page is resident.
62. **What exactly does DetectionNS include?** Time from the BPF event timestamp through ring transfer, queueing and Apply, before the current database write.
63. **Why is an ambiguous database response tricky?** The server may already have committed. insertLive reuses event keys and only aggregates new rows.
64. **Why can an active probe have a stale heartbeat?** The writer and heartbeat share the ordered consumer.
65. **Can the SSE view count every event?** It replaces a bounded snapshot and is unsuitable for complete accounting.
66. **How does an updated policy affect existing state?** The agent replaces its engine and changes its incident grouping prefix.
67. **How is attribution constrained?** The current agent checks its own cgroup inode and cannot map arbitrary pods.

## Timed explanations

**30 seconds.** Sentinel is a Linux runtime security lab. I followed a process from a kernel tracepoint through a Go rule engine into PostgreSQL. The most instructive failure happened when a database pause filled the queue. After separating disk buffering from SQL delivery, the same test retained all 486 records.

**60 seconds.** eBPF runs verified programs at selected kernel hooks. A shared ring transfers fixed-size records to Go. The engine uses cgroup, process ID and start time to distinguish identities. It reevaluates bounded history when records arrive out of order. One deliberately late write still falls outside the allowed interval. I also tested a database outage, killed the agent after it had synced a batch, and verified that its replacement delivered 2,002 distinct records. Acknowledging local storage and committing to PostgreSQL are different milestones. The distinction matters when interpreting the latency numbers.

**Three minutes.** Spend the first minute tracing the lab shell in the recorded demo. Show the process identifiers, the fork threshold and the exit sequence. Explain how the verifier constrains BPF, where ring reservations fail, and why the file and connection records represent attempts. In the second minute, show the database-pause counts in CASE_STUDIES.md. Follow a batch through file sync, directory sync, SQL conflict handling and deletion. Explain the full-disk policy and why the last unsynced batch remains vulnerable. In the final minute, show the measured latency boundary and the missed late write. Explain that the two kind nodes shared a kernel and used temporary inventory. Finish with the experiments needed for production, including independent nodes, persistent volumes, partition tests, authenticated remote transport and operator audit.
