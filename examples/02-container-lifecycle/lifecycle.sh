#!/usr/bin/env bash
# Stage 1: run, inspect, stop and remove containers; see the writable layer.
set -uo pipefail
source "$(dirname "$0")/../lib/assert.sh"
source "$(dirname "$0")/../lib/docker.sh"
cd "$REPO_ROOT" || exit 1
require_docker

app="$RUN_ID-app"
scratch="$RUN_ID-scratch"
cleanup() { docker rm -f "$app" "$scratch" > /dev/null 2>&1 || true; }
trap cleanup EXIT

build_image

# 127.0.0.1::8080 publishes container port 8080 on a random loopback port.
docker run -d --name "$app" -p 127.0.0.1::8080 "$IMAGE" > /dev/null
wait_healthy "$app" 60
assert_eq "0" "$?" "container reports healthy through its HEALTHCHECK"

port=$(host_port "$app" 8080)
assert_match '^[0-9]+$' "$port" "docker port reports the published host port"

health=$(curl -fsS "http://127.0.0.1:$port/health")
assert_eq '{"status":"ok"}' "$health" "GET /health through the published port"

root=$(curl -fsS "http://127.0.0.1:$port/")
assert_eq "examples" "$(json_field "$root" version)" "build arg VERSION reached the binary"
assert_eq "1" "$(json_field "$root" pid)" "the server is PID 1 in its own PID namespace"
assert_eq "$(docker inspect -f '{{.Config.Hostname}}' "$app")" "$(json_field "$root" hostname)" \
  "the hostname inside is the container's short ID"

# docker stop sends SIGTERM; the Go server drains and exits well before the
# 10 s SIGKILL deadline. A shell-form ENTRYPOINT would take the full 10 s.
start=$(date +%s)
docker stop "$app" > /dev/null
elapsed=$(( $(date +%s) - start ))
if (( elapsed < 5 )); then fast=yes; else fast=no; fi
assert_eq "yes" "$fast" "docker stop returns quickly (took ${elapsed}s)"
assert_eq "0" "$(docker inspect -f '{{.State.ExitCode}}' "$app")" "exit code 0 after SIGTERM"
assert_match 'stopped cleanly' "$(docker logs "$app" 2>&1)" "logs show the graceful shutdown"

# A stopped container keeps its writable layer until it is removed.
docker run --name "$scratch" alpine:3.22 sh -c 'echo hello > /note.txt' > /dev/null
assert_match 'A /note.txt' "$(docker diff "$scratch")" "docker diff lists the file added to the writable layer"
docker rm "$scratch" > /dev/null
if docker run --rm alpine:3.22 test -e /note.txt; then gone=no; else gone=yes; fi
assert_eq "yes" "$gone" "a new container from the same image does not have the file"

finish
