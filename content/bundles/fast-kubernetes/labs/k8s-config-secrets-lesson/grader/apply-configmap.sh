#!/bin/bash
test "$(kubectl get configmap myconfigmap -o jsonpath='{.data.db_server}')" = "db.mindforge.test" || exit 1
test "$(kubectl get pod configmappod -o jsonpath='{.status.phase}')" = "Running"
