$env:KUBECONFIG=(Resolve-Path .sentinel-kube).Path
if((kubectl config current-context) -ne 'kind-sentinel-p3'){throw "context"}
$ErrorActionPreference="Stop"
kubectl -n sentinel-lab get pods -o wide
kubectl -n sentinel-lab get sa sentinel -o yaml
kubectl -n sentinel-lab auth can-i list pods --as=system:serviceaccount:sentinel-lab:sentinel
$pods=@(kubectl -n sentinel-lab get pods -l app=sentinel-agent -o name)
if($pods.Count -ne 2){throw "agents"}
foreach($pod in $pods){
 kubectl -n sentinel-lab exec $pod -- /app/sentinel doctor
 kubectl -n sentinel-lab exec $pod -- /app/sentinel-lab 10 10000
 if($LASTEXITCODE){throw "lab"}
}
Start-Sleep 3
kubectl -n sentinel-lab logs -l app=sentinel-agent --prefix --tail=2
kubectl -n sentinel-lab delete $pods[0] --wait=true
kubectl -n sentinel-lab rollout status ds/sentinel-agent --timeout=90s
$replacement=kubectl -n sentinel-lab get pods -l app=sentinel-agent -o name | Where-Object {$_ -notin $pods}
if(!$replacement){throw "no replacement"}
kubectl -n sentinel-lab exec $replacement -- /app/sentinel-lab 10 10000
Start-Sleep 4
kubectl -n sentinel-lab get pods -o wide
kubectl -n sentinel-lab logs $replacement --tail=3
kubectl -n sentinel-lab exec deploy/sentinel-api -- /app/sentinel check
@'
select body->'Workload',body->>'Cgroup',count(*),count(distinct event_key),count(*) filter(where jsonb_typeof(body->'Alerts')='array') alerts from evidence group by 1,2;
select body->>'Kind',count(*) from evidence group by 1;
select count(*),max(risk) from incidents;
select stats->'Running',stats->'Committed' from agents;
'@ | kubectl -n sentinel-lab exec -i pg -- psql -U postgres
