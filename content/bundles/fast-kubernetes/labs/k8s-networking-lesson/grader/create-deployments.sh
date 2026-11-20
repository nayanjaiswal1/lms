#!/bin/bash
test "$(kubectl get deployment frontend -o jsonpath='{.status.readyReplicas}')" = "3" || exit 1
test "$(kubectl get deployment backend -o jsonpath='{.status.readyReplicas}')" = "3"
