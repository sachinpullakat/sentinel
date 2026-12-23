# Phase III · final verification

[Final isolated run](evidence/p3/local.log) passed with no skipped or failed tests. Overall statement coverage was 78.5% for the only Go package, sentinel. [Function statement percentages](evidence/p3/local-functions.log) include Apply 97.2%, parse and decode 100%, ingest 83.3%, deliver 80%, sensor 82.8% and spool head 94.1%. Entry points main and serve were not exercised under coverage. This does not imply branch or path completeness. The [earlier run](evidence/p3/test-functions.log) reached 78.3%.

[Verification script](scripts/verify.ps1) with -Sensors rebuilt BPF, checked gofmt, ran vet, executed go test -race with PostgreSQL and real Linux BPF, and rebuilt the binaries. [Build log](evidence/p3/verify.log). Plain unprivileged CI omits gated tests unless their environments are supplied. The [first BPF test attempt](evidence/p3/timer-failure.log) timed out under unrelated event traffic. A periodic ticker fixed stimulus starvation. TestQueue intentionally increments a global counter, so the later in-process probe log can show queueDrops=1. Use isolated benchmark counters for loss. The [fuzz campaigns](evidence/p3/fuzz.log) are short smoke tests.

[Live browser](evidence/p3/live-browser.log) and [offline browser](evidence/p3/static-browser.log) exercised Edge using Playwright. The live check verified stream changes, timeline, ancestry, container ID, spool indicators and filtering. The browser was not run through an outage. [Recovery](FAILURE_RECOVERY_REPORT.md) is verified separately at the agent and SQL boundaries. Browser checks use plain JavaScript. The local validation above predates hosted Actions. See the repository Actions tab for hosted status.

---

# Phase II verification

The Linux package sentinel reached 61.9% statement coverage including an isolated PostgreSQL 16 integration test, with the race detector enabled. See evidence/phase.log, phase.cover and phase-functions.log. The package is the entire module. Functions parse, Apply, decode, Key, ParentKey, authorized and enqueue each reached 100%. Ingest reached 76.7%, replay 76.7%, API handler construction and callbacks 87.7%. No separate package percentage is inferred from function percentages.

Agent startup, main, serve and kernel paths are poorly represented by unit coverage. External kernel experiments have no Go coverage instrumentation. TestLabDB skips unless SENTINEL_TEST_DB=isolated and uses a fresh disposable database. The ordinary test suite cannot substitute for this run. TestHoldout includes one explicitly reported missed detection. Its pass condition checks regressions, not perfect classification.

Commands are in scripts/verify.ps1. Short two-worker Go fuzz campaigns in evidence/fuzz.log targeted Decode and Policy with three seconds per target. These are smoke tests. No extended fuzzing or hosted CI. The dashboard is plain embedded JavaScript, so TypeScript checks do not apply. The production build embeds HTML into a static Go binary.


[Local release image](evidence/p3/release-build.log) built successfully with docker build -q -t sentinel:review .
