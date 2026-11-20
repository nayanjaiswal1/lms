#!/bin/bash
test "$(kubectl get pvc bigclaim -o jsonpath='{.status.phase} {.spec.volumeName}')" = "Bound bigpv"
