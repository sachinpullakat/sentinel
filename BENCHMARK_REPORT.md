# Phase III · current benchmark

The [stability evidence](evidence/p3/stability.txt) reconciles 450,006 in-scope records over 1,829.867 s. P95 was 461,099 ns from the BPF monotonic timestamp through rule evaluation. This excludes the current segment sync and SQL write. CPU, memory, workload pacing, tail regressions and throughput limits appear in [the performance report](PERFORMANCE_REGRESSION_REPORT.md). The earlier 407 µs P95 below used the same timing boundary on a different build. It is not a persistence measurement.

---

# Synthetic userspace measurements

Docker Linux amd64, Intel Core Ultra 5 225H, 14 Go processors. Host memory 16.58 GB. Original Go 1.25.14 tool image. No explicit CPU quota or separate warm-up. Go adaptive benchmark loops, default target one second, three repetitions. Run go test -run '^$' -bench . -benchmem -count 3 inside the tool image. New toolchains can differ.

[evidence/bench.log](evidence/bench.log) records a fixed 72-byte sample with zero-valued timing fields except start. Decode cost 4.924–4.971 ns/op. BenchmarkApply repeats one exec identity with one-second increments, three configured rules and alternating suppression. [CPU profile](evidence/profile.log) attributed 33.61% cumulative samples to fmt.Sprintf. Replacing both decimal key formatters with strconv.AppendUint reduced the median from 248.6 to 166.2 ns/op (33.1%). [After](evidence/optimized.log) still shows 270 B and three allocations per operation. To reconstruct baseline replace identity's body with return fmt.Sprintf("%d/%d",pid,start) and swap the strconv import for fmt.

TestLatency measured 10,000 synthetic Apply calls with race and coverage instrumentation on the optimized Go 1.25 build. P50/P95/P99 were 3486/4990/12674 ns (evidence/final.log). These include timer effects. Neither test measures live detection latency, database performance, collection throughput, overhead or loss under sustained load.

## Phase II · real kernel workload

Linux 6.18.58.1-microsoft-standard-WSL2 amd64, Docker Desktop on Intel Ultra 5 225H with 14 available Go processors, 16.58 GB host RAM. No explicit CPU or memory quota. PostgreSQL 16 shared a network namespace with the lab. Five rules. Each scripts/work.c iteration opens the same empty test path twice and makes two IPv4 loopback connect attempts. The producer sleeps after each iteration. No external target. User memory was touched before the first syscall. The controls are complete calls, not payloads. These are paced single-process experiments, not saturation capacity estimates.

| Evidence stem | Iterations | Requested pause | Distinct SQL events | P50 / P95 / P99 µs |
|---|---:|---:|---:|---|
| warm | 100 | 5 ms | 402 | 110 / 310 / 3587 |
| steady | 6000 | 10 ms | 24002 | 119 / 364 / 3584 |
| confirmed | 30000 | 10 ms | 120002 | 126 / 407 / 4544 |

Raw evidence is in evidence/<stem>.txt and .log. SQL percentile_disc uses the kernel monotonic timestamp to immediately after rule evaluation, excluding persistence of the current record. Times include prior database stalls. Do not interpret as alert delivery latency. confirmed took 307.775 s, about 390 events/s, 129057 callbacks reaching emit, 9055 filtered, 120002 emitted, decoded and committed, no counted ring or queue loss, 24 sampled peak backlog, 23608 KiB process high-water RSS. SQL timestamp span was 307.796 s. Before shutdown /proc user and system totaled 1031 ticks at 100 Hz, approximately 3.35% of one logical CPU averaged over producer duration. This includes startup and excludes DB CPU and kernel costs charged elsewhere. Timing is subject to concurrent development builds. steady used a 1024 queue, confirmed 8192. Both used 128-event maximum batches and a 200 ms flush tick.

The disabled 6000-iteration control in evidence/disabled.txt took 61.573 s compared with 61.377 s enabled in steady.txt. The difference is smaller than plausible scheduler variation. It cannot establish zero overhead. The initial longer.txt run reported 120002 committed but the harness exited after a duplicate kill while its mounted script changed, before SQL verification. confirmed reran from a copied script. The older warm, steady, longer, confirmed, single and batch experiments preceded the final policy refresh changes. Disregard Docker labels from hostname in those runs, which referred to the shared network namespace owner. See evidence/hostname-mismatch.log. Timing and counts are independent of that label.

[Batch comparison](PERFORMANCE_OPTIMIZATION.md) covers genuine bursts. [Reproduction](DEMONSTRATION_GUIDE.md) lists commands. No measurement proves losslessness. The 32-slot paused database experiment in evidence/recovery.log dropped 370 of 486 expected records, leaving 116 distinct keys. Heartbeat failed and later resumed. This is database unresponsiveness, not a verified TCP disconnect.

## Final build repeat

evidence/finalrun.txt records 24,002 distinct keys after 61.416 seconds, 127/350/3241 µs P50/P95/P99 kernel timestamp to detection, peak sampled queue 8, zero measured ring failures and queue drops. The full Docker ID matches the launcher. The repeat interruption in evidence/final-recovery.log reports 486 decoded, 354 dropped, 132 committed and SQL-confirmed, one retry and zero unconfirmed. This is a 32-slot saturation test, not the default steady workload.
