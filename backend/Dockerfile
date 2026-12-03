# syntax=docker/dockerfile:1
# ─── Stage 1: Build ──────────────────────────────────────────────────────────
FROM golang:1.27.4-alpine AS builder

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /build

# Download dependencies first (layer caching — only re-runs when go.mod/go.sum change)
COPY go.mod go.sum ./
RUN go mod download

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
FROM alpine:3.24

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
