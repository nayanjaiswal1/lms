cd /home/labuser/work
kubectl taint nodes node-b dedicated=gpu:NoSchedule --overwrite
cat > trainer.yaml <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: trainer
  namespace: d41
spec:
  replicas: 3
  selector:
    matchLabels: {app: trainer}
  template:
    metadata:
      labels: {app: trainer}
    spec:
      nodeSelector: {pool: gpu}
      tolerations:
      - {key: dedicated, operator: Equal, value: gpu, effect: NoSchedule}
      containers:
      - name: trainer
        image: busybox:1.36
        command: ["sleep", "3600"]
EOF
kubectl apply -f trainer.yaml
kubectl rollout restart deployment/web -n d41
kubectl rollout status deployment/web -n d41 --timeout=60s
