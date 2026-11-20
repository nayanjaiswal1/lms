#!/bin/bash
test "$(kubectl get pvc mysqlclaim -o jsonpath='{.status.phase} {.spec.volumeName}')" = "Bound mysqlpv"
