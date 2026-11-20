kubectl apply -f recreate-deployment.yaml
kubectl set image deployment/rcdeployment nginx=httpd:2.4