set -eu
export READ_TOKEN=$(openssl rand -hex 32)
export ADMIN_TOKEN=$(openssl rand -hex 32)
cp lab-work /tmp/sentinel-lab
touch /tmp/sentinel.test
for run in 1 2; do
 ./sentinel-bin agent &
 agent=$!
 sleep 2
 kill -0 $agent
 ./sentinel-bin serve &
 api=$!
 sleep 1
 ./sentinel-bin check
 /tmp/sentinel-lab 10 10000
 sleep 1
 curl -fsS -H "Authorization: Bearer $READ_TOKEN" http://127.0.0.1:8080/v1/agents
 echo
 kill -TERM $api
 wait $api
 /tmp/sentinel-lab 10 10000
 sleep 1
 kill -TERM $agent
 wait $agent
done
./sentinel-bin serve &
api=$!
sleep 1
curl -fsS -H "Authorization: Bearer $READ_TOKEN" http://127.0.0.1:8080/v1/agents
echo
kill -TERM $api
wait $api
