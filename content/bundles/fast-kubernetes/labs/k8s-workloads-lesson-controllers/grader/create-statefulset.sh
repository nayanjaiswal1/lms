#!/bin/bash
test "$(kubectl get statefulset web -o jsonpath='{.status.readyReplicas}')" = "3" || exit 1
for i in 0 1 2; do kubectl get pvc www-web-$i -o jsonpath='{.status.phase}' | grep -qx Bound || exit 1; done
kubectl get svc nginx -o jsonpath='{.spec.clusterIP}' | grep -qx None
