#!/bin/bash
test "$(kubectl get endpoints catalog -n shop -o jsonpath='{.subsets[0].addresses[*].ip}' | wc -w)" = "2"
