#!/bin/bash
test "$(kubectl get pod hungry -o jsonpath='{.status.phase}')" = "Pending" || exit 1
kubectl get pod hungry -o jsonpath='{.status.conditions[?(@.type=="PodScheduled")].message}' | grep -qi 'insufficient cpu'
