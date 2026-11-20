#!/bin/bash
test "$(kubectl get node node2 -o jsonpath='{.spec.unschedulable}')" = "true"
