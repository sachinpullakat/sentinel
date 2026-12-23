# Security review · isolated lab release

**Distribution boundary.** Review the source and sanitized static demo separately. Never host the agent, PostgreSQL, evidence directory or live API on Vercel. The [offline builder](scripts/demo.py) limits the input to one reviewed lifecycle case, removes network and admin code, escapes embedded data and rejects unexpected notes. [Hosting headers](public-demo/vercel.json) disallow outbound connections. Review the sample again if regenerating.

**Kernel and identity.** Linux capabilities BPF and PERFMON are privileged. Raw tracepoints observe the VM before filtering. A task name is mutable. Exact user pointers can fault or change. A cgroup inode match depends on the supplied runtime metadata being trustworthy and current. [Kubernetes validation](KUBERNETES_VALIDATION.md) describes the administrator's role, expiry and shared kernel.

**Control plane.** The API listens on loopback, uses separate bearer roles and limits concurrent requests. The service test exercises unauthorized access, read-only denial, policy validation and status updates. The UI keeps credentials in page memory. There is no remote TLS termination, federated identity, tenant isolation, per-user audit or time-based rate limiting. Private lab PostgreSQL uses trust solely on Docker network-none tests, or generated passwords in kind. Agent schema ownership and shared credentials in kind require separation before any real deployment. SQL access is a trust boundary. Configured policies can deliberately suppress detection. Do not assume hot-loaded policy continuity during restart or outage.

**Local disk.** [Spool implementation](spool.go) requires an owner-only directory with an exclusive lock and creates 0600 files. Use a trusted parent directory and dedicated encrypted local filesystem. Checksums detect damage, not malicious replacement. Disk quotas cover segment bytes, not database retention, directory overhead or other processes. Protect backups. No automatic event or audit retention. See [failure review](FAILURE_RECOVERY_REPORT.md).

**Scans.** [Go module verification and govulncheck v1.11.0](evidence/p3/release-scan.log) found no reachable known Go vulnerability and one module advisory outside detected call paths. [Gitleaks v8.24.3](evidence/p3/secrets.log) reported no leaks in its directory scan. The scans do not establish absence of secrets in excluded files or cover all OS packages, image layers, Git history, JavaScript or kernel security. See GitHub Actions for subsequent hosted checks. Pin action/image digests and review third-party licenses before distribution.

## Remaining risks in priority order

1. VM-wide instrumentation with spoofable process names.
2. User-memory faults and unobserved exit or syscall outcomes.
3. Late evidence outside the event-time and history bounds.
4. Queue loss or rejected batches when capacity is exhausted.
5. Unflushed batches and volume deletion on pod loss.
6. Stale pod inventory and shared-kernel interference.
7. Database permissions and lack of network transport hardening.
8. File policy fallback before the first successful database refresh.
9. Snapshot truncation and stale dashboard status during database loss.
10. Limited hardware, workload variety and replicated performance measurements.

These constrain use to authorized lab investigation. Report issues as described in [SECURITY.md](SECURITY.md).

[Final release directory scan](evidence/p3/release-secrets.log) used the same pinned Gitleaks image as CI after assembling the static release and reported no leaks.
