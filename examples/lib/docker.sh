#!/usr/bin/env bash
# Docker helpers shared by the example scripts. Source it after assert.sh.
# Every script cds to the repo root, so "." is the build context and
# compose.yaml is found without -f.

# Git Bash on Windows rewrites arguments that look like /paths; Docker needs
# them untouched (for example --entrypoint /bin/sh).
export MSYS_NO_PATHCONV=1

REPO_ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
IMAGE=${IMAGE:-learn-docker-app:examples}
# A per-run suffix so parallel runs and leftovers never collide.
RUN_ID="ld$$${RANDOM}"
export REPO_ROOT IMAGE RUN_ID

require_docker() {
  if ! docker info > /dev/null 2>&1; then
    echo "  Docker daemon is not reachable: start Docker and rerun." >&2
    exit 1
  fi
}

# build_image [extra docker build args...]: builds the starter image quietly.
build_image() {
  docker build -q --build-arg VERSION=examples "$@" -t "$IMAGE" . > /dev/null
}

# wait_healthy <container> [timeout_seconds]: polls the HEALTHCHECK status.
wait_healthy() {
  local name="$1" timeout="${2:-60}" status=""
  for _ in $(seq 1 "$timeout"); do
    status=$(docker inspect -f '{{if .State.Health}}{{.State.Health.Status}}{{end}}' "$name" 2> /dev/null)
    [[ "$status" == "healthy" ]] && return 0
    sleep 1
  done
  echo "  $name did not become healthy (last status: ${status:-none})" >&2
  docker logs "$name" >&2 || true
  return 1
}

# host_port <container> <container_port>: the host port Docker picked.
host_port() {
  docker port "$1" "$2/tcp" | head -n1 | sed 's/.*://'
}

# json_field <json> <key>: crude extractor for flat JSON, enough for checks.
json_field() {
  local json="$1" key="$2"
  sed -n "s/.*\"$key\":\(\"[^\"]*\"\|[^,}]*\).*/\1/p" <<< "$json" | tr -d '"'
}
