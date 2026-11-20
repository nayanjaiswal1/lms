#!/bin/bash
D=$(date -d "$(kubectl get deployment mysqldeployment -o jsonpath='{.metadata.creationTimestamp}')" +%s)
P=$(date -d "$(kubectl get pods -l app=mysql -o jsonpath='{.items[0].metadata.creationTimestamp}')" +%s)
[ $((P - D)) -ge 3 ] || exit 1
test "$(kubectl get pvc mysqlclaim -o jsonpath='{.status.phase} {.spec.volumeName}')" = "Bound mysqlpv"
