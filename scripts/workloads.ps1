$env:KUBECONFIG=(Resolve-Path .sentinel-kube).Path
if((kubectl config current-context) -ne 'kind-sentinel-p3'){throw "context"}
$ErrorActionPreference="Stop"
$rows=@()
foreach($node in "sentinel-p3-worker","sentinel-p3-control-plane"){
 $pod="test-"+$node
 $manifest=@{
 apiVersion='v1';kind='Pod';metadata=@{name=$pod};spec=@{
 automountServiceAccountToken=$false;nodeName=$node;restartPolicy="Never"
 containers=@(@{name="work";image="postgres:16-alpine";imagePullPolicy="Never";command=@("sleep","1800")
 resources=@{limits=@{memory="64Mi";cpu="100m"}}
 securityContext=@{runAsUser=65532;allowPrivilegeEscalation=$false;capabilities=@{drop=@("ALL")}}
 })
 }}
 $manifest|ConvertTo-Json -Depth 10|kubectl -n sentinel-lab apply -f -
 kubectl -n sentinel-lab wait --for=condition=Ready "pod/$pod" --timeout=60s
 $p=kubectl -n sentinel-lab get pod $pod -o json |ConvertFrom-Json
 $cg=kubectl -n sentinel-lab exec $pod -- stat -c %i /sys/fs/cgroup
 $rows+=@{Pod=$p.metadata.name;Node=$p.spec.nodeName;Namespace=$p.metadata.namespace;Container=$p.status.containerStatuses[0].containerID;Cgroup=[long]$cg;Expires=[DateTimeOffset]::UtcNow.ToUnixTimeSeconds()+900}
}
$json=ConvertTo-Json -InputObject $rows -Compress
Write-Output $json
$patch=@{spec=@{template=@{spec=@{containers=@(@{name='agent';image='sentinel:inventory';env=@(@{name='LAB_WORKLOADS';value=$json})})}}}}
kubectl -n sentinel-lab patch ds sentinel-agent --type strategic -p ($patch|ConvertTo-Json -Depth 10 -Compress)
if($LASTEXITCODE){throw "rollout"}
kubectl -n sentinel-lab rollout status ds/sentinel-agent --timeout=90s
foreach($r in $rows){
 kubectl -n sentinel-lab exec $r.Pod -- sh -ec 'cp /usr/local/bin/pg_isready /tmp/sentinel-lab; /tmp/sentinel-lab -U postgres -h 127.0.0.1 -p 19001 -t 1 || test $? = 2'
 if($LASTEXITCODE){throw "workload"}
}
Start-Sleep 4
kubectl -n sentinel-lab get pods -o wide
kubectl -n sentinel-lab logs -l app=sentinel-agent --tail=2 --prefix
@'
select body->'Workload',body->>'Cgroup',body->>'Kind',count(*),count(*) filter(where jsonb_typeof(body->'Alerts')='array') alerts from evidence where body->'Workload'->>'Pod' like 'test-%' group by 1,2,3;
'@|kubectl -n sentinel-lab exec -i pg -- psql -U postgres
