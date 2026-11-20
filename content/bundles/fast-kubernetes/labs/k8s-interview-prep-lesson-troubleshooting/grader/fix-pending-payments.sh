#!/bin/bash
test "$(kubectl get deploy payments -n shop -o jsonpath='{.status.readyReplicas}')" = "2" || exit 1
test -z "$(kubectl get deploy payments -n shop -o jsonpath='{.spec.template.spec.nodeSelector.pool}')"
