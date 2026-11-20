#!/bin/bash
kubectl get secret mysecret >/dev/null 2>&1 || exit 1
for p in secretvolumepod secretenvpod secretenvallpod; do
  test "$(kubectl get pod $p -o jsonpath='{.status.phase}')" = "Running" || exit 1
done
