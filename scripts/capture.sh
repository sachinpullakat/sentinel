#!/bin/sh
set -eu
./sentinel-bin doctor
cp /bin/dash /tmp/sentinel-lab
./sentinel-bin > evidence/latest.jsonl &
pid=$!
sleep 2
kill -0 "$pid"
/bin/true
/tmp/sentinel-lab -c '/bin/true; /bin/true; :'
sleep 1
kill -TERM "$pid"
wait "$pid"
cat evidence/latest.jsonl
for k in fork exec exit; do grep -q "\"$k\"" evidence/latest.jsonl; done
