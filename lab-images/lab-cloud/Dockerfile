# mindforge/lab-cloud — moto (mock AWS) + AWS CLI v2 + Terraform sandbox for the
# Cloud block of 100 Days of DevOps (docs/100-days-devops.md, S3). Labs have no
# internet and no real account: the CLI, SDKs and the Terraform aws provider all
# talk to a local moto server. moto is never auto-started; the student (or a
# setup_script) runs `moto_server -H 127.0.0.1 -p 5566`. Dummy credentials, region
# and AWS_ENDPOINT_URL are baked in so every `aws` call hits moto by default.
FROM ubuntu:26.04 AS dl
ARG TF_VERSION=1.9.8
ARG AWSCLI_VERSION=2.17.64
ARG AWS_PROVIDER_VERSION=5.70.0
RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
      ca-certificates curl unzip \
    && rm -rf /var/lib/apt/lists/*
RUN curl -fsSL --retry 5 --retry-all-errors --retry-delay 3 -o /tmp/tf.zip "https://releases.hashicorp.com/terraform/${TF_VERSION}/terraform_${TF_VERSION}_linux_amd64.zip" \
    && unzip -q /tmp/tf.zip -d /usr/local/bin terraform
RUN curl -fsSL --retry 5 --retry-all-errors --retry-delay 3 -o /tmp/awscli.zip "https://awscli.amazonaws.com/awscli-exe-linux-x86_64-${AWSCLI_VERSION}.zip" \
    && unzip -q /tmp/awscli.zip -d /tmp/awscli \
    && /tmp/awscli/aws/install --install-dir /opt/aws-cli --bin-dir /opt/aws-bin
WORKDIR /build
# terraform verifies provider checksums itself while mirroring.
RUN printf '%s\n' \
      'terraform {' \
      '  required_providers {' \
      "    aws = { source = \"hashicorp/aws\", version = \"${AWS_PROVIDER_VERSION}\" }" \
      '  }' \
      '}' > main.tf \
    && terraform providers mirror /mirror \
    && cd /mirror/registry.terraform.io/hashicorp/aws \
    && mkdir -p ${AWS_PROVIDER_VERSION}/linux_amd64 \
    && unzip -q terraform-provider-aws_${AWS_PROVIDER_VERSION}_linux_amd64.zip -d ${AWS_PROVIDER_VERSION}/linux_amd64 \
    && rm -f *.zip *.json
# Unpacked layout on purpose: init symlinks the 600 MB provider instead of
# extracting a copy into every student's .terraform.

FROM ubuntu:26.04

ARG MOTO_VERSION=5.1.22
RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
      bash coreutils findutils grep sed gawk less nano vim-tiny jq curl ca-certificates git \
      procps tree tmux python3 python3-venv ttyd \
    && rm -rf /var/lib/apt/lists/*

RUN python3 -m venv /opt/moto \
    && /opt/moto/bin/pip install --no-cache-dir "moto[server]==${MOTO_VERSION}" \
    && ln -s /opt/moto/bin/moto_server /usr/local/bin/moto_server

COPY --from=dl /usr/local/bin/terraform /usr/local/bin/terraform
COPY --from=dl /opt/aws-cli /opt/aws-cli
RUN ln -s /opt/aws-cli/v2/current/bin/aws /usr/local/bin/aws
COPY --from=dl /mirror /usr/share/terraform/providers
RUN printf '%s\n' \
      'provider_installation {' \
      '  filesystem_mirror {' \
      '    path = "/usr/share/terraform/providers"' \
      '  }' \
      '}' > /etc/terraform.rc

# Dummy credentials: moto accepts anything. 5566 avoids clashing with 5000.
ENV TF_CLI_CONFIG_FILE=/etc/terraform.rc \
    TF_IN_AUTOMATION=1 \
    CHECKPOINT_DISABLE=1 \
    AWS_ENDPOINT_URL=http://127.0.0.1:5566 \
    AWS_ACCESS_KEY_ID=test \
    AWS_SECRET_ACCESS_KEY=test \
    AWS_DEFAULT_REGION=us-east-1 \
    AWS_PAGER=""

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
