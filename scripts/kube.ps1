$env:KUBECONFIG=(Resolve-Path .sentinel-kube).Path
if((kubectl config current-context) -ne 'kind-sentinel-p3'){throw "context"}
$ErrorActionPreference="Stop"
function New-LabKey { [Convert]::ToHexString([Security.Cryptography.RandomNumberGenerator]::GetBytes(32)) }
function Set-LabSecret($name,$fields){
 @{apiVersion="v1";kind="Secret";metadata=@{name=$name};stringData=$fields}|ConvertTo-Json -Depth 5 |kubectl -n sentinel-lab create -f -
 if($LASTEXITCODE){throw "secret"}
}
$password=New-LabKey
$url="postgres://postgres:$password@sentinel-postgres/postgres?sslmode=disable"
Set-LabSecret pg @{password=$password}
Set-LabSecret sentinel-agent-db @{url=$url}
Set-LabSecret sentinel-api @{DATABASE_URL=$url;READ_TOKEN=(New-LabKey);ADMIN_TOKEN=(New-LabKey)}
kubectl -n sentinel-lab apply -f deploy/pg-lab.yaml
kubectl -n sentinel-lab wait --for=condition=Ready pod/pg --timeout=60s
kubectl -n sentinel-lab apply -f deploy/lab.yaml
kubectl -n sentinel-lab rollout status ds/sentinel-agent --timeout=60s
kubectl -n sentinel-lab rollout status deploy/sentinel-api --timeout=60s
kubectl -n sentinel-lab get pods -o wide
