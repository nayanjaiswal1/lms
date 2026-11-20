#!/bin/bash
test "$(kubectl get deployment mysqldeployment -o jsonpath='{.status.readyReplicas}')" = "1" || exit 1
kubectl get pods -l app=mysql -o jsonpath='{.items[0].spec.volumes[?(@.name=="mysqlvolume")].persistentVolumeClaim.claimName}' | grep -qx mysqlclaim
