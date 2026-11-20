kubectl delete pod web --ignore-not-found --now >/dev/null
kubectl run web --image=nginx:1.27 --labels=app=web,tier=frontend --port=80 --env=APP_ENV=dev
for i in $(seq 1 30); do [ "$(kubectl get pod web -o jsonpath='{.status.phase}')" = Running ] && break; sleep 1; done
