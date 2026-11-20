#!/bin/bash
! kubectl get pods -l app=web -o jsonpath='{.items[*].spec.nodeName}' | grep -q node2 || exit 1
test "$(kubectl get deploy web -o jsonpath='{.status.readyReplicas}')" = "4"
