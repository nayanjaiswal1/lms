#!/bin/bash
kubectl get pod hello -n dev -o jsonpath='{.spec.containers[0].image} {.metadata.labels.app}' | grep -qx 'nginx hello'
