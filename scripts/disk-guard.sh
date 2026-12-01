#!/usr/bin/env bash
# scripts/disk-guard.sh — keep the k3s/Jenkins host out of disk pressure. Above DISK_GUARD_PCT (default 85) used on /,
# the kubelet taints the node and pods go unschedulable, which failed a deploy; so free unused Docker volumes
# and build cache first. Running containers' volumes and k3s's own containerd images are never touched.
set -euo pipefail
LIMIT="${DISK_GUARD_PCT:-85}"
used() { df --output=pcent / | tail -1 | tr -dc '0-9'; }
before="$(used)"
if (( before <= LIMIT )); then echo "disk guard: / is ${before}% used (limit ${LIMIT}%), nothing to do"; exit 0; fi
echo "disk guard: / is ${before}% used (limit ${LIMIT}%), pruning unused Docker volumes and build cache"
docker volume prune -f
# size-capped, not emptied: evicted lab image layers rebuild under new ids, and their labs are verified again
docker builder prune -f --keep-storage "${PRUNE_BUILD_CACHE_KEEP:-10GB}"
after="$(used)"
echo "disk guard: / is ${after}% used"
(( after <= LIMIT )) || { echo "disk guard: still above ${LIMIT}%; free space (scripts/prune-host.sh --apply) before deploying" >&2; exit 1; }
