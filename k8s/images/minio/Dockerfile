# MinIO built from the tagged source. MinIO stopped publishing public images (docker.io/minio/minio and quay.io),
# so the deploy builds this once and serves it from the local registry (scripts/ensure-infra-images.sh).
# RELEASE must match minio.image in k8s/chart/mindforge/values.yaml.
FROM golang:1.27-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
ARG RELEASE
RUN apk add --no-cache git
WORKDIR /src
RUN git clone --depth 1 --branch "${RELEASE}" https://github.com/minio/minio.git .
# RELEASE.2024-11-07T00-52-20Z -> 2024-11-07T00:52:20Z, the version string the release binaries report
RUN v="$(echo "${RELEASE#RELEASE.}" | sed -E 's/T([0-9]+)-([0-9]+)-([0-9]+)Z/T\1:\2:\3Z/')" \
 && CGO_ENABLED=0 go build -tags kqueue -trimpath \
      -ldflags "$(MINIO_RELEASE=RELEASE go run buildscripts/gen-ldflags.go "$v")" -o /minio

FROM alpine:3.25@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e
RUN apk add --no-cache ca-certificates
COPY --from=build /minio /usr/bin/minio
EXPOSE 9000 9001
VOLUME /data
ENTRYPOINT ["/usr/bin/minio"]
