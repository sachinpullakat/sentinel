# Performance and resource review

Linux amd64 on Docker Desktop WSL2, Intel Core Ultra 5 225H. See [environment](ENVIRONMENT.md), [workload](scripts/work.c) and [runner](scripts/stability.sh). No explicit CPU quota. PostgreSQL ran in a separate container. One iteration requests two open modes on an empty file and two local connections. Generated rates below divide the expected records including exec and exit by wall time between harness timestamps. Rates are workload-specific.

| Evidence | Distinct SQL keys | P50 / P95 / P99 kernel-to-rule delay, µs | Peak RSS KiB |
|---|---:|---:|---:|
| [Phase II, 5 min](evidence/confirmed.txt) | 120,002 | 126 / 407 / 4,544 | 23,608 |
| [Phase III, 5 min](evidence/durable.txt) | 120,002 | 142 / 642 / 11,582 | 23,164 |
| [Phase III, 30 min](evidence/p3/stability.txt) | 450,006 | 151 / 461 / 3,983 | 25,676 |
| [Phase III, paced repeat](evidence/p3pace.txt) | 24,002 | 148 / 657 / 18,074 | 23,452 |
| [Burst](evidence/p3burst.txt) | 6,002 | 127 / 3,587 / 4,502 | 23,400 |
| [Higher intensity](evidence/p3pressure.txt) | 40,002 | 1,807 / 7,237 / 11,865 | 24,564 |

## Latency boundary and regressions

In [live.go](live.go), CLOCK_MONOTONIC is sampled just after Apply and group formatting. Subtracting bpf_ktime_get_ns from [the probe](bpf/lab.c) includes ring transfer, decoding, scheduling, queueing and rule evaluation, including stalls caused by earlier operations. It excludes the current spool write, database commit, API and browser. SQL percentile_disc operates on persisted observations. No per-event database latency distribution was measured.

At a requested 10 ms inter-iteration pause, 307.775 s became 311.603 s (390 versus 385 events/s). P95 increased about 58% and P99 about 155%. Agent CPU time sampled before shutdown rose from 10.31 to 17.04 seconds at 100 ticks/s, roughly 3.35% to 5.47% of one CPU. The second run wrote 63,389,696 bytes per /proc I/O. It overlapped local builds and kind setup. These are observed differences, not isolated causal estimates. The [earlier disabled control](evidence/disabled.txt) took 61.573 s for 6,000 iterations compared with [61.760 s enabled](evidence/p3pace.txt), a single unpaired difference. No reliable whole-host overhead inference.

The [prior in-memory formatter benchmark](evidence/compare.log) measured 181.2 ns/op median. The [ordered engine](evidence/p3/ordered-bench.log) measured 199.8 ns/op, about 10.3% higher, at 278 B/op and three allocations. There is no durable-only counterfactual or full factorial profile. The original CPU profile in [profile.log](evidence/profile.log) predates the spool.

## Stability reconciliation

[Raw results](evidence/p3/stability.txt) and [heartbeats](evidence/p3/stability.log) show 1,829.867 s including two one-second settles. The first leg used one producer for 45,000 iterations. The second used concurrent 45,000 and 22,500 iteration producers. The intermediate heartbeat is a sample, not a separate SQL count. Four times 112,500 plus three exec/exit pairs equals 450,006. Of 540,202 callbacks counted, 19,656 were filtered and 520,546 emitted and decoded. Cgroup isolation excluded 70,540 records from other authorized lab tests. All 450,006 in scope were durable and acknowledged with distinct keys. No measured queue or reservation loss. No attribution string was supplied for this run.

Average in-scope generation was 245.9 records/s. SQL first-to-last timestamp span was 1,829 s, about 246 rows/s. Agent user plus system time was 62.36 seconds at 100 ticks/s (3.41% of one CPU). Final RSS 23,000 KiB, write_bytes 221,372,416, sampled queue peak 120. Ring totals cover only callbacks reaching emit. Disk write traffic differs from occupied spool capacity.

The pressure run generated about 21,936 records/s over 1.824 s. SQL timestamps span 2.693 s, about 14,855 rows/s. Peak queue occupancy was 398. This brief burst does not establish sustainable capacity or locate saturation. Concurrent test activity, fixed ordering, limited repetitions and different pacing preclude extrapolation. See [failure experiments](FAILURE_RECOVERY_REPORT.md) for intentional overload.
