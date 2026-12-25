# MinIO built from the tagged source. MinIO stopped publishing public images (docker.io/minio/minio and quay.io),
# so the deploy builds this once and serves it from the local registry (scripts/ensure-infra-images.sh).
# RELEASE must match minio.image in k8s/chart/mindforge/values.yaml.
FROM golang:1.23-alpine@sha256:383395b794dffa5b53012a212365d40c8e37109a626ca30d6151c8348d380b5f AS build
ARG RELEASE
RUN apk add --no-cache git
WORKDIR /src
RUN git clone --depth 1 --branch "${RELEASE}" https://github.com/minio/minio.git .
# RELEASE.2024-11-07T00-52-20Z -> 2024-11-07T00:52:20Z, the version string the release binaries report
RUN v="$(echo "${RELEASE#RELEASE.}" | sed -E 's/T([0-9]+)-([0-9]+)-([0-9]+)Z/T\1:\2:\3Z/')" \
 && CGO_ENABLED=0 go build -tags kqueue -trimpath \
      -ldflags "$(MINIO_RELEASE=RELEASE go run buildscripts/gen-ldflags.go "$v")" -o /minio

FROM alpine:3.24@sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf
RUN apk add --no-cache ca-certificates
COPY --from=build /minio /usr/bin/minio
EXPOSE 9000 9001
VOLUME /data
ENTRYPOINT ["/usr/bin/minio"]
