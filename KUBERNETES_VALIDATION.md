# Kubernetes validation · completed local experiment

[Creation log](evidence/p3/cluster.log) and [node list](evidence/p3/nodes.log) show two Ready kind nodes running Kubernetes v1.32.5 on the **same** Docker Desktop WSL2 kernel. The test used kind v0.29.0 from the neighboring NexusFlow tools directory without modifying that project. A private kubeconfig isolated this run from other contexts.

| Check | Result |
|---|---|
| Deployment | [Rollout](evidence/p3/deploy.log) and [resources](evidence/p3/resources.log) show a DaemonSet, API, service and database. A missing local image initially delayed readiness. |
| Privileges | [Lab manifest](deploy/lab.yaml) drops all capabilities then adds BPF and PERFMON to the agent. No mounted service token. [Authorization check](evidence/p3/workloads.log) returned no for listing pods. |
| Attachment and restart | [Agent logs and SQL](evidence/p3/workloads.log) show BTF, attachment, committed heartbeats and replacement. Two original agent-local workloads and one replacement generated 42 records each and three incidents. |
| Separate pods | [Inventory and SQL](evidence/p3/pods.log) match cgroups 9834 and 10050 to separate workload container IDs, pods, namespace and nodes. Each produced one connection attempt alert on loopback port 19001. The worker also recorded earlier unsuccessful client launches before the lab supplied a database user. |
| Cleanup | [Both test nodes removed](evidence/p3/cleanup.log). No active cluster is implied. |

The kernel is shared across kind nodes. Agents see cross-node callbacks and exclude unrelated cgroups in userspace. This does not demonstrate independent physical kernel coverage. The [administrator script](scripts/workloads.ps1) reads Kubernetes metadata and the controlled container's cgroup v2 inode and patches an expiring inventory into the agents. [workload.go](workload.go) checks node, lifetime, uniqueness and size. The test uses 15-minute bindings. Expired or unmatched foreign cgroups are excluded under OWN_CGROUP_ONLY. There is no automatic discovery, runtime watch or replacement tracking for foreign pods. Inventory can become stale or be falsified by a compromised workload or administrator.

## Isolated reproduction

Use the dedicated test cluster name only after verifying it is unused. Run from PowerShell 7 with kind, kubectl, Python and Docker. The CLI alias below assumes kind is available on PATH. Deploy only in an owned disposable VM. The scripts create local secrets, use plaintext SQL and stop short of production RBAC or TLS requirements.

```powershell
docker build -t sentinel-tools -f Dockerfile.tools .
docker pull postgres:16-alpine
python scripts/build-lab.py sentinel:local
python scripts/build-lab.py sentinel:inventory
kind create cluster --name sentinel-p3 --kubeconfig .sentinel-kube --config deploy/kind.yaml --image kindest/node@sha256:e3b2327e3a5ab8c76f5ece68936e4cafaa82edf58486b769727ab0b3b97a5b0d --wait 120s
kubectl --kubeconfig .sentinel-kube create ns sentinel-lab
kubectl --kubeconfig .sentinel-kube label nodes --all sentinel-lab=true
python scripts/import-kind.py sentinel:local sentinel:inventory postgres:16-alpine
./scripts/kube.ps1
./scripts/kube-check.ps1
./scripts/workloads.ps1
kind delete cluster --name sentinel-p3 --kubeconfig .sentinel-kube
```

The import helper selects amd64 because the all-platform import failed on a missing digest. The role check intentionally expects denial. Readiness uses feature and HTTP checks. SQL rows provide separate verification. The NetworkPolicy object existed, but CNI enforcement was not tested. The database uses an ephemeral test pod. An agent's emptyDir is lost on pod replacement.
