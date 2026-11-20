#!/bin/bash
test "$(kubectl get deployment rolldeployment -o jsonpath='{.spec.template.spec.containers[0].image}')" = "httpd:2.4" || exit 1
test "$(kubectl get rs -l app=rolling --no-headers | wc -l)" -ge 2 || exit 1
test "$(kubectl get deployment rolldeployment -o jsonpath='{.status.updatedReplicas}')" = "10"
