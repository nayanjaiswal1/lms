#!/bin/bash
test "$(kubectl get hpa api -o jsonpath='{.spec.minReplicas} {.spec.maxReplicas} {.spec.metrics[0].resource.target.averageUtilization}')" = "2 8 60"
