#!/usr/bin/env bash
# Stage 3: networks, DNS, volumes, healthchecks and scaling with Compose.
set -uo pipefail
source "$(dirname "$0")/../lib/assert.sh"
source "$(dirname "$0")/../lib/docker.sh"
cd "$REPO_ROOT" || exit 1
require_docker

export COMPOSE_PROJECT_NAME="$RUN_ID"
export PROXY_PORT=$((20000 + RANDOM % 20000))
export APP_VERSION="examples"
cleanup() { docker compose down -v --remove-orphans > /dev/null 2>&1 || true; }
trap cleanup EXIT

docker compose config -q
assert_eq "0" "$?" "compose.yaml is valid"

docker compose up -d --build --wait --wait-timeout 120 > /dev/null 2>&1
assert_eq "0" "$?" "docker compose up --wait: every healthcheck passed"

url="http://127.0.0.1:$PROXY_PORT/"
first=$(curl -fsS "$url")
second=$(curl -fsS "$url")
assert_eq "1" "$(json_field "$first" visits)" "first request goes nginx -> web -> redis"
assert_eq "2" "$(json_field "$second" visits)" "the counter lives in Redis, reached by service name"

# Ports shows "6379/tcp" (exposed only) rather than "0.0.0.0:NNNN->6379/tcp".
assert_eq "6379/tcp" "$(docker compose ps --format '{{.Ports}}' cache)" "Redis publishes no host port"
assert_eq "true" "$(docker network inspect -f '{{.Internal}}' "${RUN_ID}_backend")" \
  "the backend network is internal (no route out)"

# Recreating the containers keeps the named volume, so the count survives.
docker compose down > /dev/null 2>&1
docker compose up -d --wait --wait-timeout 120 > /dev/null 2>&1
third=$(curl -fsS "$url")
assert_eq "3" "$(json_field "$third" visits)" "the named volume kept the data across down and up"

# Two web replicas behind one DNS name; nginx re-resolves every 5 s.
docker compose up -d --scale web=2 --no-recreate --wait --wait-timeout 120 > /dev/null 2>&1
sleep 6
hosts=$(for _ in $(seq 1 12); do json_field "$(curl -fsS "$url")" hostname; done | sort -u | wc -l | tr -d ' ')
assert_eq "2" "$hosts" "requests reach both replicas of web"

docker compose down -v > /dev/null 2>&1
assert_eq "" "$(docker volume ls -q --filter "name=${RUN_ID}_cache-data")" "down -v removed the volume"

finish
