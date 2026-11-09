# mindforge/lab-iac — Terraform + Ansible sandbox for the IaC block of
# 100 Days of DevOps (docs/100-days-devops.md, S4). Labs have no internet, so
# the providers (local, null, random) are baked into a filesystem mirror and
# the CLI config forbids registry access: `terraform init` works offline.
FROM ubuntu:26.04 AS tf
ARG TF_VERSION=1.9.8
RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
      ca-certificates curl unzip \
    && rm -rf /var/lib/apt/lists/*
RUN curl -fsSL --retry 5 --retry-all-errors --retry-delay 3 -o /tmp/tf.zip "https://releases.hashicorp.com/terraform/${TF_VERSION}/terraform_${TF_VERSION}_linux_amd64.zip" \
    && unzip -q /tmp/tf.zip -d /usr/local/bin terraform
WORKDIR /build
RUN printf '%s\n' \
      'terraform {' \
      '  required_providers {' \
      '  local  = { source = "hashicorp/local",  version = "2.5.2" }' \
      '  null   = { source = "hashicorp/null",   version = "3.2.3" }' \
      '  random = { source = "hashicorp/random", version = "3.6.3" }' \
      '  }' \
      '}' > main.tf \
    && terraform providers mirror /mirror

FROM ubuntu:26.04

RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
      bash coreutils findutils grep sed gawk less nano vim-tiny jq curl ca-certificates git \
      procps tree tmux openssh-client ansible-core ttyd \
    && rm -rf /var/lib/apt/lists/*

COPY --from=tf /usr/local/bin/terraform /usr/local/bin/terraform
COPY --from=tf /mirror /usr/share/terraform/providers
RUN printf '%s\n' \
      'provider_installation {' \
      '  filesystem_mirror {' \
      '    path = "/usr/share/terraform/providers"' \
      '  }' \
      '}' > /etc/terraform.rc
ENV TF_CLI_CONFIG_FILE=/etc/terraform.rc \
    TF_IN_AUTOMATION=1 \
    CHECKPOINT_DISABLE=1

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
