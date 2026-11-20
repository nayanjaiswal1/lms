#!/bin/bash
test "$(kubectl get endpoints api -o jsonpath='{.subsets[0].addresses[*].ip}' | wc -w)" = "3"
