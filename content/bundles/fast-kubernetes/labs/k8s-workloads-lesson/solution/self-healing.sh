sleep 4
kubectl delete pods -l app=frontend --wait=false
