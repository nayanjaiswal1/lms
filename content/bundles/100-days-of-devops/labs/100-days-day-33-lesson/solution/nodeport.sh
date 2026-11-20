kubectl delete service frontend-np --ignore-not-found >/dev/null
kubectl create service nodeport frontend-np --tcp=80:80 --node-port=30080
kubectl set selector service frontend-np app=frontend
for i in $(seq 1 20); do [ "$(kubectl get endpoints frontend-np -o jsonpath='{.subsets[*].addresses[*].ip}' | wc -w)" = 2 ] && break; sleep 1; done