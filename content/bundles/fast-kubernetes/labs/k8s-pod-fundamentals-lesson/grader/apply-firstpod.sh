#!/bin/bash
kubectl get pod firstpod -o jsonpath='{.metadata.labels.app} {.spec.containers[0].env[?(@.name=="USER")].value} {.status.phase}' | grep -qx 'frontend username Running'
