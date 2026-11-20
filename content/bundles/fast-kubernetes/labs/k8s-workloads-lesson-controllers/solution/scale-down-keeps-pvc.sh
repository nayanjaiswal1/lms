kubectl scale statefulset web --replicas=2
for i in $(seq 1 30); do kubectl get pod web-2 >/dev/null 2>&1 || break; sleep 1; done
