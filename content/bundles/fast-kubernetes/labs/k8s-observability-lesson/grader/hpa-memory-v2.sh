#!/bin/bash
test "$(kubectl get hpa api -o jsonpath='{.spec.maxReplicas}')" = "10" || exit 1
M=$(kubectl get hpa api -o jsonpath='{range .spec.metrics[*]}{.resource.name}={.resource.target.averageUtilization}{"\n"}{end}' | sort | tr '\n' ' ')
test "$M" = "cpu=60 memory=75 "
