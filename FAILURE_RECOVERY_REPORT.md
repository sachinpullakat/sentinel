# Database interruption and crash recovery

## What failed

The previous ordered consumer both evaluated rules and wrote to PostgreSQL. During a pause it waited for database timeouts while the sensor continued enqueueing. In the [Phase II repeat](evidence/final-recovery.log), the 32-slot queue dropped 354 of 486 decoded events. The ring reported zero reservation failures. The remaining 132 were present as distinct keys. There was no intervening HTTP agent transport. [Another earlier run](evidence/recovery.log) retained 116. Scheduling matters.

## What changed

```mermaid
flowchart TD
    A[Decoded event] --> B{Queue space?}
    B -->|No| C[Count newest drop]
    B -->|Yes| D[Evaluate and batch]
    D --> E[Write private temporary file and sync]
    E --> F[Rename and sync directory]
    F --> G[Durable acknowledgement]
    G --> H[Verify oldest segment]
    H --> I[Insert with unique event keys]
    I -->|ambiguous or failed| H
    I -->|SQL success| J[Unlink and sync directory]
```

The consumer owns detection and local writes. A single delivery goroutine retries with backoff from 100 ms to 2 s and two-second SQL deadlines. Shutdown gives the writer an eight-second drain budget checked between operations. A blocked operation may extend that. See [live.go](live.go) and [spool.go](spool.go).

A batch is durable only after file sync, rename and directory sync. The default flush tick is 200 ms and default batch is 128. Power loss or process death before that boundary can lose records. A unique run prefix plus sequence travels in the saved JSON. SQL retries reuse it. An ambiguous acknowledgement can cause repeated submissions. The Committed counter counts acknowledged batch members, including previously inserted keys. Verify unique SQL rows separately. Delivery after durable acknowledgement is at least once conditional on retained healthy storage, retry and database availability. Correlation state itself does not survive restart.

The default 64 MiB quota counts segment bytes including headers, excluding filesystem overhead. Configurable SPOOL_MIB accepts 1–8192. There are at most 16,384 queued segments and 32 MiB per segment. New batches exceeding limits are rejected and counted as unconfirmed. A corrupt head fails delivery rather than skipping evidence. Preserve the directory for investigation. SHA-256 detects accidental changes without authenticating them. Only one process may lock a directory. An incomplete .partial is discarded on reopen. The default /tmp/sentinel-spool and the Kubernetes emptyDir do not survive container or pod deletion. Use a dedicated persistent local volume for longer retention.

## Evidence

| Run | Result |
|---|---|
| [Same pause after change](evidence/p3/recovery.log) | All 486 expected rows, 486 distinct keys. SQL P95 kernel-to-rule delay 3.207 ms. The last sampled heartbeat precedes the last batch. |
| [Kill during pause](evidence/p3/crash.log) | 2,002 durable before SIGKILL, 0 committed, 66 segments totaling 877,698 bytes. RSS 20,964 KiB. New agent recovered 2,002 distinct keys with no remaining segments. |
| [Unit and DB checks](evidence/p3/local.log) | Private-directory enforcement, exclusive open, partial-file removal, checksum and truncation failures, quota rejection, duplicate SQL submission and tail flush. |

The [crash script](scripts/crash.ps1) pauses PostgreSQL, runs 500 iterations, waits six seconds and kills the agent, then restarts against the same filesystem for eight seconds before unpausing. The first observed complete count came 522 ms after unpause including polling, about 3,835 rows/s over that observation interval. SQL timestamps span 234 ms. Neither number measures per-event persistence delay. No node failure, power-cut test or exactly-once guarantee.

To reproduce after verification run `./scripts/recovery.ps1` and `./scripts/crash.ps1` separately with no other lab producer. Save stdout to new paths. The first script uses 16-event batches and a 32-slot queue. The crash script uses 32 of each.
