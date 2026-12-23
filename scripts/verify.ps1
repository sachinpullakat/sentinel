param([switch]$Sensors)
$ErrorActionPreference='Stop'
$flags=@()
if($Sensors){$flags=@('--cap-drop','ALL','--cap-add','BPF','--cap-add','PERFMON','-e','SENTINEL_BPF_TEST=isolated')}
$db=docker run -d --rm --network none -e POSTGRES_HOST_AUTH_METHOD=trust postgres:16-alpine
if(!$db){throw "postgres"}
try{
 Start-Sleep 3
 docker run --rm @flags --network "container:$db" -v "${PWD}:/src" -e SENTINEL_TEST_DB=isolated -e DATABASE_URL=postgres://postgres@127.0.0.1/postgres?sslmode=disable sentinel-tools sh -ec 'make sensor; test -z "$(gofmt -l *.go)"; go vet ./...; go test -race -v -coverprofile=evidence/p3/local.cover ./... > evidence/p3/local.log; go tool cover -func=evidence/p3/local.cover >evidence/p3/local-functions.log; go build -o sentinel-bin .; gcc scripts/work.c -o lab-work'
 if($LASTEXITCODE){throw "verification failed"}
}finally{docker stop $db}
