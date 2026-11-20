#!/bin/bash
kubectl get job cleanup -o jsonpath='{.spec.ttlSecondsAfterFinished}' 2>/dev/null | grep -qx 300
