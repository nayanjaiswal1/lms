cd /home/labuser/work
cat > api.yaml <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: api
  namespace: d41
spec:
  replicas: 6
  selector:
    matchLabels: {app: api}
  template:
    metadata:
      labels: {app: api}
    spec:
      topologySpreadConstraints:
      - maxSkew: 1
        topologyKey: topology.kubernetes.io/zone
        whenUnsatisfiable: DoNotSchedule
        labelSelector:
          matchLabels: {app: api}
      containers:
      - name: api
        image: nginx:1.27
EOF
kubectl delete deployment api -n d41 --ignore-not-found --wait=true >/dev/null
kubectl apply -f api.yaml