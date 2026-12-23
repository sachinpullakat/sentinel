$ErrorActionPreference="Stop"
$db=docker run -d --rm --network none -e POSTGRES_HOST_AUTH_METHOD=trust postgres:16-alpine
if(!$db){throw "db"}
try{
 Start-Sleep 3
 $agent=docker run --rm -d --cap-drop ALL --cap-add BPF --cap-add PERFMON --network "container:$db" -v "${PWD}:/src" -e QUEUE=32 -e BATCH=16 -e DATABASE_URL=postgres://postgres@127.0.0.1/postgres?sslmode=disable sentinel-tools sh -ec 'for i in $(seq 1 100);do test -s /tmp/id && break;sleep .1;done; LAB_CONTAINER=$(cat /tmp/id);export LAB_CONTAINER; cp lab-work /tmp/sentinel-lab; touch /tmp/sentinel.test; exec ./sentinel-bin agent'
 if(!$agent){throw "agent"}
 try{
 $agent | docker exec -i $agent sh -c 'tr -d "[:space:]" >/tmp/id'
 Start-Sleep 2
 docker exec $agent /tmp/sentinel-lab 10 10000
 Start-Sleep 1
 docker pause $db
 Start-Sleep 1
 docker exec $agent /tmp/sentinel-lab 100 1000
 Start-Sleep 2
 docker unpause $db
 Start-Sleep 3
 docker exec $agent /tmp/sentinel-lab 10 10000
 Start-Sleep 2
 docker logs $agent 2>&1
 Get-Content scripts/count.sql | docker exec -i $db psql -U postgres
 }finally{docker stop $agent}
}finally{if((docker inspect -f '{{.State.Paused}}' $db) -eq 'true'){docker unpause $db};docker stop $db}
