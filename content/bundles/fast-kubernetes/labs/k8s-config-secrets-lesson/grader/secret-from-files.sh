#!/bin/bash
test "$(kubectl get secret mysecret3 -o jsonpath='{.data.db_password}' | base64 -d)" = "S3cure-Pa55" || exit 1
test "$(kubectl get secret mysecret3 -o jsonpath='{.data.db_username}' | base64 -d)" = "admin"
