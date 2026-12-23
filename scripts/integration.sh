set -eu
export DATABASE_URL=postgres://postgres@127.0.0.1/postgres?sslmode=disable
export READ_TOKEN=$(openssl rand -hex 32) ADMIN_TOKEN=$(openssl rand -hex 32)
./sentinel-bin replay <evidence/latest.jsonl
./sentinel-bin serve &
pid=$!
trap 'kill "$pid"' EXIT
sleep 1
url=http://127.0.0.1:8080/v1
get(){ curl -fsS -H "Authorization: Bearer $READ_TOKEN" "$url/$1"; }
test "$(curl -s -o /dev/null -w "%{http_code}" "$url/events")" = 403
get events
get incidents
id=$(get incidents | sed -E 's/.*"id": *"([^"]+)".*/\1/')
curl -fsS -H "Authorization: Bearer $ADMIN_TOKEN" -d "{\"ID\":\"$id\",\"Status\":\"RESOLVED\",\"Note\":\"lab\"}" "$url/status"
get history | grep RESOLVED
get incidents | grep RESOLVED
