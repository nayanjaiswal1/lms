#!/bin/bash
d=$(kubectl get deployment api -o jsonpath='{.spec.template.spec.containers[0].image}|{.status.readyReplicas}|{.status.updatedReplicas}|{.metadata.annotations.deployment\.kubernetes\.io/revision}' 2>/dev/null) || { echo "deployment api not found"; exit 1; }
IFS='|' read -r img ready upd rev <<<"$d"
test "$img" = "nginx:1.25" || { echo "api must be back on nginx:1.25 (it runs $img)"; exit 1; }
test "$ready|$upd" = "2|2" || { echo "api must have 2 ready, updated replicas (ready=$ready updated=$upd)"; exit 1; }
test "${rev:-0}" -ge 3 || { echo "api has not been rolled forward through a new revision (revision $rev): do not delete and recreate it"; exit 1; }
