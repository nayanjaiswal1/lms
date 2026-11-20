#!/bin/bash
l=$(kubectl get namespace team-a -o jsonpath='{.metadata.labels.team}' 2>/dev/null) || { echo "namespace team-a not found"; exit 1; }
test "$l" = a || { echo "namespace team-a needs the label team=a (got '$l')"; exit 1; }
q=$(kubectl get resourcequota pods-quota -n team-a -o jsonpath='{.spec.hard.pods}' 2>/dev/null) || { echo "ResourceQuota pods-quota not found in team-a"; exit 1; }
test "$q" = 3 || { echo "pods-quota must allow 3 pods (got '$q')"; exit 1; }
n=$(kubectl get pods -n team-a -o name | wc -l)
test "$n" = 3 || { echo "team-a must run exactly 3 pods (found $n)"; exit 1; }
if kubectl run quota-probe -n team-a --image=nginx:1.27 >/dev/null 2>&1; then
  kubectl delete pod quota-probe -n team-a --now >/dev/null 2>&1
  echo "a fourth pod was accepted: the quota does not limit pods yet (it counts new pods after a few seconds, wait and retry)"; exit 1
fi
