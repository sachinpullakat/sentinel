$ErrorActionPreference="Stop"
function Assert-LabExit { if ($LASTEXITCODE) {throw "Lab step failed with $LASTEXITCODE"} }
docker build -q -t sentinel-tools -f Dockerfile.tools .
Assert-LabExit
docker run --rm -v "${PWD}:/src" sentinel-tools sh -ec 'make sensor; go test -race -cover ./...; go build -o sentinel-bin .'
Assert-LabExit
docker run --rm --network none --cap-drop ALL --cap-add BPF --cap-add PERFMON -v "${PWD}:/src" sentinel-tools sh scripts/capture.sh 2>evidence/probe.log
Assert-LabExit
$id=docker run --rm -d --network none -e POSTGRES_HOST_AUTH_METHOD=trust postgres:16-alpine
Assert-LabExit
try {
 Start-Sleep 3
 docker run --rm --network "container:$id" -v "${PWD}:/src" sentinel-tools sh scripts/integration.sh > evidence/integration.log
 Assert-LabExit
 python scripts/demo.py
 Assert-LabExit
} finally { docker stop $id }
