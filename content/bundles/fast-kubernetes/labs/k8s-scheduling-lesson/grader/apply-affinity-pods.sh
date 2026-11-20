#!/bin/bash
test "$(kubectl get pod nodeaffinitypod1 -o jsonpath='{.status.phase}')" = "Pending" || exit 1
test "$(kubectl get pod nodeaffinitypod3 -o jsonpath='{.status.phase}')" = "Pending" || exit 1
test "$(kubectl get pod nodeaffinitypod2 -o jsonpath='{.status.phase}')" = "Running"
