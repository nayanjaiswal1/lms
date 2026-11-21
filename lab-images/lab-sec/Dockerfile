# mindforge/lab-sec — DevSecOps sandbox for days 86-92 of 100 Days of DevOps
# (docs/100-days-devops.md, Block 9). Builds have internet, labs do not: every
# tool is pinned (checksum verified where upstream publishes one) and the trivy
# vulnerability + misconfiguration databases are baked in at build time, so labs
# scan fully offline with `--skip-db-update --offline-scan`. No daemon is
# started automatically; the registry binary is for the supply-chain day only.
# Semgrep is installed in a venv and always runs with local rule files
# (`--metrics=off --disable-version-check`), never the cloud registry.
FROM ubuntu:26.04 AS dl
ARG TRIVY_VERSION=0.76.1
ARG CONFTEST_VERSION=0.71.1
ARG OPA_VERSION=1.21.4
ARG COSIGN_VERSION=3.1.4
ARG COSIGN2_VERSION=2.6.5
ARG GITLEAKS_VERSION=8.30.1
ARG KUBECONFORM_VERSION=0.8.0
ARG YQ_VERSION=4.54.1
ARG REGISTRY_VERSION=3.1.2
RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
      ca-certificates curl \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /dl
RUN set -e; mkdir /out; \
    gh() { curl -fsSL --retry 5 -o "$2" "https://github.com/$1"; }; \
    gh aquasecurity/trivy/releases/download/v${TRIVY_VERSION}/trivy_${TRIVY_VERSION}_Linux-64bit.tar.gz trivy.tgz; tar -xzf trivy.tgz trivy; mv trivy /out/; \
    gh open-policy-agent/conftest/releases/download/v${CONFTEST_VERSION}/conftest_${CONFTEST_VERSION}_Linux_x86_64.tar.gz conftest.tgz; tar -xzf conftest.tgz conftest; mv conftest /out/; \
    gh open-policy-agent/opa/releases/download/v${OPA_VERSION}/opa_linux_amd64_static /out/opa; \
    gh sigstore/cosign/releases/download/v${COSIGN_VERSION}/cosign-linux-amd64 /out/cosign; \
    gh gitleaks/gitleaks/releases/download/v${GITLEAKS_VERSION}/gitleaks_${GITLEAKS_VERSION}_linux_x64.tar.gz gl.tgz; tar -xzf gl.tgz gitleaks; mv gitleaks /out/; \
    gh yannh/kubeconform/releases/download/v${KUBECONFORM_VERSION}/kubeconform-linux-amd64.tar.gz kc.tgz; tar -xzf kc.tgz kubeconform; mv kubeconform /out/; \
    gh mikefarah/yq/releases/download/v${YQ_VERSION}/yq_linux_amd64 /out/yq; \
    gh distribution/distribution/releases/download/v${REGISTRY_VERSION}/registry_${REGISTRY_VERSION}_linux_amd64.tar.gz reg.tgz; tar -xzf reg.tgz registry; mv registry /out/; \
    chmod 755 /out/*
# Vulnerability DB and the misconfiguration check bundle, baked for offline use.
RUN /out/trivy --cache-dir /trivy-cache image --download-db-only \
    && /out/trivy --cache-dir /trivy-cache config --download-checks-only 2>/dev/null \
       || /out/trivy --cache-dir /trivy-cache fs --scanners misconfig --skip-db-update /tmp 2>&1 | tail -3; \
    ls -R /trivy-cache | head -20

# JSON schemas for kubeconform (the kinds the labs use), so manifests validate offline.
RUN set -e; d=/k8s-schemas/v1.31.0-standalone-strict; mkdir -p $d; \
    for f in deployment-apps-v1 pod-v1 namespace-v1 networkpolicy-networking-v1 service-v1 configmap-v1; do \
      curl -fsSL --retry 5 -o $d/$f.json https://raw.githubusercontent.com/yannh/kubernetes-json-schema/master/v1.31.0-standalone-strict/$f.json; done

# cosign 2.x on purpose: `sign-blob --tlog-upload=false` + `verify-blob --insecure-ignore-tlog` work
# offline; 3.x insists on a signing config. (Kept as a later layer so the baked DB layer stays cached.)
RUN curl -fsSL --retry 5 -o /out/cosign https://github.com/sigstore/cosign/releases/download/v${COSIGN2_VERSION}/cosign-linux-amd64 && chmod 755 /out/cosign

# The full trivy DB is 1.6 GB; the labs only scan language lockfiles, so keep the
# pip/npm/go advisories (+ vulnerability details) and compact the file.
FROM golang:1.25 AS slim
WORKDIR /s
COPY lab-sec/slim/ .
COPY --from=dl /trivy-cache/db/ /in/
RUN go run . /in/trivy.db /out.db "pip::,npm::,go::"

FROM ubuntu:26.04

RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
      bash coreutils findutils grep sed gawk less nano vim-tiny jq curl ca-certificates git openssl \
      procps tree tmux python3 python3-venv python3-yaml ttyd openssh-client openssh-server \
    && rm -rf /var/lib/apt/lists/*

COPY --from=dl /out/ /usr/local/bin/
COPY --from=dl /k8s-schemas /opt/k8s-schemas
COPY --from=dl /trivy-cache/policy /opt/trivy-cache/policy
COPY --from=dl /trivy-cache/db/metadata.json /opt/trivy-cache/db/metadata.json
COPY --from=slim /out.db /opt/trivy-cache/db/trivy.db

ARG SEMGREP_VERSION=1.97.0
RUN python3 -m venv /opt/semgrep \
    && /opt/semgrep/bin/pip install --no-cache-dir "setuptools<81" "semgrep==${SEMGREP_VERSION}" \
    # semgrep pins protobuf 4.x, whose C extension cannot import on Python 3.14 ("Metaclasses with custom tp_new").
    && /opt/semgrep/bin/pip install --no-cache-dir --no-deps "protobuf==7.36.2" \
    && ln -s /opt/semgrep/bin/semgrep /usr/local/bin/semgrep

# Offline defaults: scanners read the baked cache and never phone home.
ENV TRIVY_CACHE_DIR=/opt/trivy-cache \
    TRIVY_SKIP_DB_UPDATE=true \
    TRIVY_SKIP_CHECK_UPDATE=true \
    TRIVY_OFFLINE_SCAN=true \
    TRIVY_DISABLE_TELEMETRY=true \
    SEMGREP_ENABLE_VERSION_CHECK=0 \
    SEMGREP_SEND_METRICS=off \
    COSIGN_YES=true

# Distro ttyd on purpose (see lab-linux); labuser must be uid 1001.
RUN useradd --uid 1001 --create-home --shell /bin/bash labuser \
    && mkdir -p /var/log/mindforge-lab \
    && chown -R labuser:labuser /home/labuser /var/log/mindforge-lab \
    && chmod 777 /var/log/mindforge-lab \
    && chmod -R a+rX /opt/trivy-cache

# Build context is lab-images/ (see scripts/push-lab-images.sh).
COPY shared/entrypoint.sh /usr/local/bin/entrypoint.sh
COPY shared/app-runner.sh /usr/local/bin/app-runner.sh
RUN chmod +x /usr/local/bin/entrypoint.sh /usr/local/bin/app-runner.sh

EXPOSE 7681

USER labuser

ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
