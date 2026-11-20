#!/bin/bash
for s in bluesvc greensvc todosvc; do
  test -n "$(kubectl get endpoints $s -o jsonpath='{.subsets[0].addresses[0].ip}' 2>/dev/null)" || exit 1
done
