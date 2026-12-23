set -eu
export DATABASE_URL=postgres://postgres@127.0.0.1/postgres?sslmode=disable
test -n "$LAB_CONTAINER"
echo $LAB_CONTAINER
cp lab-work /tmp/sentinel-lab
touch /tmp/sentinel.test
uname -r
./sentinel-bin agent 2>evidence/$RUN.log &
pid=$!
for i in $(seq 1 60);do grep -qs attached evidence/$RUN.log && break; sleep .1;done
grep attached evidence/$RUN.log
date +%s.%N
/tmp/sentinel-lab "$COUNT" "$DELAY"
date +%s.%N
sleep 1
grep -E 'VmRSS|VmHWM' /proc/$pid/status
cat /proc/$pid/io
cat /proc/$pid/stat
getconf CLK_TCK
kill -TERM $pid
wait $pid
tail -2 evidence/$RUN.log
