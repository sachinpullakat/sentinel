set -eu
export DATABASE_URL=postgres://postgres@127.0.0.1/postgres?sslmode=disable
export OWN_CGROUP_ONLY=1
cp lab-work /tmp/sentinel-lab
touch /tmp/sentinel.test
./sentinel-bin agent 2>evidence/p3/stability.log &
pid=$!
sleep 2
kill -0 "$pid"
date +%s.%N
for phase in 1 2;do
 /tmp/sentinel-lab 45000 20000 &
 worker=$!
 if [ "$phase" = 2 ];then
  /tmp/sentinel-lab 22500 40000 &
  other=$!
  wait "$other"
 fi
 wait "$worker"
 sleep 1
 date +%s.%N
 cat /proc/$pid/io
 grep -E 'VmHWM|VmRSS' /proc/$pid/status
 cut -d' ' -f14,15 /proc/$pid/stat
 tail -1 evidence/p3/stability.log
done
kill -TERM "$pid"
wait "$pid"
tail -2 evidence/p3/stability.log
