# Learn Docker 🐳

<div align="center">

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Docker Engine](https://img.shields.io/badge/Docker%20Engine-29+-2496ED.svg?logo=docker)](https://docs.docker.com/engine/)
[![CI](https://github.com/TheLearningHubOrg/learn-docker/actions/workflows/ci.yml/badge.svg)](https://github.com/TheLearningHubOrg/learn-docker/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/TheLearningHubOrg/learn-docker)](https://github.com/TheLearningHubOrg/learn-docker/releases)
[![Compose](https://img.shields.io/badge/Compose-v5-purple.svg)](https://docs.docker.com/compose/)
[![OCI](https://img.shields.io/badge/OCI-Image%20%26%20Runtime%20Spec-purple.svg)](https://opencontainers.org/)

**From your first `docker run` to staff-level container engineering, with a starter project whose every claim is checked against a real Docker daemon.**  
Images and containers, Dockerfiles and BuildKit, multi-stage builds, networking, volumes, Docker Compose, security hardening, registries and CI/CD, and the Linux namespaces, cgroups and overlay filesystems underneath.

[Getting Started](#1-stage-1-containers-images--the-docker-cli) • [Dockerfiles & BuildKit](#2-stage-2-dockerfiles-buildkit--image-optimization) • [Networking & Compose](#3-stage-3-networking-volumes--docker-compose) • [Security](#4-stage-4-security-hardening--resource-governance) • [CI/CD & Operations](#5-stage-5-registries-cicd--day-2-operations) • [Internals](#6-stage-6-container-internals--troubleshooting) • [Interview Prep](#7-stage-7-staff-docker-platform-engineer-interview-handbook--cheatsheet)

<br/>

<a href="https://www.buymeacoffee.com/manthanank">
  <img src="public/bmc-button.svg" alt="Buy Me A Coffee" width="180">
</a>

</div>

---

## 🗺️ 7-Stage Pedagogical Roadmap

```mermaid
flowchart LR
    S1["Stage 1: Containers & CLI"] --> S2["Stage 2: Dockerfiles & BuildKit"]
    S2 --> S3["Stage 3: Networking & Compose"]
    S3 --> S4["Stage 4: Security & Limits"]
    S4 --> S5["Stage 5: CI/CD & Operations"]
    S5 --> S6["Stage 6: Internals & Troubleshooting"]
    S6 --> M["Masterclasses M1-M5"]
    M --> S7["Stage 7: Staff Interview Handbook"]
```

| Stage | Focus Domain | Core Concepts & Engineering Outcomes |
| :--- | :--- | :--- |
| **Stage 1** | **Containers, Images & the Docker CLI** | Containers vs VMs, the `docker` CLI → `dockerd` → `containerd` → `runc` chain, image references (`registry/namespace/repo:tag@sha256:…`), `docker run -d -p --name --rm -it -e`, the container state machine, exit codes 125/126/127/137/143, `docker ps/logs/exec/inspect/diff/cp`, publishing on `127.0.0.1`, the writable layer. Outcome: run, inspect and stop the starter service and explain every line of it. |
| **Stage 2** | **Dockerfiles, BuildKit & Image Optimization** | Build context and `.dockerignore`, every instruction (`FROM`, `COPY`, `RUN`, `ENTRYPOINT`, `CMD`, `ARG`, `ENV`, `USER`, `HEALTHCHECK`, `STOPSIGNAL`), shell vs exec form, layer cache rules, multi-stage builds with `--target`, `RUN --mount=type=cache/secret/ssh`, heredocs, base image choice (Debian slim, Alpine, distroless, `scratch`), PID 1 and `--init`, `docker build --check`, tagging and pushing. Outcome: a 9 MB non-root image with a self-probing healthcheck. |
| **Stage 3** | **Networking, Volumes & Docker Compose** | `bridge`/`host`/`none`/`macvlan`/`ipvlan`/`overlay` drivers, user-defined networks and the embedded DNS server at `127.0.0.11`, `internal: true` networks, named volumes, bind mounts and `tmpfs`, the Compose file model, `depends_on` with `condition: service_healthy`, `up --wait`, `.env` interpolation and precedence, Compose secrets, `develop.watch`, profiles, overrides, `--scale` behind nginx. Outcome: the three-service starter stack with only one published port. |
| **Stage 4** | **Security Hardening & Resource Governance** | Non-root users, `--cap-drop ALL`, `no-new-privileges`, seccomp and AppArmor profiles, `--read-only` with `tmpfs`, rootless mode and `userns-remap`, the Docker socket threat, `--memory`/`--cpus`/`--pids-limit`, image scanning in CI. |
| **Stage 5** | **Registries, CI/CD & Day-2 Operations** | Go templates for `inspect` and `--format`, `docker buildx` multi-platform builds, GitHub Actions with GHA cache, logging drivers and rotation, `docker system df/prune`, Docker contexts, mapping Compose to Kubernetes objects. |
| **Stage 6** | **Container Internals & Troubleshooting** | The OCI runtime stack (`dockerd`, `containerd`, shim, `runc`), the eight namespaces, cgroups v2 files (`cpu.max`, `memory.max`, `memory.events`), overlay2 lower/upper/work/merged directories and whiteouts, veth pairs, bridges and NAT rules, a debugging runbook. |
| **Masterclasses** | **BuildKit, hand-built containers, networking, supply chain, production blueprint** | BuildKit's LLB graph, Bake and remote cache; a container assembled with `unshare`, cgroups and `pivot_root`; bridge, NAT, IPv6 and macvlan in depth; SBOMs, provenance and signing; the starter stack taken to production. |
| **Stage 7** | **Staff Interview Handbook** | 43 interview Q&As grouped by core concepts, internals, architecture and live debugging scenarios, plus a staff cheatsheet. |

**Language of the examples.** Docker is driven by Dockerfiles, Compose files and the `docker` CLI, so those are what this guide teaches with: every example is a Dockerfile, a `compose.yaml`, an nginx config or a shell command, and the tests in [`examples/`](examples/) are Bash scripts that build, run and inspect real containers. Something has to run inside the image, and the starter's service in [`app/`](app/) is written in Go: Docker, containerd, BuildKit and runc are all Go programs, and a static Go binary shows multi-stage builds, distroless runtimes and cross-compilation without extra noise. Where a pattern differs by runtime (Node.js, Python), [2.13](#213-the-same-pattern-for-other-runtimes) shows the Dockerfile for that runtime next to the Go one.

---

## 🆕 Docker Versions, What's New & Migration

Docker is several products that version independently. **Docker Engine** (the `dockerd` daemon plus the `docker` CLI, built from the Moby project) ships a major release roughly every few months and gets patch releases for the current major. **Docker Compose** and **Docker Buildx** are CLI plugins with their own version lines. **Docker Desktop** bundles all of them with a Linux VM for macOS and Windows and has its own 4.x numbering. When someone says "Docker 29" they mean the Engine. This guide targets **Engine 29 and Compose v5**, and everything in the starter project also works on Engine 27 and 28 with Compose v2.24 or later.

### V.1 Release Timeline

```mermaid
timeline
    title Docker Engine and tooling releases that matter for this guide
    section 2023
      Engine 23.0 : BuildKit becomes the default builder on Linux
      Compose 2.20 to 2.22 : include, develop.watch
    section 2024
      Engine 25.0 : HEALTHCHECK start-interval
      Engine 26.0 and 27.0 : IPv6 and networking clean-ups
      Dockerfile 1.8 : build checks with docker build --check
    section 2025
      Engine 28.0 : unpublished ports blocked from remote hosts
      Engine 29.0 : containerd image store default on fresh installs
    section 2026 (current stable)
      Engine 29.x : current stable patch line
      Compose v5 : current CLI plugin line
```

### V.2 Compatibility Matrix

| Component | Line this guide targets | How to check | Notes |
| --- | --- | --- | --- |
| Docker Engine | 29.x (current stable) | `docker version --format '{{.Server.Version}}'` | 27 and 28 still run every example. Older engines lack features used in Stage 3 (`depends_on.restart`, `--wait-timeout`). |
| Docker Compose | v5.x (current stable) | `docker compose version` | The plugin went from v2.x to v5. The Compose file format has no version number: the `version:` key is obsolete and ignored. |
| Docker Buildx / BuildKit | current stable | `docker buildx version` | BuildKit is the only builder in modern engines. The legacy builder is deprecated. |
| Dockerfile frontend | `docker/dockerfile:1` | first line `# syntax=docker/dockerfile:1` | Pins the latest 1.x frontend, so new syntax (heredocs, `COPY --exclude`, build checks) works on older engines. |
| containerd / runc | containerd 2.x, runc 1.3.x | `docker info` | Bundled with the Engine package. You do not upgrade them separately on Docker hosts. |
| Linux kernel | 5.x or 6.x with cgroup v2 | `docker info --format '{{.CgroupVersion}}'` | cgroup v1 is deprecated across the ecosystem. Plan for v2. |
| Docker Desktop | 4.x (current stable) | Settings → About | Ships Engine, Compose, Buildx and a Linux VM (WSL 2 on Windows, Apple Virtualization on macOS). |

### V.3 What's New in Engine 29 and Compose v5

#### The containerd image store

Classic Docker kept images in its own `graphdriver` store (overlay2 on most hosts). Newer engines can hand image storage to containerd's snapshotters instead. Fresh installs of Engine 29 and recent Docker Desktop versions use the containerd store by default; hosts upgraded in place keep the old store until you switch. The containerd store can hold multi-platform images and attestations (SBOMs, provenance) locally, which the classic store cannot.

```bash
# Before: classic store
docker info --format '{{.Driver}}'          # overlay2

# After: containerd store (fresh Engine 29 install or after opting in)
docker info --format '{{.Driver}}'          # overlayfs
docker info | grep 'driver-type'            # io.containerd.snapshotter.v1
```

To opt in on an upgraded host, set `"features": {"containerd-snapshotter": true}` in `/etc/docker/daemon.json` and restart the daemon. Images in the old store are not migrated, so pull or rebuild them afterwards.

#### Remote access to unpublished container ports is blocked

Since Engine 28 a machine on the same LAN can no longer reach a container's private IP directly unless the port is published. Before, a neighbour host that added a route to `172.17.0.0/16` could talk to any container port.

```bash
# Before (Engine 27): reachable from another host with a static route, even without -p
docker run -d --name api my-api

# After (Engine 28+): publish what you want reachable, and bind it to the interface you mean
docker run -d --name api -p 127.0.0.1:8080:8080 my-api
```

#### Healthcheck start interval

`HEALTHCHECK --start-interval` (Engine 25+) probes quickly while the container is in its start period, then falls back to the normal `--interval`. A service that boots in two seconds is marked healthy in two seconds instead of waiting for the first 30-second tick.

```dockerfile
# Before: first probe after 30 s
HEALTHCHECK --interval=30s CMD ["/server", "-healthcheck"]

# After: probe every 2 s during the first 20 s, then every 30 s
HEALTHCHECK --interval=30s --start-period=20s --start-interval=2s CMD ["/server", "-healthcheck"]
```

#### Build checks

`docker build --check` evaluates the Dockerfile against built-in rules without running a build. Rules include `JSONArgsRecommended` (shell-form `CMD`), `SecretsUsedInArgOrEnv`, `FromAsCasing` and `UndefinedVar`. The `# check=error=true` directive makes warnings fail the build.

```dockerfile
# syntax=docker/dockerfile:1
# check=error=true
FROM alpine:3.22
CMD echo "shell form"        # build fails: JSONArgsRecommended
```

#### Compose: `--wait`, `depends_on.restart` and `develop.watch`

Compose now covers the whole local loop. `docker compose up --wait` blocks until every service is running and healthy, which makes Compose usable in CI scripts (the starter's [`04-compose-stack`](examples/04-compose-stack/compose.sh) relies on it). `depends_on: {db: {condition: service_healthy, restart: true}}` restarts the dependent service when its dependency is recreated. `develop.watch` syncs or rebuilds on file changes ([3.10](#310-development-workflows-bind-mounts-compose-watch-profiles-and-overrides)).

```yaml
# Before: sleep and hope
command: sh -c "sleep 10 && ./server"

# After
depends_on:
  cache:
    condition: service_healthy
    restart: true
```

### V.4 Migration Guide (older engines and Compose v1 → Engine 29 and Compose v5)

```bash
# 1. See what you run today.
docker version --format 'client {{.Client.Version}} / server {{.Server.Version}}'
docker compose version

# 2. Compose v1 (the Python docker-compose binary) is gone. Use the plugin.
#    "docker-compose up" becomes "docker compose up". Project names now
#    use the directory name lowercased; pin it with "name:" in the file.
sed -i 's/docker-compose /docker compose /g' Makefile scripts/*.sh

# 3. Drop the obsolete "version:" key; Compose v2+ warns:
#    "the attribute `version` is obsolete, it will be ignored"
sed -i '/^version:/d' docker-compose.yml
git mv docker-compose.yml compose.yaml          # the preferred file name

# 4. Pin the Dockerfile frontend so syntax does not depend on the engine.
sed -i '1i # syntax=docker/dockerfile:1' Dockerfile

# 5. Run the build checks and fix the warnings before upgrading CI.
docker build --check .

# 6. Upgrade the Engine (Debian/Ubuntu with Docker's apt repository).
sudo apt-get update && sudo apt-get install --only-upgrade \
  docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin

# 7. Verify the daemon came back with the expected store and cgroup version.
docker info --format '{{.ServerVersion}} {{.Driver}} cgroup v{{.CgroupVersion}}'
```

### V.5 Deprecations & Breaking Changes

| Version | Deprecated / removed | Replacement | What breaks and how to fix it |
| --- | --- | --- | --- |
| Compose v2 | Compose v1 (`docker-compose`, Python) | `docker compose` plugin | Scripts calling `docker-compose` fail with `command not found`. Replace the command, or install a shim only as a stopgap. |
| Compose v2.25+ | Top-level `version:` key | Nothing; delete it | Warning only. Old guides that tell you `version: "3.8"` enables features are wrong: the Compose Specification ignores it. |
| Engine 23 | Legacy builder as default | BuildKit (`docker buildx build`) | `DOCKER_BUILDKIT=0` still selects the legacy builder, which cannot parse `RUN --mount`. Remove the variable. |
| Engine 28 | Direct routing to unpublished container ports from other hosts | Publish ports with `-p` and an explicit host IP | Setups that reached containers by private IP from another machine stop working. Publish the port or use an overlay or macvlan network. |
| Engine 29 | Very old API versions | Current CLI and SDKs | Old clients and SDK pins fail with `client version 1.xx is too old`. Upgrade the SDK, or set `DOCKER_API_VERSION` only as a temporary bridge. |
| Ecosystem | cgroup v1 | cgroup v2 (unified hierarchy) | Hosts still on v1 (old CentOS 7 era kernels) lose support. Move to a distribution that boots with cgroup v2. |
| Dockerfile | `MAINTAINER` instruction | `LABEL org.opencontainers.image.authors="…"` | Still parsed, flagged by build checks. |
| Postgres image 18 | `PGDATA` at `/var/lib/postgresql/data` | Mount the volume at `/var/lib/postgresql` | Not a Docker change, but it bites Compose users: the official `postgres:18` image moved its data directory to a version-specific path under `/var/lib/postgresql`. Compose files copied from older guides mount the wrong path. Read the image's release notes before bumping a database major. |

---

## 📋 Table of Contents

- [🆕 Docker Versions, What's New & Migration](#-docker-versions-whats-new--migration)
- [1. Stage 1: Containers, Images & the Docker CLI](#1-stage-1-containers-images--the-docker-cli)
  - [1.1 What Docker Is and the Problem It Solves](#11-what-docker-is-and-the-problem-it-solves)
  - [1.2 The Docker Architecture at a Glance](#12-the-docker-architecture-at-a-glance)
  - [1.3 Installing Docker and Verifying the Setup](#13-installing-docker-and-verifying-the-setup)
  - [1.4 Images, Containers, Registries and Tags](#14-images-containers-registries-and-tags)
  - [1.5 Running Your First Containers](#15-running-your-first-containers)
  - [1.6 The Container Lifecycle, Restart Policies and Exit Codes](#16-the-container-lifecycle-restart-policies-and-exit-codes)
  - [1.7 Everyday CLI Commands](#17-everyday-cli-commands)
  - [1.8 Port Publishing Demystified](#18-port-publishing-demystified)
  - [1.9 Ephemeral Containers and the Writable Layer](#19-ephemeral-containers-and-the-writable-layer)
  - [1.10 Line-by-Line Breakdown of the Starter Project](#110-line-by-line-breakdown-of-the-starter-project)
  - [1.11 Pitfalls](#111-pitfalls)
  - [1.12 Best Practices](#112-best-practices)
  - [1.13 Hands-on Exercise](#113-hands-on-exercise)
- [2. Stage 2: Dockerfiles, BuildKit & Image Optimization](#2-stage-2-dockerfiles-buildkit--image-optimization)
  - [2.1 Anatomy of a Dockerfile and the Build Flow](#21-anatomy-of-a-dockerfile-and-the-build-flow)
  - [2.2 The Build Context and `.dockerignore`](#22-the-build-context-and-dockerignore)
  - [2.3 Instruction Reference: `FROM`, `WORKDIR`, `COPY` and `ADD`](#23-instruction-reference-from-workdir-copy-and-add)
  - [2.4 `RUN`, `CMD` and `ENTRYPOINT`: Shell Form vs Exec Form](#24-run-cmd-and-entrypoint-shell-form-vs-exec-form)
  - [2.5 `ARG` vs `ENV`: Build Arguments, Runtime Variables and Platform Args](#25-arg-vs-env-build-arguments-runtime-variables-and-platform-args)
  - [2.6 `USER`, `EXPOSE`, `HEALTHCHECK`, `STOPSIGNAL`, `LABEL` and `VOLUME`](#26-user-expose-healthcheck-stopsignal-label-and-volume)
  - [2.7 Layers and the Build Cache](#27-layers-and-the-build-cache)
  - [2.8 Multi-Stage Builds](#28-multi-stage-builds)
  - [2.9 BuildKit: Cache Mounts, Secret Mounts, SSH Mounts and Heredocs](#29-buildkit-cache-mounts-secret-mounts-ssh-mounts-and-heredocs)
  - [2.10 Choosing a Base Image](#210-choosing-a-base-image)
  - [2.11 PID 1, Signals and Init Processes](#211-pid-1-signals-and-init-processes)
  - [2.12 Line-by-Line Breakdown of the Starter Dockerfile](#212-line-by-line-breakdown-of-the-starter-dockerfile)
  - [2.13 The Same Pattern for Other Runtimes](#213-the-same-pattern-for-other-runtimes)
  - [2.14 Build Checks and Linting](#214-build-checks-and-linting)
  - [2.15 Tagging and Pushing Images](#215-tagging-and-pushing-images)
  - [2.16 Pitfalls](#216-pitfalls)
  - [2.17 Best Practices](#217-best-practices)
  - [2.18 Hands-on Exercise](#218-hands-on-exercise)
- [3. Stage 3: Networking, Volumes & Docker Compose](#3-stage-3-networking-volumes--docker-compose)
  - [3.1 Why One Container Is Not Enough](#31-why-one-container-is-not-enough)
  - [3.2 Network Drivers and User-Defined Networks](#32-network-drivers-and-user-defined-networks)
  - [3.3 Service Discovery with the Embedded DNS Server](#33-service-discovery-with-the-embedded-dns-server)
  - [3.4 Storage: Named Volumes, Bind Mounts and tmpfs](#34-storage-named-volumes-bind-mounts-and-tmpfs)
  - [3.5 The Compose File Model](#35-the-compose-file-model)
  - [3.6 Line-by-Line Breakdown of the Starter `compose.yaml`](#36-line-by-line-breakdown-of-the-starter-composeyaml)
  - [3.7 Startup Order, Healthchecks and `depends_on`](#37-startup-order-healthchecks-and-depends_on)
  - [3.8 Configuration: Environment Variables, `.env`, Interpolation and Secrets](#38-configuration-environment-variables-env-interpolation-and-secrets)
  - [3.9 Compose CLI Workflows](#39-compose-cli-workflows)
  - [3.10 Development Workflows: Bind Mounts, Compose Watch, Profiles and Overrides](#310-development-workflows-bind-mounts-compose-watch-profiles-and-overrides)
  - [3.11 Scaling Services and Reverse Proxying](#311-scaling-services-and-reverse-proxying)
  - [3.12 Pitfalls](#312-pitfalls)
  - [3.13 Best Practices](#313-best-practices)
  - [3.14 Hands-on Exercise](#314-hands-on-exercise)
- [4. Stage 4: Security Hardening & Resource Governance](#4-stage-4-security-hardening--resource-governance)
  - [4.1 The Container Threat Model](#41-the-container-threat-model)
  - [4.2 Non-Root Users and User Namespaces](#42-non-root-users-and-user-namespaces)
  - [4.3 Capabilities, seccomp, AppArmor and `no-new-privileges`](#43-capabilities-seccomp-apparmor-and-no-new-privileges)
  - [4.4 Read-Only Root Filesystems and tmpfs](#44-read-only-root-filesystems-and-tmpfs)
  - [4.5 The Docker Socket Is Root](#45-the-docker-socket-is-root)
  - [4.6 Rootless Docker](#46-rootless-docker)
  - [4.7 Resource Limits: CPU, Memory and PIDs](#47-resource-limits-cpu-memory-and-pids)
  - [4.8 Image Scanning in CI](#48-image-scanning-in-ci)
  - [4.9 Pitfalls](#49-pitfalls)
  - [4.10 Best Practices](#410-best-practices)
  - [4.11 Hands-on Exercise](#411-hands-on-exercise)
- [5. Stage 5: Registries, CI/CD & Day-2 Operations](#5-stage-5-registries-cicd--day-2-operations)
  - [5.1 Docker CLI Power Tools and Go Templates](#51-docker-cli-power-tools-and-go-templates)
  - [5.2 Multi-Platform Builds with Buildx](#52-multi-platform-builds-with-buildx)
  - [5.3 A CI Pipeline for Images](#53-a-ci-pipeline-for-images)
  - [5.4 Logging Drivers and Log Rotation](#54-logging-drivers-and-log-rotation)
  - [5.5 Disk Usage and Cleanup](#55-disk-usage-and-cleanup)
  - [5.6 Docker Contexts and Remote Engines](#56-docker-contexts-and-remote-engines)
  - [5.7 From Compose to Kubernetes](#57-from-compose-to-kubernetes)
  - [5.8 Pitfalls](#58-pitfalls)
  - [5.9 Best Practices](#59-best-practices)
  - [5.10 Hands-on Exercise](#510-hands-on-exercise)
- [6. Stage 6: Container Internals & Troubleshooting](#6-stage-6-container-internals--troubleshooting)
  - [6.1 The OCI Runtime Architecture: `dockerd`, `containerd`, Shim and `runc`](#61-the-oci-runtime-architecture-dockerd-containerd-shim-and-runc)
  - [6.2 Linux Namespaces](#62-linux-namespaces)
  - [6.3 Linux cgroups v2: CPU, Memory and the OOM Killer](#63-linux-cgroups-v2-cpu-memory-and-the-oom-killer)
  - [6.4 Storage Drivers and overlay2: LowerDir, UpperDir, Copy-on-Write and Whiteouts](#64-storage-drivers-and-overlay2-lowerdir-upperdir-copy-on-write-and-whiteouts)
  - [6.5 Bridge Networking: veth Pairs, the Bridge and NAT](#65-bridge-networking-veth-pairs-the-bridge-and-nat)
  - [6.6 A Debugging Runbook](#66-a-debugging-runbook)
  - [6.7 Pitfalls](#67-pitfalls)
  - [6.8 Best Practices](#68-best-practices)
  - [6.9 Hands-on Exercise](#69-hands-on-exercise)
- [M1. Masterclass: BuildKit Internals, Bake & Remote Caching](#m1-masterclass-buildkit-internals-bake--remote-caching)
  - [M1.1 How BuildKit Solves a Build](#m11-how-buildkit-solves-a-build)
- [M2. Masterclass: Building a Container by Hand](#m2-masterclass-building-a-container-by-hand)
  - [M2.1 The Steps runc Performs](#m21-the-steps-runc-performs)
- [M3. Masterclass: Container Networking Deep Dive](#m3-masterclass-container-networking-deep-dive)
  - [M3.1 The Path of a Published-Port Request](#m31-the-path-of-a-published-port-request)
- [M4. Masterclass: Software Supply Chain: SBOM, Provenance and Signing](#m4-masterclass-software-supply-chain-sbom-provenance-and-signing)
  - [M4.1 Where Each Control Sits](#m41-where-each-control-sits)
- [M5. Masterclass: Production Blueprint for the Starter Stack](#m5-masterclass-production-blueprint-for-the-starter-stack)
  - [M5.1 Target Architecture](#m51-target-architecture)
- [7. Stage 7: Staff Docker Platform Engineer Interview Handbook & Cheatsheet](#7-stage-7-staff-docker-platform-engineer-interview-handbook--cheatsheet)
  - [7.1 Core Concepts (Q1-Q12)](#71-core-concepts-q1-q12)
  - [7.2 Internals & Performance (Q13-Q26)](#72-internals--performance-q13-q26)
  - [7.3 Architecture & Design (Q27-Q37)](#73-architecture--design-q27-q37)
  - [7.4 Scenario & Debugging Questions (Q38-Q43)](#74-scenario--debugging-questions-q38-q43)
  - [7.5 Staff Cheatsheet](#75-staff-cheatsheet)
- [🧪 Example Projects](#-example-projects)
- [📝 Cheat Sheets](#-cheat-sheets)
- [📚 Resources](#-resources)
- [🤝 Contributing](#-contributing)
- [📄 License](#-license)
- [🙏 Acknowledgments](#-acknowledgments)
- [🌐 Connect with me](#-connect-with-me)
- [☕ Support](#-support)

---

## 1. Stage 1: Containers, Images & the Docker CLI

This stage builds the mental model everything else rests on: what a container is (and is not), how an image differs from a container, and how the `docker` CLI talks to the daemon. You need a terminal and an installed Docker Engine or Docker Desktop; no prior container experience. By the end you can run, inspect, stop and clean up containers, publish ports safely, and read every line of the starter service in [`app/`](app/).

```mermaid
flowchart LR
    DF["Dockerfile"] -->|"docker build"| IMG["Image (read-only layers + config)"]
    IMG -->|"docker push"| REG["Registry (Docker Hub, GHCR, ECR)"]
    REG -->|"docker pull"| IMG2["Image on another host"]
    IMG -->|"docker run"| C1["Container A (writable layer)"]
    IMG -->|"docker run"| C2["Container B (writable layer)"]
    IMG2 -->|"docker run"| C3["Container C"]
```

### 1.1 What Docker Is and the Problem It Solves

Before containers, shipping software meant shipping instructions: "install Python 3.11, this OpenSSL, these system packages, then run the app". Each machine followed those instructions slightly differently.

- Developer Alice develops on macOS with Python 3.11 and SQLite 3.39.
- Developer Bob tests on Windows 11 with Python 3.10 and missing C++ compiler tools.
- Production runs on Red Hat Enterprise Linux 8 with an older glibc and OpenSSL.

The application then fails in production with something like `ImportError: /lib64/libc.so.6: version 'GLIBC_2.34' not found`.

Docker replaces the instructions with an artefact. An **image** contains the application, its language runtime, its system libraries and its filesystem layout, plus metadata saying which command to start. A **container** is a process started from that image, isolated by the Linux kernel. The same image runs the same way on a laptop, a CI runner, AWS ECS, Azure Container Apps, Google Cloud Run or a Kubernetes node, because everything above the kernel travels with it.

A container is not a virtual machine. A VM emulates hardware and boots its own kernel. A container is an ordinary Linux process that the host kernel restricts: **namespaces** limit what it can see, **cgroups** limit what it can use, and a layered filesystem gives it its own root directory. On macOS and Windows, Docker Desktop runs a small Linux VM and your containers are processes inside that VM.

```mermaid
flowchart TB
    subgraph VM["Virtual machines"]
        direction TB
        A1["App A"] --> G1["Guest OS + kernel"]
        A2["App B"] --> G2["Guest OS + kernel"]
        G1 --> HV["Hypervisor"]
        G2 --> HV
    end
    subgraph CT["Containers"]
        direction TB
        B1["App A + its libraries"] --> K["Shared host kernel: namespaces + cgroups"]
        B2["App B + its libraries"] --> K
    end
```

| Property | Virtual machine | Container |
| --- | --- | --- |
| Isolation boundary | Hardware virtualisation, separate kernel | Kernel namespaces, cgroups, seccomp, capabilities |
| Start time | Seconds to minutes (boots an OS) | Milliseconds (starts a process) |
| Size | Gigabytes (full OS image) | Megabytes (the starter image is about 9 MB) |
| Kernel | Any (Linux guest on Windows host) | The host's kernel; a Linux container needs a Linux kernel |
| Density | Tens per host | Hundreds or thousands per host |
| Security strength | Strong: a guest kernel bug stays in the guest | Weaker by default: a kernel bug can be a host escape. Harden it (Stage 4) or use a sandboxed runtime such as gVisor or Kata Containers |

### 1.2 The Docker Architecture at a Glance

The `docker` command you type is only a client. It sends HTTP requests over a Unix socket (`/var/run/docker.sock`) or a named pipe on Windows to the **Docker daemon**, `dockerd`. The daemon manages images, networks and volumes, runs builds through BuildKit, and delegates container execution to **containerd**, which starts a small **shim** process per container that calls **runc** to create the namespaces and cgroups. Stage 6 takes this apart in detail; for now the chain is enough to read error messages correctly.

```mermaid
sequenceDiagram
    participant CLI as docker CLI
    participant D as dockerd
    participant R as Registry
    participant C as containerd
    participant S as shim + runc
    CLI->>D: POST /containers/create (image nginx:alpine)
    D->>R: pull manifest and layers (if missing)
    R-->>D: layers, verified by sha256 digest
    D->>C: create container (OCI spec)
    CLI->>D: POST /containers/{id}/start
    D->>C: start task
    C->>S: spawn shim, shim runs runc
    S-->>C: PID 1 running in new namespaces
    D-->>CLI: container ID
```

Two consequences matter right away:

1. **"Cannot connect to the Docker daemon"** is a client-side message. The CLI is fine; the daemon is not running, or your user cannot open the socket.
2. **Access to the socket is root on the host.** Anyone who can call the API can start a privileged container that mounts `/`. Adding a user to the `docker` group is equivalent to giving them `sudo` ([4.5](#45-the-docker-socket-is-root)).

### 1.3 Installing Docker and Verifying the Setup

| Platform | What to install | Notes |
| --- | --- | --- |
| Linux server or VM | Docker Engine from Docker's apt/dnf repository | Distribution packages (`docker.io`) often lag behind. Use the upstream repository for current stable. |
| Linux desktop | Docker Engine, or Docker Desktop for Linux | Desktop runs a VM even on Linux; Engine runs natively. |
| macOS | Docker Desktop (or another VM-based engine) | Containers run inside a Linux VM. Bind mounts cross the VM boundary and are slower. |
| Windows | Docker Desktop with the WSL 2 backend | Keep projects inside the WSL filesystem (`\\wsl$\…`) for fast bind mounts. |

On Debian or Ubuntu with Docker's repository configured:

```bash
sudo apt-get update
sudo apt-get install -y docker-ce docker-ce-cli containerd.io \
  docker-buildx-plugin docker-compose-plugin

# Optional and security-relevant: lets your user run docker without sudo.
# Membership of the docker group is equivalent to root on this machine.
sudo usermod -aG docker "$USER"
newgrp docker
```

Verify the client, the server and the plugins:

```bash
docker version --format 'client {{.Client.Version}}, server {{.Server.Version}}'
docker compose version
docker buildx version
docker info --format 'driver={{.Driver}} cgroup=v{{.CgroupVersion}} rootless={{range .SecurityOptions}}{{.}} {{end}}'
docker run --rm hello-world
```

When `docker run hello-world` runs:

1. The CLI asks the daemon to create a container from `hello-world:latest`.
2. The daemon finds no local copy and pulls it from Docker Hub: `Unable to find image 'hello-world:latest' locally`, then `Pulling from library/hello-world`.
3. The daemon downloads the layers and verifies each against its sha256 digest.
4. The daemon creates the container, starts its single binary, streams its output to your terminal, and the process exits. `--rm` deletes the stopped container afterwards.

### 1.4 Images, Containers, Registries and Tags

Four nouns cover most of Docker:

1. **Dockerfile**: a text file of instructions (`FROM`, `COPY`, `RUN`, `CMD`) that describes how to build an image.
2. **Image**: an immutable, content-addressed bundle of filesystem layers plus a JSON config (entrypoint, environment, user, exposed ports). In object-oriented terms the image is the class.
3. **Container**: a running (or stopped) instance of an image, with its own writable layer, network namespace and process tree. The container is the object; one image can back hundreds of containers.
4. **Registry**: a server that stores images and serves them over the OCI Distribution API: Docker Hub, GitHub Container Registry (`ghcr.io`), Amazon ECR, Google Artifact Registry, Azure Container Registry, or a self-hosted Harbor or `registry:2`.

An image reference has up to five parts:

```text
ghcr.io/thelearninghuborg/learn-docker-app:1.6.0@sha256:4f1c...e9
└──┬──┘ └──────┬───────┘ └───────┬───────┘ └─┬─┘ └──────┬──────┘
registry    namespace         repository     tag      digest
```

| Part | Default when omitted | What it means |
| --- | --- | --- |
| Registry | `docker.io` | The host that serves the image. |
| Namespace | `library` on Docker Hub | The user or organisation. `nginx` is really `docker.io/library/nginx`. |
| Repository | required | The image name. |
| Tag | `latest` | A **mutable** pointer. `nginx:1.29` today and next month can be different images. |
| Digest | none | The sha256 of the manifest. **Immutable**: the same digest always means the same bytes. |

Tags are labels you move; digests are identities. Pin by digest when reproducibility matters (production deploys, base images in regulated builds), and let tooling such as Dependabot or Renovate update the digest.

```bash
docker pull nginx:1.29-alpine
docker image inspect --format '{{index .RepoDigests 0}}' nginx:1.29-alpine
docker run --rm nginx@sha256:<digest-from-above> nginx -v   # same bytes, forever
```

A multi-platform image is one tag that points at an **image index** listing a manifest per platform (`linux/amd64`, `linux/arm64`, …). `docker pull` picks the entry matching the host, which is why the same `nginx:1.29-alpine` works on an x86 server and an Apple Silicon laptop ([5.2](#52-multi-platform-builds-with-buildx)).

### 1.5 Running Your First Containers

Start a web server in the background:

```bash
docker run -d -p 8080:80 --name my-web-server nginx:alpine
curl -I http://localhost:8080        # HTTP/1.1 200 OK, Server: nginx
```

| Flag | Meaning |
| --- | --- |
| `-d` | Detached: run in the background and print the container ID. |
| `-p 8080:80` | Publish container port 80 on host port 8080 (all interfaces). |
| `--name my-web-server` | A stable name instead of a random one such as `eager_turing`. |
| `nginx:alpine` | The image; Alpine-based variant of the official nginx image. |
| `--rm` | Delete the container when it exits. Use it for one-off commands. |
| `-it` | Interactive with a TTY: needed for shells (`docker run --rm -it alpine sh`). |
| `-e KEY=value` | Set an environment variable in the container. |
| `--env-file .env` | Load many variables from a file. |
| `-v name:/path` / `--mount` | Attach a volume or bind mount ([3.4](#34-storage-named-volumes-bind-mounts-and-tmpfs)). |
| `--network NAME` | Attach to a user-defined network ([3.2](#32-network-drivers-and-user-defined-networks)). |
| `--restart unless-stopped` | Restart policy (see 1.6). |

Arguments after the image name replace the image's default command:

```bash
docker run --rm alpine:3.22 echo "hello from $(hostname)"   # $(hostname) runs on the HOST
docker run --rm alpine:3.22 sh -c 'echo "hello from $(hostname)"'  # runs inside
```

The first line is a classic surprise: your shell expands `$(hostname)` before Docker sees the arguments. Single quotes pass the text through to the container's shell.

### 1.6 The Container Lifecycle, Restart Policies and Exit Codes

A container moves through a small state machine. `docker ps` shows only running containers; `docker ps -a` shows all of them, including the stopped ones that still hold their writable layer.

```mermaid
stateDiagram-v2
    [*] --> Created: docker create
    Created --> Running: docker start
    [*] --> Running: docker run
    Running --> Paused: docker pause
    Paused --> Running: docker unpause
    Running --> Exited: process exits, docker stop, docker kill
    Exited --> Running: docker start, restart policy
    Exited --> [*]: docker rm
    Running --> Restarting: restart policy fires
    Restarting --> Running
```

`docker stop` sends `SIGTERM` (or the image's `STOPSIGNAL`), waits 10 seconds by default (`-t` changes it), then sends `SIGKILL`. `docker kill` sends `SIGKILL` immediately unless you pass `-s`. `docker pause` freezes every process with the cgroup freezer without signalling them.

Restart policies decide what the daemon does when the main process exits:

| Policy | Restarts on crash | Restarts on daemon boot | Use for |
| --- | --- | --- | --- |
| `no` (default) | No | No | One-off jobs, development |
| `on-failure[:N]` | Only for non-zero exit, at most N times | Yes, if it was running | Batch workers that should retry |
| `always` | Yes | Yes, even if you stopped it manually before the reboot | Rarely what you want |
| `unless-stopped` | Yes | Yes, unless you stopped it | Long-running services on a single host |

The exit code tells you who ended the process:

| Exit code | Meaning | Typical cause |
| --- | --- | --- |
| `0` | Clean exit | The process finished or handled `SIGTERM` (the starter does). |
| `1`, `2`, … | Application error | Unhandled exception, bad config. Read `docker logs`. |
| `125` | Docker itself failed | Bad flag, name conflict, unknown network. The container never started. |
| `126` | Command found but not executable | Missing `+x` bit, wrong interpreter line. |
| `127` | Command not found | Typo in `CMD`, binary missing from a slim image, or a dynamically linked binary on `scratch` (the kernel reports the missing loader as "no such file"). |
| `137` | Killed by `SIGKILL` (128 + 9) | `docker kill`, the stop timeout expired, or the kernel OOM killer. Check `docker inspect -f '{{.State.OOMKilled}}'`. |
| `143` | Terminated by `SIGTERM` (128 + 15) | The process took the default `SIGTERM` action (die). That happens when it is not PID 1, for example under `docker run --init`, so the signal is not ignored. A graceful handler would exit 0 instead. |

### 1.7 Everyday CLI Commands

Docker groups commands by object (`docker container …`, `docker image …`, `docker network …`, `docker volume …`). The short forms (`docker ps`, `docker rm`) are aliases and remain supported.

| Command | What it does | Example |
| :--- | :--- | :--- |
| `docker run` | Create and start a container | `docker run -d -p 8080:8080 learn-docker-app` |
| `docker ps` / `docker ps -a` | List running / all containers | `docker ps --format 'table {{.Names}}\t{{.Status}}\t{{.Ports}}'` |
| `docker logs` | Show stdout and stderr | `docker logs -f --since 5m web` |
| `docker exec` | Run a command in a running container | `docker exec -it my-web-server sh` |
| `docker stop` / `docker start` | Graceful stop / start an existing container | `docker stop -t 30 web` |
| `docker restart` | Stop then start | `docker restart web` |
| `docker rm` | Delete a stopped container (`-f` stops it first) | `docker rm -f web` |
| `docker images` / `docker image ls` | List local images | `docker image ls --filter dangling=true` |
| `docker rmi` / `docker image rm` | Delete an image | `docker image rm nginx:alpine` |
| `docker pull` / `docker push` | Download / upload an image | `docker pull --platform linux/arm64 alpine:3.22` |
| `docker inspect` | Full JSON for any object | `docker inspect -f '{{.State.Health.Status}}' web` |
| `docker cp` | Copy files between host and container | `docker cp web:/etc/nginx/nginx.conf .` |
| `docker diff` | Files changed in the writable layer | `docker diff web` |
| `docker top` | Processes in the container, as the host sees them | `docker top web` |
| `docker stats` | Live CPU, memory, network, PIDs | `docker stats --no-stream` |
| `docker events` | Stream of daemon events | `docker events --filter container=web` |
| `docker port` | Published port mappings | `docker port web 8080/tcp` |

`docker exec` needs a binary inside the container. The starter's distroless image has no shell, so `docker exec -it <id> sh` fails with `exec: "sh": executable file not found in $PATH`. That is intended: debug it from the outside with `docker logs`, `docker inspect`, or a debug container that shares its namespaces (`docker run --rm -it --pid container:<id> --network container:<id> busybox:1.37`).

### 1.8 Port Publishing Demystified

A container has its own network namespace with its own loopback and its own `eth0`. Nothing outside can reach it until you **publish** a port, which tells Docker to install forwarding rules from a host port to the container port.

```mermaid
flowchart LR
    U["Browser: localhost:8080"] --> HP["Host port 8080 (0.0.0.0)"]
    HP -->|"DNAT rule installed by dockerd"| CP["Container eth0 172.17.0.2:80"]
    CP --> P["nginx listening on 0.0.0.0:80"]
    X["Process listening on 127.0.0.1:80 inside"] -.->|"unreachable: wrong interface"| CP
```

The syntax is `-p [host_ip:]host_port:container_port[/protocol]`:

| Form | Result |
| --- | --- |
| `-p 8080:80` | Host port 8080 on **every** interface, including public ones. |
| `-p 127.0.0.1:8080:80` | Loopback only. The safe default on laptops and servers. |
| `-p 127.0.0.1::80` | A random free host port on loopback; read it with `docker port`. The starter's examples use this. |
| `-p 5353:53/udp` | UDP instead of TCP. |
| `-P` | Publish every `EXPOSE`d port on random host ports. |

Three rules prevent most port problems:

1. **`EXPOSE` publishes nothing.** It is metadata saying which port the process listens on. Only `-p`/`-P` (or `ports:` in Compose) opens anything.
2. **Bind the server to `0.0.0.0` inside the container.** A process listening on `127.0.0.1` accepts only connections from inside the same container, so forwarded traffic arriving on `eth0` is refused and `curl` reports `Empty reply from server` or `Connection reset by peer`. The starter listens on `":" + PORT`, which is every interface.
3. **Published ports bypass host firewalls such as `ufw`.** Docker inserts its NAT rules ahead of the rules `ufw` manages, so `-p 5432:5432` on a cloud VM exposes your database to the internet even when `ufw deny 5432` is set. Bind to `127.0.0.1` or a private IP instead.

### 1.9 Ephemeral Containers and the Writable Layer

Each container gets a thin writable layer on top of the image's read-only layers. Everything the process writes outside a volume lands there. The layer survives `docker stop` and `docker start`, and disappears with `docker rm`. The starter's [`02-container-lifecycle`](examples/02-container-lifecycle/lifecycle.sh) example proves both halves:

```bash
docker run --name scratch alpine:3.22 sh -c 'echo hello > /note.txt'
docker diff scratch                 # A /note.txt   (A=added, C=changed, D=deleted)
docker rm scratch
docker run --rm alpine:3.22 cat /note.txt   # cat: can't open '/note.txt': No such file or directory
```

To keep data beyond a container's life, put it in a **volume**:

```bash
docker volume create my-database-data
docker run -d --name db -e POSTGRES_PASSWORD=dev-only \
  -v my-database-data:/var/lib/postgresql postgres:18-alpine
docker rm -f db                     # the container is gone...
docker volume ls                    # ...the volume and its data are not
```

Spawning a new container with the same `-v my-database-data:…` picks the data up again. Stage 3 compares volumes, bind mounts and `tmpfs` in depth.

`docker commit` can turn a container's writable layer into a new image. Avoid it for anything you ship: the result has no Dockerfile, so nobody can review, rebuild or patch it. Treat containers as disposable and rebuild images from source.

### 1.10 Line-by-Line Breakdown of the Starter Project

```text
learn-docker/
├── app/                      Go HTTP service (the thing we containerise)
│   ├── main.go               routes, config from env, graceful shutdown, -healthcheck
│   ├── counter.go            tiny Redis client over raw RESP (no dependencies)
│   ├── main_test.go          go test: handlers, readiness, probe, fake Redis
│   └── go.mod
├── Dockerfile                multi-stage: build → test → distroless runtime (Stage 2)
├── .dockerignore             keeps the build context to app/ (Stage 2.2)
├── compose.yaml              proxy + web + cache with networks and a volume (Stage 3)
├── docker/nginx.conf         reverse proxy that re-resolves "web" via Docker DNS
└── examples/                 Bash scripts that assert real Docker behaviour
    ├── 01-image-anatomy/     what is inside the image
    ├── 02-container-lifecycle/ run, health, stop, writable layer
    ├── 03-build-cache/       cache hits, build args, context size
    ├── 04-compose-stack/     DNS, volumes, internal network, scaling
    └── run-all.sh
```

Run it:

```bash
git clone https://github.com/TheLearningHubOrg/learn-docker.git && cd learn-docker
docker build -t learn-docker-app .
docker run -d --name app -p 127.0.0.1:8080:8080 learn-docker-app
curl -s localhost:8080/        # {"hostname":"3f2a…","message":"Hello from a container","pid":1,"version":"dev","visits":null}
docker ps --format '{{.Names}} {{.Status}}'   # app Up 20 seconds (healthy)
docker stop app                # returns in about a second; exit code 0
bash examples/run-all.sh       # every claim in Stages 1-3, checked
```

The parts of [`app/main.go`](app/main.go) that exist because the service runs in a container:

```go
func configFromEnv() Config {
	cfg := Config{Port: os.Getenv("PORT"), RedisAddr: os.Getenv("REDIS_ADDR")}
	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	return cfg
}

func run(cfg Config, logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           NewHandler(cfg, logger),
		ReadHeaderTimeout: 5 * time.Second,
	}
	// ... ListenAndServe in a goroutine, wait for ctx.Done(), then:
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
```

| Line / API | Role | What happens at runtime |
| :--- | :--- | :--- |
| `os.Getenv("PORT")` | Twelve-factor config | The image sets `ENV PORT=8080`; `docker run -e PORT=9090` overrides it without a rebuild. |
| `Addr: ":" + cfg.Port` | Bind every interface | Equivalent to `0.0.0.0:8080`, so traffic forwarded to the container's `eth0` is accepted (rule 2 in 1.8). |
| `signal.NotifyContext(…, syscall.SIGTERM, …)` | Handle `docker stop` | As PID 1 the process gets no default `SIGTERM` action from the kernel; without this handler `docker stop` would wait 10 s and `SIGKILL` it. |
| `srv.Shutdown(shutdownCtx)` | Graceful drain | Stops accepting connections, finishes in-flight requests, then `run` returns and the process exits 0. |
| `5*time.Second` | Drain budget | Shorter than Docker's 10 s default stop timeout, so the drain always finishes before `SIGKILL`. |
| `slog.NewJSONHandler(os.Stdout, nil)` | Logs to stdout | Docker's logging driver captures stdout and stderr; files inside the container would vanish with it. |
| `GET /health` | Liveness | Never checks Redis, so a Redis outage does not cause restart loops. |
| `GET /ready` | Readiness | Checks Redis; returns 503 when it is unreachable. |
| `-healthcheck` flag | Self-probe | The distroless image has no `curl`, so `HEALTHCHECK CMD ["/server","-healthcheck"]` runs the binary in probe mode. |
| `os.Hostname()` | Shows which container answered | Defaults to the container's short ID; Stage 3 uses it to see load balancing across replicas. |

### 1.11 Pitfalls

| Pitfall | Symptom | Fix |
| --- | --- | --- |
| Daemon not running or socket not accessible | `Cannot connect to the Docker daemon at unix:///var/run/docker.sock. Is the docker daemon running?` | Start Docker Desktop or `sudo systemctl start docker`. Check `docker context ls` points where you think. |
| User not allowed on the socket | `permission denied while trying to connect to the Docker daemon socket at unix:///var/run/docker.sock` | Use `sudo`, rootless mode, or the `docker` group (knowing it is root-equivalent). |
| Host port already taken | `Bind for 0.0.0.0:8080 failed: port is already allocated` | Pick another host port (`-p 8081:8080`) or stop the other container (`docker ps --filter publish=8080`). |
| Name reused | `Conflict. The container name "/web" is already in use by container "…"` | `docker rm -f web` first, or use `--rm` for throwaway runs. |
| Server bound to `127.0.0.1` inside | `curl: (52) Empty reply from server` or `Connection reset by peer` | Listen on `0.0.0.0` (or `:PORT`). |
| Wrong CPU architecture | `exec format error`, or `no matching manifest for linux/arm64/v8 in the manifest list entries` | Use a multi-platform image, pass `--platform`, or build for both ([5.2](#52-multi-platform-builds-with-buildx)). |
| Relying on `latest` | Yesterday's working deploy pulls a new major today | Pin a version tag, and a digest for production. |
| Anonymous Docker Hub pulls in CI | `toomanyrequests: You have reached your pull rate limit` | Log in (`docker login`), use a registry mirror, or pull base images from your own registry. |
| Data written into the container | Data gone after `docker rm` or redeploy | Use a named volume for anything that must survive. |
| Published database on a public VM | Port reachable from the internet despite `ufw deny` | Publish on `127.0.0.1` or a private interface only. |

### 1.12 Best Practices

- **Use `--rm` for one-off commands**: stopped containers pile up and keep their writable layers on disk.
- **Name long-lived containers**: scripts and colleagues can find `web` but not `eager_turing`.
- **Publish on `127.0.0.1` unless the service must be public**: Docker's NAT rules bypass host firewalls.
- **Pin image versions, and digests for production**: tags move; digests do not.
- **Log to stdout and stderr**: the logging driver collects them, rotates them and ships them.
- **Handle `SIGTERM` in your application**: PID 1 has no default signal handling, so an unhandled `SIGTERM` costs a 10-second timeout and a `SIGKILL`.
- **Keep state in volumes or external services**: then any container can be deleted and recreated at any time.
- **Learn `docker inspect -f`**: it answers almost every "why is this container doing that" question without a shell inside.

### 1.13 Hands-on Exercise

1. Build and run the starter on a random loopback port, then find the port:

   ```bash
   docker build -t learn-docker-app .
   docker run -d --name ex1 -p 127.0.0.1::8080 -e PORT=8080 learn-docker-app
   docker port ex1 8080/tcp            # 127.0.0.1:49153 (yours will differ)
   ```

2. Wait for `docker ps` to show `(healthy)`, call `/` and `/ready`, and confirm that `pid` is `1` and `hostname` equals `docker inspect -f '{{.Config.Hostname}}' ex1`.
3. Time `docker stop ex1`. It should return in about a second with exit code `0` (`docker inspect -f '{{.State.ExitCode}}' ex1`), and `docker logs ex1` should end with `"msg":"stopped cleanly"`.
4. Run it again with `-e PORT=9090 -p 127.0.0.1::9090` and check that the healthcheck still passes (it reads the same `PORT`).
5. Stretch: start it with `--entrypoint /bin/sh` and explain the error.

Expected output and the full solution are encoded as assertions in [`examples/02-container-lifecycle/lifecycle.sh`](examples/02-container-lifecycle/lifecycle.sh); run `bash examples/02-container-lifecycle/lifecycle.sh` to check your understanding.

[Back to top ⤴️](#-table-of-contents)

---

## 2. Stage 2: Dockerfiles, BuildKit & Image Optimization

A Dockerfile is a build recipe, and BuildKit is the engine that executes it as a dependency graph with caching. This stage covers every instruction you will use, the cache rules that decide whether a rebuild takes two seconds or two minutes, multi-stage builds, BuildKit's mounts for caches and secrets, and how to choose a base image. It assumes Stage 1. By the end you can read and write a production Dockerfile like the starter's, which compiles, tests and ships a 9 MB non-root image from one file.

```mermaid
flowchart LR
    CTX["Build context (files after .dockerignore)"] --> FE["Dockerfile frontend (# syntax=docker/dockerfile:1)"]
    DF["Dockerfile"] --> FE
    FE --> LLB["LLB graph: one node per instruction"]
    LLB --> SOLVER["BuildKit solver: cache lookup per node"]
    SOLVER -->|"hit"| CACHE["Reuse cached layer"]
    SOLVER -->|"miss"| EXEC["Run step in a temporary container"]
    CACHE --> OUT["Exporter: image, tarball or registry push"]
    EXEC --> OUT
```

### 2.1 Anatomy of a Dockerfile and the Build Flow

A Dockerfile is a list of instructions read top to bottom. Each `FROM` starts a **stage**. Within a stage, filesystem instructions (`COPY`, `ADD`, `RUN`) produce layers, and metadata instructions (`ENV`, `WORKDIR`, `USER`, `EXPOSE`, `CMD`, `ENTRYPOINT`, `HEALTHCHECK`, `LABEL`) change the image config without adding file content.

```mermaid
flowchart TD
    Base["FROM: base image or earlier stage"] --> Config["ARG and ENV: build-time and run-time variables"]
    Config --> Meta["WORKDIR, USER, EXPOSE: execution context"]
    Meta --> Files["COPY and ADD: bring files in"]
    Files --> Exec["RUN: install, compile, test"]
    Exec --> Health["HEALTHCHECK: how Docker probes the container"]
    Health --> Entry["ENTRYPOINT + CMD: the process that becomes PID 1"]
```

Two lines at the top can change how the file is parsed. They are **parser directives** and must come before any instruction or other comment:

```dockerfile
# syntax=docker/dockerfile:1
# check=error=true
```

`# syntax=` tells BuildKit which Dockerfile frontend image to use. `docker/dockerfile:1` floats on the newest 1.x release, so features such as heredocs and `COPY --exclude` work even if the engine itself is older. `# check=` configures the build checks from [2.14](#214-build-checks-and-linting).

Build an image with `docker build` (an alias for `docker buildx build`):

```bash
docker build -t learn-docker-app:dev .                  # "." is the build context
docker build -f docker/Dockerfile.prod -t app:prod .    # another Dockerfile, same context
docker build --target test .                            # stop at the "test" stage
docker build --build-arg VERSION=1.6.0 -t app:1.6.0 .   # set an ARG
docker build --progress=plain --no-cache .              # full logs, ignore cache
```

### 2.2 The Build Context and `.dockerignore`

The last argument to `docker build` is the **build context**: the directory whose files `COPY` and `ADD` can see. The client sends it to BuildKit before anything runs. If that directory holds `.git`, `node_modules`, datasets or `.env` files, every build uploads them, every `COPY . .` invalidates the cache when any of them changes, and secrets can end up in a layer.

`.dockerignore` uses glob patterns (with `**` and `!` exceptions) relative to the context root. The starter's file excludes everything except what the build needs:

```text
.git
.github
**/node_modules
**/dist
*.md
examples
docker
compose*.yaml
Dockerfile
.dockerignore
.env
.env.*
```

| Line / pattern | Role | Effect at build time |
| :--- | :--- | :--- |
| `.git` | VCS history | Often the largest directory; excluding it also stops commits from busting the cache. |
| `**/node_modules`, `**/dist` | Host-built artefacts | The image builds its own; host copies would be the wrong OS or architecture. |
| `*.md`, `examples`, `docker` | Docs and tests | Editing the README no longer triggers a rebuild of `COPY app/ ./`. |
| `Dockerfile`, `.dockerignore` | Build files | Not needed inside the image. BuildKit reads them separately. |
| `.env`, `.env.*` | Local secrets | Can never be copied into a layer by accident. |

The [`03-build-cache`](examples/03-build-cache/cache.sh) example asserts that the starter's context is only a few hundred bytes (`transferring context: 155B`). A missing `.dockerignore` in a Node project easily sends hundreds of megabytes.

### 2.3 Instruction Reference: `FROM`, `WORKDIR`, `COPY` and `ADD`

#### `FROM`: base images and stages

```dockerfile
# FROM [--platform=<platform>] <image>[:<tag>][@<digest>] [AS <name>]
FROM node:24-alpine AS deps
FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS build
FROM gcr.io/distroless/static-debian13:nonroot AS runtime
FROM scratch
```

| Parameter | Purpose | Rule of thumb |
| :--- | :--- | :--- |
| `AS <name>` | Names the stage for `COPY --from=<name>` and `--target <name>` | Name every stage in a multi-stage file; numeric indexes break when stages move. |
| `--platform=$BUILDPLATFORM` | Runs this stage on the builder's native architecture | Use it for compiler stages when the language cross-compiles (Go, Rust, .NET). |
| `--platform=linux/amd64` | Forces one platform | Only when an upstream image exists for one platform. On Apple Silicon this runs under emulation. |
| `@sha256:…` | Pins exact bytes | Combine with a tag for readability: `alpine:3.22@sha256:…`. |

#### `WORKDIR`

```dockerfile
WORKDIR /usr/src/app        # created if missing; later relative paths resolve here
```

Each `RUN` is a fresh shell, so `RUN cd /app` has no effect on the next instruction. Use `WORKDIR`, and always give it an absolute path.

#### `COPY` and `ADD`

```dockerfile
# COPY: the default for local files
COPY app/go.mod ./
COPY --chown=10001:10001 --chmod=0755 scripts/entry.sh /usr/local/bin/entry.sh
COPY --from=build /out/server /server
COPY --exclude=*.log --exclude=**/testdata . /src/

# ADD: only for its two extra features
ADD release-v2.1.tar.gz /opt/app/                       # local tar is auto-extracted
ADD --checksum=sha256:<hash> https://example.com/tool.tar.gz /tmp/   # verified download
```

| Dimension | `COPY` | `ADD` |
| :--- | :--- | :--- |
| Local files and directories | Yes | Yes |
| Auto-extracts local `.tar`, `.tar.gz`, `.tar.bz2`, `.tar.xz` | No, copies the file as is | Yes |
| Remote URLs and Git repositories | No | Yes; pin with `--checksum` (URLs) or a commit (Git) |
| Predictability | High | Lower: the same line behaves differently depending on the file type |
| Recommendation | Default | Only when you want extraction or a checksum-verified download |

Useful flags: `--chown` and `--chmod` set ownership and mode without an extra `RUN chown` layer (which would duplicate every file); `--from` copies out of another stage or image; `--exclude` filters files; `--link` makes the copied layer independent of the layers below it, so rebasing on a new base image reuses it.

### 2.4 `RUN`, `CMD` and `ENTRYPOINT`: Shell Form vs Exec Form

These three are the most confused instructions:

```mermaid
flowchart LR
    RUN["RUN (build time)"] -->|"installs packages, compiles, tests"| Layer["New image layer"]
    ENTRYPOINT["ENTRYPOINT (run time)"] -->|"the executable"| Process["Container PID 1"]
    CMD["CMD (run time)"] -->|"default arguments, or the whole command if no ENTRYPOINT"| Process
    ARGS["docker run IMAGE args"] -->|"replace CMD"| Process
    FLAG["docker run --entrypoint X"] -->|"replaces ENTRYPOINT"| Process
```

Each takes two syntaxes:

```dockerfile
# Exec form: JSON array, executed directly, no shell
ENTRYPOINT ["/server"]
CMD ["--port", "8080"]

# Shell form: a string, wrapped as /bin/sh -c "..."
CMD node server.js
```

| | Exec form `["a","b"]` | Shell form `a b` |
| --- | --- | --- |
| Process tree | Your binary is PID 1 | `/bin/sh` is PID 1 and your app is its child |
| Signals from `docker stop` | Delivered to your app | Delivered to `sh`, which (in most shells) does not forward them; `docker stop` waits 10 s then kills |
| Variable expansion (`$HOME`) | None | Yes, by the shell |
| Works without a shell in the image | Yes (distroless, `scratch`) | No |
| JSON pitfalls | Must use double quotes. `['node','x']` is invalid JSON and silently falls back to shell form, failing with `/bin/sh: 1: [node,: not found` | None |

How `ENTRYPOINT` and `CMD` combine:

```dockerfile
ENTRYPOINT ["node", "server.js"]
CMD ["--port", "8080"]
```

| You run | The container executes |
| --- | --- |
| `docker run my-app` | `node server.js --port 8080` |
| `docker run my-app --port 9000` | `node server.js --port 9000` (args replace `CMD`) |
| `docker run --entrypoint sh my-app -c 'ls /'` | `sh -c 'ls /'` |

Rules: use `ENTRYPOINT` for the program, `CMD` for its default arguments. If `ENTRYPOINT` is in shell form, `CMD` and run-time arguments are ignored. Setting `ENTRYPOINT` in a later stage or child image resets any inherited `CMD`.

`RUN` uses shell form normally (pipes and `&&` need a shell). Long scripts read better as **heredocs**, supported by the `docker/dockerfile:1` frontend:

```dockerfile
# syntax=docker/dockerfile:1
FROM debian:13-slim
RUN <<EOF
set -eux
apt-get update
apt-get install -y --no-install-recommends ca-certificates curl
rm -rf /var/lib/apt/lists/*
EOF
```

Every line runs in one shell and produces one layer. `set -eux` makes the build fail on the first error and prints each command. Without `set -e`, only the last command's exit status counts.

### 2.5 `ARG` vs `ENV`: Build Arguments, Runtime Variables and Platform Args

```dockerfile
ARG GO_VERSION=1.26                 # before the first FROM: usable in FROM lines
FROM golang:${GO_VERSION}-alpine AS build
ARG VERSION=dev                     # inside a stage: usable in later instructions
ARG TARGETOS TARGETARCH             # predefined by BuildKit, declared to use them
ENV PORT=8080                       # persists into the image config and every container
```

| | `ARG` | `ENV` |
| --- | --- | --- |
| Available during `RUN` | Yes, from its declaration to the end of the stage | Yes |
| Present in the running container | No | Yes |
| Set from the CLI | `--build-arg KEY=value` | `docker run -e KEY=value` overrides it |
| Scope | Per stage; redeclare `ARG X` after `FROM` to use a global one | Inherited by child stages and child images |
| Cache effect | Changing the value invalidates the first instruction that uses it, and everything after | Changing it invalidates everything after the `ENV` line |

BuildKit predefines platform arguments you can declare and use: `BUILDPLATFORM`, `BUILDOS`, `BUILDARCH` (where the build runs) and `TARGETPLATFORM`, `TARGETOS`, `TARGETARCH`, `TARGETVARIANT` (what you are building for). The starter uses `TARGETOS` and `TARGETARCH` to cross-compile Go natively instead of under QEMU emulation.

> [!CAUTION]
> Never pass API keys or passwords through `ARG` or `ENV`. Build arguments are recorded in the image history and in provenance attestations, and `ENV` values are in the image config for anyone who can pull it: `docker history --no-trunc <image>` and `docker image inspect <image>` show them. The build check `SecretsUsedInArgOrEnv` warns about names like `API_TOKEN`. Use secret mounts ([2.9](#29-buildkit-cache-mounts-secret-mounts-ssh-mounts-and-heredocs)) for build-time secrets and runtime injection (Compose secrets, orchestrator secrets) for run-time ones.

### 2.6 `USER`, `EXPOSE`, `HEALTHCHECK`, `STOPSIGNAL`, `LABEL` and `VOLUME`

#### `USER`: drop root

Containers run as root (UID 0) unless the image or `docker run --user` says otherwise. Root in a container is the same UID 0 as on the host unless user namespaces are enabled; combined with a kernel or runtime bug it becomes host root. Create an unprivileged user and switch to it:

```dockerfile
# Alpine / BusyBox
RUN addgroup -S -g 10001 app && adduser -S -u 10001 -G app app
# Debian / Ubuntu
RUN groupadd --system --gid 10001 app && useradd --system --uid 10001 --gid app --no-create-home app

WORKDIR /app
COPY --chown=10001:10001 . .
USER 10001:10001
```

Use a **numeric** UID:GID. Kubernetes' `runAsNonRoot: true` can only verify a numeric user; with `USER app` the kubelet refuses to start the Pod with `container has runAsNonRoot and image has non-numeric user (app), cannot verify user is non-root`. The starter uses distroless's built-in nonroot user as `USER 65532:65532`.

#### `EXPOSE`

```dockerfile
EXPOSE 8080
EXPOSE 5353/udp
```

Documentation for humans and for `docker run -P`. It does not publish anything ([1.8](#18-port-publishing-demystified)).

#### `HEALTHCHECK`

```dockerfile
# HEALTHCHECK [OPTIONS] CMD <command>    or    HEALTHCHECK NONE
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --start-interval=1s --retries=3 \
    CMD ["/server", "-healthcheck"]
```

| Option | Meaning | Typical value |
| :--- | :--- | :--- |
| `--interval` | Time between probes once started | `10s`-`30s` |
| `--timeout` | A probe slower than this counts as failed | `3s`-`5s` |
| `--start-period` | Grace period: failures do not count toward `--retries` | Boot time of the app, `5s`-`60s` |
| `--start-interval` | Probe interval during the start period (Engine 25+) | `1s`-`2s` |
| `--retries` | Consecutive failures before the status becomes `unhealthy` | `3` |

The command runs **inside** the container, so it must exist there. `curl -f http://localhost/health || exit 1` works only if `curl` is installed. Exit code `0` means healthy, `1` unhealthy. The status appears in `docker ps` and `docker inspect -f '{{json .State.Health}}'`, and Compose uses it for `depends_on: condition: service_healthy`. Plain Docker does **not** restart an unhealthy container; orchestrators and `autoheal`-style tools act on it. Kubernetes ignores `HEALTHCHECK` entirely and uses its own probes.

#### `STOPSIGNAL`

```dockerfile
STOPSIGNAL SIGQUIT      # nginx: graceful shutdown on SIGQUIT, fast shutdown on SIGTERM
```

Changes the signal `docker stop` sends. The official nginx image already sets `SIGQUIT`.

#### `LABEL`

```dockerfile
LABEL org.opencontainers.image.source="https://github.com/TheLearningHubOrg/learn-docker" \
      org.opencontainers.image.licenses="MIT" \
      org.opencontainers.image.version="1.6.0"
```

Use the `org.opencontainers.image.*` keys from the OCI annotations spec. GHCR links an image to its repository through `…source`, and scanners read `…version`. `MAINTAINER` is deprecated; use `org.opencontainers.image.authors`.

#### `VOLUME`

```dockerfile
VOLUME ["/var/lib/app/data"]
```

Declares that a path holds data. Every `docker run` without an explicit mount then creates an anonymous volume there, and any later `RUN` that writes to that path in the same Dockerfile has its changes discarded. Prefer to leave `VOLUME` out and mount explicitly at run time.

### 2.7 Layers and the Build Cache

Each filesystem instruction creates a layer, and BuildKit computes a **cache key** for it from the instruction text, the parent's key, and for `COPY`/`ADD` the checksums of the copied files. If the key matches a cached result, the step is skipped (`CACHED` in `--progress=plain` output). The first miss invalidates every later step in that stage.

```mermaid
flowchart TD
    A["FROM golang:1.26-alpine (cached)"] --> B["COPY app/go.mod (cached: go.mod unchanged)"]
    B --> C["RUN go mod download (cached)"]
    C --> D["COPY app/ (MISS: main.go changed)"]
    D --> E["RUN go build (re-runs)"]
    E --> F["runtime: COPY --from=build /out/server (re-runs)"]
```

What invalidates a step:

| Instruction | Cache key includes | Consequence |
| --- | --- | --- |
| `RUN cmd` | Only the command string (and parent) | `RUN apt-get update` stays cached for months. Combine `update` and `install` in one `RUN` so they invalidate together. |
| `COPY`/`ADD` | Content checksums of the source files (mtime is ignored) | `COPY . .` near the top makes any file change rebuild everything below it. |
| `ARG` used in a step | The resolved value | `--build-arg VERSION=…` should be consumed as late as possible. |
| `ENV`, `WORKDIR`, `USER` | The values | Cheap, but they still invalidate later steps when changed. |
| `RUN --mount=type=secret` | Not the secret's content | Rotating a token does not bust the cache. Add a `--build-arg` nonce if you need a rerun. |

Order a Dockerfile from **least to most frequently changed**: base image, system packages, dependency manifests, dependency install, source code, build. The starter copies `app/go.mod` and runs `go mod download` before `COPY app/ ./`, and declares `ARG VERSION` just before the `go build` step. The [`03-build-cache`](examples/03-build-cache/cache.sh) example checks that changing `VERSION` reruns only the compile step while `go mod download` stays `CACHED`, and that identical inputs produce an identical image ID.

The same rule for Node.js:

```dockerfile
# Bad: any source change reinstalls every dependency
COPY . .
RUN npm ci

# Good: dependencies re-install only when the lockfile changes
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
```

Inspect what you built:

```bash
docker history learn-docker-app                # one row per layer or config change
docker history --no-trunc --format '{{.CreatedBy}}' learn-docker-app
docker image inspect -f '{{json .RootFS.Layers}}' learn-docker-app
```

### 2.8 Multi-Stage Builds

Shipping compilers, SDKs, test suites and package-manager caches in a production image makes it large (slower pulls, slower autoscaling) and gives an attacker tools to work with. A multi-stage Dockerfile uses several `FROM` lines: early stages carry the toolchain, and the final stage copies only the artefacts it needs.

```mermaid
flowchart LR
    subgraph build["Stage build: golang 1.26-alpine, about 240 MB"]
        S1["go.mod"] --> S2["go mod download"] --> S3["go build, static binary"]
    end
    subgraph test["Stage test: only with --target test"]
        T1["go vet + go test"]
    end
    subgraph runtime["Stage runtime: distroless static, about 2 MB base"]
        R1["/server, uid 65532"]
    end
    S3 --> T1
    S3 -->|"COPY --from=build /out/server"| R1
```

BuildKit builds only the stages the target needs. With no `--target`, that is the last stage and its dependencies, so the starter's `test` stage is skipped in a normal build and runs only with `docker build --target test .`. Order matters: the default target is the **last** stage in the file, so put the runtime stage last.

The same technique for a Node.js TypeScript service (updated from this guide's earlier Node example: `node:24-alpine`, and `npm prune --omit=dev` instead of the removed `--production` flag):

```dockerfile
# syntax=docker/dockerfile:1
FROM node:24-alpine AS build
WORKDIR /app
COPY package.json package-lock.json tsconfig.json ./
RUN --mount=type=cache,target=/root/.npm npm ci
COPY src/ ./src/
RUN npm run build && npm prune --omit=dev

FROM node:24-alpine AS runtime
WORKDIR /app
ENV NODE_ENV=production PORT=8080
COPY --from=build --chown=node:node /app/package.json ./
COPY --from=build --chown=node:node /app/node_modules ./node_modules
COPY --from=build --chown=node:node /app/dist ./dist
USER node
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
  CMD ["wget", "-q", "--spider", "http://127.0.0.1:8080/health"]
CMD ["node", "dist/server.js"]
```

Typical results for a small service:

| Approach | Typical size | Contents |
| --- | --- | --- |
| Single stage on `node:24` (Debian) | 1.1-1.3 GB | Full OS, compilers, npm cache, dev dependencies, sources |
| Single stage on `node:24-alpine` | 250-400 MB | Smaller OS, still dev dependencies and build tools |
| Multi-stage on `node:24-alpine` | 150-200 MB | Runtime plus production dependencies |
| Multi-stage Go on distroless static (the starter) | About 9 MB | One static binary, CA certificates, `/etc/passwd` |

Other things multi-stage builds give you:

- **Test stages** that fail the build in CI without shipping test tools (`--target test`).
- **Parallelism**: independent stages (frontend assets and backend binary) build concurrently.
- **Copying from images**, not just stages: `COPY --from=busybox:1.37-musl /bin/busybox /bin/busybox` pulls one static binary out of another image without a package manager.
- **Debug variants**: a `debug` stage based on the runtime that adds a shell, built only on demand.

### 2.9 BuildKit: Cache Mounts, Secret Mounts, SSH Mounts and Heredocs

BuildKit replaced the legacy sequential builder (it is the default since Engine 23). It solves the Dockerfile as a graph, runs independent branches in parallel, skips unused stages, and adds `RUN --mount` types that bring data into a single step without leaving it in a layer.

#### Cache mounts

```dockerfile
# Go: module and build caches persist between builds on the same builder
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -o /out/server .

# npm, pip, apt
RUN --mount=type=cache,target=/root/.npm npm ci
RUN --mount=type=cache,target=/root/.cache/pip pip install -r requirements.txt
RUN --mount=type=cache,target=/var/cache/apt,sharing=locked \
    --mount=type=cache,target=/var/lib/apt,sharing=locked \
    apt-get update && apt-get install -y --no-install-recommends build-essential
```

The mounted directory lives in the builder's storage, not in the image layer, so it speeds up rebuilds without bloating the result. When a layer cache miss forces `npm ci` to rerun, the packages come from the cache mount instead of the network. Cache mounts are local to one builder: a fresh CI runner starts empty unless you export the cache ([5.3](#53-a-ci-pipeline-for-images)). `sharing=locked` serialises concurrent builds that use the same cache, which apt requires.

#### Secret mounts

Never pass private SSH keys, tokens or credentials through `ARG` or `ENV`. A secret mount exposes a file (or environment variable) to one `RUN` step only; it is not written to any layer, the history or the cache key.

```dockerfile
# syntax=docker/dockerfile:1
FROM alpine:3.22
RUN apk add --no-cache git
# The secret is a file at /run/secrets/gh_token for the duration of this RUN only.
RUN --mount=type=secret,id=gh_token,required=true \
    git clone "https://x-access-token:$(cat /run/secrets/gh_token)@github.com/my-org/private-repo.git" /src
# Or as an environment variable for one step:
RUN --mount=type=secret,id=npm_token,env=NPM_TOKEN npm ci
```

```bash
docker build --secret id=gh_token,src="$HOME/.github_token" -t private-app .
docker build --secret id=npm_token,env=NPM_TOKEN .     # read from your environment
```

The secret is absent from the final image, but anything the step writes based on it (a cloned repository with the token in `.git/config`) is not. Scrub credentials in the same `RUN`, or copy only the build output into a later stage.

#### SSH mounts

```dockerfile
RUN --mount=type=ssh git clone git@github.com:my-org/private-repo.git /src
```

```bash
docker build --ssh default .        # forwards your local ssh-agent socket for that step
```

The private key never enters the build; only the agent socket is forwarded.

#### Bind mounts

```dockerfile
# Use files from the context (or another stage) without COPYing them into a layer
RUN --mount=type=bind,source=requirements.txt,target=/tmp/requirements.txt \
    pip install -r /tmp/requirements.txt
```

### 2.10 Choosing a Base Image

The base image sets your size, your C library, your patch cadence and your debugging experience.

| Base image | Typical size | C library | Shell / package manager | Assessment |
| --- | --- | --- | --- | --- |
| `ubuntu:24.04` | About 30 MB compressed, 80 MB unpacked | glibc | bash, apt | Familiar, heavy. Good for build stages. |
| `debian:13-slim` | About 30 MB compressed | glibc | bash, apt | Good default runtime when you need glibc and a shell. |
| `alpine:3.22` | About 4 MB compressed, 8 MB unpacked | musl | BusyBox sh, apk | Very small. musl differs from glibc in DNS resolution, locale and threading defaults; prebuilt Python wheels and some native modules behave differently or need compiling. |
| `gcr.io/distroless/static-debian13` | About 2 MB | none needed | none | For static binaries (Go with `CGO_ENABLED=0`, Rust with musl). No shell to exploit or to debug with. |
| `gcr.io/distroless/base-debian13`, `…/cc-debian13` | About 20-30 MB | glibc (+ libstdc++ for `cc`) | none | For dynamically linked binaries. |
| Language images (`node:24-alpine`, `python:3.13-slim`) | 50-200 MB | depends on variant | yes | The easy path; pick the `-slim` or `-alpine` variant for runtime. |
| `scratch` | 0 bytes | none | none | Empty filesystem. You must add CA certificates, timezone data and a passwd entry yourself if the binary needs them. |
| Hardened images (Docker Hardened Images, Chainguard, others) | small | varies | usually none | Minimal images rebuilt frequently with SBOMs and signatures; evaluate them where CVE counts drive compliance. |

Decision rules:

1. **Static binary** (Go, Rust): `distroless/static` (or `scratch` if you add certificates). The starter does this.
2. **Needs glibc** (most C extensions, Python wheels, Java): a `-slim` Debian variant or distroless `base`/`cc`.
3. **Needs a shell at run time** (entrypoint scripts): `-slim` or Alpine, not distroless.
4. **Python and other native-extension ecosystems**: prefer Debian slim over Alpine unless you have measured; musl often means compiling wheels from source and slower builds.

Go has a specific trap: a binary built with cgo enabled links against glibc dynamically. Copied into `scratch` or `distroless/static`, it fails with the confusing `exec /server: no such file or directory`, because the missing file is the dynamic loader, not the binary. `CGO_ENABLED=0` (as in the starter) produces a static binary.

### 2.11 PID 1, Signals and Init Processes

In Linux, PID 1 is special: the kernel does not apply the default action (terminate) for signals that PID 1 has not installed a handler for. A process that would die on `SIGTERM` as PID 5 simply ignores it as PID 1. PID 1 also inherits orphaned processes and must `wait()` for them, or they linger as zombies.

```mermaid
sequenceDiagram
    participant U as docker stop
    participant D as dockerd
    participant P as PID 1 in container
    U->>D: stop (timeout 10 s)
    D->>P: SIGTERM (or STOPSIGNAL)
    alt PID 1 handles SIGTERM
        P->>P: drain requests, close connections
        P-->>D: exit 0 within a second or two
    else PID 1 ignores SIGTERM (shell form, no handler)
        D->>D: wait the full 10 s
        D->>P: SIGKILL
        P-->>D: exit 137, in-flight requests dropped
    end
```

#### Shell form vs exec form

```dockerfile
# Anti-pattern: /bin/sh -c "node server.js" is PID 1 and does not forward SIGTERM
CMD node server.js

# Exec form: node is PID 1 and receives SIGTERM directly
CMD ["node", "server.js"]
```

Exec form is necessary but not sufficient: the application itself must handle `SIGTERM`. Node.js (`process.on('SIGTERM', …)`) and Python (`signal.signal(signal.SIGTERM, …)`) install no handler by default, so as PID 1 they ignore it. The starter's Go server uses `signal.NotifyContext` and shuts down in about a second; [`02-container-lifecycle`](examples/02-container-lifecycle/lifecycle.sh) asserts that `docker stop` returns quickly with exit code 0.

#### Init processes for zombies and signal forwarding

If the application spawns child processes (shelling out, worker pools, headless browsers) or you cannot change its signal handling, run a tiny init as PID 1. It forwards signals to the child and reaps zombies.

```bash
docker run --init my-image            # Docker injects its bundled tini as PID 1
```

```dockerfile
# Or bake it into the image
RUN apk add --no-cache tini
ENTRYPOINT ["/sbin/tini", "--"]
CMD ["node", "server.js"]
```

#### Entrypoint scripts

A shell entrypoint that prepares config and then starts the app must end with `exec`, which replaces the shell with the app so the app becomes PID 1:

```sh
#!/bin/sh
set -eu
: "${PORT:=8080}"
envsubst < /etc/app/config.tmpl > /tmp/config.json
exec /usr/local/bin/app --config /tmp/config.json "$@"
```

Without `exec`, the shell stays PID 1 and swallows `SIGTERM`.

### 2.12 Line-by-Line Breakdown of the Starter Dockerfile

```dockerfile
# syntax=docker/dockerfile:1
ARG GO_VERSION=1.26

FROM --platform=$BUILDPLATFORM golang:${GO_VERSION}-alpine AS build
WORKDIR /src
COPY app/go.mod ./
RUN go mod download

COPY app/ ./
ARG TARGETOS TARGETARCH
ARG VERSION=dev
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/server .

FROM build AS test
RUN --mount=type=cache,target=/root/.cache/go-build \
    go vet ./... && go test -count=1 ./...

FROM gcr.io/distroless/static-debian13:nonroot AS runtime
LABEL org.opencontainers.image.source="https://github.com/TheLearningHubOrg/learn-docker"
COPY --from=build /out/server /server
ENV PORT=8080
EXPOSE 8080
USER 65532:65532
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
    CMD ["/server", "-healthcheck"]
ENTRYPOINT ["/server"]
```

| Line / API | Role | What happens at build or run time |
| :--- | :--- | :--- |
| `# syntax=docker/dockerfile:1` | Frontend pin | BuildKit pulls the latest 1.x Dockerfile frontend, so `RUN --mount` works everywhere. |
| `ARG GO_VERSION=1.26` | Global build arg | Declared before `FROM`, so it can parameterise the base image tag (`--build-arg GO_VERSION=1.27`). |
| `FROM --platform=$BUILDPLATFORM … AS build` | Native compiler stage | On an amd64 runner building `linux/arm64`, the compiler still runs as amd64 at full speed. |
| `COPY app/go.mod ./` + `RUN go mod download` | Dependency layer | Cached until `go.mod` changes. The starter has no third-party modules, so this is near instant, but the pattern scales. |
| `COPY app/ ./` | Source layer | Only `app/` is copied; `.dockerignore` already removed everything else from the context. |
| `ARG TARGETOS TARGETARCH` | Predefined platform args | Filled in by BuildKit per target platform, for example `linux` and `arm64`. |
| `ARG VERSION=dev` | Late build arg | Declared after the expensive steps so changing it reruns only `go build`. |
| `--mount=type=cache,target=/root/.cache/go-build` | Compiler cache | Incremental compiles across builds; not stored in the image. |
| `CGO_ENABLED=0` | Static linking | No glibc dependency, so the binary runs on `distroless/static`. |
| `-trimpath -ldflags="-s -w"` | Reproducible, smaller binary | Removes local paths and debug symbols. |
| `-X main.version=${VERSION}` | Stamp the version | `GET /` reports it; the examples assert it equals the build arg. |
| `FROM build AS test` | Test stage | Inherits the compiled tree; skipped unless `--target test`. |
| `FROM gcr.io/distroless/static-debian13:nonroot` | Runtime base | About 2 MB: CA certificates, `/etc/passwd` with `nonroot` (65532), timezone data, no shell. |
| `COPY --from=build /out/server /server` | The only file added | The runtime stage has exactly one layer of our own. |
| `ENV PORT=8080` / `EXPOSE 8080` | Config and docs | The process, `EXPOSE` and CI's `APP_PORT` all agree on 8080. |
| `USER 65532:65532` | Non-root, numeric | Satisfies Kubernetes `runAsNonRoot` verification. |
| `HEALTHCHECK … CMD ["/server","-healthcheck"]` | Self-probe | Exec form, because there is no shell to run `curl`. |
| `ENTRYPOINT ["/server"]` | PID 1 | Exec form so `SIGTERM` reaches the Go signal handler. |

### 2.13 The Same Pattern for Other Runtimes

The shape is the same everywhere: dependency manifests first, install with a cache mount, copy source, build, then a slim non-root runtime with exec-form `CMD`.

Python with FastAPI or Flask served by a production server:

```dockerfile
# syntax=docker/dockerfile:1
FROM python:3.13-slim AS build
ENV PIP_DISABLE_PIP_VERSION_CHECK=1 PYTHONDONTWRITEBYTECODE=1
WORKDIR /app
RUN python -m venv /venv
COPY requirements.txt ./
RUN --mount=type=cache,target=/root/.cache/pip /venv/bin/pip install -r requirements.txt

FROM python:3.13-slim AS runtime
ENV PATH="/venv/bin:$PATH" PYTHONUNBUFFERED=1 PORT=8000
RUN useradd --system --uid 10001 --no-create-home app
WORKDIR /app
COPY --from=build /venv /venv
COPY --chown=10001:10001 app/ ./app/
USER 10001:10001
EXPOSE 8000
CMD ["uvicorn", "app.main:app", "--host", "0.0.0.0", "--port", "8000"]
```

`PYTHONUNBUFFERED=1` makes `print` and logging appear in `docker logs` immediately instead of when a buffer fills. The virtual environment is the unit you copy between stages.

A static site or SPA: build with Node, serve with unprivileged nginx:

```dockerfile
# syntax=docker/dockerfile:1
FROM node:24-alpine AS build
WORKDIR /app
COPY package.json package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci
COPY . .
RUN npm run build

FROM nginxinc/nginx-unprivileged:1.29-alpine AS runtime
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 8080
```

The unprivileged image runs nginx as UID 101 and listens on 8080, because a non-root process cannot bind ports below 1024 by default.

### 2.14 Build Checks and Linting

BuildKit ships rules that catch common mistakes. Run them without building:

```bash
docker build --check .
```

On a deliberately bad file the output looks like this:

```text
WARNING: SecretsUsedInArgOrEnv - https://docs.docker.com/go/dockerfile/rule/secrets-used-in-arg-or-env/
Do not use ARG or ENV instructions for sensitive data (ARG "API_TOKEN")

WARNING: JSONArgsRecommended - https://docs.docker.com/go/dockerfile/rule/json-args-recommended/
JSON arguments recommended for CMD to prevent unintended behavior related to OS signals
```

Useful rules include `FromAsCasing` (`from x as y` mixes case), `UndefinedVar`, `UndefinedArgInFrom`, `StageNameCasing`, `MultipleInstructionsDisallowed` (two `CMD` lines) and `WorkdirRelativePath`. Make warnings fatal with a directive, or skip one rule:

```dockerfile
# syntax=docker/dockerfile:1
# check=error=true;skip=JSONArgsRecommended
```

For deeper linting, **hadolint** parses the Dockerfile and runs ShellCheck on every `RUN`. The starter's CI runs it with warnings as failures:

```bash
docker run --rm -i hadolint/hadolint:latest-alpine hadolint --failure-threshold warning - < Dockerfile
```

Typical hadolint findings: `DL3008` (pin apt package versions), `DL3018` (pin apk versions), `DL3025` (use JSON for `CMD`), `DL3059` (merge consecutive `RUN`s), `DL3066` (use a numeric `USER`, which is why the starter uses `65532:65532`).

### 2.15 Tagging and Pushing Images

Once an image is built and tested, publish it to a registry:

```bash
# 1. Authenticate (prefer an access token to your password)
docker login -u <your-dockerhub-username>
echo "$GITHUB_TOKEN" | docker login ghcr.io -u <github-username> --password-stdin

# 2. Give the local image registry-qualified tags
docker tag learn-docker-app <your-dockerhub-username>/learn-docker-app:1.6.0
docker tag learn-docker-app <your-dockerhub-username>/learn-docker-app:1.6
docker tag learn-docker-app ghcr.io/<owner>/learn-docker-app:1.6.0

# 3. Push; layers already in the registry are skipped
docker push <your-dockerhub-username>/learn-docker-app:1.6.0
docker push <your-dockerhub-username>/learn-docker-app:1.6
docker push ghcr.io/<owner>/learn-docker-app:1.6.0

# 4. Deploy by digest, which the push prints
docker run -d -p 8080:8080 <your-dockerhub-username>/learn-docker-app@sha256:<digest>
```

A tagging scheme that works for most teams:

| Tag | Mutable? | Purpose |
| --- | --- | --- |
| `1.6.0` | No (by policy) | The release. Never re-push it. |
| `1.6`, `1` | Yes | Track the latest patch or minor for consumers who want updates. |
| `sha-6a47eba` | No | Every CI build, traceable to a commit. |
| `main`, `edge` | Yes | Latest build of a branch, for staging. |
| `latest` | Yes | Convenience only. Never deploy it. |

`docker tag` creates no copy; it adds another name for the same image ID. Registries deduplicate layers by digest, so pushing three tags uploads the layers once. Enable tag immutability where the registry supports it (ECR, GAR, Harbor) to enforce the "never re-push a release" rule.

### 2.16 Pitfalls

| Pitfall | Symptom | Fix |
| --- | --- | --- |
| File excluded or outside the context | `failed to compute cache key: failed to calculate checksum of ref …: "/config.yaml": not found` | Check `.dockerignore` and the context path; `COPY ../x` cannot escape the context. |
| `COPY . .` before dependency install | Every code change reinstalls all dependencies (minutes per build) | Copy lockfiles first, install, then copy source ([2.7](#27-layers-and-the-build-cache)). |
| `apt-get update` in its own `RUN` | `E: Unable to locate package` or stale versions months later | One `RUN` with `update && install … && rm -rf /var/lib/apt/lists/*`. |
| Shell-form `CMD`/`ENTRYPOINT` | `docker stop` takes 10 s; exit 137; build check `JSONArgsRecommended` | Exec form, and handle `SIGTERM` in the app. |
| Single-quoted JSON | `/bin/sh: 1: [node,: not found` | Exec form needs double quotes: `["node","server.js"]`. |
| cgo binary on `scratch`/distroless static | `exec /server: no such file or directory` | `CGO_ENABLED=0`, or use `distroless/base`. |
| `HEALTHCHECK` uses a missing tool | Status stays `starting`, then `unhealthy`; `docker inspect` shows `exec: "curl": executable file not found` | Install the tool, or probe with the app binary as the starter does. |
| Secret in `ARG`/`ENV` | Token visible in `docker history --no-trunc`; `SecretsUsedInArgOrEnv` warning | `RUN --mount=type=secret`. |
| `RUN rm` to "remove" a file from an earlier layer | Image size unchanged; the file is still extractable from the lower layer | Delete in the same `RUN` that created it, or use a multi-stage build. |
| `RUN chown -R` on a big directory | Image size doubles (every file is copied into a new layer) | `COPY --chown=…` instead. |
| Runtime stage not last | `docker build .` produces the test or debug image | Put the production stage at the end, or always pass `--target`. |
| Non-numeric `USER` | Kubernetes: `image has non-numeric user (app), cannot verify user is non-root` | `USER 10001:10001`. |
| `VOLUME` declared before writing to it | Files written by later `RUN` steps are missing at run time | Write first, or drop `VOLUME` and mount at run time. |

### 2.17 Best Practices

- **Start every Dockerfile with `# syntax=docker/dockerfile:1`**: you get current syntax and checks regardless of the engine version.
- **Use multi-stage builds and put the runtime stage last**: toolchains stay out of production and `docker build .` builds the right thing.
- **Order instructions from stable to volatile**: dependency layers stay cached across code changes.
- **Keep the context small with `.dockerignore`**: faster uploads, fewer cache misses, no leaked `.env`.
- **Use exec form for `ENTRYPOINT`, `CMD` and `HEALTHCHECK`**: signals reach the app and distroless images work.
- **Run as a numeric non-root user**: limits damage and satisfies Kubernetes policy checks.
- **Use cache mounts for package managers and secret mounts for credentials**: faster builds without bloat or leaks.
- **Pin base images to a specific tag, and a digest in regulated environments**: builds become reproducible and updates become reviewable pull requests.
- **Combine related shell commands with heredocs and `set -eux`**: one layer, readable, fails on the first error.
- **Run `docker build --check` and hadolint in CI**: mistakes surface in review, not production.
- **Add OCI labels (`org.opencontainers.image.source`, `.version`, `.licenses`)**: registries and scanners link images to code.

### 2.18 Hands-on Exercise

1. Build the starter twice with `--progress=plain` and find the `CACHED` lines. Then edit a comment in `app/main.go` and rebuild: which steps rerun? Which stay cached?
2. Run `docker build --target test .` and make a test fail on purpose (change `"ok"` to `"OK"` in `main.go`'s `/health` handler). Confirm the build fails and the runtime image is untouched. Revert the change.
3. Build with `--build-arg VERSION=exercise`, run the image, and confirm `GET /` reports `"version":"exercise"`.
4. Measure the effect of the base image: change the runtime stage to `FROM golang:1.26-alpine`, rebuild, and compare `docker image ls` sizes (expect roughly 9 MB vs 250 MB). Revert.
5. Write a Dockerfile for a static HTML page served by `nginxinc/nginx-unprivileged:1.29-alpine`, run `docker build --check` and hadolint on it, and fix every warning.

The assertions for steps 1 and 3 live in [`examples/03-build-cache/cache.sh`](examples/03-build-cache/cache.sh), and the image properties from step 4 (user, size, no shell, exec-form healthcheck) in [`examples/01-image-anatomy/image.sh`](examples/01-image-anatomy/image.sh).

[Back to top ⤴️](#-table-of-contents)

---

## 3. Stage 3: Networking, Volumes & Docker Compose

Real applications are several cooperating processes: a reverse proxy, an API, a database, a cache, a worker. This stage covers how containers find and reach each other (network drivers and the embedded DNS server), where their data lives (volumes, bind mounts, `tmpfs`), and how Docker Compose describes the whole set in one file with startup ordering, health gating, configuration and scaling. It builds on Stages 1 and 2. By the end you can read every line of the starter's [`compose.yaml`](compose.yaml), which runs nginx, the Go service and Redis with exactly one published port.

```mermaid
flowchart LR
    U["Browser or curl"] -->|"host port 8080"| P["proxy: nginx-unprivileged"]
    subgraph frontend["network: frontend"]
        P
        W1["web replica 1"]
        W2["web replica 2"]
    end
    subgraph backend["network: backend (internal: true)"]
        W1b["web replica 1"]
        W2b["web replica 2"]
        R["cache: redis 8"]
    end
    P -->|"DNS: web"| W1
    P -->|"DNS: web"| W2
    W1b -->|"DNS: cache:6379"| R
    W2b -->|"DNS: cache:6379"| R
    R --- V[("volume: cache-data")]
```

Each web replica is one container attached to both networks; the diagram draws it once per network.

### 3.1 Why One Container Is Not Enough

A typical service needs several collaborating processes:

1. **Edge**: a reverse proxy or load balancer (nginx, Traefik, Caddy) that terminates TLS and routes requests.
2. **Application**: one or more API services (Go, Node.js, Python, Java).
3. **Primary database**: PostgreSQL or MySQL, with data that must survive restarts.
4. **Cache**: Redis or Valkey.
5. **Asynchronous work**: a message broker (RabbitMQ, Kafka) and workers.

The rule is **one concern per container**. Each process gets its own image, lifecycle, logs, resource limits and scaling. Putting nginx, the app and Postgres in one container under `supervisord` throws all of that away: one crash restarts everything, logs interleave, and you cannot scale the app without also cloning the database.

Running five `docker run` commands by hand, each with the right network, volume, environment and port flags, is error-prone and unreviewable. Compose turns that into a versioned file.

### 3.2 Network Drivers and User-Defined Networks

Every container joins one or more networks. The driver decides how packets move.

| Driver | What the container gets | Use for |
| --- | --- | --- |
| `bridge` (default) | Its own network namespace, a veth pair into a Linux bridge on the host, NAT to the outside | Almost everything on a single host |
| `host` | The host's network namespace; no isolation, no port mapping | Network-heavy tools that need the host stack; Linux only in the full sense |
| `none` | Only a loopback interface | Batch jobs that must not touch the network |
| `overlay` | A VXLAN network spanning several Docker hosts (Swarm) | Multi-host Swarm services |
| `macvlan` | Its own MAC address on the physical LAN | Legacy apps that must appear as physical hosts |
| `ipvlan` | Its own IP on the LAN, sharing the host's MAC | Like macvlan where switches limit MAC addresses per port |

There are two kinds of bridge network, and the difference matters:

| | Default `bridge` network (`docker0`) | User-defined bridge (`docker network create`, every Compose project) |
| --- | --- | --- |
| DNS by container name | **No** | Yes, through the embedded DNS server |
| Isolation | Every container that did not choose a network shares it | Only containers you attach |
| Attach and detach live | No | `docker network connect` / `disconnect` |
| Recommended | No; legacy `--link` era | Yes |

```bash
docker network create appnet
docker run -d --name db --network appnet -e POSTGRES_PASSWORD=dev-only postgres:18-alpine
docker run --rm --network appnet postgres:18-alpine pg_isready -h db       # db:5432 - accepting connections
docker run --rm postgres:18-alpine pg_isready -h db                        # fails: default bridge, no DNS for "db"

docker network create --internal backend-only   # no default route: containers cannot reach the internet
docker network inspect appnet -f '{{range .Containers}}{{.Name}} {{.IPv4Address}}{{"\n"}}{{end}}'
```

`--internal` networks are a cheap egress control. The starter puts Redis on an internal `backend` network: it can talk to `web`, but has no route out, and [`04-compose-stack`](examples/04-compose-stack/compose.sh) asserts that `docker network inspect -f '{{.Internal}}'` is `true`.

`localhost` inside a container means that container. To reach a service on the host from a container, use `host.docker.internal` (built into Docker Desktop; on Linux add `--add-host=host.docker.internal:host-gateway`).

### 3.3 Service Discovery with the Embedded DNS Server

On user-defined networks, Docker runs a DNS resolver for each container at `127.0.0.11`. It answers queries for container names, Compose service names and network aliases with the containers' IPs on the networks the asking container shares, and forwards everything else to the host's upstream resolvers.

```mermaid
sequenceDiagram
    participant W as web container
    participant DNS as embedded DNS 127.0.0.11
    participant D as dockerd name table
    participant UP as upstream DNS
    W->>DNS: A? cache
    DNS->>D: containers named or aliased "cache" on my networks
    D-->>DNS: 172.20.0.3
    DNS-->>W: cache = 172.20.0.3
    W->>DNS: A? github.com
    DNS->>UP: forward
    UP-->>DNS: 140.82.x.x
    DNS-->>W: github.com = 140.82.x.x
```

How it is wired: Docker writes `nameserver 127.0.0.11` into the container's `/etc/resolv.conf` and adds NAT rules inside the container's network namespace that redirect port 53 on that address to a socket served by `dockerd`. Consequences:

- **Names follow containers, IPs do not.** A recreated container usually gets a new IP. Always connect by name.
- **Scaled services return several A records.** `web` with two replicas resolves to two IPs. Clients that resolve once at startup (nginx with a static `proxy_pass http://web:8080`) stick to the first answer. The starter's [`docker/nginx.conf`](docker/nginx.conf) uses `resolver 127.0.0.11 valid=5s` and a variable in `proxy_pass` so nginx re-resolves, and the compose example checks that requests reach both replicas.
- **Aliases** give one container several names: `docker network connect --alias db --alias postgres appnet pg1`, or `networks: {backend: {aliases: [db]}}` in Compose.
- The default bridge has none of this; that is why `--link` existed.

```bash
docker compose exec proxy cat /etc/resolv.conf          # nameserver 127.0.0.11
docker compose exec proxy nslookup web 127.0.0.11       # one address per web replica
```

### 3.4 Storage: Named Volumes, Bind Mounts and tmpfs

Three ways to put data into a container's filesystem, from most managed to least:

```mermaid
flowchart TB
    subgraph C["Container filesystem view"]
        L["/ : image layers + writable layer"]
        A["/var/lib/postgresql : named volume"]
        B["/app/src : bind mount"]
        T["/tmp : tmpfs"]
    end
    A --> VD["/var/lib/docker/volumes/NAME/_data (managed by Docker)"]
    B --> HD["Any host path, e.g. ~/project/src"]
    T --> RAM["Host memory, gone when the container stops"]
```

| Feature | Named volume | Bind mount | `tmpfs` |
| --- | --- | --- | --- |
| Syntax | `-v pgdata:/var/lib/postgresql` | `-v "$(pwd)/src:/app/src"` | `--tmpfs /tmp:size=64m` |
| Host location | `/var/lib/docker/volumes/<name>/_data`, managed by Docker | The path you name | RAM |
| Created by | Docker, on first use or `docker volume create` | You (the path must exist for `--mount`) | Docker, per container |
| Survives `docker rm` | Yes | Yes (it is your directory) | No |
| Initial content | Copied from the image's directory on first mount when empty | Hides whatever the image had at that path | Empty |
| Performance on Docker Desktop | Native speed (inside the VM) | Crosses the VM boundary; slower for many small files | Fastest |
| Portability | Same everywhere | Depends on the host's paths and permissions | Same everywhere |
| Best for | Databases, caches, uploads | Local development: live source code, config files | Secrets at rest, scratch space with `--read-only` |

Prefer the explicit `--mount` syntax in scripts; it fails loudly instead of creating surprise directories:

```bash
docker run -d \
  --mount type=volume,source=pgdata,target=/var/lib/postgresql \
  --mount type=bind,source="$(pwd)/init.sql",target=/docker-entrypoint-initdb.d/init.sql,readonly \
  --mount type=tmpfs,target=/tmp,tmpfs-size=67108864 \
  -e POSTGRES_PASSWORD=dev-only postgres:18-alpine
```

With `-v`, a typo in a host path silently creates an empty root-owned directory and mounts it. With `--mount type=bind`, a missing source is an error: `invalid mount config for type "bind": bind source path does not exist`.

Back up and restore a volume with a throwaway container:

```bash
docker run --rm -v pgdata:/data:ro -v "$(pwd)":/backup alpine:3.22 \
  tar czf /backup/pgdata.tgz -C /data .
docker run --rm -v pgdata-restored:/data -v "$(pwd)":/backup alpine:3.22 \
  tar xzf /backup/pgdata.tgz -C /data
```

For a database, a file-level copy of a running instance can be inconsistent. Stop the container first, or use the database's own tool (`pg_dump`, `redis-cli --rdb`).

**Permissions.** A volume or bind mount keeps the owner of its files. A container running as UID 10001 cannot write to a host directory owned by your UID 1000, and fails with `permission denied`. Fix it by creating the directory in the image with the right owner (a new named volume copies that ownership on first mount), by `chown` on the host, or by running with `--user "$(id -u):$(id -g)"` for development.

### 3.5 The Compose File Model

Compose reads `compose.yaml` (or `compose.yml`, `docker-compose.yaml`, `docker-compose.yml`) and turns it into containers, networks and volumes named after the **project** (the directory name, or `name:` in the file). The format is the Compose Specification; it has no version number.

```mermaid
classDiagram
    class Project {
      name
      services
      networks
      volumes
      configs
      secrets
    }
    class Service {
      image or build
      environment
      ports
      depends_on
      healthcheck
      deploy.resources
    }
    class Network {
      driver
      internal
    }
    class Volume {
      driver
      external
    }
    Project "1" --> "*" Service
    Project "1" --> "*" Network
    Project "1" --> "*" Volume
    Service "*" --> "*" Network : attaches to
    Service "*" --> "*" Volume : mounts
```

A classic API + Postgres + Redis stack, updated from this guide's earlier version (no `version:` key, Postgres 18 and Redis 8, credentials from `.env`, the database not published):

```yaml
name: shop

services:
  api:
    build: .
    ports:
      - "127.0.0.1:3000:3000"
    environment:
      PORT: "3000"
      DATABASE_URL: postgres://${DB_USER}:${DB_PASS}@db:5432/${DB_NAME}
      REDIS_URL: redis://cache:6379
    depends_on:
      db:
        condition: service_healthy
      cache:
        condition: service_started
    networks: [internal-app-net]

  db:
    image: postgres:18-alpine
    environment:
      POSTGRES_USER: ${DB_USER}
      POSTGRES_PASSWORD: ${DB_PASS}
      POSTGRES_DB: ${DB_NAME}
    volumes:
      - pg-storage:/var/lib/postgresql
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U $${POSTGRES_USER} -d $${POSTGRES_DB}"]
      interval: 10s
      timeout: 5s
      retries: 5
    networks: [internal-app-net]

  cache:
    image: redis:8-alpine
    networks: [internal-app-net]

volumes:
  pg-storage: {}

networks:
  internal-app-net: {}
```

`$${POSTGRES_USER}` uses a doubled `$` so Compose leaves it alone and the container's shell expands it. A single `$` would be interpolated by Compose from your `.env` at parse time.

What Compose creates for this file: network `shop_internal-app-net`, volume `shop_pg-storage`, and containers `shop-api-1`, `shop-db-1`, `shop-cache-1`, each labelled `com.docker.compose.project=shop`. Those labels are how `docker compose down` knows what to remove.

### 3.6 Line-by-Line Breakdown of the Starter `compose.yaml`

```yaml
name: learn-docker

services:
  proxy:
    image: nginxinc/nginx-unprivileged:1.29-alpine
    ports:
      - "${PROXY_PORT:-8080}:8080"
    volumes:
      - ./docker/nginx.conf:/etc/nginx/conf.d/default.conf:ro
    depends_on:
      web:
        condition: service_healthy
    healthcheck:
      test: ["CMD", "wget", "-q", "-O", "/dev/null", "http://127.0.0.1:8080/nginx-health"]
    networks: [frontend]

  web:
    build:
      context: .
      args:
        VERSION: ${APP_VERSION:-compose}
    image: learn-docker-app:${APP_VERSION:-compose}
    environment:
      PORT: "8080"
      REDIS_ADDR: cache:6379
    depends_on:
      cache:
        condition: service_healthy
        restart: true
    read_only: true
    cap_drop: [ALL]
    security_opt: ["no-new-privileges:true"]
    deploy:
      resources:
        limits: { cpus: "0.50", memory: 64M, pids: 64 }
    networks: [frontend, backend]

  cache:
    image: redis:8-alpine
    command: ["redis-server", "--appendonly", "yes", "--save", ""]
    volumes:
      - cache-data:/data
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
    networks: [backend]

networks:
  frontend: {}
  backend:
    internal: true

volumes:
  cache-data: {}
```

| Line / key | Role | What happens at runtime |
| :--- | :--- | :--- |
| `name: learn-docker` | Project name | Prefix for every container, network and volume. `COMPOSE_PROJECT_NAME` or `-p` overrides it; the examples use a random name per run. |
| `"${PROXY_PORT:-8080}:8080"` | The only published port | Interpolated from the shell or `.env`, default 8080. nginx-unprivileged listens on 8080 because it runs as UID 101. |
| `./docker/nginx.conf:…:ro` | Bind-mounted config | Relative paths resolve against the compose file's directory. `:ro` stops the container from modifying it. |
| `depends_on.web.condition: service_healthy` | Health gate | nginx starts only after the web container's `HEALTHCHECK` (from the image) reports healthy. |
| `build.context` + `args.VERSION` | Build from the Dockerfile | `docker compose up --build` runs the Stage 2 build with `VERSION` set. |
| `image: learn-docker-app:…` | Name the built image | Without it Compose names the image `learn-docker-web`. |
| `REDIS_ADDR: cache:6379` | Service discovery | `cache` is resolved by the embedded DNS server on the `backend` network. |
| `depends_on.cache.restart: true` | Dependency-aware restart | If Compose recreates `cache`, it restarts `web` too. |
| `read_only: true` | Immutable root filesystem | Any write outside a volume or tmpfs fails. The Go binary writes nothing, so it runs unchanged. |
| `cap_drop: [ALL]` | No Linux capabilities | The process cannot change file ownership, bind ports below 1024, or use raw sockets. |
| `no-new-privileges:true` | Block privilege escalation | setuid binaries cannot raise privileges. Stage 4 explains each control. |
| `deploy.resources.limits` | cgroup limits | 0.5 CPU, 64 MiB memory, 64 processes. Compose applies them without Swarm. |
| `networks: [frontend, backend]` | Two-legged service | `web` is reachable from nginx and can reach Redis; nginx cannot reach Redis. |
| `--appendonly yes --save ""` | Redis persistence | AOF on, RDB snapshots off; data goes to `/data`, which is the volume. |
| `healthcheck: redis-cli ping` | Readiness of Redis | `web` waits for `PONG`, not just for the process to start. |
| `backend.internal: true` | No egress | Containers only on `backend` have no default route. |
| `cache-data: {}` | Named volume | Survives `docker compose down`; deleted only by `down -v`. |

The [`04-compose-stack`](examples/04-compose-stack/compose.sh) example asserts each property: the stack becomes healthy with `--wait`, the visit counter increments through nginx and Redis, Redis has no published port, the backend network is internal, the counter survives `down`/`up`, two replicas both receive traffic, and `down -v` removes the volume.

### 3.7 Startup Order, Healthchecks and `depends_on`

`depends_on` controls **start order**, and with conditions it controls **readiness gating**. Compose builds a dependency graph from the `depends_on` entries, starts services with no dependencies first, and starts each dependent service once its dependencies meet their condition. A cycle (A depends on B depends on A) is rejected when the file is loaded.

```mermaid
sequenceDiagram
    participant C as docker compose up --wait
    participant R as cache
    participant W as web
    participant P as proxy
    C->>R: create and start
    loop every 5 s
        C->>R: healthcheck redis-cli ping
    end
    R-->>C: healthy
    C->>W: create and start (cache is service_healthy)
    loop every 10 s
        C->>W: healthcheck /server -healthcheck
    end
    W-->>C: healthy
    C->>P: create and start (web is service_healthy)
    P-->>C: healthy
    C-->>C: --wait returns exit code 0
```

| Condition | Waits for | Use when |
| --- | --- | --- |
| `service_started` (the short form `depends_on: [db]`) | The container to be running | The dependency is ready the moment it starts, or the client retries |
| `service_healthy` | Its `healthcheck` to pass | Databases, brokers, anything with a boot phase |
| `service_completed_successfully` | The container to exit 0 | One-shot jobs: migrations, seeding, certificate generation |

```yaml
services:
  migrate:
    image: my-api
    command: ["./migrate", "up"]
    depends_on:
      db: { condition: service_healthy }
  api:
    image: my-api
    depends_on:
      migrate: { condition: service_completed_successfully }
```

Healthchecks gate **startup only**. If Redis dies an hour later, Compose does not stop `web`; the restart policy restarts Redis, and `web` must tolerate the gap (the starter's `/ready` returns 503 and `/` reports `visits_error` until Redis is back). Production code needs retries with backoff regardless of `depends_on`.

`docker compose up --wait` exits non-zero if any service fails to become healthy within `--wait-timeout`, which makes it a good CI gate.

### 3.8 Configuration: Environment Variables, `.env`, Interpolation and Secrets

Never hard-code credentials in a Dockerfile or a committed compose file. There are two different mechanisms and they are often confused:

1. **Interpolation**: Compose replaces `${VAR}` in the compose file itself, using your shell environment and a `.env` file next to the compose file. This happens before any container exists.
2. **Container environment**: `environment:` and `env_file:` set variables inside the container.

A `.env` file (gitignored, with a committed `.env.example`):

```bash
DB_USER=app
DB_PASS=change-me-locally
DB_NAME=shop
```

Referenced in `compose.yaml`:

```yaml
services:
  db:
    image: postgres:18-alpine
    environment:
      POSTGRES_USER: ${DB_USER}
      POSTGRES_PASSWORD: ${DB_PASS:?set DB_PASS in .env}
      POSTGRES_DB: ${DB_NAME:-shop}
  api:
    env_file:
      - path: ./api.env
        required: false
```

| Syntax | Meaning |
| --- | --- |
| `${VAR}` | Value, or empty string with a warning if unset |
| `${VAR:-default}` | Default when unset or empty |
| `${VAR-default}` | Default only when unset |
| `${VAR:?message}` | Fail with `message` when unset or empty |
| `$$` | A literal `$` passed to the container |

Precedence for a variable **inside the container**, highest first: `docker compose run -e`, then `environment:` in the file (whose values may be interpolated from the shell or `.env`), then `env_file:`, then `ENV` in the image. Check the result with `docker compose config` (fully interpolated file) or `docker compose exec web env`.

Environment variables leak easily: `docker inspect` shows them, crash reporters dump them, and child processes inherit them. For real secrets, Compose can mount files instead:

```yaml
services:
  db:
    image: postgres:18-alpine
    environment:
      POSTGRES_PASSWORD_FILE: /run/secrets/db_password
    secrets: [db_password]
secrets:
  db_password:
    file: ./secrets/db_password.txt     # or  environment: DB_PASSWORD
```

The secret appears as a file at `/run/secrets/db_password` and not in `docker inspect`. Many official images (Postgres, MySQL, MariaDB) accept a `*_FILE` variant of their password variables for exactly this.

### 3.9 Compose CLI Workflows

```bash
docker compose up -d                       # create and start everything in the background
docker compose up -d --build --wait        # rebuild images, wait until healthy (CI-friendly)
docker compose ps                          # status and health of each service
docker compose logs -f --tail=100 web      # follow one service's logs
docker compose exec web /server -healthcheck && echo healthy   # run a command in a running service
docker compose run --rm cache redis-cli -h cache get visits   # one-off container with the service's config
docker compose up -d --scale web=3         # three replicas of web
docker compose config                      # the merged, interpolated model; validates the file
docker compose config -q                   # validate only (exit code)
docker compose top                         # processes per service
docker compose restart web                 # restart without recreating
docker compose up -d --force-recreate web  # recreate a service's containers
docker compose pull                        # fetch newer images for image: services
docker compose down                        # remove containers and networks, keep volumes
docker compose down -v                     # also delete named volumes (data loss)
docker compose down --rmi local            # also delete images Compose built
```

`up` is idempotent: run it again after editing the file and Compose recreates only the services whose configuration changed. `restart` does **not** pick up config changes; `up -d` does.

### 3.10 Development Workflows: Bind Mounts, Compose Watch, Profiles and Overrides

#### Hot reloading with a bind mount

```bash
# Mount the project into the container, but keep the image's node_modules:
docker run -it -p 127.0.0.1:3000:3000 \
  -v "$(pwd)":/app -v /app/node_modules -w /app node:24-alpine sh
```

Edits on the host appear inside the container immediately. The second `-v /app/node_modules` is an anonymous volume that stops the bind mount from hiding the container's own dependencies (host-installed `node_modules` may contain binaries for the wrong OS).

#### Compose Watch

`develop.watch` syncs files or rebuilds the image when files change, without bind-mounting the whole tree:

```yaml
services:
  web:
    build: .
    develop:
      watch:
        - action: rebuild          # Go is compiled: rebuild the image on source changes
          path: ./app
        - action: sync             # interpreted languages: copy changed files in
          path: ./static
          target: /srv/static
        - action: sync+restart     # copy config and restart the process
          path: ./config.yaml
          target: /etc/app/config.yaml
```

```bash
docker compose up --watch          # or: docker compose watch
```

| Approach | Good for | Drawback |
| --- | --- | --- |
| Bind mount | Interpreted languages with their own file watcher (Vite, nodemon, `uvicorn --reload`) | Slow on Docker Desktop with many files; host permissions leak in |
| `watch: sync` | Same, without mounting the whole tree | Needs the image to contain the dev server |
| `watch: rebuild` | Compiled languages (Go, Rust, Java) | Each change costs a build (fast with cache mounts) |

#### Override files and profiles

Compose merges `compose.yaml` with `compose.override.yaml` automatically when the latter exists. Keep production-like settings in the base file and developer conveniences in the override:

```yaml
# compose.override.yaml (local only)
services:
  web:
    environment:
      LOG_LEVEL: debug
  cache:
    ports:
      - "127.0.0.1:6379:6379"     # reach Redis from host tools during development
```

```bash
docker compose -f compose.yaml -f compose.ci.yaml up -d   # explicit files, merged left to right
```

Profiles keep optional services out of the default `up`:

```yaml
services:
  redis-insight:
    image: redis/redisinsight:latest
    profiles: [tools]
```

```bash
docker compose --profile tools up -d
```

`include:` pulls another compose file in as a sub-project with its own relative paths, which suits a team that owns a shared stack (for example observability) used by several repositories.

### 3.11 Scaling Services and Reverse Proxying

```bash
docker compose up -d --scale web=2 --wait
for i in 1 2 3 4 5 6; do curl -s localhost:8080/ | grep -o '"hostname":"[^"]*"'; done
```

Each replica is a separate container (`learn-docker-web-1`, `learn-docker-web-2`) with its own IP, registered under the same DNS name. Three things make this work in the starter:

1. **Only the proxy publishes a port.** A scaled service cannot publish a fixed host port: the second replica fails with `Bind for 0.0.0.0:8080 failed: port is already allocated`. Put a proxy in front, or publish a range.
2. **nginx re-resolves the name.** With `resolver 127.0.0.11 valid=5s` and `proxy_pass $upstream`, new replicas are picked up within five seconds.
3. **The service is stateless.** The visit counter lives in Redis, so every replica returns the same sequence.

```nginx
server {
    listen 8080;
    resolver 127.0.0.11 valid=5s ipv6=off;
    set $upstream http://web:8080;

    location / {
        proxy_pass $upstream;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

| Line | Role | What happens at runtime |
| :--- | :--- | :--- |
| `listen 8080` | Unprivileged port | Matches the container side of `ports:`. |
| `resolver 127.0.0.11 valid=5s` | Docker DNS | nginx caches answers for 5 s, then asks again. |
| `set $upstream …` + `proxy_pass $upstream` | Runtime resolution | A variable forces resolution per request (with caching) instead of once at config load. A literal hostname would also make nginx refuse to start if `web` did not resolve yet. |
| `proxy_set_header X-Forwarded-For` | Client IP | The app sees the proxy's IP as the peer; this header carries the original. |

Compose replicas share one host. For more than one machine, the next step is Swarm services or Kubernetes Deployments ([5.7](#57-from-compose-to-kubernetes)).

### 3.12 Pitfalls

| Pitfall | Symptom | Fix |
| --- | --- | --- |
| Containers on the default bridge | `ping: bad address 'db'`, `could not translate host name "db" to address` | Create a user-defined network, or use Compose, which always does. |
| Connecting to `localhost` from a container | `connection refused` to `localhost:5432` | Use the service name (`db:5432`). `localhost` is the container itself. |
| `depends_on` without a health condition | App crashes on boot with `ECONNREFUSED` / `connection refused`, then works after a restart | Add a `healthcheck` and `condition: service_healthy`, and retry in the client. |
| Bind mount hides installed dependencies | `Error: Cannot find module 'express'` after mounting the project | Add an anonymous volume for the dependency directory (`-v /app/node_modules`) or use `develop.watch`. |
| Host directory permissions | `permission denied` writing to a bind mount as a non-root user | Match UIDs (`--user "$(id -u):$(id -g)"`) or prepare ownership in the image. |
| `-v` with a mistyped host path | Empty root-owned directory appears, app finds no files | Use `--mount type=bind,…`, which errors on a missing source. |
| Obsolete `version:` key | `the attribute "version" is obsolete, it will be ignored` | Delete the line. |
| `$` in a compose value | `invalid interpolation format`, or a variable silently becomes empty | Escape as `$$`. |
| Scaling a service with a fixed host port | `Bind for 0.0.0.0:8080 failed: port is already allocated` | Publish only the proxy, or remove `ports:` from the scaled service. |
| `docker compose restart` after editing the file | Old config still running | `docker compose up -d` recreates changed services. |
| `docker compose down -v` in the wrong directory | Database volume deleted | Treat `-v` as `rm -rf`; mark important volumes `external: true` so Compose never deletes them. |
| Wrong Postgres data path after upgrading | Fresh empty database after moving to `postgres:18` | Mount the volume where the image's release notes say (`/var/lib/postgresql` for 18). |
| nginx with a literal upstream hostname | `host not found in upstream "web"` at startup, or traffic stuck on an old IP | Use `resolver 127.0.0.11` and a variable in `proxy_pass`. |

### 3.13 Best Practices

- **Always use user-defined networks**: you get DNS by name and isolation from unrelated containers.
- **Publish only the edge service, and bind it to `127.0.0.1` on shared machines**: everything else talks over internal networks.
- **Mark networks that need no internet access `internal: true`**: it is free egress control for databases and caches.
- **Use named volumes for data and bind mounts only for development**: volumes are portable and fast; bind mounts depend on the host.
- **Give every stateful dependency a healthcheck and gate on `service_healthy`**: start order alone does not mean ready.
- **Keep secrets in files (`secrets:`) rather than environment variables**: they stay out of `docker inspect` and crash dumps.
- **Commit `.env.example`, ignore `.env`, and fail fast with `${VAR:?message}`**: missing config becomes an obvious error.
- **Pin the project with `name:`**: resource names stay stable when someone clones into a different directory.
- **Use `docker compose up --wait` in CI and scripts**: it turns healthchecks into a pass/fail gate.
- **Run `docker compose config` before committing**: it validates the file and shows the merged result.
- **Keep services stateless so they can scale**: put state in the database, cache or object storage.

### 3.14 Hands-on Exercise

1. Start the starter stack and call it twice:

   ```bash
   docker compose up -d --build --wait
   curl -s localhost:8080/ ; curl -s localhost:8080/   # visits 1, then 2
   ```

2. Prove the network layout: `docker compose exec proxy nslookup cache 127.0.0.11` should **fail** (the proxy is not on `backend`), while `web` reaches `cache` (it is on both).
3. Stop Redis with `docker compose stop cache`. Call `/ready` through the proxy and confirm a 503, then `docker compose start cache` and watch it recover. Note that `web` was never restarted.
4. Run `docker compose down` and `docker compose up -d --wait`: the counter continues. Run `docker compose down -v` and `up` again: it restarts at 1.
5. Scale `web` to three replicas and count distinct `hostname` values over twenty requests.
6. Stretch: add a `migrate` one-shot service that runs `redis-cli SET visits 100` with `condition: service_completed_successfully`, so `web` starts counting at 101.

Steps 1, 4 and 5 are asserted in [`examples/04-compose-stack/compose.sh`](examples/04-compose-stack/compose.sh). Run the whole suite with `bash examples/run-all.sh`.

[Back to top ⤴️](#-table-of-contents)

---

## 4. Stage 4: Security Hardening & Resource Governance

A default container is isolated but not hardened: it runs as root, keeps a set of Linux capabilities, can write anywhere in its filesystem and can use all the host's CPU and memory. This stage removes those defaults one by one and explains what each control stops. It assumes Stages 1-3; the starter's `web` service already applies most of these controls in [`compose.yaml`](compose.yaml).

```mermaid
flowchart TB
    A["Attacker gains code execution in the app"] --> U{"Runs as root?"}
    U -->|"yes"| R1["Can modify the image filesystem, bind low ports, use capabilities"]
    U -->|"no: USER 65532"| L1["Limited to its own files"]
    L1 --> C{"Capabilities dropped, no-new-privileges?"}
    C -->|"yes"| L2["setuid binaries cannot escalate"]
    L2 --> S{"seccomp + AppArmor/SELinux"}
    S --> L3["Dangerous syscalls return EPERM"]
    L3 --> RO{"Read-only rootfs, limits"}
    RO --> L4["No persistence, no fork bomb, no memory exhaustion"]
    L4 --> K["Remaining risk: kernel bugs, so patch hosts or use rootless or a sandboxed runtime"]
```

### 4.1 The Container Threat Model

Containers share the host kernel. Isolation comes from several independent kernel features, and hardening means layering them so one failure is not a full compromise:

| Layer | Default in Docker | Hardened setting |
| --- | --- | --- |
| User | root (UID 0) | `USER 10001:10001` in the image, or `--user` |
| Capabilities | A reduced default set (about 14, including `CHOWN`, `NET_BIND_SERVICE`, `SETUID`, `SETGID`, `NET_RAW`) | `--cap-drop ALL`, add back only what is needed |
| Privilege escalation | Allowed through setuid binaries | `--security-opt no-new-privileges` |
| Syscalls | Default seccomp profile blocks dozens of dangerous calls | Keep it on; tighten with a custom profile for high-risk services |
| MAC | AppArmor `docker-default` on Ubuntu/Debian, SELinux on RHEL family | Keep it on; never `--privileged` |
| Filesystem | Writable root | `--read-only` plus `--tmpfs /tmp` |
| Resources | Unlimited | `--memory`, `--cpus`, `--pids-limit` |
| Engine | Root daemon | Rootless mode, or user namespace remapping |

`--privileged` turns most of this off at once: all capabilities, all devices, no seccomp, no AppArmor. Treat it as "this container is the host".

### 4.2 Non-Root Users and User Namespaces

Stage 2 showed how to create and switch to a non-root user in the Dockerfile ([2.6](#26-user-expose-healthcheck-stopsignal-label-and-volume)). You can also override at run time:

```bash
docker run --rm --user 10001:10001 alpine:3.22 id      # uid=10001 gid=10001
docker run --rm alpine:3.22 id                         # uid=0(root) gid=0(root)
```

Without user namespaces, UID 0 in the container **is** UID 0 on the host, restricted only by capabilities, seccomp and MAC. With `userns-remap`, the daemon maps container UIDs to an unprivileged range on the host, so root inside is, for example, UID 100000 outside:

```json
{
  "userns-remap": "default"
}
```

Put that in `/etc/docker/daemon.json` and restart. Docker creates a `dockremap` user with subordinate ID ranges in `/etc/subuid` and `/etc/subgid`. Trade-offs: existing images and volumes are stored separately under the remapped root, `--privileged` and `--network host` are restricted, and bind-mounted host files appear owned by `nobody` unless you adjust permissions.

### 4.3 Capabilities, seccomp, AppArmor and `no-new-privileges`

Linux splits root's power into **capabilities**. Docker grants a small default set; most services need none of them.

```bash
docker run --rm --cap-drop ALL alpine:3.22 chown nobody /tmp
# chown: /tmp: Operation not permitted

docker run --rm --cap-drop ALL --cap-add NET_BIND_SERVICE --user 10001 my-proxy   # bind :80 as non-root
```

**seccomp** filters system calls with a BPF program. The kernel exposes several hundred syscalls, and a typical service uses a small fraction. Docker's default profile is an allowlist that blocks dozens of risky calls, including `kexec_load`, `reboot`, `init_module`, `open_by_handle_at`, `keyctl` and `add_key`, and allows `mount`, `unshare` or `bpf` only together with the matching capability. A blocked call returns `EPERM` (Operation not permitted), even for root inside the container.

```bash
docker info --format '{{.SecurityOptions}}'                      # [name=seccomp,profile=builtin name=cgroupns ...]
docker run --rm --security-opt seccomp=./strict.json my-image    # custom profile
```

**AppArmor** (Debian, Ubuntu) and **SELinux** (Fedora, RHEL) add mandatory access control on files and operations. On SELinux hosts, bind mounts need a label: `-v ./data:/data:Z` (private) or `:z` (shared), or the container gets `Permission denied` despite correct UNIX permissions.

**`no-new-privileges`** sets the kernel's `PR_SET_NO_NEW_PRIVS` flag, so `execve` of a setuid binary such as `su` or `sudo` cannot raise privileges. It costs nothing for services that never need it.

### 4.4 Read-Only Root Filesystems and tmpfs

```bash
docker run -d --read-only --tmpfs /tmp:rw,noexec,nosuid,size=16m \
  -v app-uploads:/srv/uploads my-api
```

A read-only root filesystem stops an attacker from dropping binaries or modifying the app, and stops "container drift" (manual fixes inside a running container that vanish on redeploy). Writes go only where you allow them: a `tmpfs` for scratch space, a volume for real data. Apps that fail with `Read-only file system` usually write PID files, caches or temp files; point those at the `tmpfs` path. The starter's `web` service runs with `read_only: true` unchanged because the Go binary writes nothing.

### 4.5 The Docker Socket Is Root

`/var/run/docker.sock` is the daemon's API. The daemon runs as root and will do whatever an API client asks, including this:

```bash
docker run --rm -it -v /:/host alpine:3.22 chroot /host sh    # a root shell on the host
```

So:

- Anyone in the `docker` group, or any process that can open the socket, is root on the host.
- Mounting the socket into a container (`-v /var/run/docker.sock:/var/run/docker.sock`) gives that container host root. CI runners, Traefik, Portainer and "Docker-in-Docker" setups often do this; isolate them on dedicated hosts.
- Exposing the API on TCP without mutual TLS (`-H tcp://0.0.0.0:2375`) is remote root for anyone who can reach the port. Use SSH contexts instead ([5.6](#56-docker-contexts-and-remote-engines)).
- If a tool only needs to read container metadata, put a filtering proxy in front of the socket that allows only the `GET` endpoints it needs.

### 4.6 Rootless Docker

Standard Docker runs `dockerd` and `containerd` as root. A container escape through a kernel or runtime bug (CVE-2019-5736 overwrote the host's `runc` binary; CVE-2024-21626 leaked a host file descriptor into the container) lands the attacker on the host as root.

**Rootless mode** runs the daemon and containers inside a user namespace owned by an ordinary user. Host UID 1000 becomes UID 0 inside the engine's namespace. An attacker who escapes a container ends up as that unprivileged user, with no access to other users' data, kernel modules or hardware.

```bash
dockerd-rootless-setuptool.sh install          # from the docker-ce-rootless-extras package
systemctl --user enable --now docker
docker context use rootless
docker info --format '{{.SecurityOptions}}'    # includes name=rootless
```

| | Rootful | Rootless |
| --- | --- | --- |
| Daemon runs as | root | your user |
| Escape lands as | host root | your user |
| Ports below 1024 | Yes | Needs `net.ipv4.ip_unprivileged_port_start` or a capability on `rootlesskit` |
| Networking | Kernel bridge + NAT | User-space networking (slower for heavy traffic) |
| cgroup limits | Yes | Yes on cgroup v2 with systemd delegation |
| Overlay storage | overlay2 | overlay2 on modern kernels, otherwise fuse-overlayfs |

### 4.7 Resource Limits: CPU, Memory and PIDs

An unconstrained container with a memory leak can consume all host RAM until the kernel's OOM killer starts killing whatever scores highest, possibly `dockerd` or your database. Always set limits in production:

```bash
docker run -d --name bounded-app \
  --memory=512m --memory-reservation=256m \
  --cpus=1.5 \
  --pids-limit=200 \
  -p 127.0.0.1:3000:3000 my-app:latest
```

| Flag | cgroup v2 file | Effect |
| --- | --- | --- |
| `--memory=512m` | `memory.max` | Hard ceiling. Exceeding it triggers the OOM killer inside the cgroup; the container exits with 137 and `State.OOMKilled=true`. |
| `--memory-reservation=256m` | `memory.low` | Soft guarantee used under host memory pressure. |
| `--memory-swap` | `memory.swap.max` | Total memory plus swap. Equal to `--memory` disables swap for the container. |
| `--cpus=1.5` | `cpu.max` = `150000 100000` | At most 150 ms of CPU time per 100 ms period, across all cores. Exceeding it throttles the process; it is never killed for CPU. |
| `--cpu-shares` / `--cpu-weight` | `cpu.weight` | Relative share when the CPU is contended. |
| `--pids-limit=200` | `pids.max` | Caps process and thread count; stops fork bombs. |

```mermaid
flowchart LR
    A["Process allocates memory"] --> B{"cgroup usage above memory.max?"}
    B -->|"no"| C["Allocation succeeds"]
    B -->|"yes"| D["Kernel reclaims page cache in the cgroup"]
    D --> E{"Still above the limit?"}
    E -->|"no"| C
    E -->|"yes"| F["OOM killer picks a process in the cgroup"]
    F --> G["SIGKILL: exit 137, OOMKilled true, memory.events oom_kill +1"]
```

Language runtimes need to know the limit. Java 10+ and Go 1.19+ (with `GOMEMLIMIT`) respect container limits; Node.js sizes its heap from the cgroup limit in recent versions, but `--max-old-space-size` set to about 75% of the limit is still the safe choice. Watch for **CPU throttling** (Stage 6 shows `cpu.stat`): a latency-sensitive service that hits its `--cpus` quota stalls until the next 100 ms period.

### 4.8 Image Scanning in CI

Base images collect CVEs over time even when your code does not change. Scan every image in CI and fail on serious findings:

```bash
trivy image --severity HIGH,CRITICAL --ignore-unfixed --exit-code 1 learn-docker-app:ci
grype learn-docker-app:ci --fail-on high
docker scout cves learn-docker-app:ci --only-severity critical,high --exit-code
```

Scanning is half the job: rebuild images regularly (weekly, and when base images publish fixes) so patched layers actually reach production. Smaller bases help most: the starter's distroless image has almost nothing for a scanner to find. Supply-chain controls that go further (SBOMs, provenance attestations, signatures) are covered in [M4](#m4-masterclass-software-supply-chain-sbom-provenance-and-signing).

### 4.9 Pitfalls

| Pitfall | Symptom | Fix |
| --- | --- | --- |
| `--privileged` to "fix" a permission error | Works, and the container can now control the host | Find the one capability or device it needs (`--cap-add`, `--device`). |
| Mounting the Docker socket into an app container | A compromised app becomes host root | Do not. Use a dedicated runner host or a filtering socket proxy. |
| `--read-only` without a writable temp dir | `Read-only file system` on startup | Add `--tmpfs /tmp` (and any cache directory the app uses). |
| Memory limit below the runtime's heap size | Exit 137, `OOMKilled: true`, in a loop | Size the limit for heap + off-heap, and tell the runtime (`GOMEMLIMIT`, `-XX:MaxRAMPercentage`, `--max-old-space-size`). |
| CPU limit on a latency-sensitive service | p99 latency spikes with low average CPU | Check `nr_throttled` in `cpu.stat`; raise `--cpus` or remove the limit and use `cpu.weight`. |
| SELinux denies a bind mount | `Permission denied` although `ls -l` looks fine | Relabel with `:Z` or `:z`. |
| Rootless daemon on cgroup v1 | Resource limits silently ignored | Use a cgroup v2 host with systemd user delegation. |
| Scanning without rebuilding | Dashboards show the same CVEs for months | Rebuild on a schedule and on base-image updates. |

### 4.10 Best Practices

- **Run as a numeric non-root user**: most container-escape techniques need root inside the container.
- **Drop all capabilities and add back only what is needed**: most services need none.
- **Set `no-new-privileges`**: setuid binaries cannot be used to escalate.
- **Keep the default seccomp and AppArmor/SELinux profiles on**: they block whole classes of kernel attacks.
- **Use a read-only root filesystem with an explicit `tmpfs`**: no persistence for attackers, no drift for operators.
- **Set memory, CPU and PID limits on every production container**: one bad container must not take down the host.
- **Never expose the Docker API without TLS or SSH, and treat the `docker` group as root**: socket access is host access.
- **Consider rootless mode on shared or developer machines**: an escape then lands as an unprivileged user.
- **Scan in CI and rebuild on a schedule**: vulnerabilities are fixed by new images, not by reports.

### 4.11 Hands-on Exercise

Run the starter image with every control from this stage and confirm it still passes its healthcheck:

```bash
docker run -d --name hardened -p 127.0.0.1::8080 \
  --read-only --cap-drop ALL --security-opt no-new-privileges \
  --memory 64m --cpus 0.5 --pids-limit 64 learn-docker-app
docker inspect -f '{{.State.Health.Status}} mem={{.HostConfig.Memory}} cpus={{.HostConfig.NanoCpus}}' hardened
```

Then trigger an OOM kill on purpose with `docker run --rm --memory 16m alpine:3.22 sh -c 'tail /dev/zero'` and confirm the exit code is 137.

[Back to top ⤴️](#-table-of-contents)

---

## 5. Stage 5: Registries, CI/CD & Day-2 Operations

Building an image on a laptop is the easy part. This stage covers what happens after: inspecting and scripting Docker with Go templates, building for several CPU architectures, a CI pipeline with caching, logging and disk management on long-running hosts, managing remote engines, and moving from Compose to Kubernetes. The starter's [`.github/workflows/ci.yml`](.github/workflows/ci.yml) is the reference pipeline.

```mermaid
flowchart LR
    G["git push"] --> L["Lint: hadolint, compose config, ShellCheck"]
    L --> T["Test: go test, docker build --target test"]
    T --> B["buildx build: linux/amd64 + linux/arm64"]
    B --> S["Scan: Trivy or Scout"]
    S --> P["Push tags + digest to registry"]
    P --> D["Deploy by digest"]
```

### 5.1 Docker CLI Power Tools and Go Templates

`--format` and `inspect -f` take Go templates, so you can extract exactly the field you need without `jq`:

```bash
# Private IP of a container on each of its networks
docker inspect -f '{{range $k, $v := .NetworkSettings.Networks}}{{$k}}={{$v.IPAddress}} {{end}}' prod-api

# Host PID of the container's PID 1 (for nsenter, perf, strace)
docker inspect -f '{{.State.Pid}}' prod-api

# Health status and the last probe outputs
docker inspect -f '{{.State.Health.Status}}' prod-api
docker inspect -f '{{json .State.Health.Log}}' prod-api | jq .

# Mounts: source -> destination (type)
docker inspect -f '{{range .Mounts}}{{.Source}} -> {{.Destination}} ({{.Type}}){{"\n"}}{{end}}' prod-api

# A one-shot resource table
docker stats --no-stream --format "table {{.Name}}\t{{.CPUPerc}}\t{{.MemUsage}}\t{{.NetIO}}\t{{.PIDs}}"

# Everything restarting or unhealthy, by name
docker ps --filter health=unhealthy --format '{{.Names}}'
docker ps -a --filter status=restarting --format '{{.Names}} {{.Status}}'
```

Useful template functions: `json`, `index`, `range`, `join`, `upper`, `lower`, `printf`, `table` (only in `--format`).

### 5.2 Multi-Platform Builds with Buildx

ARM servers (AWS Graviton, Ampere), Apple Silicon laptops and x86 CI runners all pull the same tags. A multi-platform build produces one manifest per platform and an image index that ties them together under one tag.

```bash
docker buildx create --name multi --driver docker-container --use
docker buildx build --platform linux/amd64,linux/arm64 \
  -t ghcr.io/<owner>/learn-docker-app:1.6.0 --push .
docker buildx imagetools inspect ghcr.io/<owner>/learn-docker-app:1.6.0
```

```mermaid
flowchart TD
    T["ghcr.io/owner/learn-docker-app:1.6.0"] --> IDX["Image index (manifest list)"]
    IDX --> M1["Manifest linux/amd64"]
    IDX --> M2["Manifest linux/arm64"]
    IDX --> AT["Attestation manifests: SBOM, provenance"]
    M1 --> L1["Config + layers for amd64"]
    M2 --> L2["Config + layers for arm64"]
    P1["docker pull on an x86 server"] -.->|"selects"| M1
    P2["docker pull on Graviton or Apple Silicon"] -.->|"selects"| M2
```

Three ways to produce the non-native platform:

| Method | How | Speed |
| --- | --- | --- |
| Emulation | QEMU via `binfmt_misc` runs arm64 binaries on amd64 | 5-20x slower for compile-heavy steps |
| Cross-compilation | `FROM --platform=$BUILDPLATFORM` + `GOOS`/`GOARCH` (Go), `--target` (Rust), `TARGETARCH`-aware installs | Native speed |
| Native builders | A remote arm64 builder node (`docker buildx create --append ssh://arm-host`) | Native speed, more infrastructure |

The starter's Dockerfile cross-compiles, so building `linux/arm64` on an amd64 runner costs about the same as `linux/amd64`. The classic image store cannot hold multi-platform images locally; push them, or use the containerd image store ([V.3](#the-containerd-image-store)).

### 5.3 A CI Pipeline for Images

The starter's CI has three jobs. Simplified:

```yaml
jobs:
  test:
    steps:
      - uses: actions/checkout@v5
      - uses: actions/setup-go@v6
        with: { go-version-file: app/go.mod }
      - run: cd app && go vet ./... && go test -race ./...
      - run: docker run --rm -i hadolint/hadolint:latest-alpine hadolint --failure-threshold warning - < Dockerfile
      - run: docker compose config -q
  examples:
    needs: test
    steps:
      - uses: actions/checkout@v5
      - run: bash examples/run-all.sh
  docker:
    needs: test
    steps:
      - uses: actions/checkout@v5
      - uses: docker/setup-buildx-action@v3
      - uses: docker/build-push-action@v6
        with:
          load: true
          tags: guide-app:ci
          cache-from: type=gha
          cache-to: type=gha,mode=max
      - run: docker run -d -p 8080:8080 guide-app:ci && curl --retry 10 --retry-connrefused -fsS localhost:8080/health
```

Points that matter in any CI system:

- **Export the build cache.** CI runners start empty, so layer and mount caches are lost between runs. `cache-to: type=gha,mode=max` stores every stage's layers in the GitHub Actions cache; `type=registry,ref=…:buildcache` works everywhere.
- **Test the image, not just the code.** A smoke test that starts the container and calls the health endpoint catches wrong ports, missing files and bad entrypoints that unit tests never see.
- **Push by digest and record it.** Deploy the exact digest that passed tests, not a tag that might move.
- **Authenticate pulls.** Anonymous Docker Hub pulls are rate-limited per IP, and shared CI IPs hit the limit quickly.

### 5.4 Logging Drivers and Log Rotation

Docker captures each container's stdout and stderr through a logging driver. The default `json-file` driver writes to `/var/lib/docker/containers/<id>/<id>-json.log` and, without rotation, grows until the disk is full. Configure rotation daemon-wide in `/etc/docker/daemon.json`:

```json
{
  "log-driver": "local",
  "log-opts": {
    "max-size": "50m",
    "max-file": "5"
  }
}
```

| Driver | `docker logs` works | Notes |
| --- | --- | --- |
| `json-file` | Yes | Default. Set `max-size` and `max-file` or it never rotates. |
| `local` | Yes | Compressed, rotated by default; a better default for single hosts. |
| `journald` | Yes | Integrates with `journalctl`; good on systemd hosts. |
| `syslog`, `gelf`, `fluentd`, `awslogs`, `gcplogs`, `splunk` | Through dual logging (enabled by default since Engine 20.10) | Ship directly to a central system. |

Daemon-wide settings apply only to containers created afterwards. Per container: `docker run --log-opt max-size=10m --log-opt max-file=3 …`, or `logging:` in Compose.

### 5.5 Disk Usage and Cleanup

```bash
docker system df            # images, containers, volumes, build cache: size and reclaimable
docker system df -v         # per object

docker container prune      # stopped containers
docker image prune          # dangling images (<none>:<none>)
docker image prune -a       # every image not used by a container
docker builder prune --keep-storage 10GB   # trim the BuildKit cache
docker volume prune         # anonymous volumes not used by a container (named ones need -a)
docker system prune         # containers, networks, dangling images, build cache
docker system prune -a --volumes   # everything unused, including volumes: data loss
```

A **dangling image** is an untagged image (`<none>:<none>`), usually left behind when a rebuild moves a tag to a new image. An **unused image** is tagged but not referenced by any container. `prune -a` removes both. On CI hosts, a scheduled `docker system prune -af --filter "until=72h"` keeps disks in check without deleting today's cache.

### 5.6 Docker Contexts and Remote Engines

A **context** bundles an endpoint and its credentials, so one CLI can drive several engines:

```bash
docker context create staging --docker "host=ssh://deploy@staging.example.com"
docker context ls
docker --context staging ps
docker context use staging && docker compose up -d && docker context use default
DOCKER_CONTEXT=staging docker stats --no-stream
```

SSH contexts reuse your SSH keys and never open the Docker API on a TCP port. They are the simplest safe way to deploy a Compose stack to a single remote host.

### 5.7 From Compose to Kubernetes

Compose describes containers on one host; Kubernetes describes desired state across a cluster. Most Compose concepts have a direct counterpart:

| Docker / Compose | Kubernetes | Role |
| --- | --- | --- |
| Container | Container (inside a Pod) | Smallest unit of execution |
| Service with one container | Pod | Shared network and storage for tightly coupled containers |
| Service with `--scale` | Deployment (manages ReplicaSets) | Declarative replicas and rolling updates |
| Stateful service (database) | StatefulSet | Stable identity and per-replica storage |
| One agent per host | DaemonSet | Exactly one Pod per node |
| One-shot job (`service_completed_successfully`) | Job / CronJob | Run to completion, optionally on a schedule |
| `ports:` | Service (ClusterIP, NodePort, LoadBalancer) | Stable virtual IP and load balancing |
| Reverse proxy service | Ingress or Gateway API `HTTPRoute` | L7 routing and TLS |
| `environment:` | ConfigMap | Configuration decoupled from the image |
| `secrets:` | Secret | Base64 in the API, encrypted at rest when configured |
| Named volume | PersistentVolumeClaim | Storage claim fulfilled by a StorageClass |
| User-defined network | CNI plugin (Calico, Cilium) + NetworkPolicy | Flat Pod network; isolation by policy |
| `HEALTHCHECK` | Liveness, readiness and startup probes | Kubernetes ignores `HEALTHCHECK` and uses probes |
| `deploy.resources.limits` | `resources.requests` and `limits` | Scheduling and cgroup limits |

The image itself does not change: the same digest runs under both. What changes is everything around it. The companion guide [learn-kubernetes](https://github.com/TheLearningHubOrg/learn-kubernetes) continues from here.

### 5.8 Pitfalls

| Pitfall | Symptom | Fix |
| --- | --- | --- |
| `json-file` without rotation | Host disk full; `no space left on device` from unrelated services | `max-size`/`max-file`, or the `local` driver. |
| No cache export in CI | Every build downloads and compiles everything | `cache-to`/`cache-from` with `gha` or a registry cache. |
| Building arm64 under emulation | Builds take 10x longer, occasional `illegal instruction` | Cross-compile with `$BUILDPLATFORM`, or add native builders. |
| `docker system prune -a --volumes` on a server | Databases gone | Never prune volumes on hosts with state; prune images and build cache only. |
| Deploying `:latest` | Different hosts run different code | Deploy by digest. |
| Docker API on `tcp://0.0.0.0:2375` | Cryptominers within hours | SSH contexts, or TLS with client certificates. |

### 5.9 Best Practices

- **Script with `--format` and `inspect -f`**: stable, typed output beats parsing tables.
- **Cross-compile in multi-platform builds**: native speed for every architecture.
- **Export build caches in CI**: rebuilds take seconds instead of minutes.
- **Smoke-test the built image in CI**: catches entrypoint, port and file errors before deploy.
- **Rotate logs on every host**: unbounded logs are a common cause of outages.
- **Deploy by digest and keep the tag-to-digest mapping**: rollbacks become exact.
- **Use SSH contexts for remote engines**: no exposed API port.

### 5.10 Hands-on Exercise

1. Start a local registry (`docker run -d -p 127.0.0.1:5000:5000 --name reg registry:3`), create a `docker-container` builder with `--driver-opt network=host`, build the starter for `linux/amd64,linux/arm64` with `-t localhost:5000/app:1 --push`, and list both platforms with `docker buildx imagetools inspect localhost:5000/app:1`.
2. Write a one-line Go template that prints `name status health` for every container on the host.
3. Configure the `local` logging driver for one container with `--log-driver local --log-opt max-size=1m`, generate logs, and confirm rotation in `docker inspect -f '{{.LogPath}}'`.

[Back to top ⤴️](#-table-of-contents)

---

## 6. Stage 6: Container Internals & Troubleshooting

This stage opens the box: what `dockerd`, containerd, the shim and runc each do, the kernel features that create isolation, how overlay2 assembles a filesystem from layers, and how packets reach a container. Knowing these mechanisms is what lets you debug the problems that `docker logs` cannot explain.

```mermaid
flowchart TD
    CLI["Docker CLI"] -->|"REST API over Unix socket"| Dockerd["dockerd: images, networks, volumes, builds"]
    Dockerd -->|"gRPC over containerd.sock"| Containerd["containerd: content store, snapshots, tasks"]
    Containerd -->|"spawn"| Shim["containerd-shim-runc-v2 (one per container)"]
    Shim -->|"runc create / start with an OCI bundle"| Runc["runc"]
    Runc -->|"clone, namespaces, cgroups, pivot_root, execve"| Proc["Container PID 1"]
    Runc -.->|"exits after start"| Gone["runc is gone"]
    Shim -.->|"holds stdio, reaps PID 1, reports exit code"| Proc
```

### 6.1 The OCI Runtime Architecture: `dockerd`, `containerd`, Shim and `runc`

There is no single binary that "runs containers". Docker coordinates a modular stack whose interfaces are standardised by the Open Container Initiative (OCI image, runtime and distribution specs):

1. **`dockerd`**: the user-facing daemon. Serves the Docker API, manages networks and volumes, runs BuildKit, and translates a `docker run` into a containerd container and task.
2. **`containerd`**: a CNCF graduated container supervisor. Pulls and stores content (layers, manifests), prepares filesystems through snapshotters, and tracks container lifecycle.
3. **`containerd-shim-runc-v2`**: one per container. It sits between containerd and the container process, keeps stdin/stdout open, reaps PID 1 and records its exit code. Because the shim is the container's parent, `dockerd` and `containerd` can restart (with `live-restore` enabled) without killing running containers.
4. **`runc`**: the reference OCI runtime. It reads the bundle's `config.json`, calls `clone(2)` with namespace flags, writes the cgroup limits, sets up mounts and `pivot_root`, drops capabilities, applies seccomp, and `execve`s the entrypoint. Then it exits.

Other OCI runtimes can replace runc per container: `crun` (C, faster start), `runsc` from gVisor (a user-space kernel that intercepts syscalls), `kata-runtime` (each container in a lightweight VM). Select one with `docker run --runtime=<name>` after registering it in `daemon.json`.

### 6.2 Linux Namespaces

Namespaces give a process its own view of a kernel resource:

| Namespace | Clone flag | Isolates | Docker default |
| --- | --- | --- | --- |
| PID | `CLONE_NEWPID` | Process IDs; the entrypoint is PID 1 inside | New per container (`--pid host` shares the host's) |
| NET | `CLONE_NEWNET` | Interfaces, routes, firewall rules, ports | New per container (`--network host`/`container:<id>` share) |
| MNT | `CLONE_NEWNS` | Mount table; the container's root filesystem | New per container |
| UTS | `CLONE_NEWUTS` | Hostname and NIS domain | New per container |
| IPC | `CLONE_NEWIPC` | System V IPC, POSIX message queues | New per container (`--ipc` can share) |
| USER | `CLONE_NEWUSER` | UID/GID mappings; root inside can be unprivileged outside | **Not** used by default; only with `userns-remap` or rootless mode |
| CGROUP | `CLONE_NEWCGROUP` | The visible cgroup hierarchy | New per container on cgroup v2 hosts |
| TIME | `CLONE_NEWTIME` | Boot and monotonic clocks | Not used by Docker |

```bash
pid=$(docker inspect -f '{{.State.Pid}}' web)
sudo ls -l /proc/$pid/ns                 # one symlink per namespace, e.g. net:[4026532541]
sudo nsenter -t "$pid" -n ip addr        # run the host's ip tool inside the container's netns
```

### 6.3 Linux cgroups v2: CPU, Memory and the OOM Killer

Namespaces govern **visibility**; control groups govern **consumption**. Modern distributions (systemd 247+ and kernel 5.8+ are a safe baseline) mount cgroup v2 as a single unified hierarchy at `/sys/fs/cgroup`. With the `systemd` cgroup driver, a container's cgroup lives under `system.slice/docker-<id>.scope`; with `cgroupfs`, under `docker/<id>`:

```text
/sys/fs/cgroup/system.slice/docker-<id>.scope/
  ├── cpu.max          "150000 100000" = 1.5 CPUs; "max 100000" = unlimited
  ├── cpu.weight       relative share, 1-10000 (default 100)
  ├── cpu.stat         usage_usec, nr_periods, nr_throttled, throttled_usec
  ├── memory.max       hard limit in bytes, e.g. 536870912 = 512 MiB
  ├── memory.high      throttling threshold below the hard limit
  ├── memory.current   current usage, including page cache
  ├── memory.events    low, high, max, oom, oom_kill counters
  └── pids.max         maximum number of tasks
```

CPU limits use the kernel's CFS bandwidth control: allocated CPUs = quota ÷ period. With `--cpus=1.5`, `cpu.max` is `150000 100000`: the cgroup may consume 150 ms of CPU time per 100 ms of wall-clock time, summed across all its threads. A multi-threaded process that burns through that quota in 40 ms is paused for the remaining 60 ms. The ratio `nr_throttled / nr_periods` in `cpu.stat` is the standard signal of CPU starvation.

```mermaid
flowchart LR
    P0["Period starts: quota 50 ms for --cpus=0.5"] --> R["4 busy threads run in parallel"]
    R --> E["Quota used up after about 12.5 ms of wall time"]
    E --> T["Whole cgroup throttled: nr_throttled +1"]
    T --> P1["Next period at 100 ms: quota refilled"]
    P1 --> R
```

### 6.4 Storage Drivers and overlay2: LowerDir, UpperDir, Copy-on-Write and Whiteouts

overlay2 stacks the image's read-only layers and the container's writable layer into one merged view:

```text
merged/   what the container sees as /
  ▲
upper/    container's writable layer (diff/): new files, modified copies, whiteouts
  ▲
lower/    image layers, read-only, stacked: l3/diff : l2/diff : l1/diff
work/     scratch space overlayfs needs for atomic copy-up
```

- **Copy-on-write (copy-up)**: the first write to a file from a lower layer copies the whole file into `upper/`. Lower layers stay untouched and shared by every container from the image. Writing one byte to a 2 GB file inside a container costs a 2 GB copy.
- **Whiteouts**: deleting a lower-layer file creates a character device `0/0` with the same name in `upper/`, which hides it in `merged/`. The image's tar layers encode the same thing as `.wh.<name>` files.
- **Opaque directories**: deleting a directory and recreating it marks it with the `trusted.overlay.opaque=y` extended attribute (in tar layers, `.wh..wh..opq`), so the lower directory's contents do not show through.

```bash
docker inspect -f '{{json .GraphDriver.Data}}' web | jq .   # LowerDir, UpperDir, MergedDir, WorkDir (classic store)
```

### 6.5 Bridge Networking: veth Pairs, the Bridge and NAT

```mermaid
flowchart LR
    subgraph Host["Host network namespace"]
        Eth0["eth0: physical NIC"]
        NAT["iptables/nftables: DNAT for -p, MASQUERADE for egress"]
        Bridge["docker0 or br-xxxx bridge 172.17.0.1"]
        VethHost["veth1a2b3c"]
        Eth0 --- NAT
        NAT --- Bridge
        Bridge --- VethHost
    end
    subgraph Container["Container network namespace"]
        VethC["eth0 172.17.0.2"]
        App["server on :8080"]
        VethC --- App
    end
    VethHost <-->|"veth pair: a virtual cable"| VethC
```

1. **veth pair**: two linked virtual interfaces; one end becomes `eth0` in the container, the other attaches to the bridge.
2. **Bridge**: a layer-2 software switch (`docker0` for the default network, `br-<id>` for user-defined ones) forwarding frames between containers on the same subnet.
3. **Port publishing (DNAT)**: `-p 8080:3000` installs a rule equivalent to

   ```bash
   -A DOCKER -p tcp -m tcp --dport 8080 -j DNAT --to-destination 172.17.0.2:3000
   ```

   plus a userland proxy (`docker-proxy`) for traffic from the host's own loopback.
4. **Egress (SNAT)**: outgoing traffic is masqueraded behind the host's address:

   ```bash
   -A POSTROUTING -s 172.17.0.0/16 ! -o docker0 -j MASQUERADE
   ```

Recent engines can program the same rules through nftables instead of iptables. [M3](#m3-masterclass-container-networking-deep-dive) covers both, plus IPv6 and macvlan.

### 6.6 A Debugging Runbook

When a container misbehaves, work from the outside in:

1. **State and exit code**: `docker ps -a --filter name=web` and `docker inspect -f '{{.State.Status}} exit={{.State.ExitCode}} oom={{.State.OOMKilled}} err={{.State.Error}}' web`.
2. **Logs**: `docker logs --tail 100 --timestamps web`. Nothing at all usually means the process never started (bad entrypoint, missing binary, wrong architecture).
3. **Configuration actually applied**: `docker inspect web | jq '.[0].Config, .[0].HostConfig'` (entrypoint, env, mounts, limits).
4. **Filesystem**: start a shell from the same image with the entrypoint overridden: `docker run --rm -it --entrypoint sh <image>`. For shell-less images, copy files out with `docker cp web:/path .`.
5. **Namespaces from a debug container**: share the target's PID and network namespaces with a toolbox image:

   ```bash
   docker run --rm -it --pid container:web --network container:web nicolaka/netshoot
   # ps aux, ss -ltnp, curl localhost:8080, tcpdump -i eth0, dig cache
   ```

6. **From the host**: `nsenter -t "$(docker inspect -f '{{.State.Pid}}' web)" -n -p <cmd>`, `docker top web`, `docker stats web`, the cgroup files from [6.3](#63-linux-cgroups-v2-cpu-memory-and-the-oom-killer).
7. **The daemon**: `docker events --since 10m`, `journalctl -u docker -u containerd`.

### 6.7 Pitfalls

| Pitfall | Symptom | Fix |
| --- | --- | --- |
| Writing large files that live in image layers | Slow first write, disk spikes (copy-up of the whole file) | Keep mutable data on volumes. |
| Many small deletes in a later layer | Image does not shrink | Whiteouts hide files but lower layers keep them; delete in the same layer or use multi-stage. |
| Assuming root in a container is unprivileged | Escapes become host root | User namespaces are off by default; harden per Stage 4. |
| Reading `top` inside a container for limits | Shows host CPU and memory, not the cgroup's | Read `/sys/fs/cgroup/cpu.max` and `memory.max`. |
| Restarting `dockerd` kills containers | Outage during engine upgrades | Enable `"live-restore": true` in `daemon.json`. |

### 6.8 Best Practices

- **Debug with namespace-sharing toolbox containers, not by adding tools to production images**: images stay minimal.
- **Watch `memory.events` and `cpu.stat`**: OOM kills and throttling show up there before they show up in user reports.
- **Enable `live-restore` on servers**: daemon upgrades no longer restart workloads.
- **Keep mutable data off the overlay filesystem**: volumes avoid copy-up costs and survive the container.

### 6.9 Hands-on Exercise

Start the starter container, find its host PID, list its namespaces under `/proc/<pid>/ns`, and compare them with those of a second container started with `--network container:<first>`: the `net` inode should match and the others should differ. On Docker Desktop, run the commands inside the VM with `docker run --rm -it --privileged --pid host alpine:3.22 nsenter -t 1 -m -u -n -i sh`.

[Back to top ⤴️](#-table-of-contents)

---

## M1. Masterclass: BuildKit Internals, Bake & Remote Caching

How BuildKit turns a Dockerfile into a content-addressed graph, why that graph makes caching and parallelism possible, and how to share that cache across CI runners and teams.

### M1.1 How BuildKit Solves a Build

```mermaid
flowchart LR
    DF["Dockerfile"] --> FE["Frontend image docker/dockerfile:1"]
    FE --> LLB["LLB: low-level build graph"]
    LLB --> SOL["Solver: cache key per vertex"]
    SOL --> LC["Local cache"]
    SOL --> RC["Remote cache: registry, gha, s3"]
    SOL --> W["Workers: runc or containerd"]
    W --> EXP["Exporters: image, oci, tar, local, registry"]
```

The frontend parses the Dockerfile into LLB, a graph in which every vertex (a source, an exec, a file operation) has a cache key derived from its inputs. The solver walks the graph, reuses any vertex whose key is already cached locally or in an imported remote cache, runs independent branches in parallel, and hands the result to an exporter. Bake (`docker buildx bake`) builds several targets from one HCL or Compose definition with shared cache.

[Back to top ⤴️](#-table-of-contents)

---

## M2. Masterclass: Building a Container by Hand

Assemble a container without Docker using `unshare`, a cgroup directory and `pivot_root`, then compare each step with what runc does from an OCI bundle.

### M2.1 The Steps runc Performs

```mermaid
flowchart TD
    A["Unpack image layers into rootfs/"] --> B["unshare: new PID, mount, UTS, IPC and net namespaces"]
    B --> C["mkdir a cgroup, write memory.max and cpu.max, add the PID"]
    C --> D["Mount /proc, /dev, /sys inside the new mount namespace"]
    D --> E["pivot_root into rootfs/, unmount the old root"]
    E --> F["Drop capabilities, apply seccomp, set no_new_privs"]
    F --> G["execve the entrypoint as PID 1"]
```

`chroot(2)` only changes the apparent root of one process and can be escaped by a root process that keeps a directory file descriptor outside the new root. `pivot_root(2)` swaps the root of the whole mount namespace and lets the old root be unmounted, leaving no path back.

[Back to top ⤴️](#-table-of-contents)

---

## M3. Masterclass: Container Networking Deep Dive

Packet paths for bridge networks with iptables and nftables, published ports and `docker-proxy`, IPv6 networks, `macvlan` and `ipvlan`, and multi-host overlay networks.

### M3.1 The Path of a Published-Port Request

```mermaid
sequenceDiagram
    participant C as Client 203.0.113.7
    participant H as Host eth0
    participant N as nat PREROUTING DOCKER chain
    participant B as Bridge br-xxxx
    participant K as Container eth0 172.18.0.2
    C->>H: TCP SYN to host:8080
    H->>N: DNAT 8080 to 172.18.0.2:8080
    N->>B: forward (filter DOCKER-USER, DOCKER)
    B->>K: deliver through the veth pair
    K-->>C: reply, connection tracking reverses the NAT
```

Macvlan gives each container its own MAC address on the physical network, which some switches restrict per port; ipvlan shares the host's MAC and gives each container its own IP.

[Back to top ⤴️](#-table-of-contents)

---

## M4. Masterclass: Software Supply Chain: SBOM, Provenance and Signing

Generate SBOM and provenance attestations at build time, sign images with cosign, verify signatures before deployment, and evaluate hardened base images.

### M4.1 Where Each Control Sits

```mermaid
flowchart LR
    SRC["Source commit"] --> BLD["buildx build --sbom=true --provenance=mode=max"]
    BLD --> IDX["Image index: image manifests + attestation manifests"]
    IDX --> SIGN["cosign sign by digest"]
    SIGN --> REG["Registry"]
    REG --> VER["Admission or deploy step verifies signature and provenance"]
    VER --> RUN["Run only verified digests"]
```

Attestations are stored next to the image in the registry as extra manifests in the image index, so they travel with the digest.

[Back to top ⤴️](#-table-of-contents)

---

## M5. Masterclass: Production Blueprint for the Starter Stack

Take the starter from `docker compose up` to production: multi-platform images pushed by digest, signed and scanned in CI, deployed to a remote host over an SSH context with health-gated rollouts, rotated logs, backups of the Redis volume, and the same image on Kubernetes.

### M5.1 Target Architecture

```mermaid
flowchart LR
    GH["GitHub Actions"] -->|"push by digest, signed"| REG["GHCR"]
    REG -->|"docker compose pull over SSH context"| HOST["Production host"]
    subgraph HOST_STACK["Production host"]
        PX["proxy with TLS"] --> WEB["web x N, read-only, limits"]
        WEB --> RD["redis with AOF on a volume"]
    end
    HOST --- HOST_STACK
    RD -->|"nightly backup"| OBJ["Object storage"]
```

[Back to top ⤴️](#-table-of-contents)

---

## 7. Stage 7: Staff Docker Platform Engineer Interview Handbook & Cheatsheet

Questions are grouped from fundamentals to live debugging. Answers aim at the level expected from a staff engineer: what happens, why, the trade-offs, and how to verify it on a real host.

### 7.1 Core Concepts (Q1-Q12)

#### Q1. How is a container different from a virtual machine?

A virtual machine emulates hardware and boots its own guest kernel on a hypervisor. A container is an ordinary process on the host kernel, restricted by namespaces (what it can see), cgroups (what it can use), capabilities, seccomp and a separate root filesystem. Containers therefore start in milliseconds and pack densely, but share the kernel's attack surface: a kernel vulnerability can become a host escape, which is why multi-tenant platforms add user namespaces, rootless engines, gVisor or Kata Containers. A Linux container needs a Linux kernel, which is why Docker Desktop runs a VM on macOS and Windows.

#### Q2. Which Linux namespaces does Docker use?

Docker creates new PID, network, mount, UTS and IPC namespaces for each container, and a cgroup namespace on cgroup v2 hosts. The user namespace is **not** used by default: root in a container is root on the host unless `userns-remap` or rootless mode is enabled. The time namespace exists in the kernel but Docker does not use it. Flags such as `--pid host`, `--network container:<id>` and `--ipc shareable` deliberately share namespaces, which is how debug containers attach to a target ([6.2](#62-linux-namespaces)).

#### Q3. Explain `ENTRYPOINT` vs `CMD` and how they interact.

`ENTRYPOINT` is the executable; `CMD` supplies default arguments to it, or the whole command when there is no `ENTRYPOINT`. With `ENTRYPOINT ["nginx"]` and `CMD ["-g", "daemon off;"]` the container runs `nginx -g "daemon off;"`. Arguments after the image name in `docker run` replace `CMD` (`docker run img -c /custom.conf` runs `nginx -c /custom.conf`), and `--entrypoint` replaces `ENTRYPOINT`.

Form matters. If `ENTRYPOINT` uses shell form, Docker runs `/bin/sh -c "…"`, ignores `CMD` and run-time arguments, and the shell becomes PID 1 and swallows `SIGTERM`. Use exec form for both. A child image that sets `ENTRYPOINT` resets the inherited `CMD`.

#### Q4. What is the difference between `EXPOSE` and `-p`?

`EXPOSE 80` is metadata in the image config that documents the port the process listens on; it opens nothing. `-p 8080:80` publishes the port: the daemon installs NAT rules (and a `docker-proxy` for loopback traffic) that forward host port 8080 to container port 80. `-P` publishes every exposed port on random host ports. Containers on the same user-defined network reach each other on any listening port without either.

#### Q5. Compare anonymous volumes, named volumes, bind mounts and tmpfs.

An **anonymous volume** (`VOLUME /data` in a Dockerfile, or `-v /data`) is a Docker-managed volume with a random name; it is easy to lose track of and is removed with the container only when `--rm` is used. A **named volume** (`-v pgdata:/var/lib/postgresql`) is managed by Docker under `/var/lib/docker/volumes`, survives container removal, is pre-populated from the image on first mount, and is the right choice for databases. A **bind mount** (`-v "$(pwd)/src:/app/src"`) maps a host path; it depends on host paths and permissions and suits development. A **tmpfs** mount lives in memory and disappears when the container stops; it suits scratch space for read-only containers and secrets at rest.

#### Q6. What is the difference between `docker stop` and `docker kill`?

`docker stop` sends `SIGTERM` (or the image's `STOPSIGNAL`), waits a grace period (10 seconds by default, `-t` to change), then sends `SIGKILL`. `docker kill` sends `SIGKILL` immediately, or any signal with `-s` (for example `docker kill -s HUP` to make nginx reload). Use `stop` for normal shutdown so the application can drain requests and close connections; use `kill` for stuck processes or to deliver custom signals.

#### Q7. What is the difference between `docker pause` and `docker stop`?

`docker stop` signals PID 1 and the container exits; its memory is released. `docker pause` uses the cgroup freezer (`cgroup.freeze` on cgroup v2) to suspend every process in the container without signalling them; memory stays allocated and `docker unpause` resumes them exactly where they were. Paused containers still hold their ports and memory, and network clients see timeouts rather than resets.

#### Q8. Why is `COPY` preferred over `ADD`?

`COPY` does one predictable thing: copy files from the build context or another stage. `ADD` also extracts local tar archives and downloads URLs or Git repositories, so the same line behaves differently depending on the file type, and an unpinned download is a supply-chain risk. Use `COPY` by default, `ADD` only when you want auto-extraction or a remote source pinned with `--checksum` (URLs) or a commit (Git).

#### Q9. What does `.dockerignore` do and why does it matter?

The client sends the build context to BuildKit before any instruction runs. `.dockerignore` filters that context with glob patterns. Excluding `.git`, `node_modules`, build output and local data makes the upload smaller, stops unrelated changes from invalidating `COPY . .` and every step after it, and keeps secrets such as `.env` from being copied into a layer by accident. The starter's context is a few hundred bytes for that reason ([2.2](#22-the-build-context-and-dockerignore)).

#### Q10. What is a dangling image versus an unused image?

A dangling image has no tag (`<none>:<none>`). It usually appears when you rebuild and the tag moves to the new image, leaving the old one nameless. An unused image is tagged but not referenced by any container. `docker image prune` removes dangling images; `docker image prune -a` removes all unused ones, which also deletes base images you will need to pull again.

#### Q11. What is a Docker context?

A context is a named endpoint plus credentials for a Docker engine: the local socket, a remote host over SSH (`docker context create prod --docker host=ssh://deploy@prod`) or a TLS-protected TCP endpoint. `docker context use prod` or `--context prod` makes the same CLI and Compose files act on that engine. SSH contexts are the safe way to manage remote engines because they never expose the API on a network port.

#### Q12. Compare host networking with bridge networking.

On a **bridge** network the container has its own network namespace and IP, reaches the outside through NAT, and receives traffic only on published ports. With **host** networking (`--network host`) the container shares the host's network namespace: no NAT overhead and no port mapping, but no isolation, port conflicts with host services, and `-p` is ignored. Host networking suits network appliances and some high-throughput workloads on Linux; on Docker Desktop it applies to the VM, not your laptop's network.

### 7.2 Internals & Performance (Q13-Q26)

#### Q13. Walk through exactly what happens when you run `docker run`.

1. **CLI to daemon**: the CLI turns flags into JSON and calls `POST /containers/create` then `/containers/{id}/start` on `dockerd` over the Unix socket.
2. **Image resolution**: if the image is missing, the daemon (or containerd, when the containerd image store is enabled) resolves the tag to a manifest for the host platform and downloads layers, verifying each against its sha256 digest.
3. **Filesystem**: the snapshotter or graph driver (overlay2) stacks the read-only layers and creates an empty writable layer.
4. **Networking and mounts**: `dockerd` allocates an IP on the chosen network, prepares volumes and mounts, and builds an OCI runtime spec (`config.json`) with namespaces, cgroup limits, capabilities, seccomp profile, mounts and the process to run.
5. **containerd and shim**: containerd creates the container and starts a `containerd-shim-runc-v2` for it; the shim invokes `runc create` and `runc start`.
6. **runc and the kernel**: runc clones the process into new namespaces, writes the cgroup files, mounts `/proc` and friends, calls `pivot_root`, drops capabilities, applies seccomp, and `execve`s the entrypoint. The network namespace is wired to the bridge with a veth pair.
7. **Steady state**: runc exits. The shim remains the parent of PID 1, holds its stdio for `docker logs` and `attach`, and reports the exit code when it ends.

#### Q14. How does `pivot_root` differ from `chroot`, and why is `chroot` not enough?

`chroot(2)` changes the root directory for path resolution of one process and its children. It does not change the mount namespace, and a process with `CAP_SYS_CHROOT` that keeps a file descriptor to a directory outside the new root can walk back out (`fchdir` to the descriptor, then `chroot(".")` after enough `..`). `pivot_root(2)` works on the mount namespace: it makes the new root the root of the namespace and moves the old root to a directory that can then be unmounted with `umount2(put_old, MNT_DETACH)`. After that, no path leads back to the host's filesystem. runc uses `pivot_root` inside a new mount namespace, falling back to `chroot` only in special cases such as a ramdisk root.

#### Q15. How does overlay2 work?

overlay2 presents a merged directory built from read-only lower directories (the image layers, shared by every container from that image) and one writable upper directory per container, plus a work directory for atomic operations. Reads come from the topmost layer that has the file. The first write to a lower-layer file triggers copy-up: the whole file is copied into the upper directory and modified there. Deletes create whiteout entries that hide lower files. Large files that are modified in place therefore belong on volumes, not in the image ([6.4](#64-storage-drivers-and-overlay2-lowerdir-upperdir-copy-on-write-and-whiteouts)).

#### Q16. What is an opaque directory in overlayfs?

When a container deletes a directory that exists in a lower layer and then creates a directory with the same name, overlayfs marks the new upper directory opaque with the extended attribute `trusted.overlay.opaque=y` (tar layers record it as a `.wh..wh..opq` entry). An opaque directory hides everything below it, so files from the old lower directory (say `a.txt` and `b.txt`) do not reappear next to the new `c.txt`.

#### Q17. How does Docker's embedded DNS server work?

On user-defined networks, each container's `/etc/resolv.conf` points at `127.0.0.11`. NAT rules inside the container's network namespace redirect DNS traffic for that address to a resolver served by `dockerd`. It answers queries for container names, service names and aliases with addresses on networks the requester shares, and forwards other queries to the host's upstream resolvers. Scaled services return several A records. The default `bridge` network has no embedded DNS, which is why containers on it cannot resolve each other by name.

#### Q18. How does bridge networking work?

Docker creates a Linux bridge (`docker0` for the default network, `br-<id>` per user-defined network) that acts as a layer-2 switch. Each container gets a veth pair: one end becomes `eth0` inside the container's network namespace, the other plugs into the bridge. The bridge has the subnet's gateway address. Outbound traffic is masqueraded (SNAT) behind the host's IP, and published ports are DNAT rules from the host port to the container's IP and port, programmed through iptables or nftables.

#### Q19. How do you detect CPU throttling in a container?

On cgroup v2 read `cpu.stat` in the container's cgroup: `nr_periods` (enforcement periods elapsed), `nr_throttled` (periods in which the quota ran out) and `throttled_usec` (total time stalled). A rising `nr_throttled / nr_periods` ratio means the CPU limit is too tight for the workload's bursts, even when average utilisation looks low. Multi-threaded runtimes are hit hardest: eight threads can burn a 1-CPU quota in 12.5 ms of a 100 ms period, then stall for the remaining 87.5 ms. Fix it by raising `--cpus`, reducing parallelism (`GOMAXPROCS`, worker counts), or replacing hard quotas with `cpu.weight` shares.

#### Q20. What happens when a container exceeds its memory limit?

The kernel first tries to reclaim memory charged to the cgroup (page cache). If usage still exceeds `memory.max`, the OOM killer kills a process inside the cgroup with `SIGKILL`. When that process is PID 1, the container exits with code 137 and `docker inspect` shows `State.OOMKilled: true`; `memory.events` increments `oom_kill`. Adding swap with `--memory-swap` only delays the kill and makes the process slow. The real fixes are sizing the limit for the runtime's actual footprint, telling the runtime about the limit (`GOMEMLIMIT`, `-XX:MaxRAMPercentage`, `--max-old-space-size`) and fixing leaks.

#### Q21. What is BuildKit and what does it improve over the legacy builder?

BuildKit is Docker's build engine and the default since Engine 23. It parses the Dockerfile into a graph (LLB) and solves it with content-addressed caching, so it can run independent stages in parallel, skip stages the target does not need, and import and export caches to registries or CI caches. It adds `RUN --mount` types for caches, secrets, SSH agents and bind mounts, heredocs, multi-platform output, SBOM and provenance attestations, and build checks. The legacy builder executed instructions strictly in order, built every stage, and could not keep secrets out of layers.

#### Q22. How do BuildKit cache mounts keep images small and builds fast?

`RUN --mount=type=cache,target=/root/.npm npm ci` mounts a directory from the builder's storage into that one step. Package managers read and write their download cache there, so a rerun after a layer cache miss fetches nothing it already has. The mounted directory is not part of the layer, so the image carries no cache. Without it you choose between a bloated image (cache left in the layer) and slow builds (cache deleted in the same `RUN`). Cache mounts are per builder; CI needs a persistent builder or exported layer cache to benefit.

#### Q23. How does the default seccomp profile protect containers?

seccomp attaches a BPF filter to the container's processes that checks every syscall number and arguments. Docker's default profile is an allowlist: common calls are permitted, dozens of risky ones (`kexec_load`, `reboot`, `init_module`, `open_by_handle_at`, `keyctl`, `add_key`, and others) are refused with `EPERM`, and some (`mount`, `unshare`, `bpf`) are allowed only when the container also has the matching capability. Because the filter applies even to root inside the container, it blocks entire classes of kernel exploits that depend on rarely used syscalls. `--security-opt seccomp=unconfined` disables it and should be treated as a red flag in review.

#### Q24. What are OCI runtime hooks?

The OCI runtime spec lets a bundle's `config.json` list programs to run at defined points in the container lifecycle: `createRuntime` (in the runtime namespace after the container's namespaces exist), `createContainer` (in the container's namespaces before `pivot_root`), `startContainer` (just before the user process runs), `poststart` and `poststop`. The older `prestart` hook is deprecated in favour of `createRuntime`. GPU toolkits use hooks to inject device files and libraries, and network or monitoring agents use them to set up interfaces or register containers.

#### Q25. How do multi-platform images work?

A multi-platform tag points at an OCI image index (Docker calls it a manifest list) containing one manifest per platform, each identified by `os`, `architecture` and optional `variant`. `docker pull` reads the index and fetches only the manifest and layers for the host's platform; `--platform` overrides that. Buildx produces the index by building each platform, either under QEMU emulation, by cross-compiling from `$BUILDPLATFORM`, or on native builder nodes, and pushes all manifests plus the index together.

#### Q26. How does free-threaded Python (PEP 703) change Python containers?

The Global Interpreter Lock forced CPU-bound Python services to scale with processes (`gunicorn -w 4`, Celery workers), multiplying memory and complicating shared state. PEP 703 makes the GIL optional: Python 3.13 shipped an experimental free-threaded build, and from Python 3.14 the free-threaded build is officially supported (PEP 779), though not the default. In containers this means a single process can use all CPUs granted by `--cpus` with threads, so worker counts and memory limits must be re-tuned, and every C extension in the image must support the free-threaded ABI. Measure before switching: single-threaded code runs somewhat slower on the free-threaded build.

### 7.3 Architecture & Design (Q27-Q37)

#### Q27. How do distroless images improve security, and what do they cost?

Distroless images contain the application's runtime dependencies (CA certificates, timezone data, a passwd file, optionally glibc or a language runtime) and nothing else: no shell, no package manager, no `curl` or `ls`. Scanners find far fewer CVEs because there is far less software, and an attacker who achieves code execution cannot spawn a shell or download tools with what is in the image. The costs are operational: no `docker exec sh`, healthchecks must use the application binary (as the starter's `-healthcheck` flag does), and debugging relies on debug containers that share namespaces or on `:debug` image variants.

#### Q28. What is rootless Docker, and how does it limit the impact of a breakout?

Rootless mode runs `dockerd`, containerd and the containers inside a user namespace owned by an unprivileged user, using `rootlesskit` and user-space networking. UID 0 inside maps to that user outside. A container escape through a runtime or kernel bug (CVE-2019-5736, CVE-2024-21626 are the classic runc examples) then yields only that user's privileges, with no access to other users' files, kernel modules or devices. The trade-offs are slower user-space networking, no binding of ports below 1024 without extra configuration, and some storage and cgroup features that require cgroup v2 with systemd delegation ([4.6](#46-rootless-docker)).

#### Q29. Why is mounting the Docker socket into a container dangerous?

The socket is the daemon's full API, and the daemon runs as root. A process that can write to it can start a container with `-v /:/host --privileged` and `chroot` into the host filesystem, which is host root in one command. Mounting `/var/run/docker.sock` into a container therefore grants host root to anything that compromises that container. If a tool genuinely needs the API, run it on a dedicated host, put a filtering proxy in front of the socket that allows only the endpoints it needs, or use rootless Docker so the blast radius is one user.

#### Q30. Compare Docker Swarm and Kubernetes.

Swarm is built into the Docker Engine (`docker swarm init`), uses the Compose file format for stacks, and gives you replicated services, overlay networks, secrets and rolling updates with very little to operate. Kubernetes has a separate control plane (API server, etcd, scheduler, controllers), a much richer API (Deployments, StatefulSets, CRDs and operators, NetworkPolicies, autoscalers, Gateway API) and a large ecosystem, at the cost of significantly more operational complexity. Swarm suits small teams running a handful of services on a few hosts; Kubernetes suits platform teams, multi-tenant clusters and anything that needs the ecosystem. Managed Kubernetes services shift much of the operational cost to the provider.

#### Q31. What is the difference between the macvlan and ipvlan drivers?

Both put containers directly on a physical network without bridge NAT. **macvlan** gives each container its own MAC address, so it appears as a separate host on the LAN; many switches and cloud networks limit MAC addresses per port or drop unknown MACs, which limits density or breaks it outright. **ipvlan** gives each container its own IP but shares the parent interface's MAC address; L2 mode behaves like a switch, and L3 mode routes between subnets without broadcast traffic. In both, the host cannot reach its own macvlan or ipvlan containers through the parent interface without an extra shim interface.

#### Q32. What are volume drivers and when do you need one?

The default `local` driver stores data on the host under `/var/lib/docker/volumes`, or mounts NFS, CIFS or block devices through its `type`/`o`/`device` options. Plugin drivers (cloud block storage, distributed filesystems) let a volume follow a container to another host: if a service is rescheduled, the driver detaches and reattaches the same storage. On a single host you rarely need anything but `local`; across hosts, most teams move to Kubernetes CSI drivers rather than Docker volume plugins.

#### Q33. How should container logging be designed?

Applications write to stdout and stderr; the logging driver decides where that goes. The default `json-file` driver never rotates unless configured, so production hosts need `max-size` and `max-file` in `/etc/docker/daemon.json` (or the `local` driver, which rotates and compresses by default). Centralised logging either uses a shipping driver (`fluentd`, `gelf`, `awslogs`, `journald`) or a node agent that tails the files; dual logging keeps `docker logs` working with remote drivers. Log structured JSON, never log secrets, and remember that driver settings apply only to containers created after the change ([5.4](#54-logging-drivers-and-log-rotation)).

#### Q34. How does Compose order startup with `depends_on`, and what does it not guarantee?

Compose builds a dependency graph from `depends_on`, starts services without dependencies first, and starts each dependent service once its dependencies meet the declared condition: `service_started`, `service_healthy` (the dependency's healthcheck passes) or `service_completed_successfully` (a one-shot job exited 0). A cycle is rejected when the file is loaded. The short form `depends_on: [db]` only waits for the container to start, not for Postgres to accept connections. Even with `service_healthy`, the gate applies only at startup: if the database restarts later, dependents keep running and must retry. `restart: true` on a dependency makes Compose restart dependents when it recreates the dependency.

#### Q35. How do you shrink a 1 GB image to under 50 MB?

1. Use a multi-stage build so compilers, SDKs and dev dependencies stay in the build stage.
2. Choose a small runtime base: distroless or `scratch` for static binaries, Alpine or Debian slim otherwise.
3. Copy only artefacts into the runtime stage, and use `--chown` instead of a separate `RUN chown -R`, which duplicates every file into a new layer.
4. Clean package manager caches in the same `RUN` that created them, or use cache mounts so they never enter a layer.
5. Add a strict `.dockerignore` so `.git`, `node_modules`, tests and data never reach the context.
6. Strip binaries (`-ldflags="-s -w"` in Go, `strip` for C/C++, `opt-level` and `strip = true` in Rust).
7. Inspect with `docker history` or a layer explorer to find the layer that is actually large.

The starter goes from a 240 MB build stage to a 9 MB runtime image this way.

#### Q36. How do you build vulnerability scanning into CI?

Scan the built image before pushing and fail the pipeline on severities your policy forbids, for example `trivy image --severity HIGH,CRITICAL --ignore-unfixed --exit-code 1 app:ci`, or the equivalent with Grype or Docker Scout. Scan again on a schedule against what is already deployed, because new CVEs are published against unchanged images. Pair scanning with automated base-image updates (Dependabot or Renovate bumping digests) and scheduled rebuilds; otherwise the reports never turn into fixes. Keep a reviewed allowlist with expiry dates for findings that are not exploitable in your context.

#### Q37. What is container drift and how do you prevent it?

Drift is a running container that no longer matches its image because someone changed it in place: `docker exec` followed by `apt-get install`, edited config files, a hot-patched binary. The change disappears on the next deploy and was never reviewed. Prevent it by running with `--read-only` (writes only to declared volumes and tmpfs), treating containers as disposable, making every change through the Dockerfile and the pipeline, and alerting on `docker diff` output or on exec events in production.

### 7.4 Scenario & Debugging Questions (Q38-Q43)

#### Q38. `docker stop` takes exactly 10 seconds and the container exits with 137. What is wrong?

Diagnosis: 10 seconds is the default stop timeout and 137 is `SIGKILL`, so PID 1 ignored `SIGTERM`. Check `docker inspect -f '{{json .Config.Entrypoint}} {{json .Config.Cmd}}'`. Either the command uses shell form, so `/bin/sh -c` is PID 1 and does not forward the signal, or the application is PID 1 without a `SIGTERM` handler; Node.js and Python install none by default, and the kernel ignores unhandled signals for PID 1.

Fix: use exec form, add a `SIGTERM` handler that drains and exits, and if the app spawns children or cannot be changed, run it under an init (`docker run --init` or `tini` as `ENTRYPOINT`). Entrypoint scripts must `exec` the final command. Prevent a repeat with the `JSONArgsRecommended` build check and a CI test that times `docker stop`, like the starter's [`02-container-lifecycle`](examples/02-container-lifecycle/lifecycle.sh).

#### Q39. The container runs, the port is published, but `curl localhost:8080` gets `Empty reply from server`. Why?

Diagnosis: the published port forwards to the container's `eth0`, so the process must listen there. Run `docker run --rm --network container:<id> nicolaka/netshoot ss -ltnp` (or check the app's startup log): it shows the server bound to `127.0.0.1:8080`, the container's own loopback. Forwarded connections arrive on `eth0`, find no listener and are reset.

Fix: bind to `0.0.0.0` (or `::`) inside containers, usually by configuration (`--host 0.0.0.0` for uvicorn and Vite, `HOST=0.0.0.0` for many Node frameworks). Prevent it by making the listen address part of the image's defaults and by smoke-testing the published port in CI.

#### Q40. nginx in front of the app keeps working after you scale the app, but only one replica gets traffic. Why?

Diagnosis: nginx resolves a literal hostname in `proxy_pass http://web:8080` once at startup and caches that IP for its lifetime, so new replicas (or a recreated container with a new IP) are never seen. Check with `docker compose exec proxy nslookup web 127.0.0.11`, which shows several addresses while traffic hits one.

Fix: add `resolver 127.0.0.11 valid=5s;` and route through a variable (`set $upstream http://web:8080; proxy_pass $upstream;`), as the starter's [`docker/nginx.conf`](docker/nginx.conf) does, or use a proxy that watches Docker or service discovery directly. The starter's compose example asserts that two replicas both receive requests.

#### Q41. The `STOPSIGNAL` instruction: when do you need it?

When the application's graceful-shutdown signal is not `SIGTERM`. nginx shuts down gracefully on `SIGQUIT` and fast on `SIGTERM`, so the official image sets `STOPSIGNAL SIGQUIT`; some job runners use `SIGINT` or `SIGUSR1`. Setting it in the Dockerfile means every `docker stop`, Compose and Swarm shutdown sends the right signal without wrappers. Under Kubernetes, containerd and CRI-O honour the image's `STOPSIGNAL` when the kubelet stops a container, and recent Kubernetes releases add a Pod-level override (`lifecycle.stopSignal`); a `preStop` hook covers anything a signal cannot.

#### Q42. A container exits immediately after `docker run`. How do you debug it?

1. Read the state: `docker inspect -f 'exit={{.State.ExitCode}} oom={{.State.OOMKilled}} err={{.State.Error}}' <id>`. Exit 125 points at Docker (bad flag or network), 126/127 at the command (not executable, not found, wrong architecture or missing dynamic loader), 137 at OOM or kill, other codes at the app.
2. Read the logs: `docker logs --tail 100 <id>`.
3. Check what was supposed to run: `docker inspect -f '{{json .Config.Entrypoint}} {{json .Config.Cmd}}' <image>`.
4. Get a shell in the same image with the entrypoint overridden: `docker run --rm -it --entrypoint sh <image>`, then run the command by hand. For distroless images, use the `:debug` variant or copy files out with `docker create` plus `docker cp`.
5. Check the platform: `docker image inspect -f '{{.Os}}/{{.Architecture}}' <image>` against `uname -m`.

#### Q43. A Docker host's disk is full. What do you do now, and how do you stop it happening again?

Diagnosis: `docker system df -v` shows images, containers, volumes and build cache with what is reclaimable; `du -sh /var/lib/docker/containers/*/*-json.log` finds unrotated logs, the most common culprit on servers. Large writable layers show up as containers with big `SIZE` in `docker ps -s`.

Fix now: truncate runaway logs (`truncate -s 0 <file>`), remove stopped containers and unused images (`docker container prune`, `docker image prune -a`), and trim the build cache (`docker builder prune --keep-storage 10GB`). Do not run `docker system prune --volumes` on a host with stateful containers.

Prevent: configure log rotation in `daemon.json`, schedule image and build-cache pruning with an age filter on CI hosts, keep mutable data on volumes that are monitored separately, and alert on `/var/lib/docker` disk usage.

### 7.5 Staff Cheatsheet

| Need | Docker answer | Gotcha |
| --- | --- | --- |
| Small, safe runtime image | Multi-stage build, distroless or slim base, `USER 10001:10001` | Distroless has no shell for `HEALTHCHECK` or `exec`. |
| Fast rebuilds | Copy lockfiles first, `RUN --mount=type=cache`, export cache in CI | `COPY . .` early busts every later layer. |
| Build-time secret | `RUN --mount=type=secret,id=x` + `--secret id=x,src=…` | Files the step writes can still contain it. |
| Graceful shutdown | Exec-form `ENTRYPOINT`, `SIGTERM` handler, `--init` for child processes | PID 1 ignores unhandled signals. |
| Readiness gating | `healthcheck` + `depends_on: condition: service_healthy` + `up --wait` | Gates startup only; clients still need retries. |
| Service discovery | User-defined network, connect by service name | Default bridge has no DNS; nginx caches DNS. |
| Persistent data | Named volume; `--mount` syntax | `down -v` and `prune --volumes` delete it. |
| Safe port exposure | `-p 127.0.0.1:8080:8080`, publish only the edge | Published ports bypass `ufw`. |
| Hardening | `--read-only --cap-drop ALL --security-opt no-new-privileges` | Add `--tmpfs` for scratch paths. |
| Resource limits | `--memory`, `--cpus`, `--pids-limit` | CPU quotas throttle bursts; tell runtimes the memory limit. |
| Multi-arch | `buildx build --platform linux/amd64,linux/arm64` + cross-compilation | Emulated builds are slow. |
| Deploy reproducibly | Push, then deploy by `@sha256:` digest | Tags are mutable. |
| Logs | `local` driver or `json-file` with rotation | Settings apply only to new containers. |
| Debug a shell-less container | `docker run --pid container:X --network container:X nicolaka/netshoot` | Needs the same host and permission to the socket. |
| Remote engine | SSH context | Never expose `tcp://…:2375`. |

[Back to top ⤴️](#-table-of-contents)

---

## 🧪 Example Projects

| Project | Builds on | What you practise | Stretch goal |
| --- | --- | --- | --- |
| [Starter project](./app/) with [`Dockerfile`](Dockerfile), [`compose.yaml`](compose.yaml) and [`examples/`](examples/) (in this repo) | Stages 1-3 | Multi-stage build to distroless, self-probing healthcheck, graceful shutdown, Compose with internal networks, a volume and a scaled service behind nginx | Add a Postgres service with `secrets:` and a migration job gated by `service_completed_successfully` |
| Containerise an existing app you own | [2.8](#28-multi-stage-builds), [2.13](#213-the-same-pattern-for-other-runtimes) | Choosing a base image, ordering layers, `.dockerignore`, non-root user | Get it under 100 MB and passing `docker build --check` with `error=true` |
| Local development stack with hot reload | [3.10](#310-development-workflows-bind-mounts-compose-watch-profiles-and-overrides) | `develop.watch`, override files, profiles for optional tools | One `docker compose up --watch` starts the app, database, mail catcher and admin UI |
| Private registry with pull-through cache | [2.15](#215-tagging-and-pushing-images), [5.3](#53-a-ci-pipeline-for-images) | Running `registry:3`, TLS, authentication, mirroring Docker Hub | Point CI at the mirror and measure the drop in pull time and rate-limit errors |
| Multi-platform release pipeline | [5.2](#52-multi-platform-builds-with-buildx), [5.3](#53-a-ci-pipeline-for-images) | Buildx with cross-compilation, GHA cache, tags and digests | Add SBOM and provenance attestations and verify them before deploy |
| Hardened runtime profile | [Stage 4](#4-stage-4-security-hardening--resource-governance) | `--read-only`, `--cap-drop ALL`, seccomp, limits, rootless mode | Write a custom seccomp profile from observed syscalls and run the starter with it |
| Container from scratch | [Stage 6](#6-stage-6-container-internals--troubleshooting), [M2](#m2-masterclass-building-a-container-by-hand) | `unshare`, cgroup files, `pivot_root` | Reproduce `docker run --memory 64m alpine sh` with shell commands only |
| Single-host production deploy | [5.6](#56-docker-contexts-and-remote-engines), [M5](#m5-masterclass-production-blueprint-for-the-starter-stack) | SSH contexts, health-gated updates, log rotation, volume backups | Zero-downtime update of `web` with two replicas and nginx |

## 📝 Cheat Sheets

### CLI / Commands

```bash
# Images
docker build -t app:dev .                        # build from ./Dockerfile
docker build --target test .                     # build up to one stage
docker build --check .                           # run build checks only
docker buildx build --platform linux/amd64,linux/arm64 -t reg/app:1 --push .
docker image ls                                  # list images
docker history app:dev                           # layers and the instructions that made them
docker image inspect -f '{{.Config.User}}' app:dev
docker tag app:dev reg/app:1.0.0 && docker push reg/app:1.0.0
docker image prune -a                            # remove unused images

# Containers
docker run -d --name web -p 127.0.0.1:8080:8080 app:dev
docker run --rm -it --entrypoint sh alpine:3.22  # throwaway shell
docker ps -a --format 'table {{.Names}}\t{{.Status}}\t{{.Ports}}'
docker logs -f --since 10m web
docker exec -it web sh                           # needs a shell in the image
docker inspect -f '{{.State.Health.Status}}' web
docker stats --no-stream
docker stop web && docker rm web
docker cp web:/etc/app/config.yaml .
docker diff web

# Networks and volumes
docker network create appnet
docker network inspect appnet
docker volume create data && docker volume inspect data
docker run --rm -v data:/d -v "$PWD":/b alpine:3.22 tar czf /b/data.tgz -C /d .

# Compose
docker compose up -d --build --wait
docker compose ps
docker compose logs -f web
docker compose exec web /server -healthcheck
docker compose up -d --scale web=3
docker compose config
docker compose down            # keep volumes
docker compose down -v         # delete volumes too

# Housekeeping and remote engines
docker system df
docker system prune
docker builder prune --keep-storage 10GB
docker context create prod --docker host=ssh://deploy@prod.example.com
docker --context prod ps
```

### Dockerfile and Compose Quick Reference

| Task | Code |
| --- | --- |
| Pin the frontend | `# syntax=docker/dockerfile:1` |
| Named build stage | `FROM golang:1.26-alpine AS build` |
| Native compiler for cross builds | `FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS build` |
| Copy from a stage | `COPY --from=build /out/server /server` |
| Copy with ownership | `COPY --chown=10001:10001 . /app` |
| Cache mount | `RUN --mount=type=cache,target=/root/.npm npm ci` |
| Secret mount | `RUN --mount=type=secret,id=token,env=TOKEN ./fetch.sh` |
| Multi-line script | `RUN <<EOF` … `EOF` with `set -eux` |
| Non-root user | `USER 10001:10001` |
| Healthcheck | `HEALTHCHECK --interval=10s --timeout=3s CMD ["/server","-healthcheck"]` |
| Program + default args | `ENTRYPOINT ["/server"]` + `CMD ["--port","8080"]` |
| Build arg with default | `ARG VERSION=dev` |
| OCI labels | `LABEL org.opencontainers.image.source="https://…"` |
| Compose health gate | `depends_on: {db: {condition: service_healthy}}` |
| Compose interpolation default | `${PROXY_PORT:-8080}` |
| Compose required variable | `${DB_PASS:?set DB_PASS}` |
| Compose internal network | `networks: {backend: {internal: true}}` |
| Compose resource limits | `deploy: {resources: {limits: {cpus: "0.5", memory: 64M}}}` |
| Compose secret | `secrets: [db_password]` + top-level `secrets: {db_password: {file: ./db.txt}}` |
| Compose watch | `develop: {watch: [{action: rebuild, path: ./app}]}` |

## 📚 Resources

- [Docker documentation](https://docs.docker.com/)
- [Dockerfile reference](https://docs.docker.com/reference/dockerfile/)
- [Docker Engine release notes](https://docs.docker.com/engine/release-notes/)
- [Compose file reference](https://docs.docker.com/reference/compose-file/)
- [Compose Specification](https://github.com/compose-spec/compose-spec)
- [Docker Build and BuildKit documentation](https://docs.docker.com/build/)
- [Build checks reference](https://docs.docker.com/reference/build-checks/)
- [Docker Engine security](https://docs.docker.com/engine/security/)
- [Rootless mode](https://docs.docker.com/engine/security/rootless/)
- [Moby project (Docker Engine source)](https://github.com/moby/moby)
- [BuildKit source](https://github.com/moby/buildkit)
- [Docker Compose source](https://github.com/docker/compose)
- [OCI image, runtime and distribution specifications](https://github.com/opencontainers)
- [containerd](https://containerd.io/)
- [runc](https://github.com/opencontainers/runc)
- [Distroless images](https://github.com/GoogleContainerTools/distroless)

## 🤝 Contributing

Contributions are welcome. Read the [contributing guide](https://github.com/TheLearningHubOrg/.github/blob/main/CONTRIBUTING.md) and the [code of conduct](https://github.com/TheLearningHubOrg/.github/blob/main/CODE_OF_CONDUCT.md) before you open a pull request. Commit messages follow [Conventional Commits](https://www.conventionalcommits.org/), which drive the automated changelog. Run `bash examples/run-all.sh` before you push; it needs a running Docker daemon.

## 📄 License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- [Docker](https://www.docker.com/) and the [Moby project](https://mobyproject.org/) maintainers
- [containerd](https://containerd.io/), [runc](https://github.com/opencontainers/runc) and the [Open Container Initiative](https://opencontainers.org/)
- [Go](https://go.dev/), the language of the starter service
- [Distroless](https://github.com/GoogleContainerTools/distroless) base images
- [nginx](https://nginx.org/) and [Redis](https://redis.io/), used in the Compose stack
- [hadolint](https://github.com/hadolint/hadolint) and [ShellCheck](https://www.shellcheck.net/), used in CI

## 🌐 Connect with me

- [Twitter](https://twitter.com/manthan_ank)
- [LinkedIn](https://www.linkedin.com/in/manthanank)
- [Facebook](https://www.facebook.com/manthanank/)
- [Instagram](https://www.instagram.com/manthan_ank/)
- [YouTube](https://www.youtube.com/@manthanank)
- [GitHub](https://github.com/manthanank)

## ☕ Support

If you like this learning repository and find it useful, consider buying me a coffee or sponsoring me through GitHub Sponsors. Your support helps me keep these guides up to date. Thank you!

[![Buy Me A Coffee](https://img.shields.io/badge/Buy%20Me%20a%20Coffee-donate-FFDD00?logo=buymeacoffee&logoColor=000)](https://www.buymeacoffee.com/manthanank)

[![Sponsor Me](https://img.shields.io/badge/Sponsor-GitHub-green?logo=github)](https://github.com/sponsors/manthanank)

---

Show your support by 🌟 the repository.
