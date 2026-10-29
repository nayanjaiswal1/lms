#!/usr/bin/env bash
# scripts/lib-lab-images.sh — the one list of lab sandbox images. Sourced by push-lab-images.sh
# and deploy-remote-k3s.sh; add a new lab image here only.
# Each entry: "<dockerfile>|<name:tag>|<build context>". The tag matches LABS_IMAGE_PROFILES and the
# course frontmatter. Images that COPY from lab-images/shared/ need the wider lab-images context.
LAB_IMAGE_SPECS=(
  "lab-images/lab-docker/Dockerfile|mindforge/lab-docker:27|lab-images/lab-docker"
  "lab-images/lab-docker/Dockerfile.sysbox|mindforge/lab-docker-sysbox:27|lab-images/lab-docker"
  "lab-images/lab-k8s/Dockerfile|mindforge/lab-k8s:1.31|lab-images/lab-k8s"
  "lab-images/lab-node-web/Dockerfile|mindforge/lab-node-web:22|lab-images"
  "lab-images/lab-python-web/Dockerfile|mindforge/lab-python-web:3.12|lab-images"
  "lab-images/lab-debug/Dockerfile|mindforge/lab-debug:1|lab-images"
  "lab-images/lab-linux/Dockerfile|mindforge/lab-linux:24.04|lab-images"
  "lab-images/lab-iac/Dockerfile|mindforge/lab-iac:1|lab-images"
  "lab-images/lab-obs/Dockerfile|mindforge/lab-obs:1|lab-images"
  "lab-images/lab-cloud/Dockerfile|mindforge/lab-cloud:1|lab-images"
  "lab-images/lab-sec/Dockerfile|mindforge/lab-sec:1|lab-images"
  "lab-images/lab-docker-static/Dockerfile|mindforge/lab-docker-static:1|lab-images"
  "lab-images/lab-ci/Dockerfile|mindforge/lab-ci:1|lab-images"
  "lab-images/lab-sre/Dockerfile|mindforge/lab-sre:1|lab-images"
)
