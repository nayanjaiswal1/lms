#!/bin/bash
test "$(kubectl get pod test -o jsonpath='{.status.phase}')" = "Pending" || exit 1
kubectl get pod test -o jsonpath='{.status.conditions[?(@.type=="PodScheduled")].message}' | grep -qi taint
