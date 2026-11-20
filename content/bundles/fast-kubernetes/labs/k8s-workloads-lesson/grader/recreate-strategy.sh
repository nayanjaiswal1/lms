#!/bin/bash
kubectl get deployment rcdeployment -o jsonpath='{.spec.strategy.type} {.spec.template.spec.containers[0].image}' | grep -qx 'Recreate httpd:2.4'
