#!/bin/bash
kubectl get node kwok-node -o jsonpath='{range .spec.taints[*]}{.key}={.value}:{.effect}{"\n"}{end}' | grep -qx 'app=production:NoSchedule'
