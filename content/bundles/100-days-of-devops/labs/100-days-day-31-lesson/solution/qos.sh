kubectl delete pod guard burst --ignore-not-found --now >/dev/null
kubectl apply -f - <<'YAML'
apiVersion: v1
kind: Pod
metadata: {name: guard}
spec:
  containers:
  - name: app
    image: nginx:1.27
    resources:
      requests: {cpu: 250m, memory: 128Mi}
      limits: {cpu: 250m, memory: 128Mi}
---
apiVersion: v1
kind: Pod
metadata: {name: burst}
spec:
  containers:
  - name: app
    image: nginx:1.27
    resources:
      requests: {cpu: 100m}
      limits: {cpu: 500m}
YAML
