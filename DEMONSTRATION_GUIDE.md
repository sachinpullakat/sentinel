# Phase III · start here

For the static, read-only demo, open public-demo/index.html. No service is needed. To rebuild from the reviewed historical input run python scripts/demo.py. Only the public-demo directory should be considered for static distribution.

For an owned, isolated Docker Desktop lab, run in PowerShell 7 with Python, Node.js and Edge available. Use a new load output stem and copy any earlier local test artifacts first. Scripts write to evidence. Keep tests sequential. Kind deployment has a separate [runbook](KUBERNETES_VALIDATION.md).

```powershell
docker build -t sentinel-tools -f Dockerfile.tools .
./scripts/verify.ps1 -Sensors
./scripts/load.ps1 myrun 6000 10000 128
npm install --no-save --no-package-lock playwright-core
node scripts/browser.cjs
./scripts/ui.ps1
```

The UI test opens an automated browser, checks the authenticated stream and stops the temporary containers. For an interactive session follow the Linux instructions below. Use separate, long random tokens. Configure SPOOL_DIR on private durable storage for process restart recovery. For controlled outage tests run scripts/recovery.ps1 and scripts/crash.ps1. The long stability script takes roughly half an hour and replaces its prior stability outputs. Use a disposable copy for reproduction. The dashboard shows the last received heartbeat, so stale data during an outage cannot establish current disk occupancy.

---

# Phase II lab

Run on an isolated owned Docker Desktop Linux VM only. PowerShell 7, Python 3 and a current Docker CLI are required. The benchmark scripts start temporary containers, drop all capture capabilities except BPF and PERFMON, and share only the isolated database network namespace. Run each experiment alone. Do not edit the binary or workload during capture.

```powershell
docker build -t sentinel-tools -f Dockerfile.tools .
./scripts/verify.ps1
./scripts/lab.ps1
./scripts/load.ps1 repeat 6000 10000 128
./scripts/load.ps1 extended 30000 10000 128
./scripts/load.ps1 row 1500 100 1
./scripts/load.ps1 bulk 1500 100 128
./scripts/recovery.ps1
```

verify.ps1 builds lab.o, sentinel-bin and lab-work and runs the database-backed race suite. lab.ps1 retains the process-only replay workflow. The load script arguments are output stem, iterations, requested sleep in microseconds and batch capacity. The current script sets QUEUE=8192. For the disabled comparison use docker run --rm --network none --cap-drop ALL -v "${PWD}:/src" sentinel-tools sh scripts/baseline.sh. Use a fresh stem to preserve evidence. Read both the agent log and database summary before interpreting drops. Database containers are disposable.

For browser testing install playwright-core in a local npm project with Edge available. Run node scripts/browser.cjs for the static demo and ./scripts/ui.ps1 for an isolated live browser test. The latter launches a temporary loopback relay and restricts the browser to read operations. No public ports or persistent test tokens are required.

## Interactive lab

In a dedicated Linux VM, provide a private PostgreSQL URL through DATABASE_URL. Compile with make sensor, go build -o sentinel-bin . and gcc scripts/work.c -o /tmp/sentinel-lab. Start ./sentinel-bin agent with BPF and PERFMON capabilities. In a separate unprivileged process start ./sentinel-bin serve with the same database and independent random READ_TOKEN and ADMIN_TOKEN secrets. Open http://127.0.0.1:8080, check Stream and submit the reader token. In a clean disposable test environment create /tmp/sentinel.test and run /tmp/sentinel-lab 50 100000. Observe the paired file and loopback attempts. Expand an incident and compare event times and ancestry. Use an admin token only to validate a YAML draft or deliberately activate it. Stop via SIGTERM and check the final counters. Never deploy the lab API directly to the internet.
