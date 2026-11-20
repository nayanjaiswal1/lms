kubectl delete deployment shop --ignore-not-found >/dev/null
kubectl create deployment shop --image=nginx:1.26 --replicas=3
kubectl rollout status deployment/shop --timeout=90s
