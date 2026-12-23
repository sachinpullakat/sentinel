# Phase III measurements

For event-time processing, durability costs, current comparisons and statistical limitations see [performance regression review](PERFORMANCE_REGRESSION_REPORT.md). Earlier optimization evidence follows.

---

# Performance review

The Phase I 33.1% median reduction was a Go 1.25 formatter experiment with three runs per version. scripts/compare.sh reconstructs the baseline on current code in a temporary directory. In evidence/compare.log, formatting took 255.2–273.0 ns/op versus 179.1–183.0 with AppendUint. Medians 261.6 and 181.2 imply 30.7% lower cost on Go 1.26.12. Both variants allocated 278 B/op in three allocations. Fixed order and short samples limit inference.

## Database batching

Evidence in single.txt and batch.txt under evidence compares BATCH=1 with 128 using 1,500 iterations, 100 µs requested sleep, queue capacity 8192 and fresh isolated PostgreSQL containers. Each group contained one exec, one exit and 6,000 I/O attempts. Both persisted 6,002 distinct keys. One statement per event allowed a queue peak of 5,547 and P95 detection delay of 3291.65 ms. A single SQL statement expanding a JSON array with aggregate incident upsert reduced sampled peak to 193 and P95 to 4.45 ms. SQL timestamp span fell from 3.824411 to 0.303649 seconds. This is the effect of batching under a burst, not a general database speedup. Larger batches can delay low-rate persistence up to the 200 ms tick in an idle system. One run per setting, no randomized order, producer pacing subject to scheduling. This is queue and SQL timing evidence, not a new CPU flame graph.
