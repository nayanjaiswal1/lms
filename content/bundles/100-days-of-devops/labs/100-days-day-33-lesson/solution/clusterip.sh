kubectl delete service backend-svc --ignore-not-found >/dev/null
kubectl expose deployment backend --name=backend-svc --port=80 --target-port=8080
for i in $(seq 1 20); do [ -n "$(kubectl get endpoints backend-svc -o jsonpath='{.subsets[0].addresses[0].ip}' 2>/dev/null)" ] && break; sleep 1; done
