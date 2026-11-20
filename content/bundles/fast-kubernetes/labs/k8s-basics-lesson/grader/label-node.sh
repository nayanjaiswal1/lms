#!/bin/bash
kubectl get node kwok-node -o jsonpath='{.metadata.labels.env}' | grep -qx lab
