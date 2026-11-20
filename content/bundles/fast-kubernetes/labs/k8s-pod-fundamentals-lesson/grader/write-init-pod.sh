#!/bin/bash
kubectl get pod initpod -o jsonpath='{.spec.initContainers[0].name} {.spec.initContainers[0].image} {.spec.containers[0].image}' | grep -qx 'setup busybox:1.36 nginx:1.27'
