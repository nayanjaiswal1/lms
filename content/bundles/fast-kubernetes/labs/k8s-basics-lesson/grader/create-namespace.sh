#!/bin/bash
kubectl get namespace dev -o jsonpath='{.status.phase}' | grep -qx Active
