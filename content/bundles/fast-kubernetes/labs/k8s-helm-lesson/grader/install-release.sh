#!/bin/bash
helm status web -o json 2>/dev/null | grep -q '"status":"deployed"' || exit 1
test "$(kubectl get deployment web-webapp -o jsonpath='{.spec.replicas}')" = "2"
