# mindforge/lab-ci — Gitea + gitea runner (host mode) + lint tools for the CI/CD
# block of 100 Days of DevOps (docs/100-days-devops.md, S1). Labs have no
# internet: release binaries are pinned and checksum verified at build time.
# Nothing is auto-started; a day's setup_script runs `ci-up` (lab-images/lab-ci/ci-up)
# which starts Gitea on 127.0.0.1:3300 (sqlite, no SSH, no mail) and one runner
# with label ubuntu-latest:host, so jobs run as labuser on this same container.
FROM ubuntu:26.04 AS dl
ARG GITEA_VERSION=1.27.3
ARG GITEA_SHA256=4da93c2c10b6980c359bcb86d5573ebfd7770e2e151756534edee24c8c12d971
ARG RUNNER_VERSION=4.1.0
ARG RUNNER_SHA256=e02f7697cd4ab0ccab95f21584675ee838a79fd80ce4642026ef9fe5a4045beb
ARG ACTIONLINT_VERSION=1.7.12
ARG ACTIONLINT_SHA256=8aca8db96f1b94770f1b0d72b6dddcb1ebb8123cb3712530b08cc387b349a3d8
RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
      ca-certificates curl xz-utils \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /dl
RUN set -e; \
    curl -fsSL --retry 5 --retry-all-errors --retry-delay 3 -o gitea "https://github.com/go-gitea/gitea/releases/download/v${GITEA_VERSION}/gitea-${GITEA_VERSION}-linux-amd64"; \
    echo "$GITEA_SHA256  gitea" | sha256sum -c -; \
    curl -fsSL --retry 5 --retry-all-errors --retry-delay 3 -o runner.xz "https://gitea.com/gitea/runner/releases/download/v${RUNNER_VERSION}/gitea-runner-${RUNNER_VERSION}-linux-amd64.xz"; \
    echo "$RUNNER_SHA256  runner.xz" | sha256sum -c -; \
    xz -d runner.xz; \
    curl -fsSL --retry 5 --retry-all-errors --retry-delay 3 -o al.tgz "https://github.com/rhysd/actionlint/releases/download/v${ACTIONLINT_VERSION}/actionlint_${ACTIONLINT_VERSION}_linux_amd64.tar.gz"; \
    echo "$ACTIONLINT_SHA256  al.tgz" | sha256sum -c -; \
    tar -xzf al.tgz actionlint; \
    mkdir /out; install -m 0755 gitea /out/gitea; install -m 0755 runner /out/gitea-runner; install -m 0755 actionlint /out/actionlint

FROM ubuntu:26.04

RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
      bash coreutils findutils grep sed gawk less nano vim-tiny jq curl ca-certificates git make \
      procps tree tmux python3 yamllint shellcheck sqlite3 nodejs ttyd \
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

COPY lab-ci/bin/ /usr/local/bin/
COPY lab-ci/actions/ /opt/ci-actions/
COPY lab-ci/seed.sh /opt/ci-seed.sh
RUN chmod +x /usr/local/bin/ci-* /opt/ci-seed.sh

USER labuser

# Frozen Gitea + registered runner; ci-up copies it to ~/.ci on first use.
RUN /opt/ci-seed.sh

ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
