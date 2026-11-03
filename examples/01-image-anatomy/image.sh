#!/usr/bin/env bash
# Stage 1.3 and Stage 2: build the starter image and check what ended up in it.
set -uo pipefail
source "$(dirname "$0")/../lib/assert.sh"
source "$(dirname "$0")/../lib/docker.sh"
cd "$REPO_ROOT" || exit 1
require_docker

build_image
assert_eq "0" "$?" "docker build succeeds"

assert_eq "65532:65532" "$(docker image inspect -f '{{.Config.User}}' "$IMAGE")" \
  "runs as uid 65532 (distroless nonroot), not root"
assert_eq '{"8080/tcp":{}}' "$(docker image inspect -f '{{json .Config.ExposedPorts}}' "$IMAGE")" \
  "EXPOSE documents port 8080"
assert_eq '["/server"]' "$(docker image inspect -f '{{json .Config.Entrypoint}}' "$IMAGE")" \
  "ENTRYPOINT is exec form, so the binary is PID 1"
assert_eq '["CMD","/server","-healthcheck"]' "$(docker image inspect -f '{{json .Config.Healthcheck.Test}}' "$IMAGE")" \
  "HEALTHCHECK calls the binary itself (exec form)"
assert_match 'PORT=8080' "$(docker image inspect -f '{{json .Config.Env}}' "$IMAGE")" \
  "ENV PORT is baked into the image config"
assert_eq "https://github.com/TheLearningHubOrg/learn-docker" \
  "$(docker image inspect -f '{{index .Config.Labels "org.opencontainers.image.source"}}' "$IMAGE")" \
  "OCI source label is set"

size=$(docker image inspect -f '{{.Size}}' "$IMAGE")
if (( size < 25000000 )); then ok=yes; else ok=no; fi
assert_eq "yes" "$ok" "runtime image is under 25 MB (actual: $((size / 1000000)) MB)"

# Distroless has no shell. Starting one must fail.
if docker run --rm --entrypoint /bin/sh "$IMAGE" -c true > /dev/null 2>&1; then shell=present; else shell=absent; fi
assert_eq "absent" "$shell" "the runtime image contains no /bin/sh"

# The test stage is skipped by a normal build and only runs when targeted.
if docker build -q --target test . > /dev/null; then t=passed; else t=failed; fi
assert_eq "passed" "$t" "docker build --target test runs go vet and go test"

finish
