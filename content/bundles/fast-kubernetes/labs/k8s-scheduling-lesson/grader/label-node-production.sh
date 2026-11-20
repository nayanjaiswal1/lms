#!/bin/bash
for p in nodeaffinitypod1 nodeaffinitypod3; do
  test "$(kubectl get pod $p -o jsonpath='{.status.phase}')" = "Running" || exit 1
done
