#!/bin/bash
kubectl get job manual -o jsonpath='{.metadata.annotations.cronjob\.kubernetes\.io/instantiate}' | grep -qx manual
