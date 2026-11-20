#!/bin/bash
d=$(kubectl get deployment shop -o jsonpath='{.spec.template.spec.containers[0].image}|{.spec.strategy.type}|{.spec.strategy.rollingUpdate.maxSurge}|{.spec.strategy.rollingUpdate.maxUnavailable}|{.status.updatedReplicas}|{.status.readyReplicas}|{.metadata.annotations.deployment\.kubernetes\.io/revision}' 2>/dev/null) || { echo "deployment shop not found"; exit 1; }
IFS='|' read -r img typ surge unav upd ready rev <<<"$d"
test "$img" = "nginx:1.27" || { echo "shop must run nginx:1.27 (it runs $img)"; exit 1; }
test "$typ|$surge|$unav" = "RollingUpdate|1|0" || { echo "strategy must be RollingUpdate with maxSurge 1 and maxUnavailable 0 (got $typ|$surge|$unav)"; exit 1; }
test "$upd|$ready" = "3|3" || { echo "the rollout is not finished (updated=$upd ready=$ready)"; exit 1; }
test "${rev:-0}" -ge 2 || { echo "no second revision exists: this was a recreate, not a rollout"; exit 1; }
r=$(kubectl get rs -l app=shop -o jsonpath='{range .items[*]}{.spec.replicas} {end}' | tr ' ' '\n' | sort -n | tr '\n' ' ')
test "$r" = "0 3 " || { echo "expected one ReplicaSet with 3 replicas and the old one scaled to 0 (got: $r)"; exit 1; }
