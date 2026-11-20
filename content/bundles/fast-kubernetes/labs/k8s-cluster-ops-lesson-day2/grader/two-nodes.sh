#!/bin/bash
test "$(kubectl get deploy web -o jsonpath='{.status.readyReplicas}')" = "4" || exit 1
kubectl get pods -l app=web -o jsonpath='{.items[*].spec.nodeName}' | grep -q node2
