# syntax=docker/dockerfile:1
# ─── Stage 1: Build ──────────────────────────────────────────────────────────
FROM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS builder

RUN apk add --no-cache ca-certificates tzdata git openssh-client

WORKDIR /build

# Download dependencies first (layer caching — only re-runs when go.mod/go.sum change)
COPY go.mod go.sum ./
# kit (github.com/nayanjaiswal1/kit) is private: go fetches it over SSH with the read-only deploy key, passed as
# the BuildKit secret kit_deploy_key (docker build --secret id=kit_deploy_key,src=<key file>). It never lands in a layer.
ENV GOPRIVATE=github.com/nayanjaiswal1/*
RUN --mount=type=secret,id=kit_deploy_key,required=true \
    echo 'github.com ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl' > /tmp/github_known_hosts && \
    GIT_SSH_COMMAND="ssh -i /run/secrets/kit_deploy_key -o IdentitiesOnly=yes -o UserKnownHostsFile=/tmp/github_known_hosts" \
    GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=url.ssh://git@github.com/nayanjaiswal1/kit.insteadOf \
    GIT_CONFIG_VALUE_0=https://github.com/nayanjaiswal1/kit \
    go mod download

# Copy source and compile. The build cache mount survives between builds on the same daemon (Jenkins' k3s host,
# a laptop), so a source change recompiles only the packages it touched instead of the whole tree. Modules stay in
# the layer above, not a mount: CI's layer cache (type=gha) stores layers but never mount contents.
COPY . .
RUN --mount=type=cache,id=gobuild,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" -o /bin/server ./cmd/server \
    && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" -o /bin/coursegen ./cmd/coursegen \
    && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" -o /bin/mf ./cmd/mf

# ─── Stage 2: Minimal runtime ────────────────────────────────────────────────
FROM alpine:3.24@sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf

# Take Alpine's OpenSSL fixes (CVE-2026-124709) the day they ship; the base image tag can lag by days and
# the image-scan job fails the build on fixable HIGH CVEs.
# CA certs for outbound HTTPS (OAuth, SMTP, MaxMind), timezone data, the
# docker CLI (the server shells out to `docker` — internal/labs/container.go —
# to spawn/exec/stop lab sandbox containers via the mounted host socket), and
# poppler-utils' pdftotext (internal/captures/extract.go shells out to it to
# pull text from a captured PDF before AI structuring — a screenshot capture
# is instead sent to the vision-capable LLM directly, no OCR binary needed).
RUN apk add --no-cache ca-certificates tzdata docker-cli poppler-utils && \
    apk upgrade --no-cache libcrypto3 libssl3 busybox

WORKDIR /app

COPY --from=builder /bin/server /app/server
# Imports CI-verified platform labs with the pod's own DB/MinIO credentials:
# `kubectl exec -i deploy/backend -- /app/coursegen blocks import ... -`
# (scripts/import-lab-artifacts.sh).
COPY --from=builder /bin/coursegen /app/coursegen
# Post-deploy content drift check with the pod's DB/MinIO credentials:
# `kubectl exec deploy/backend -- /app/mf drift --db` (read-only; Jenkinsfile).
COPY --from=builder /bin/mf /app/mf

# Run unprivileged (audit H-10). The docker CLI reaches the daemon over TCP
# via DOCKER_HOST (socket proxy), so no docker group membership is needed.
RUN adduser -S -D -H -u 10001 app
USER 10001

EXPOSE 8080

ENTRYPOINT ["/app/server"]
