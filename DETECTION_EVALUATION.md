# Phase III · bounded event-time validation

[Original failure](evidence/p3/before.log) reproduces a write at 4 ns arriving behind a read at 5 ns. The previous code returned immediately. [Current regression and scenarios](evidence/p3/local.log) show TestLateWrite passing and the original eight cases at TP 5, FP 0, TN 3, FN 0. This suite is now regression evidence.

[Version 3 labels](scripts/labels-v3.json) contain 35 separate, hand-authored synthetic scenarios in seven categories. A positive scenario should generate at least one alert. Each test uses fresh state. [Test code](v3_test.go) also compares counts. The ancestry cases use a dedicated known-parent rule. Labels were created separately from the original regression cases, by the same project team. They are not independent external validation.

| Expected | Alert | No alert |
|---|---:|---:|
| Positive | 19 | 1 |
| Negative | 0 | 15 |

[Observed outcomes](evidence/p3/v3.log) yield precision 19/19 = 100%, recall 19/20 = 95%, F1 38/39 = 97.44% and false-positive rate 0/15 = 0%. The sole missed file write exceeded the configured bound. The test explicitly records this known miss while passing the implementation checks. No claims about real-world attack accuracy follow.

```mermaid
flowchart LR
    A[Arrival] --> B{Compare with group watermark}
    B -->|within lateness| C[Sorted insertion in bounded history]
    B -->|too old| D[Keep evidence and count expiry]
    C --> E[Evaluate current and affected later targets]
    E --> F[Apply suppression and emit new alerts]
```

[Engine](engine.go) scopes process identity by cgroup, PID and boot start. The watermark is the greatest observed time per group. Default lateness 5 ms is inclusive, configurable via LATENESS_US from 0 through 10,000,000. No intentional sleep. Each group retains at most 64 records. Earlier prerequisites can trigger a newly completed sequence on arrival. Equal timestamps do not establish strict sequence order. Matching nonzero-time duplicates in history are ignored for detection. This is not global deduplication. Emitted alerts are not retracted. Missing parents, state eviction, cross-group reassignment, policy reload, suppression and restart can change outcomes. The 4,096-identity FIFO and 300-second idle reset bound state. See [performance comparison](PERFORMANCE_REGRESSION_REPORT.md).

---

# Controlled policy checks

Ground truth is whether a synthetic scenario should emit an alert, independent of incident count. TestControls in engine_test.go constructs ten observations across six independent scenarios with rules.yaml. Positive cases are launch, repeated burst and sequence. Negative cases are ordinary execution, single fork and expired window. Burst additionally expects only one alert after suppression.

| Expected | Alert | Quiet |
|---|---:|---:|
| Alert | 3 | 0 |
| Quiet | 0 | 3 |

Precision, recall and F1 equal 1 and false-positive rate equals 0 on these six hand-authored regression cases only. They were designed with the rules, use simplified identities, and include no independent attack corpus. See evidence/upgraded.log. Separately TestRecorded checks the original kernel sequence against launch, quiet, burst and lifecycle. The benign true command is a kernel filter control. Absence in the stream does not prove every normal workload is quiet.

## Phase II · scenario-level labels

scripts/labels.json supplies 12 independent regression scenarios with expected alert counts. TestLabels uses fresh rule state per case. Six positive and six negative cases matched (TP 6, FP 0, TN 6, FN 0). Exact counts check suppression and sequences too.

scripts/holdout.json was written separately after the rules and includes boundary and ordering cases. No tuning was applied against this set. TestHoldout in evidence/phase.log recorded TP 4, FP 0, TN 3, FN 1. Precision 100%, recall 80%, F1 88.9%, false-positive rate 0/3. The missed write had an older timestamp than a previous read. The engine skips late records. These are hand-labelled synthetic cases from the same author, with no independent population sampling. Do not pool the suites or treat these results as attack detection rates. The kernel validation checks data flow separately. See BENCHMARK_REPORT.md for monotonic detection delay.
