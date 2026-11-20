#!/bin/bash
kubectl get job hello -o jsonpath='{.spec.template.spec.containers[0].image} {.status.succeeded}' | grep -qx 'busybox:1.36 1'
