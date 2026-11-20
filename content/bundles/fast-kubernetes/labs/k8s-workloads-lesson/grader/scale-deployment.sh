#!/bin/bash
test "$(kubectl get deployment firstdeployment -o jsonpath='{.spec.replicas}/{.status.readyReplicas}')" = "5/5"
