#!/bin/bash
test "$(kubectl get deployment firstdeployment -o jsonpath='{.status.readyReplicas}')" = "3"
