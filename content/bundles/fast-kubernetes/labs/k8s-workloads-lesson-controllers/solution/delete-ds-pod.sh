sleep 4
kubectl delete $(kubectl get pods -l name=fluentd-elasticsearch --field-selector spec.nodeName=node2 -o name | head -1) --wait=false
