#!/bin/bash
test "$(kubectl get ns team-a -o jsonpath='{.metadata.labels.pod-security\.kubernetes\.io/enforce}')" = "restricted" || exit 1
! kubectl get pod root-pod -n team-a >/dev/null 2>&1
