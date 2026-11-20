#!/bin/bash
test "$(kubectl get pod ssd-pod -o jsonpath='{.spec.nodeSelector.disktype} {.spec.nodeName} {.status.phase}')" = "ssd kwok-node Running"
