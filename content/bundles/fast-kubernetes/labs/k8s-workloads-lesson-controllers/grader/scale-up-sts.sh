#!/bin/bash
kubectl get pod web-3 -o jsonpath='{.status.phase}' | grep -qx Running && kubectl get pvc www-web-3 >/dev/null 2>&1
