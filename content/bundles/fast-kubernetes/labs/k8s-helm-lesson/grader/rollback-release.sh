#!/bin/bash
test "$(kubectl get deployment web-webapp -o jsonpath='{.spec.replicas}')" = "2" || exit 1
helm history web | awk 'NR>1{print $1}' | grep -qx 3
