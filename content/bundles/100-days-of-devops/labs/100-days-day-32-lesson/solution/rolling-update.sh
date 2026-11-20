kubectl delete deployment shop --ignore-not-found >/dev/null
kubectl create deployment shop --image=nginx:1.26 --replicas=3
kubectl rollout status deployment/shop --timeout=90s
kubectl patch deployment shop -p '{"spec":{"strategy":{"type":"RollingUpdate","rollingUpdate":{"maxSurge":1,"maxUnavailable":0}}}}'
kubectl set image deployment/shop nginx=nginx:1.27
kubectl rollout status deployment/shop --timeout=90s
