#!/bin/bash
kubectl get pod multicontainer -o jsonpath='{.spec.containers[*].name}' | grep -qx 'webcontainer sidecarcontainer' || exit 1
kubectl get pod multicontainer -o jsonpath='{.spec.volumes[0].emptyDir}' | grep -q '{}' || exit 1
kubectl get pod multicontainer -o jsonpath='{.status.phase}' | grep -qx Running
