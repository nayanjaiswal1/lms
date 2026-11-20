#!/bin/bash
S=$(kubectl get statefulset web -o jsonpath='{.metadata.creationTimestamp}')
P=$(kubectl get pod web-0 -o jsonpath='{.metadata.creationTimestamp}')
[ $(( $(date -d "$P" +%s) - $(date -d "$S" +%s) )) -ge 3 ] || exit 1
kubectl get pod web-0 -o jsonpath='{.spec.volumes[?(@.name=="www")].persistentVolumeClaim.claimName}' | grep -qx www-web-0
