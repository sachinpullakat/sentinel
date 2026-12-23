# Sentinel v1.0.0 · controlled Linux lab

This release packages original eBPF probes, a Go rule engine, bounded PostgreSQL recovery and an interactive recorded investigation. Start with the [README](README.md), [engineering decisions](CASE_STUDIES.md) and [scope review](FINAL_SECURITY_REVIEW.md).

The two kind nodes shared one VM kernel. Foreign pod attribution used expiring administrator-supplied bindings. Detection missed one out-of-window scenario. SQL commit is outside the reported latency boundary. The lab is not production-ready.

Only public-demo/ is intended for static hosting. No configuration secrets are required. Userspace and original documentation are Apache-2.0. The BPF component is GPL-2.0-only.
