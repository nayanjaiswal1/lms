#!/bin/bash
test "$(kubectl get pvc orders-data -n shop -o jsonpath='{.status.phase} {.spec.volumeName}')" = "Bound orders-pv"
