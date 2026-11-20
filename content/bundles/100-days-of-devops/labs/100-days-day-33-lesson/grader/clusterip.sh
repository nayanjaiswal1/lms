#!/bin/bash
s=$(kubectl get service backend-svc -o jsonpath='{.spec.type}|{.spec.ports[0].port}|{.spec.ports[0].targetPort}|{.spec.selector.app}' 2>/dev/null) || { echo "service backend-svc not found"; exit 1; }
test "$s" = "ClusterIP|80|8080|backend" || { echo "backend-svc must be ClusterIP, port 80 to targetPort 8080, selecting app=backend (type|port|targetPort|selector = $s)"; exit 1; }
e=$(kubectl get endpoints backend-svc -o jsonpath='{.subsets[*].addresses[*].ip}|{.subsets[0].ports[0].port}')
n=$(echo "${e%%|*}" | wc -w)
test "$n|${e##*|}" = "2|8080" || { echo "backend-svc must have 2 endpoints on port 8080 (found $n on port ${e##*|})"; exit 1; }
