#!/bin/bash
test "$(kubectl get svc frontendlb -o jsonpath='{.spec.type}')" = "LoadBalancer"
