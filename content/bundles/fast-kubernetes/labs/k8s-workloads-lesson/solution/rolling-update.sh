kubectl apply -f rolling-deployment.yaml
kubectl rollout status deployment/rolldeployment --timeout=60s
kubectl set image deployment/rolldeployment nginx=httpd:2.4
kubectl rollout status deployment/rolldeployment --timeout=60s
