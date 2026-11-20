#!/bin/bash
test "$(kubectl get deploy web -o jsonpath='{.spec.template.spec.containers[0].resources.limits.cpu}|{.spec.template.spec.containers[0].resources.limits.memory}')" = "250m|128Mi" || exit 1
Q=$(kubectl get pods -l app=web -o jsonpath='{range .items[*]}{.status.qosClass}{"\n"}{end}' | sort -u)
test "$Q" = "Guaranteed"
