#!/usr/bin/env bash
# Stage 2: layer caching, build arguments and the build context.
set -uo pipefail
source "$(dirname "$0")/../lib/assert.sh"
source "$(dirname "$0")/../lib/docker.sh"
cd "$REPO_ROOT" || exit 1
require_docker

tag="learn-docker-app:$RUN_ID"
cleanup() { docker image rm "$tag" "$tag-v2" > /dev/null 2>&1 || true; }
trap cleanup EXIT

docker build -q --provenance=false --build-arg VERSION=cache-test -t "$tag" . > /dev/null
first=$(docker image inspect -f '{{.Id}}' "$tag")

log=$(docker build --progress=plain --provenance=false --build-arg VERSION=cache-test -t "$tag" . 2>&1)
second=$(docker image inspect -f '{{.Id}}' "$tag")
assert_eq "$first" "$second" "same inputs give the same image ID"
assert_match 'CACHED' "$log" "the rebuild reuses cached steps"

# .dockerignore keeps the context to app/ plus a few small files.
ctx=$(grep -oE 'transferring context: [0-9.]+[kMG]?B' <<< "$log" | tail -n1)
assert_match 'transferring context: [0-9.]+k?B$' "$ctx" "build context stays in bytes or kB ($ctx)"

# A new VERSION changes only the go build step; go mod download stays cached.
log2=$(docker build --progress=plain --provenance=false --build-arg VERSION=cache-test-2 -t "$tag-v2" . 2>&1)
third=$(docker image inspect -f '{{.Id}}' "$tag-v2")
if [[ "$third" != "$first" ]]; then changed=yes; else changed=no; fi
assert_eq "yes" "$changed" "a different build arg produces a different image"
step=$(grep -E '^#[0-9]+ \[build [0-9]+/[0-9]+\] RUN go mod download' <<< "$log2" | head -n1 | cut -d' ' -f1)
assert_match 'CACHED' "$(grep -E "^${step:-none} CACHED" <<< "$log2")" \
  "go mod download is served from cache when only the build arg changes"

finish
