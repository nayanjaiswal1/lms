#!/bin/bash
test "$(kubectl get deploy checkout -n shop -o jsonpath='{.spec.template.spec.containers[0].resources.requests.cpu}')" = "100m" || exit 1
test "$(kubectl get deploy checkout -n shop -o jsonpath='{.status.updatedReplicas}/{.status.readyReplicas}')" = "3/3"
