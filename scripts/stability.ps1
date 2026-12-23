$db=docker run --rm -d --network none -e POSTGRES_HOST_AUTH_METHOD=trust postgres:16-alpine
if(!$db){throw "database"}
try{
 Start-Sleep 3
 docker run --rm --network "container:$db" --cap-drop ALL --cap-add BPF --cap-add PERFMON -v "${PWD}:/src" sentinel-tools sh -ec 'cp scripts/stability.sh /tmp/stable; cp sentinel-bin /tmp/agent; sed -i "s|./sentinel-bin|/tmp/agent|" /tmp/stable; sh /tmp/stable' >evidence/p3/stability.txt
 if($LASTEXITCODE){throw "stability"}
 Get-Content scripts/count.sql |docker exec -i $db psql -U postgres >>evidence/p3/stability.txt
}finally{docker stop $db}
