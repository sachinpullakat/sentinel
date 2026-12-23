set -eu
dir=$(mktemp -d)
cp *.go go.mod go.sum schema.sql index.html rules.yaml "$dir/"
cd "$dir"
cp event.go original
for mode in fmt append;do
 echo "$mode"
 if [ "$mode" = fmt ];then
 sed -i -e 's/"strconv"/"fmt"/' -e '/var buf \[32\]byte/,$d' event.go
 echo 'return fmt.Sprintf("%d/%d",pid,start)}' >>event.go
 else cp original event.go;fi
 go test -run '^$' -bench '^BenchmarkApply$' -benchmem -count 3
done
