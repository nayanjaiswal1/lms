#!/bin/bash
kubectl get pod mypod -o jsonpath='{.spec.containers[0].image} {.status.phase}' | grep -qx 'nginx:1.27 Running'
