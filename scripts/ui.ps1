$ErrorActionPreference="Stop"
$oldToken=$env:READ_TOKEN
$oldContainer=$env:SENTINEL_UI_CONTAINER
$db=docker run -d --rm --network none -e POSTGRES_HOST_AUTH_METHOD=trust postgres:16-alpine
if(!$db){throw "postgres"}
try {
 Start-Sleep 3
 $env:READ_TOKEN=[Convert]::ToHexString([Security.Cryptography.RandomNumberGenerator]::GetBytes(32))
 $ui=docker run --rm --network "container:$db" --cap-drop ALL --cap-add BPF --cap-add PERFMON -d -v "${PWD}:/src" -e OWN_CGROUP_ONLY=1 -e READ_TOKEN -e DATABASE_URL=postgres://postgres@127.0.0.1/postgres?sslmode=disable sentinel-tools sh -ec 'for i in $(seq 1 100);do test -s /tmp/id && break;sleep .1;done; LAB_CONTAINER=$(cat /tmp/id);export LAB_CONTAINER; cp lab-work /tmp/sentinel-lab; touch /tmp/sentinel.test; ./sentinel-bin agent & agent=$!; trap "kill -TERM $agent; wait $agent" EXIT; sleep 2; ./sentinel-bin serve & sleep 1; /tmp/sentinel-lab 600 100000'
 if(!$ui){throw "ui"}
 try{
 $ui | docker exec -i $ui sh -c 'tr -d "[:space:]" >/tmp/id'
 Start-Sleep 7
 $env:SENTINEL_UI_CONTAINER=$ui
 Write-Output ("Docker ID prefix "+$ui.Substring(0,12))
 docker exec $db psql -U postgres -c "select distinct body->'Workload' from evidence"
 node scripts/ui.cjs
 if($LASTEXITCODE){throw "browser"}
 }finally{docker stop -t 1 $ui}
}finally{
 $env:SENTINEL_UI_CONTAINER=$oldContainer
 $env:READ_TOKEN=$oldToken
 docker stop $db
}
