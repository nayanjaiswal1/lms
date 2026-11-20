kubectl set resources deployment web -c nginx --requests=cpu=250m,memory=128Mi --limits=cpu=250m,memory=128Mi
kubectl rollout status deployment/web --timeout=60s
sleep 5
