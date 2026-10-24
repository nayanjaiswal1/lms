# mindforge/lab-sre — Reliability and capstone days of 100 Days of DevOps
# (days 93-100): PostgreSQL 16 server + client tools that run as labuser on a
# unix socket / high port (no systemd, no root), ApacheBench for load tests,
# python3 for tiny local services, make for the capstone pipeline. No egress
# needed at runtime. Postgres is NEVER auto-started: a setup_script runs
# initdb/pg_ctl in the student's own directory.
FROM ubuntu:24.04

RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
      bash coreutils findutils grep sed gawk less nano vim-tiny jq curl ca-certificates git \
      procps psmisc iproute2 netcat-openbsd util-linux tree tmux make python3 \
      postgresql-16 postgresql-client-16 apache2-utils ttyd \
    && rm -rf /var/lib/apt/lists/* \
    && systemctl disable postgresql 2>/dev/null || true

# Debian's cluster wrappers need root; the server binaries live here.
ENV PATH=/usr/lib/postgresql/16/bin:$PATH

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
