kubectl apply -f /home/labuser/work/node2.yaml
for i in $(seq 1 30); do kubectl get node node2 -o jsonpath='{.status.conditions[?(@.type=="Ready")].status}' | grep -qx True && break; sleep 1; done
kubectl apply -f /home/labuser/work/web.yaml
