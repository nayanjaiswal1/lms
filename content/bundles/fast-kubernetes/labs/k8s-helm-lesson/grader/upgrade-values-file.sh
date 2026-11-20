#!/bin/bash
test "$(kubectl get deployment web-webapp -o jsonpath='{.spec.replicas} {.spec.template.spec.containers[0].image}')" = "3 nginx:1.27" || exit 1
helm history web | awk 'NR>1{print $1}' | grep -qx 2
