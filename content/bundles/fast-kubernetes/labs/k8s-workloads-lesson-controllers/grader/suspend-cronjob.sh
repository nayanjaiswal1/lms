#!/bin/bash
kubectl get cronjob hello -o jsonpath='{.spec.suspend}' | grep -qx true
