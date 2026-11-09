# mindforge/lab-obs — Prometheus + Alertmanager + node-exporter sandbox for the
# Observability block of 100 Days of DevOps (docs/100-days-devops.md, S2).
# Builds have internet, labs do not: release tarballs are pinned and checksum
# verified. Services are never auto-started; the student (or a setup_script)
# starts them on 9090 / 9093 / 9100. Grafana is deliberately absent (spike S2
# fallback): dashboards are taught as JSON validated with jq.
FROM ubuntu:26.04 AS dl
ARG PROM_VERSION=2.55.1
ARG PROM_SHA256=19700bdd42ec31ee162e4079ebda4cd0a44432df4daa637141bdbea4b1cd8927
ARG AM_VERSION=0.27.0
ARG AM_SHA256=23c3f5a3c73de91dbaec419f3c492bef636deb02680808e5d842e6553aa16074
ARG NE_VERSION=1.8.2
ARG NE_SHA256=6809dd0b3ec45fd6e992c19071d6b5253aed3ead7bf0686885a51d85c6643c66
RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
      ca-certificates curl \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /dl
RUN set -e; \
    fetch() { curl -fsSL --retry 5 --retry-all-errors --retry-delay 3 -o "$1.tgz" "$2"; echo "$3  $1.tgz" | sha256sum -c -; tar -xzf "$1.tgz"; }; \
    fetch prom "https://github.com/prometheus/prometheus/releases/download/v${PROM_VERSION}/prometheus-${PROM_VERSION}.linux-amd64.tar.gz" "$PROM_SHA256"; \
    fetch am   "https://github.com/prometheus/alertmanager/releases/download/v${AM_VERSION}/alertmanager-${AM_VERSION}.linux-amd64.tar.gz" "$AM_SHA256"; \
    fetch ne   "https://github.com/prometheus/node_exporter/releases/download/v${NE_VERSION}/node_exporter-${NE_VERSION}.linux-amd64.tar.gz" "$NE_SHA256"; \
    mkdir /out; \
    cp prometheus-*/prometheus prometheus-*/promtool alertmanager-*/alertmanager alertmanager-*/amtool node_exporter-*/node_exporter /out/

FROM ubuntu:26.04

RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
      bash coreutils findutils grep sed gawk less nano vim-tiny jq curl ca-certificates \
      procps tree tmux python3 ttyd \
    && rm -rf /var/lib/apt/lists/*

COPY --from=dl /out/ /usr/local/bin/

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
