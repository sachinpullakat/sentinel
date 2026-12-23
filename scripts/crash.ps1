$ErrorActionPreference="Stop"
$db=docker run -d --rm --network none -e POSTGRES_HOST_AUTH_METHOD=trust postgres:16-alpine
if(!$db){throw "db"}
try{
 Start-Sleep 3
 $runner=docker run -d --rm --network "container:$db" --cap-drop ALL --cap-add BPF --cap-add PERFMON -v "${PWD}:/src" -e BATCH=32 -e QUEUE=32 -e DATABASE_URL=postgres://postgres@127.0.0.1/postgres?sslmode=disable sentinel-tools sleep infinity
 if(!$runner){throw "agent"}
 try{
 docker exec $runner sh -ec 'cp lab-work /tmp/sentinel-lab; touch /tmp/sentinel.test'
 docker exec -d $runner sh -ec 'echo $$ >/tmp/pid; exec ./sentinel-bin agent 2>/tmp/first'
 Start-Sleep 3
 docker pause $db
 docker exec $runner /tmp/sentinel-lab 500 5000
 Start-Sleep 6
 docker exec $runner sh -ec 'du -sb /tmp/sentinel-spool; ls /tmp/sentinel-spool | wc -l; grep VmRSS /proc/$(cat /tmp/pid)/status; kill -KILL $(cat /tmp/pid); cat /tmp/first'
 docker exec -d $runner sh -ec 'echo $$ >/tmp/pid; exec ./sentinel-bin agent 2>/tmp/second'
 Start-Sleep 8
 docker unpause $db
 $sw=[Diagnostics.Stopwatch]::StartNew()
 for($i=0;$i -lt 35;$i++){
 $rows=docker exec $db psql -U postgres -Atc 'select count(*) from evidence'
 if($rows -eq '2002'){break}
 Start-Sleep -Milliseconds 300
 }
 Write-Output "Recovery observed after $($sw.ElapsedMilliseconds) ms including polling"
 docker exec $runner sh -ec 'kill -TERM $(cat /tmp/pid); sleep 2; cat /tmp/second; du -sb /tmp/sentinel-spool'
 Get-Content scripts/count.sql |docker exec -i $db psql -U postgres
 if($rows -ne '2002'){throw "reconciliation"}
 }finally{docker stop -t 1 $runner}
}finally{if((docker inspect -f '{{.State.Paused}}' $db) -eq 'true'){docker unpause $db};docker stop $db}
