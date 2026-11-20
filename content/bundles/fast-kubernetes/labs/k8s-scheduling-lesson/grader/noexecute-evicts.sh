#!/bin/bash
kubectl get node kwok-node -o jsonpath='{range .spec.taints[*]}{.key}:{.effect}{"\n"}{end}' | grep -qx 'version:NoExecute' || exit 1
! kubectl get pod toleratedpod1 >/dev/null 2>&1 && ! kubectl get pod toleratedpod2 >/dev/null 2>&1
