#!/bin/bash
test "$(kubectl get pv pv-1 pv-2 pv-3 pv-4 --no-headers 2>/dev/null | wc -l)" = "4"
