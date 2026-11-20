kubectl set selector service broken-svc app=backend
for i in $(seq 1 20); do [ "$(kubectl get endpoints broken-svc -o jsonpath='{.subsets[*].addresses[*].ip}' | wc -w)" = 2 ] && break; sleep 1; done
