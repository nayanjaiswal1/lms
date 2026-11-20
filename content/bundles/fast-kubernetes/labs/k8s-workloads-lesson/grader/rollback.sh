#!/bin/bash
test "$(kubectl get deployment rolldeployment -o jsonpath='{.spec.template.spec.containers[0].image}')" = "nginx:1.27" || exit 1
kubectl rollout history deployment/rolldeployment | grep -q '^3 '
