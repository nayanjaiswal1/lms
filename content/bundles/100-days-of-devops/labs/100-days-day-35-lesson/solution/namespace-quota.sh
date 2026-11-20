kubectl create namespace team-a --dry-run=client -o yaml | kubectl apply -f - >/dev/null
kubectl label namespace team-a team=a --overwrite
kubectl create quota pods-quota -n team-a --hard=pods=3 --dry-run=client -o yaml | kubectl apply -f - >/dev/null
for i in 1 2 3; do kubectl get pod web$i -n team-a >/dev/null 2>&1 || kubectl run web$i -n team-a --image=nginx:1.27 >/dev/null; done
for i in $(seq 1 30); do [ "$(kubectl get resourcequota pods-quota -n team-a -o jsonpath='{.status.used.pods}')" = 3 ] && break; sleep 1; done