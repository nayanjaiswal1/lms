#!/bin/bash
g=$(kubectl get pod guard -o jsonpath='{.status.qosClass}|{.spec.containers[0].resources.requests.cpu}|{.spec.containers[0].resources.limits.cpu}|{.spec.containers[0].resources.requests.memory}|{.spec.containers[0].resources.limits.memory}' 2>/dev/null) || { echo "pod guard not found"; exit 1; }
test "$g" = "Guaranteed|250m|250m|128Mi|128Mi" || { echo "guard must be Guaranteed with cpu 250m and memory 128Mi as both request and limit (got $g)"; exit 1; }
b=$(kubectl get pod burst -o jsonpath='{.status.qosClass}|{.spec.containers[0].resources.requests.cpu}|{.spec.containers[0].resources.limits.cpu}' 2>/dev/null) || { echo "pod burst not found"; exit 1; }
test "$b" = "Burstable|100m|500m" || { echo "burst must be Burstable with request 100m and limit 500m cpu (got $b)"; exit 1; }
