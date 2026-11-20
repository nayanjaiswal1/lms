kubectl -n team-a delete pod plain --ignore-not-found --wait=false >/dev/null
kubectl apply -n team-a -f - <<'EOF'
apiVersion: v1
kind: ResourceQuota
metadata: {name: compute}
spec:
  hard:
    pods: "4"
    requests.cpu: "1"
    limits.cpu: "2"
    requests.memory: 1Gi
---
apiVersion: v1
kind: LimitRange
metadata: {name: defaults}
spec:
  limits:
  - type: Container
    default: {cpu: 500m, memory: 256Mi}
    defaultRequest: {cpu: 100m, memory: 128Mi}
EOF
sleep 1
kubectl -n team-a run plain --image=nginx:1.27 --restart=Never
