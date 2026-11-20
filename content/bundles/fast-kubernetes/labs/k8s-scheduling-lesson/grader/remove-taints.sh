#!/bin/bash
test -z "$(kubectl get node kwok-node -o jsonpath='{.spec.taints}')" || exit 1
test "$(kubectl get pod test -o jsonpath='{.status.phase}')" = "Running"
