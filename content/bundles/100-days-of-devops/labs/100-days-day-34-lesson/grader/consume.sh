#!/bin/bash
p=$(kubectl get pod cfg-pod -o jsonpath='{.status.phase}|{.spec.containers[0].env[?(@.name=="LOG_LEVEL")].valueFrom.configMapKeyRef.name}/{.spec.containers[0].env[?(@.name=="LOG_LEVEL")].valueFrom.configMapKeyRef.key}|{.spec.containers[0].env[?(@.name=="DB_PASSWORD")].valueFrom.secretKeyRef.name}/{.spec.containers[0].env[?(@.name=="DB_PASSWORD")].valueFrom.secretKeyRef.key}|{.spec.containers[0].volumeMounts[?(@.mountPath=="/etc/app")].name}' 2>/dev/null) || { echo "pod cfg-pod not found"; exit 1; }
IFS='|' read -r phase cm sec vm <<<"$p"
test "$phase" = Running || { echo "cfg-pod is not Running (phase $phase)"; exit 1; }
test "$cm" = "app-config/LOG_LEVEL" || { echo "LOG_LEVEL must come from configMapKeyRef app-config/LOG_LEVEL (got '$cm')"; exit 1; }
test "$sec" = "db-creds/password" || { echo "DB_PASSWORD must come from secretKeyRef db-creds/password (got '$sec')"; exit 1; }
test -n "$vm" || { echo "nothing is mounted at /etc/app"; exit 1; }
v=$(kubectl get pod cfg-pod -o jsonpath="{.spec.volumes[?(@.name==\"$vm\")].configMap.name}")
test "$v" = app-config || { echo "the volume mounted at /etc/app must be the ConfigMap app-config (got '$v')"; exit 1; }
