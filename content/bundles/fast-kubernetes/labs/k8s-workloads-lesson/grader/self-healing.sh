#!/bin/bash
# every current frontend pod must be younger than the deployment by a few seconds (i.e. replacements)
D=$(date -d "$(kubectl get deployment firstdeployment -o jsonpath='{.metadata.creationTimestamp}')" +%s)
N=$(kubectl get pods -l app=frontend -o jsonpath='{range .items[*]}{.metadata.creationTimestamp}{"\n"}{end}' | while read t; do [ $(( $(date -d "$t" +%s) - D )) -ge 3 ] && echo new; done | wc -l)
test "$N" -ge 3
