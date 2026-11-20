#!/bin/bash
R=$(kubectl get role deployer -n team-a -o jsonpath='{range .rules[*]}{.resources[*]}:{.verbs[*]}{"\n"}{end}')
echo "$R" | grep -q '^deployments:.*create' || exit 1
echo "$R" | grep -q '^deployments:.*patch' || exit 1
P=$(echo "$R" | grep '^pods:') || exit 1
echo "$P" | grep -q list && ! echo "$P" | grep -qE 'create|delete|update|patch'
