cd /home/labuser/work
kubectl label nodes node-a node-c disk=ssd --overwrite
cat > cache.yaml <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: cache
  namespace: d41
spec:
  replicas: 2
  selector:
    matchLabels: {app: cache}
  template:
    metadata:
      labels: {app: cache}
    spec:
      affinity:
        nodeAffinity:
          requiredDuringSchedulingIgnoredDuringExecution:
            nodeSelectorTerms:
            - matchExpressions:
              - {key: disk, operator: In, values: [ssd]}
      containers:
      - name: cache
        image: redis:7
EOF
kubectl delete deployment cache -n d41 --ignore-not-found --wait=true >/dev/null
kubectl apply -f cache.yaml
