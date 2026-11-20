#!/bin/bash
for p in toleratedpod1 toleratedpod2; do
  test "$(kubectl get pod $p -o jsonpath='{.status.phase}')" = "Running" || exit 1
done
test "$(kubectl get pod test -o jsonpath='{.status.phase}')" = "Pending"
