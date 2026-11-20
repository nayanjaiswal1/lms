#!/bin/bash
out=$(kubectl get pod web -o jsonpath='{.status.phase}|{.spec.containers[0].image}|{.metadata.labels.app}|{.metadata.labels.tier}|{.spec.containers[0].ports[0].containerPort}|{.spec.containers[0].env[?(@.name=="APP_ENV")].value}' 2>/dev/null) || { echo "pod web not found"; exit 1; }
test "$out" = "Running|nginx:1.27|web|frontend|80|dev" || { echo "pod web does not match the description (phase|image|app|tier|port|APP_ENV = $out)"; exit 1; }
