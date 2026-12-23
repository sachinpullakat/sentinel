# Current security policy

See [final security review](FINAL_SECURITY_REVIEW.md) for the release boundaries. Discuss vulnerabilities privately with the maintainer via GitHub private reporting if enabled. Until then avoid publishing sensitive evidence. Only the static recorded page is suitable for public hosting after review. Keep the agent, credentials, spool and operational logs private. The original notes below document historical limitations.

---

# Lab trust model

Use only an isolated owned Linux VM. Probes see scheduler activity VM-wide before filtering. A comm is mutable and spoofable. Another process named sentinel-lab can enter the capture. Cgroup ID alone establishes no container identity. A compromised agent, kernel or editable JSONL can forge the entire timeline. The recorded label indicates ingestion mode only.

Grant BPF and PERFMON solely to the short-lived capture process. Never serve externally. Local bearer tokens provide reader and investigator roles without TLS, rate limits or user attribution. Protect database credentials and evidence files using OS permissions. Treat policies as trusted administrator input. Validation constrains fields but does not sandbox YAML parsing. Avoid sensitive notes. Replay failures roll back the transaction. Preserve the capture and inspect the database before retrying. Monitor disk use manually.

Report issues privately to the maintainer via GitHub private vulnerability reporting when available. Withhold traces and tokens from public reports. Publication requires dependency review, secret scanning, licensing decisions and remote transport hardening.

## Phase II review

The live agent owns its lab schema and uses direct pgx authentication through DATABASE_URL. Trust mode is confined to disposable PostgreSQL instances on a network namespace without external interfaces. Never reuse this setup on a reachable network. API readers can view event metadata and policies. Admin POST can change incident state or activate a bounded 16 KiB rule document. There is no personal attribution, mutual TLS or per-user throttling. A 32-request concurrent cap limits API work. The loopback browser relay in scripts/ui.cjs is temporary, requires a random token and forwards only enumerated GET paths. Docker control is privileged, so it belongs only on the developer machine.

Scope includes the entire kernel before comm filtering. The name can be spoofed. An untrusted container can exhaust ring or database capacity. Only own cgroup inode equality allows optional launcher-provided metadata. Hostname is meaningful as a Docker ID only under the tested default configuration. Treat arbitrary deployment environment variables as assertions. Do not publish operational archives. Recorded HTML contains selected process metadata and no token. Use the static demo only after manual review.

go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./... reported zero reachable findings and one advisory in required modules (evidence/phase-scan.log). The scan excludes image packages, kernel, JavaScript and runtime configuration. Go module checksums verified locally. CI action tags and image bases remain mutable. No complete secret history or image vulnerability review.
