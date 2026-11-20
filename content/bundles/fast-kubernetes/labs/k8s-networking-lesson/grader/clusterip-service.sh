#!/bin/bash
test "$(kubectl get svc backend -o jsonpath='{.spec.type}')" = "ClusterIP" || exit 1
test "$(kubectl get endpoints backend -o jsonpath='{.subsets[0].addresses[*].ip}' | wc -w)" = "3"
