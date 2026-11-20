#!/bin/bash
s=$(kubectl get service frontend-np -o jsonpath='{.spec.type}|{.spec.ports[0].port}|{.spec.ports[0].nodePort}|{.spec.selector.app}' 2>/dev/null) || { echo "service frontend-np not found"; exit 1; }
test "$s" = "NodePort|80|30080|frontend" || { echo "frontend-np must be NodePort with port 80, nodePort 30080 and selector app=frontend (type|port|nodePort|selector = $s)"; exit 1; }
n=$(kubectl get endpoints frontend-np -o jsonpath='{.subsets[*].addresses[*].ip}' | wc -w)
test "$n" = 2 || { echo "frontend-np has $n endpoints, expected 2"; exit 1; }
