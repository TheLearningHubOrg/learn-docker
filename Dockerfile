# syntax=docker/dockerfile:1
# The starter image for learn-docker. Stage 2 of the README walks through it.
#
#   docker build -t learn-docker-app .                   # runtime image (last stage)
#   docker build --target test .                         # run vet + tests in the build
#   docker build --build-arg VERSION=1.6.0 -t app:1.6.0 .
#   docker run --rm -p 8080:8080 learn-docker-app

ARG GO_VERSION=1.26

# ---- build: full Go toolchain, never shipped --------------------------------
# --platform=$BUILDPLATFORM runs the compiler natively even when you build for
# another architecture; Go cross-compiles through GOOS/GOARCH instead of QEMU.
FROM --platform=$BUILDPLATFORM golang:${GO_VERSION}-alpine AS build
WORKDIR /src

# Dependency manifests first: this layer stays cached until go.mod changes.
COPY app/go.mod ./
RUN go mod download

COPY app/ ./
ARG TARGETOS TARGETARCH
ARG VERSION=dev
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/server .

# ---- test: only built when asked for with --target test ----------------------
FROM build AS test
RUN --mount=type=cache,target=/root/.cache/go-build \
    go vet ./... && go test -count=1 ./...

# ---- runtime: no shell, no package manager, uid 65532 -----------------------
FROM gcr.io/distroless/static-debian13:nonroot AS runtime
LABEL org.opencontainers.image.title="learn-docker-app" \
      org.opencontainers.image.source="https://github.com/TheLearningHubOrg/learn-docker" \
      org.opencontainers.image.licenses="MIT"
COPY --from=build /out/server /server
ENV PORT=8080
EXPOSE 8080
# Numeric UID:GID so Kubernetes runAsNonRoot can verify it without /etc/passwd.
USER 65532:65532
# Exec form, no shell: the binary probes itself because there is no curl here.
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
    CMD ["/server", "-healthcheck"]
ENTRYPOINT ["/server"]
