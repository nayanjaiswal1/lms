#!/bin/bash
test "$(kubectl get cronjob hello -o jsonpath='{.spec.schedule}')" = "*/1 * * * *" || exit 1
kubectl get jobs -o jsonpath='{range .items[*]}{.metadata.ownerReferences[0].name}{"\n"}{end}' | grep -qx hello
