# mindforge/lab-docker-static — Docker block (days 21-30) of 100 Days of DevOps
# WITHOUT a Docker daemon. Nested Docker cannot start on every host (sysbox /
# containerd limits, docs/labs.md "Nested Docker labs"), so this image teaches what
# is gradeable offline: Dockerfile and compose authoring (hadolint, `docker compose
# config`), image layers and OCI layouts (skopeo, crane, jq) and registries (the CNCF
# `registry` binary on a high port). ponytail: no run/exec/logs/build against a real
# daemon; use lab-docker/lab-docker-sysbox for that once the host supports it.
# Builds have internet, labs do not: every release is pinned and checksum verified.
FROM ubuntu:26.04 AS dl
ARG DOCKER_VERSION=27.5.1
ARG DOCKER_SHA256=4f798b3ee1e0140eab5bf30b0edc4e84f4cdb53255a429dc3bbae9524845d640
ARG COMPOSE_VERSION=2.32.4
ARG COMPOSE_SHA256=ed1917fb54db184192ea9d0717bcd59e3662ea79db48bff36d3475516c480a6b
ARG HADOLINT_VERSION=2.12.0
ARG HADOLINT_SHA256=56de6d5e5ec427e17b74fa48d51271c7fc0d61244bf5c90e828aab8362d55010
ARG CRANE_VERSION=0.20.2
ARG CRANE_SHA256=c14340087103ba9dadf61d45acd20675490fd0ccbd56ac7901fc1b502137f44b
ARG REGISTRY_VERSION=3.0.0
ARG REGISTRY_SHA256=61c9a2c0d5981a78482025b6b69728521fbc78506d68b223d4a2eb825de5ca3d
RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
      ca-certificates curl \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /dl
RUN set -e; mkdir /out; \
    get() { curl -fsSL --retry 5 --retry-all-errors --retry-delay 3 -o "$1" "$2"; echo "$3  $1" | sha256sum -c -; }; \
    get docker.tgz "https://download.docker.com/linux/static/stable/x86_64/docker-${DOCKER_VERSION}.tgz" "$DOCKER_SHA256"; \
    tar -xzf docker.tgz docker/docker; mv docker/docker /out/docker; \
    mkdir -p /out/plugins; \
    get compose "https://github.com/docker/compose/releases/download/v${COMPOSE_VERSION}/docker-compose-linux-x86_64" "$COMPOSE_SHA256"; \
    mv compose /out/plugins/docker-compose; \
    get hadolint "https://github.com/hadolint/hadolint/releases/download/v${HADOLINT_VERSION}/hadolint-Linux-x86_64" "$HADOLINT_SHA256"; \
    mv hadolint /out/hadolint; \
    get crane.tgz "https://github.com/google/go-containerregistry/releases/download/v${CRANE_VERSION}/go-containerregistry_Linux_x86_64.tar.gz" "$CRANE_SHA256"; \
    tar -xzf crane.tgz crane; mv crane /out/crane; \
    get registry.tgz "https://github.com/distribution/distribution/releases/download/v${REGISTRY_VERSION}/registry_${REGISTRY_VERSION}_linux_amd64.tar.gz" "$REGISTRY_SHA256"; \
    tar -xzf registry.tgz registry; mv registry /out/registry; \
    chmod +x /out/docker /out/plugins/docker-compose /out/hadolint /out/crane /out/registry

FROM ubuntu:26.04

RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
      bash coreutils findutils grep sed gawk less nano vim-tiny jq curl wget ca-certificates git \
      procps tree tmux python3 skopeo ttyd \
    && rm -rf /var/lib/apt/lists/*

COPY --from=dl /out/docker /out/hadolint /out/crane /out/registry /usr/local/bin/
COPY --from=dl /out/plugins/ /usr/local/lib/docker/cli-plugins/
# Seed OCI layouts (no daemon, no registry): deterministic digests for the layer days.
COPY lab-docker-static/mkimage.py /usr/local/lib/mindforge/mkimage.py
RUN python3 /usr/local/lib/mindforge/mkimage.py /usr/share/lab-static-images \
    && chmod -R a+rX /usr/share/lab-static-images

# Distro ttyd on purpose (see lab-linux); labuser must be uid 1001.
RUN useradd --uid 1001 --create-home --shell /bin/bash labuser \
    && mkdir -p /var/log/mindforge-lab \
    && chown -R labuser:labuser /home/labuser /var/log/mindforge-lab \
    && chmod 777 /var/log/mindforge-lab

# Build context is lab-images/ (see scripts/push-lab-images.sh).
COPY shared/entrypoint.sh /usr/local/bin/entrypoint.sh
COPY shared/app-runner.sh /usr/local/bin/app-runner.sh
RUN chmod +x /usr/local/bin/entrypoint.sh /usr/local/bin/app-runner.sh

EXPOSE 7681

USER labuser

ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
