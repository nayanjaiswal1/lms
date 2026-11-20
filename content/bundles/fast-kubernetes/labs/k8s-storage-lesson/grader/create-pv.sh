#!/bin/bash
kubectl get pv mysqlpv -o jsonpath='{.spec.capacity.storage} {.spec.persistentVolumeReclaimPolicy}' | grep -qx '5Gi Retain'
