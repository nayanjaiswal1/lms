#!/bin/bash
s=$(kubectl get service broken-svc -o jsonpath='{.spec.ports[0].port}|{.spec.ports[0].targetPort}|{.spec.selector.app}' 2>/dev/null) || { echo "service broken-svc not found"; exit 1; }
test "$s" = "80|8080|backend" || { echo "broken-svc must forward 80 to 8080 and select app=backend (port|targetPort|selector = $s)"; exit 1; }
n=$(kubectl get endpoints broken-svc -o jsonpath='{.subsets[*].addresses[*].ip}' | wc -w)
test "$n" = 2 || { echo "broken-svc has $n endpoints, expected the 2 backend pods"; exit 1; }
