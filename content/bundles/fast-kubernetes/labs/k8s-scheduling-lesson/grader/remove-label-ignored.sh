#!/bin/bash
test -z "$(kubectl get node kwok-node -o jsonpath='{.metadata.labels.app}')" || exit 1
test "$(kubectl get pod nodeaffinitypod1 -o jsonpath='{.status.phase}')" = "Running"
