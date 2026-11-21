#!/bin/bash
# node2 only exists once the two-nodes task is done: without it there is nothing to be schedulable.
kubectl get node node2 >/dev/null 2>&1 || exit 1
test -z "$(kubectl get node node2 -o jsonpath='{.spec.unschedulable}')"
