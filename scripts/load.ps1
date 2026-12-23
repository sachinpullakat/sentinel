param([string]$Run="steady",[int]$Count=6000,[int]$Delay=10000,[int]$Batch=128)
if($Run -notmatch '^[a-z0-9]+$' -or $Count -lt 1 -or $Delay -lt 0){throw "invalid workload"}
$id=docker run -d --rm --network none -e POSTGRES_HOST_AUTH_METHOD=trust postgres:16-alpine
if(!$id){throw "postgres"}
try{
 Start-Sleep 3
 $runner=docker run -d --rm --network "container:$id" --cap-drop ALL --cap-add BPF --cap-add PERFMON -v "${PWD}:/src" -e OWN_CGROUP_ONLY=1 -e QUEUE=8192 -e RUN=$Run -e COUNT=$Count -e DELAY=$Delay -e BATCH=$Batch sentinel-tools sleep infinity
 if(!$runner){throw 'runner'}
 try{
 docker exec -e LAB_CONTAINER=$runner $runner sh -ec 'cp scripts/load.sh /tmp/run; sh /tmp/run' > "evidence/$Run.txt"
 if($LASTEXITCODE){throw "agent"}
 }finally{docker stop -t 1 $runner}
 Get-Content scripts/count.sql | docker exec -i $id psql -U postgres >> "evidence/$Run.txt"
 Get-Content "evidence/$Run.txt"
} finally {docker stop $id}
