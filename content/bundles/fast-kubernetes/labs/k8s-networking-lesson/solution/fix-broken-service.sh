sed -i 's/app: backnd/app: backend/' broken-svc.yaml
kubectl apply -f broken-svc.yaml
