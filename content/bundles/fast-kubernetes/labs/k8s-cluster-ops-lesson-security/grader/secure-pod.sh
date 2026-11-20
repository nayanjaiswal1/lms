#!/bin/bash
kubectl get pod safe-pod -n team-a >/dev/null 2>&1 || exit 1
test "$(kubectl get pod safe-pod -n team-a -o jsonpath='{.spec.containers[0].securityContext.allowPrivilegeEscalation}')" = "false"
